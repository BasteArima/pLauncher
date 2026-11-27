package parser

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type steamFixtureTransport func(*http.Request) (*http.Response, error)

func (f steamFixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSteamCovers(t *testing.T) {
	const details = `{"42":{"success":true,"data":{"name":"Fixture","header_image":"https://cdn.test/header.jpg"}}}`
	const assets = `{"response":{"store_items":[{"assets":{"asset_url_format":"steam/apps/42/${FILENAME}?t=1","main_capsule_2x":"rev/wide.jpg","library_capsule":"rev/tall.jpg"}}]}}`
	for _, tc := range []struct {
		name, wide, tall string
		storeAssets      bool
	}{
		{"pair", "rev/wide.jpg", "rev/tall.jpg", true},
		{"only wide", "rev/wide.jpg", "", true},
		{"only tall", "", "rev/tall.jpg", true},
		{"missing artwork", "", "", true},
		{"fallback without asset service", "header.jpg", "library_600x900.jpg", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			transport := steamFixtureTransport(func(r *http.Request) (*http.Response, error) {
				requests++
				status, mime, body := 200, "application/json", ""
				switch r.URL.Path {
				case "/api/appdetails":
					body = details
				case "/IStoreBrowseService/GetItems/v1/":
					if tc.storeAssets && strings.Contains(r.URL.Query().Get("input_json"), `"country_code":"US"`) {
						body = assets
					} else {
						status = 503
					}
				default:
					mime = "image/jpeg"
					for _, path := range []string{tc.wide, tc.tall} {
						if path != "" && strings.HasSuffix(r.URL.Path, "/"+path) {
							body = path
						}
					}
					if body == "" {
						status, mime = 404, "text/html"
					}
				}
				return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {mime}}, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			p := SteamParser{client: &http.Client{Transport: transport}}
			ctx := context.Background()
			const page = "https://store.steampowered.com/app/42/"
			if _, err := p.Parse(ctx, page, ""); err != nil || requests != 1 {
				t.Fatalf("metadata check: %v, %d requests", err, requests)
			}
			primary, secondary := tc.wide, tc.tall
			if primary == "" {
				primary, secondary = secondary, ""
			}
			for _, dir := range []string{"", t.TempDir()} {
				g, err := p.Parse(WithPreviewImages(ctx), page, dir)
				if err != nil {
					t.Fatal(err)
				}
				for _, cover := range []struct{ path, want string }{{g.CoverPath, primary}, {g.CoverPathTall, secondary}} {
					if cover.want == "" {
						if cover.path != "" {
							t.Errorf("unexpected cover %q", cover.path)
						}
					} else if dir == "" {
						if !strings.Contains(cover.path, "/"+cover.want) {
							t.Errorf("preview %q, want %q", cover.path, cover.want)
						}
					} else {
						body, err := os.ReadFile(cover.path)
						if err != nil || filepath.Dir(cover.path) != dir || string(body) != cover.want {
							t.Errorf("download %q, want %q: %v", cover.path, cover.want, err)
						}
					}
				}
			}
		})
	}
}
