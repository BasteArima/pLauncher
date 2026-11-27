package main

import (
	"os"
	"path/filepath"

	"game-launcher/internal/apperr"
	"game-launcher/internal/parser"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ImportF95Metadata imports a saved F95zone thread into an existing game.
func (a *App) ImportF95Metadata(gameID, dialogTitle string) (bool, error) {
	repo, dataDir := a.repo, a.dataDir
	if repo == nil || a.isLocked() {
		return false, nil
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   dialogTitle,
		Filters: []runtime.FileFilter{{DisplayName: "HTML", Pattern: "*.html;*.htm"}},
	})
	if err != nil {
		return false, gameInfoParseErr(err)
	}
	if path == "" || a.repo != repo || a.isLocked() {
		return false, nil
	}
	if _, err := a.gameByID(gameID); err != nil {
		return false, err
	}
	saveDir, err := os.MkdirTemp(filepath.Join(dataDir, "covers"), "f95-")
	if err != nil {
		return false, apperr.New("app.library_save", nil, "couldn't save game info: %w", err)
	}
	saved := false
	defer func() {
		if !saved {
			_ = os.RemoveAll(saveDir)
		}
	}()
	parsed, url, err := parser.ParseSavedF95(a.ctx, path, saveDir)
	if err != nil {
		return false, gameInfoParseErr(err)
	}

	a.collectionMu.Lock()
	defer a.collectionMu.Unlock()
	if a.repo != repo || a.isLocked() || a.ctx.Err() != nil {
		return false, nil
	}
	game, err := a.gameByID(gameID)
	if err != nil {
		return false, err
	}
	a.applyParsedMetadata(game, parsed, url, false, false)
	if err := repo.SaveGame(a.ctx, game); err != nil {
		return false, apperr.New("app.library_save", nil, "couldn't save game info: %w", err)
	}
	saved = true
	return true, nil
}
