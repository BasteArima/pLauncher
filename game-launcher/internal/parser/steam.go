package parser

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"game-launcher/internal/apperr"
	"game-launcher/internal/models"
)

// SteamParser получает данные через официальный appdetails API Steam (без скрейпинга).
type SteamParser struct {
	client *http.Client
}

var steamAppID = regexp.MustCompile(`/app/(\d+)`)

// steamResponse описывает нужные поля ответа store API.
type steamResponse map[string]struct {
	Success bool `json:"success"`
	Data    struct {
		Name             string   `json:"name"`
		ShortDescription string   `json:"short_description"`
		HeaderImage      string   `json:"header_image"`
		Developers       []string `json:"developers"`
		Publishers       []string `json:"publishers"`
		Genres           []struct {
			Description string `json:"description"`
		} `json:"genres"`
		Screenshots []struct {
			PathFull string `json:"path_full"`
		} `json:"screenshots"`
	} `json:"data"`
}

func (p *SteamParser) Parse(ctx context.Context, pageURL string, saveDir string) (*models.Game, error) {
	m := steamAppID.FindStringSubmatch(pageURL)
	if len(m) < 2 {
		return nil, apperr.New("steam.appid", nil, "couldn't determine the Steam app ID from the link")
	}
	appID := m[1]

	apiURL := fmt.Sprintf("https://store.steampowered.com/api/appdetails?appids=%s&l=russian", appID)
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, requestErr("Steam", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, httpStatusErr("Steam", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var parsed steamResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, apperr.New("parse.read", nil, "error parsing Steam response: %w", err)
	}
	entry, ok := parsed[appID]
	if !ok || !entry.Success {
		return nil, apperr.New("steam.nodata", apperr.P{"id": appID}, "Steam returned no data for app %s", appID)
	}
	d := entry.Data

	game := &models.Game{Languages: []string{}}
	game.Title = cleanText(d.Name)
	game.Description = cleanText(html.UnescapeString(stripHTMLTags(d.ShortDescription)))
	if game.Description == "" {
		game.Description = ""
	}
	for _, g := range d.Genres {
		if g.Description != "" {
			game.Tags = append(game.Tags, g.Description)
		}
	}

	// Автор — разработчик (фолбэк на издателя). Движка у Steam API нет.
	if len(d.Developers) > 0 {
		game.Author = cleanText(d.Developers[0])
	} else if len(d.Publishers) > 0 {
		game.Author = cleanText(d.Publishers[0])
	}

	if !wantsImages(ctx, saveDir) {
		return game, nil
	}

	var screenshotURLs []string
	for _, s := range d.Screenshots {
		if s.PathFull != "" {
			screenshotURLs = append(screenshotURLs, s.PathFull)
		}
	}

	assets := p.storeAssets(ctx, appID)
	wide := p.firstCover(ctx, saveDir, pageURL, "cover_wide_", assets.url(assets.MainCapsule2x), assets.url(assets.MainCapsule), d.HeaderImage)
	tall := p.firstCover(ctx, saveDir, pageURL, "cover_tall_", assets.url(assets.LibraryCapsule2x), assets.url(assets.LibraryCapsule),
		steamAssetCDN+"steam/apps/"+appID+"/library_600x900.jpg")
	downloadInto(ctx, p.client, game, "", screenshotURLs, saveDir, pageURL)
	game.CoverPath, game.CoverPathTall = wide, tall
	if wide == "" {
		game.CoverPath, game.CoverPathTall = tall, ""
	}
	return game, nil
}

const steamAssetCDN = "https://shared.fastly.steamstatic.com/store_item_assets/"

type steamAssets struct {
	Format           string `json:"asset_url_format"`
	MainCapsule      string `json:"main_capsule"`
	MainCapsule2x    string `json:"main_capsule_2x"`
	LibraryCapsule   string `json:"library_capsule"`
	LibraryCapsule2x string `json:"library_capsule_2x"`
}

func (a steamAssets) url(filename string) string {
	if filename == "" || !strings.Contains(a.Format, "${FILENAME}") {
		return ""
	}
	return steamAssetCDN + strings.Replace(a.Format, "${FILENAME}", filename, 1)
}

// Steam may publish each capsule under its own revision-specific directory.
func (p *SteamParser) storeAssets(ctx context.Context, appID string) steamAssets {
	query := fmt.Sprintf(`{"ids":[{"appid":%s}],"context":{"language":"russian","country_code":"US"},"data_request":{"include_assets":true}}`, appID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://api.steampowered.com/IStoreBrowseService/GetItems/v1/?input_json="+url.QueryEscape(query), nil)
	if err != nil {
		return steamAssets{}
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return steamAssets{}
	}
	defer resp.Body.Close()
	var data struct {
		Response struct {
			Items []struct {
				Assets steamAssets `json:"assets"`
			} `json:"store_items"`
		} `json:"response"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&data) != nil || len(data.Response.Items) == 0 {
		return steamAssets{}
	}
	return data.Response.Items[0].Assets
}

func (p *SteamParser) firstCover(ctx context.Context, saveDir, referer, prefix string, candidates ...string) string {
	for _, candidate := range candidates {
		if ctx.Err() != nil {
			break
		}
		if candidate == "" {
			continue
		}
		if saveDir != "" {
			paths := DownloadImagesAsync(ctx, p.client, []string{candidate}, saveDir, referer, prefix)
			if len(paths) > 0 {
				return paths[0]
			}
		} else if p.previewImageExists(ctx, candidate) {
			return candidate
		}
	}
	return ""
}

func (p *SteamParser) previewImageExists(ctx context.Context, candidate string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, candidate, nil)
	if err != nil {
		return false
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK && strings.HasPrefix(resp.Header.Get("Content-Type"), "image/")
}
