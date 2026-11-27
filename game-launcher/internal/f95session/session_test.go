package f95session

import "testing"

func TestForumThread(t *testing.T) {
	for _, tc := range []struct {
		input, target string
		id            uint64
	}{
		{"https://f95zone.to/threads/a-game.50358/page-2#post-7", "https://f95zone.to/threads/a-game.50358/", 50358},
		{"http://www.f95zone.to/threads/50358/", "https://www.f95zone.to/threads/50358/", 50358},
		{"https://f95zone.to.evil.example/threads/50358/", "", 0},
		{"https://example.org/f95zone.to/threads/50358/", "", 0},
		{"https://user@f95zone.to/threads/50358/", "", 0},
		{"https://f95zone.to:8443/threads/50358/", "", 0},
		{"https://f95zone.to/threads/game.50358fake/", "", 0},
	} {
		if target, id, ok := ForumThread(tc.input); target != tc.target || id != tc.id || ok != (tc.id != 0) {
			t.Errorf("%s => %q, %d, %v", tc.input, target, id, ok)
		}
	}
}
