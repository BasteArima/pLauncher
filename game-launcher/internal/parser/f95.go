package parser

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"game-launcher/internal/apperr"
	"game-launcher/internal/models"

	"github.com/PuerkitoBio/goquery"
	nethtml "golang.org/x/net/html"
)

// f95LanguageRe — поле "Language:" в теле первого поста.
var f95LanguageRe = regexp.MustCompile(`(?is)<b>\s*Languages?\s*:?\s*</b>\s*:?\s*(.*?)<br`)

// F95Parser реализация парсера для f95zone
type F95Parser struct {
	client *http.Client
}

// Parse загружает страницу f95, достает данные и вызывает скачивание скриншотов
func (p *F95Parser) Parse(ctx context.Context, pageURL string, saveDir string) (*models.Game, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", pageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, requestErr("F95zone", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, httpStatusErr("F95zone", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, readErr(err)
	}

	game, coverURL, screenshotURLs := f95Document(doc, pageURL)

	// Недостающие гостевые картинки пробуем взять из Latest Updates, когда сайт даёт доступ.
	// Проверке обновлений картинки не нужны: лишних запросов не делаем.
	if wantsImages(ctx, saveDir) && (coverURL == "" || len(screenshotURLs) == 0) {
		if id := f95ThreadID(pageURL); id != 0 {
			cover, screens, lerr := f95LatestImages(ctx, p.client, id, game.Title)
			if lerr != nil {
				fmt.Printf("F95: не удалось получить картинки темы %d: %v\n", id, lerr)
			}
			if coverURL == "" {
				coverURL = cover
			}
			if len(screenshotURLs) == 0 {
				screenshotURLs = screens
			}
		}
	}

	screenshotURLs = slices.DeleteFunc(screenshotURLs, func(shot string) bool { return shot == coverURL })
	downloadInto(ctx, p.client, game, coverURL, screenshotURLs, saveDir, pageURL)
	return game, nil
}

// ParseAuthenticated parses the first post read by the local F95zone session.
// Media URLs are fetched without sending the browser's session data.
func (p *F95Parser) ParseAuthenticated(ctx context.Context, pageURL, page, saveDir string) (*models.Game, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		return nil, readErr(err)
	}
	game, cover, shots := f95Document(doc, pageURL)
	if game.Title == "" || doc.Find("article.message-body div.bbWrapper").Length() == 0 {
		return nil, readErr(fmt.Errorf("F95zone first post is missing"))
	}
	downloadInto(ctx, p.client, game, cover, shots, saveDir, pageURL)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if (cover != "" && game.CoverPath == "") || (len(shots) > 0 && len(game.Images) == 0) {
		return nil, apperr.New("parse.f95_media", nil, "F95zone attachments could not be downloaded")
	}
	return game, nil
}

