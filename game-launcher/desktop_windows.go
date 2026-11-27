package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const prefsKey = `Software\pLauncher`

func closeToTrayEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, prefsKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	value, _, _ := k.GetIntegerValue("CloseToTray")
	return value == 1
}

func setCloseToTray(enabled bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, prefsKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	var value uint32
	if enabled {
		value = 1
	}
	return k.SetDWordValue("CloseToTray", value)
}

func desktopPreferences() (DesktopPreferences, error) {
	return readDesktopPreferences(runKey)
}

func readDesktopPreferences(startupKey string) (DesktopPreferences, error) {
	p := DesktopPreferences{Supported: true, CloseToTray: closeToTrayEnabled(), Autostart: "off"}
	k, err := registry.OpenKey(registry.CURRENT_USER, startupKey, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	defer k.Close()
	cmd, _, err := k.GetStringValue("pLauncher")
	if errors.Is(err, registry.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	p.Autostart = "window"
	if strings.HasSuffix(cmd, " "+backgroundFlag) {
		p.Autostart = "tray"
	}
	return p, nil
}

func setAutostart(mode string) error {
	return writeAutostart(runKey, mode)
}
func writeAutostart(startupKey, mode string) error {
	if mode != "off" && mode != "tray" && mode != "window" {
		return fmt.Errorf("invalid startup mode")
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, startupKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if mode == "off" {
		err = k.DeleteValue("pLauncher")
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := `"` + exe + `"`
	if mode == "tray" {
		cmd += " " + backgroundFlag
	}
	return k.SetStringValue("pLauncher", cmd)
}

func trayText(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func trayMenu(hwnd win.HWND, labels [3]string, x, y int32) int {
	menu := win.CreatePopupMenu()
	if menu == 0 {
		return 0
	}
	defer win.DestroyMenu(menu)
	for i, label := range labels {
		item := win.MENUITEMINFO{FMask: win.MIIM_ID | win.MIIM_STRING, WID: uint32(i + 1), DwTypeData: trayText(label)}
		item.CbSize = uint32(unsafe.Sizeof(item))
		win.InsertMenuItem(menu, uint32(i), true, &item)
	}
	win.SetForegroundWindow(hwnd)
	id := win.TrackPopupMenu(menu, win.TPM_RETURNCMD|win.TPM_RIGHTBUTTON, x, y, 0, hwnd, nil)
	win.PostMessage(hwnd, win.WM_NULL, 0, 0)
	return int(id)
}

// One hidden top-level window receives shell callbacks and Explorer's restart broadcast.
// Menu dispatch runs off its message thread so Quit can wait for icon removal.
func startTray(labels func() [3]string, action func(int)) func() {
	ready := make(chan win.HWND, 1)
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		const callback = win.WM_APP + 1
		recreated := win.RegisterWindowMessage(trayText("TaskbarCreated"))
		instance := win.GetModuleHandle(nil)
		name := trayText("pLauncher.NotificationArea")
		var data win.NOTIFYICONDATA
		add := func() bool {
			if !win.Shell_NotifyIcon(win.NIM_ADD, &data) {
				return false
			}
			data.UVersion = win.NOTIFYICON_VERSION_4
			if !win.Shell_NotifyIcon(win.NIM_SETVERSION, &data) {
				win.Shell_NotifyIcon(win.NIM_DELETE, &data)
				return false
			}
			return true
		}
		proc := func(hwnd win.HWND, msg uint32, w, l uintptr) uintptr {
			switch msg {
			case callback:
				switch uint16(l) {
				case win.NIN_SELECT, win.NIN_KEYSELECT:
					go action(1)
				case win.WM_CONTEXTMENU:
					if id := trayMenu(hwnd, labels(), int32(int16(w)), int32(int16(w>>16))); id != 0 {
						go action(id)
					}
				}
				return 0
			case recreated:
				if data.HWnd != 0 && !add() {
					go action(1)
				}
				return 0
			case win.WM_CLOSE:
				win.PostQuitMessage(0)
				return 0
			}
			return win.DefWindowProc(hwnd, msg, w, l)
		}
		class := win.WNDCLASSEX{HInstance: instance, LpszClassName: name, LpfnWndProc: syscall.NewCallback(proc)}
		class.CbSize = uint32(unsafe.Sizeof(class))
		if win.RegisterClassEx(&class) == 0 {
			ready <- 0
			return
		}
		defer win.UnregisterClass(name)
		hwnd := win.CreateWindowEx(0, name, name, 0, 0, 0, 0, 0, 0, 0, instance, nil)
		if hwnd == 0 {
			ready <- 0
			return
		}
		defer win.DestroyWindow(hwnd)
		exe, _ := os.Executable()
		icon := win.ExtractIcon(instance, trayText(exe), 0)
		if icon > 1 {
			defer win.DestroyIcon(icon)
		} else {
			icon = win.LoadIcon(0, win.MAKEINTRESOURCE(win.IDI_APPLICATION))
		}
		data = win.NOTIFYICONDATA{HWnd: hwnd, UID: 1, HIcon: icon, UFlags: win.NIF_ICON | win.NIF_TIP | win.NIF_MESSAGE | win.NIF_SHOWTIP, UCallbackMessage: callback}
		data.CbSize = uint32(unsafe.Sizeof(data))
		copy(data.SzTip[:], syscall.StringToUTF16("pLauncher"))
		if !add() {
			ready <- 0
			return
		}
		defer win.Shell_NotifyIcon(win.NIM_DELETE, &data)
		ready <- hwnd
		var m win.MSG
		for win.GetMessage(&m, 0, 0, 0) > 0 {
			win.TranslateMessage(&m)
			win.DispatchMessage(&m)
		}
	}()
	hwnd := <-ready
	if hwnd == 0 {
		<-done
		return nil
	}
	return func() { win.PostMessage(hwnd, win.WM_CLOSE, 0, 0); <-done }
}
