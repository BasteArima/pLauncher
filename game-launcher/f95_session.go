package main

import (
	"context"
	"errors"

	"game-launcher/internal/apperr"
	"game-launcher/internal/f95session"
	"game-launcher/internal/models"
	"game-launcher/internal/parser"
)

func (a *App) GetF95SessionStatus() string {
	if !f95session.Supported() || a.isLocked() {
		return ""
	}
	if a.f95.SignedIn() {
		return "connected"
	}
	return "guest"
}

// SignInF95 opens the forum's own login in a separate WebView.
func (a *App) SignInF95(title string) (bool, error) {
	if a.repo == nil || a.collectionPrivate() {
		return false, nil
	}
	ok, err := a.f95.SignIn(a.ctx, title)
	return ok && !a.collectionPrivate(), f95SessionError(err)
}

func (a *App) SignOutF95() error {
	if a.collectionPrivate() {
		return nil
	}
	return f95SessionError(a.f95.SignOut(a.ctx))
}

func (a *App) usesF95Session(url string) bool {
	_, _, valid := f95session.ForumThread(url)
	return valid && a.f95.SignedIn()
}

func (a *App) parseGameInfo(ctx context.Context, p parser.SiteParser, url, saveDir string, signedIn bool) (*models.Game, error) {
	if f95, ok := p.(*parser.F95Parser); ok && signedIn {
		if a.collectionPrivate() {
			return nil, context.Canceled
		}
		page, err := a.f95.Fetch(ctx, url)
		if err != nil {
			return nil, f95SessionError(err)
		}
		return f95.ParseAuthenticated(ctx, url, page, saveDir)
	}
	return p.Parse(ctx, url, saveDir)
}

func f95SessionError(err error) error {
	switch {
	case err == nil, errors.Is(err, context.Canceled):
		return err
	case errors.Is(err, f95session.ErrSignIn):
		return apperr.New("parse.f95_sign_in", nil, "Your F95zone session has expired. Sign in again")
	default:
		return apperr.New("parse.f95_session", nil, "F95zone could not be opened in the browser: %w", err)
	}
}
