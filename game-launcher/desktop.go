package main

import (
	"context"
	"sync"
	"sync/atomic"

	"game-launcher/internal/apperr"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const backgroundFlag = "--start-in-tray"

type DesktopPreferences struct {
	Supported   bool   `json:"supported"`
	CloseToTray bool   `json:"close_to_tray"`
	Autostart   string `json:"autostart"`
}

type desktopState struct {
	mu       sync.Mutex
	stop     func()
	labels   atomic.Pointer[[3]string]
	hidden   atomic.Bool
	quitting atomic.Bool
}

func (a *App) GetDesktopPreferences() (DesktopPreferences, error) {
	p, err := desktopPreferences()
	return p, desktopError(err)
}

func desktopError(err error) error {
	if err == nil {
		return nil
	}
	return apperr.New("desktop.settings", nil, "Could not change desktop settings: %w", err)
}

func (a *App) SetCloseToTray(enabled bool) error { return desktopError(setCloseToTray(enabled)) }
func (a *App) SetAutostart(mode string) error    { return desktopError(setAutostart(mode)) }
func (a *App) SetTrayLabels(open, settings, quit string) {
	a.desktop.labels.Store(&[3]string{open, settings, quit})
}

func (a *App) ensureTray() bool {
	d := &a.desktop
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stop == nil {
		d.stop = startTray(func() [3]string {
			if labels := d.labels.Load(); labels != nil {
				return *labels
			}
			return [3]string{"Open pLauncher", "Settings", "Quit"}
		}, func(action int) {
			switch action {
			case 1, 2:
				a.showFromSecondInstance()
				if action == 2 && !a.isLocked() {
					a.emit("tray-settings")
				}
			case 3:
				a.quitDesktop()
			}
		})
	}
	return d.stop != nil
}

func (a *App) beforeClose(ctx context.Context) bool {
	if a.desktop.quitting.Load() || !closeToTrayEnabled() || !a.ensureTray() {
		return false
	}
	a.desktop.hidden.Store(true)
	runtime.WindowHide(ctx)
	return true
}
func (a *App) quitDesktop() {
	a.desktop.quitting.Store(true)
	runtime.Quit(a.ctx)
}
func (a *App) stopTray() {
	a.desktop.mu.Lock()
	defer a.desktop.mu.Unlock()
	if a.desktop.stop != nil {
		a.desktop.stop()
		a.desktop.stop = nil
	}
}
