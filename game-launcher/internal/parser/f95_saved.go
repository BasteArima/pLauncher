package parser

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"

	"game-launcher/internal/apperr"
	"game-launcher/internal/models"

	"github.com/PuerkitoBio/goquery"
)

const maxF95SavedPage = 16 << 20

// ParseSavedF95 reads an HTML copy of a thread and downloads its F95zone attachments.
func ParseSavedF95(ctx context.Context, filePath, saveDir string) (*models.Game, string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, "", readErr(err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxF95SavedPage+1))
	if err != nil {
		return nil, "", readErr(err)
	}
	if len(data) > maxF95SavedPage {
		return nil, "", invalidF95SavedPage()
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(data))
	if err != nil {
		return nil, "", readErr(err)
	}

	pageURL := doc.Find("head link[rel='canonical']").First().AttrOr("href", "")
	link, err := url.Parse(pageURL)
	if err != nil || link.Scheme != "https" || link.User != nil ||
		(link.Host != "f95zone.to" && link.Host != "www.f95zone.to") ||
		!strings.HasPrefix(link.Path, "/threads/") || f95ThreadID(link.Path) == 0 {
		return nil, "", invalidF95SavedPage()
	}
	game, cover, shots := f95Document(doc, pageURL)
	if game.Title == "" || doc.Find("article.message-body").First().Find("div.bbWrapper").Length() == 0 {
		return nil, "", invalidF95SavedPage()
	}
	if !savedF95Image(cover) {
		cover = ""
	}
	shots = slices.DeleteFunc(shots, func(shot string) bool { return !savedF95Image(shot) })

	client := newHTTPClient("")
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 || !savedF95Image(req.URL.String()) {
			return http.ErrUseLastResponse
		}
		return nil
	}
	downloadInto(ctx, client, game, cover, shots, saveDir, pageURL)
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	if (cover != "" && game.CoverPath == "") || (len(shots) > 0 && len(game.Images) == 0) {
		return nil, "", apperr.New("parse.saved_f95_media", nil, "F95zone attachments could not be downloaded")
	}
	return game, pageURL, nil
}

func savedF95Image(src string) bool {
	u, err := url.Parse(src)
	return err == nil && u.Scheme == "https" && u.User == nil && u.Port() == "" && f95AttachmentURL(src)
}

func invalidF95SavedPage() error {
	return apperr.New("parse.saved_f95", nil, "Select an HTML file saved from an F95zone game thread")
}