func f95Document(doc *goquery.Document, pageURL string) (*models.Game, string, []string) {
	game := &models.Game{
		Languages: []string{},
	}

	// 1. Заголовок и версия.
	// H1 содержит метки-префиксы (VN, Ren'Py, Completed и т.п.) отдельными
	// ссылками <a>, а уже текстом идёт "Название [версия] [разработчик]".
	// Убираем метки и разбираем оставшийся текст готовыми хелперами.
	titleSel := doc.Find("h1.p-title-value").First()
	clone := titleSel.Clone()
	clone.Find("a, .label-append, .labelLink").Remove()
	rawTitle := cleanText(clone.Text()) // "College of Mysteria [v0.13] [HappySteveGames]"

	game.Title = cleanReleaseTitle(rawTitle)
	if game.Title == "" {
		game.Title = rawTitle
	}
	game.Version = versionFromTitle(rawTitle) // "[v0.13]" -> "v0.13"
	game.Author = authorFromTitle(rawTitle)   // последняя скобка "[HappySteveGames]"

	// Движок — из меток-префиксов h1 (VN, Ren'Py, Completed): берём первую,
	// что распознаётся как движок.
	game.Engine = f95DocumentEngine(doc)

	post := doc.Find("article.message-body").First()
	body := post.Find("div.bbWrapper").First()
	htmlContent, _ := body.Html()
	if len(body.Nodes) > 0 {
		game.Description = f95Overview(body.Nodes[0])
	}

	// 2.1 Фолбэк версии: поле "Version:" в теле поста ("<b>Version</b>: 0.13").
	if game.Version == "" && htmlContent != "" {
		if m := regexp.MustCompile(`(?is)<b>\s*Version\s*:?\s*</b>\s*:?\s*([^<\n]+)`).FindStringSubmatch(htmlContent); len(m) > 1 {
			game.Version = cleanText(html.UnescapeString(m[1]))
		}
	}

	// 2.2 Фолбэк автора: поле "Developer:" в теле поста
	// ("<b>Developer</b>: <a>HappySteve</a> - <a>Patreon</a>"). Берём часть до " - ".
	if game.Author == "" && htmlContent != "" {
		if m := regexp.MustCompile(`(?is)<b>\s*Developer\s*/?\s*Publisher?\s*:?\s*</b>\s*:?\s*(.*?)<br`).FindStringSubmatch(htmlContent); len(m) > 1 {
			dev := cleanText(html.UnescapeString(stripHTMLTags(m[1])))
			if i := strings.Index(dev, " - "); i >= 0 {
				dev = dev[:i]
			}
			game.Author = cleanText(dev)
		}
	}

	// 2.5 Языки: сначала поле "Language:" первого поста, иначе ищем по всему его тексту
	// (там легко встретить название языка не по делу).
	if m := f95LanguageRe.FindStringSubmatch(htmlContent); len(m) > 1 {
		game.Languages = detectLanguages(html.UnescapeString(stripHTMLTags(m[1])))
	}
	if len(game.Languages) == 0 {
		game.Languages = detectLanguages(body.Text())
	}

	// 2.6 Теги темы (видны и без входа)
	doc.Find(".js-tagList a.tagItem").Each(func(i int, s *goquery.Selection) {
		if tag := cleanText(s.Text()); tag != "" {
			game.Tags = append(game.Tags, tag)
		}
	})

	// 3. Собираем ссылки на картинки (только из первого, главного поста)
	var coverURL string
	var screenshotURLs []string
	origin := pageOrigin(pageURL, "https://f95zone.to")

	post.Find("img.bbImage").Each(func(_ int, s *goquery.Selection) {
		src := ""

		// Логика поиска фулл-сайза
		parent := s.Parent()
		if parent.Is("a") {
			href := parent.AttrOr("href", "")
			if strings.HasPrefix(href, "http") || strings.HasPrefix(href, "//") || strings.HasPrefix(href, "/attachments/") {
				src = f95ImageURL(href, origin)
			}
		}
		if src == "" {
			src = f95ImageURL(s.AttrOr("data-src", ""), origin)
		}
		if src == "" {
			src = f95ImageURL(s.AttrOr("src", ""), origin)
		}

		// Если нашли нормальную ссылку и это не смайлик
		if src != "" && !strings.Contains(src, "smilies") {
			src = strings.ReplaceAll(src, "/thumb/", "/")

			// Если обложки еще нет - первая картинка становится обложкой
			if coverURL == "" {
				coverURL = src
			} else {
				// Остальные идут в скриншоты (с проверкой на дубликаты)
				isDup := (src == coverURL)
				for _, u := range screenshotURLs {
					if u == src {
						isDup = true
						break
					}
				}
				if !isDup {
					screenshotURLs = append(screenshotURLs, src)
				}
			}
		}
	})

	// Гостевая страница может содержать ссылку на обложку в Open Graph.
	// Принимаем только вложение F95, иначе в карточку может попасть логотип сайта.
	if coverURL == "" {
		doc.Find("meta[property='og:image']").EachWithBreak(func(_ int, meta *goquery.Selection) bool {
			candidate := f95ImageURL(meta.AttrOr("content", ""), origin)
			if f95AttachmentURL(candidate) {
				coverURL = candidate
				return false
			}
			return true
		})
	}

	return game, coverURL, screenshotURLs
}

