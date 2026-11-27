//go:build !windows

package main

import "errors"

func closeToTrayEnabled() bool                        { return false }
func desktopPreferences() (DesktopPreferences, error) { return DesktopPreferences{}, nil }
func setCloseToTray(bool) error                       { return errors.New("not supported") }
func setAutostart(string) error                       { return errors.New("not supported") }
func startTray(func() [3]string, func(int)) func()    { return nil }
