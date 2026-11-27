package f95session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const HelperFlag = "--f95-session"
const loginURL = "https://f95zone.to/login/"

var (
	ErrSignIn  = errors.New("F95zone sign-in required")
	ErrBlocked = errors.New("F95zone browser could not open the thread")
)

type Session struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	work   map[context.Context]context.CancelFunc
}

type response struct {
	State string `json:"state"`
	HTML  string `json:"html,omitempty"`
}

func Supported() bool { return runtime.GOOS == "windows" }

// ForumThread normalizes post and page links to the first page of the same thread.
func ForumThread(raw string) (string, uint64, bool) {
	u, err := url.Parse(raw)
	if err != nil || !forumHost(u) || (u.Scheme != "https" && u.Scheme != "http") {
		return "", 0, false
	}
	path, ok := strings.CutPrefix(u.Path, "/threads/")
	if !ok {
		return "", 0, false
	}
	part, _, _ := strings.Cut(path, "/")
	idText := part[strings.LastIndexByte(part, '.')+1:]
	id, err := strconv.ParseUint(idText, 10, 64)
	if err != nil || id == 0 {
		return "", 0, false
	}
	return (&url.URL{Scheme: "https", Host: u.Host, Path: "/threads/" + part + "/"}).String(), id, true
}

func forumHost(u *url.URL) bool {
	return u != nil && u.User == nil && (strings.EqualFold(u.Host, "f95zone.to") || strings.EqualFold(u.Host, "www.f95zone.to"))
}

func forumOrigin(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && forumHost(u)
}

func profileRoot() (string, error) {
	dir, err := os.UserCacheDir()
	return filepath.Join(dir, "pLauncher", "F95zone"), err
}

func (s *Session) SignedIn() bool {
	dir, err := profileRoot()
	if err != nil || !Supported() {
		return false
	}
	_, err = os.Stat(filepath.Join(dir, "signed-in"))
	return err == nil
}

func (s *Session) Cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
	for _, cancel := range s.work {
		cancel()
	}
}

// Context also cancels the media downloads that follow a browser request.
func (s *Session) Context(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	s.mu.Lock()
	if s.work == nil {
		s.work = make(map[context.Context]context.CancelFunc)
	}
	s.work[ctx] = cancel
	s.mu.Unlock()
	return ctx, func() {
		cancel()
		s.mu.Lock()
		delete(s.work, ctx)
		s.mu.Unlock()
	}
}

func (s *Session) SignIn(ctx context.Context, title string) (bool, error) {
	result, err := s.run(ctx, "login", "", title, 5*time.Minute)
	return result.State == "ok", err
}

func (s *Session) SignOut(ctx context.Context) error {
	_, err := s.run(ctx, "logout", "", "", 30*time.Second)
	return err
}

func (s *Session) Fetch(ctx context.Context, rawURL string) (string, error) {
	target, _, ok := ForumThread(rawURL)
	if !ok {
		return "", ErrBlocked
	}
	result, err := s.run(ctx, "fetch", target, "", 40*time.Second)
	return result.HTML, err
}

func (s *Session) run(ctx context.Context, mode, target, title string, timeout time.Duration) (response, error) {
	var result response
	if !Supported() {
		return result, ErrBlocked
	}
	s.mu.Lock()
	if s.cancel != nil {
		s.mu.Unlock()
		return result, errors.New("another F95zone session operation is in progress")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	s.cancel = cancel
	s.mu.Unlock()
	defer func() {
		cancel()
		s.mu.Lock()
		s.cancel = nil
		s.mu.Unlock()
	}()

	exe, err := os.Executable()
	if err != nil {
		return result, err
	}
	data, err := exec.CommandContext(ctx, exe, HelperFlag, mode, target, title).Output()
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return result, err
	}
	if result.State == "closed" {
		return result, nil
	}
	if result.State == "blocked" {
		return result, ErrBlocked
	}
	if result.State != "ok" && result.State != "guest" {
		return result, errors.New("unexpected F95zone session response")
	}
	dir, err := profileRoot()
	if err != nil {
		return result, err
	}
	marker := filepath.Join(dir, "signed-in")
	if result.State == "guest" || mode == "logout" {
		if err := os.Remove(marker); err != nil && !errors.Is(err, os.ErrNotExist) {
			return result, err
		}
		if result.State == "guest" {
			return result, ErrSignIn
		}
	}
	if mode == "login" {
		err = os.WriteFile(marker, nil, 0600)
	}
	return result, err
}

// RunHelper owns the isolated browser profile in a process without Wails bindings.
func RunHelper(mode, target, title string, out io.Writer) error {
	switch mode {
	case "login":
		target = loginURL
	case "fetch":
		var ok bool
		target, _, ok = ForumThread(target)
		if !ok {
			return ErrBlocked
		}
	case "logout":
		target = ""
	default:
		return fmt.Errorf("unknown F95zone session operation %q", mode)
	}
	dir, err := profileRoot()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	result, err := runBrowser(mode, filepath.Join(dir, "WebView"), target, title, forumOrigin)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(result)
}
