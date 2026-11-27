package main

import (
	"fmt"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"
)

// Exercise the real registry operations in a disposable key outside Windows startup.
func TestDesktopAutostart(t *testing.T) {
	key := fmt.Sprintf(`Software\pLauncher-test-%d-%d`, os.Getpid(), time.Now().UnixNano())
	defer registry.DeleteKey(registry.CURRENT_USER, key)
	for _, mode := range []string{"tray", "window", "off", "off"} {
		if err := writeAutostart(key, mode); err != nil {
			t.Fatal(err)
		}
		p, err := readDesktopPreferences(key)
		if err != nil || p.Autostart != mode {
			t.Fatalf("mode=%q, prefs=%+v, err=%v", mode, p, err)
		}
		if mode == "off" {
			continue
		}
		k, err := registry.OpenKey(registry.CURRENT_USER, key, registry.QUERY_VALUE)
		if err != nil {
			t.Fatal(err)
		}
		cmd, _, err := k.GetStringValue("pLauncher")
		k.Close()
		exe, _ := os.Executable()
		want := `"` + exe + `"`
		if mode == "tray" {
			want += " " + backgroundFlag
		}
		if err != nil || cmd != want {
			t.Fatalf("got %q (%v), want %q", cmd, err, want)
		}
	}
}