// f95Overview follows the rendered lines of the first post, including formatted paragraphs.
func f95Overview(body *nethtml.Node) string {
	var text strings.Builder
	var walk func(*nethtml.Node)
	walk = func(node *nethtml.Node) {
		if node.Type == nethtml.TextNode {
			text.WriteString(strings.ReplaceAll(node.Data, "\n", " "))
			return
		}
		if node.Type != nethtml.ElementNode {
			return
		}
		switch node.Data {
		case "br":
			text.WriteByte('\n')
			return
		case "script", "style":
			return
		case "b", "strong":
			label, _, _ := strings.Cut(goquery.NewDocumentFromNode(node).Text(), ":")
			if strings.EqualFold(strings.TrimSpace(label), "Overview") {
				text.WriteByte('\n')
			}
		}
		for _, attr := range node.Attr {
			if attr.Key == "class" {
				classes := strings.Fields(attr.Val)
				if slices.Contains(classes, "bbCodeBlock") || slices.Contains(classes, "bbMediaWrapper") {
					return
				}
				break
			}
		}
		switch node.Data {
		case "div", "p", "ul", "ol", "li", "blockquote":
			text.WriteByte('\n')
			defer text.WriteByte('\n')
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(body)

	var overview []string
	started := false
	for _, rawLine := range strings.Split(text.String(), "\n") {
		line := cleanText(rawLine)
		label, value, _ := strings.Cut(line, ":")
		label = strings.ToLower(strings.TrimSpace(label))
		if !started {
			if label != "overview" {
				continue
			}
			started = true
			line = strings.TrimSpace(value)
		} else if f95PostField(label) {
			break
		}
		if line != "" {
			overview = append(overview, line)
		}
	}
	return strings.Join(overview, "\n")
}

func f95PostField(label string) bool {
	label = strings.ReplaceAll(strings.ReplaceAll(label, " /", "/"), "/ ", "/")
	switch label {
	case "thread updated", "game updated", "release date", "developer", "developer/publisher",
		"publisher", "censored", "censorship", "version", "os", "platform", "platforms",
		"language", "languages", "genre", "tags", "installation", "changelog", "change log",
		"downloads", "download", "screenshots", "developer notes", "system requirements",
		"extras", "credits":
		return true
	}
	return false
}

func f95ImageURL(src, origin string) string {
	src = strings.TrimSpace(src)
	if strings.HasPrefix(src, "/") || strings.HasPrefix(src, "https://") || strings.HasPrefix(src, "http://") {
		return absoluteURL(src, origin)
	}
	return ""
}

func f95AttachmentURL(src string) bool {
	u, err := url.Parse(src)
	if err != nil {
		return false
	}
	switch u.Hostname() {
	case "preview.f95zone.to", "attachments.f95zone.to":
		return true
	case "f95zone.to", "www.f95zone.to":
		return strings.HasPrefix(u.Path, "/attachments/")
	}
	return false
}

// cleanText убирает лишние пробелы и переносы строк
func cleanText(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", "")
	// Схлопываем множественные пробелы в один
	re := regexp.MustCompile(`\s+`)
	return strings.TrimSpace(re.ReplaceAllString(s, " "))
}

// stripHTMLTags вырезает все HTML теги из строки
func stripHTMLTags(s string) string {
	re := regexp.MustCompile(`<[^>]*>`)
	return re.ReplaceAllString(s, "")
}

// Read only the thread title labels, never engine names mentioned in replies.
func f95DocumentEngine(doc *goquery.Document) string {
	var labels []string
	doc.Find("h1.p-title-value").First().Find(".labelLink").Each(func(_ int, s *goquery.Selection) {
		labels = append(labels, cleanText(s.Text()))
	})
	return engineFromTokens(labels)
}
