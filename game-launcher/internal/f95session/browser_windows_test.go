package f95session

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestWebViewSession(t *testing.T) {
	if os.Getenv("PLAUNCHER_F95_WEBVIEW_TEST") != "1" {
		t.Skip("requires the local Windows WebView2 runtime")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Path == "/login" {
			fmt.Fprint(w, `<!doctype html><html data-logged-in="false" data-template="login">
			<h1>Fixture login</h1><form><input aria-label="Test username"></form>
			<script>
			function waitForVisibleForm() {
				const input = document.querySelector("input");
				if (document.visibilityState === "visible" && input.getBoundingClientRect().width > 0) {
					location.replace("/set-session");
				} else {
					requestAnimationFrame(waitForVisibleForm);
				}
			}
			requestAnimationFrame(waitForVisibleForm);
			</script></html>`)
			return
		}
		loggedIn := r.URL.Path == "/set-session"
		if loggedIn {
			http.SetCookie(w, &http.Cookie{Name: "test_session", Value: "ok", Path: "/", MaxAge: 3600, HttpOnly: true})
		}
		if cookie, err := r.Cookie("test_session"); err == nil && cookie.Value == "ok" {
			loggedIn = true
		}
		fmt.Fprintf(w, `<!doctype html><html data-logged-in="%t" data-template="thread_view">
		<h1 class="p-title-value">Fixture</h1>
		<article class="message-body"><div class="bbWrapper">First post</div></article>
		<article class="message-body"><div class="bbWrapper">Ignored reply</div></article>
		</html>`, loggedIn)
	}))
	defer server.Close()
	profile := t.TempDir()
	t.Cleanup(func() {
		// WebView2 can finish writing its isolated test profile after its host exits.
		deadline := time.Now().Add(3 * time.Second)
		for os.RemoveAll(profile) != nil && time.Now().Before(deadline) {
			time.Sleep(50 * time.Millisecond)
		}
	})
	for _, tc := range []struct {
		mode, path, want string
	}{
		{"login", "/login", "ok"},
		{"fetch", "/thread", "ok"},
		{"logout", "", "ok"},
		{"fetch", "/thread", "guest"},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestWebViewFixtureHelper$")
		cmd.Env = append(os.Environ(), "PLAUNCHER_TEST_BROWSER_PROFILE="+profile, "PLAUNCHER_TEST_BROWSER_MODE="+tc.mode,
			"PLAUNCHER_TEST_BROWSER_URL="+server.URL+tc.path, "PLAUNCHER_TEST_BROWSER_ORIGIN="+server.URL+"/")
		output, err := cmd.Output()
		cancel()
		if err != nil {
			if exit, ok := err.(*exec.ExitError); ok {
				t.Fatalf("%s: %v\n%s", tc.mode, err, exit.Stderr)
			}
			t.Fatal(err)
		}
		var r response
		if err := json.Unmarshal(output, &r); err != nil || r.State != tc.want {
			t.Fatalf("%s %s: state=%q, %v", tc.mode, tc.path, r.State, err)
		}
		if tc.mode == "fetch" && tc.want == "ok" && (!strings.Contains(r.HTML, "First post") || strings.Contains(r.HTML, "Ignored reply")) {
			t.Fatal("expected only the first post")
		}
	}
}

func TestWebViewFixtureHelper(t *testing.T) {
	profile := os.Getenv("PLAUNCHER_TEST_BROWSER_PROFILE")
	if profile == "" {
		t.Skip("runs as a subprocess of TestWebViewSession")
	}
	origin := os.Getenv("PLAUNCHER_TEST_BROWSER_ORIGIN")
	allowed := func(u string) bool { return strings.HasPrefix(u, origin) }
	result, err := runBrowser(os.Getenv("PLAUNCHER_TEST_BROWSER_MODE"), profile, os.Getenv("PLAUNCHER_TEST_BROWSER_URL"), "F95zone test", allowed)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		t.Fatal(err)
	}
	os.Exit(0)
}
