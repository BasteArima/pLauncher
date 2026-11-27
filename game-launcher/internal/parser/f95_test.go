package parser

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// AVIF-заголовок: сервер F95 отдаёт такие данные и по ссылкам вида .png
var avifBytes = append([]byte{0, 0, 0, 0x20}, []byte("ftypavif----")...)

// Страница темы глазами гостя: вместо вложений — призыв войти, картинок в посте нет.
const f95GuestPage = `<html><body>
<h1 class="p-title-value"><span class="p-title-prefix"><a class="labelLink"><span>VN</span></a><a class="labelLink"><span>Ren&#039;Py</span></a></span>Living with Chainsaw [v0.90] [Dr.Ergenecon]</h1>
<dl class="tagList"><dd><span class="js-tagList">
<a href="/tags/2dcg/" class="tagItem" dir="auto"> 2dcg </a>
<a href="/tags/romance/" class="tagItem" dir="auto"> romance </a>
</span></dd></dl>
<article class="message-body js-selectToQuote"><div class="bbWrapper">
Log in or register to see attachments
<b>Overview</b>:<br />A story about a boy and a chainsaw.<br /><b>Language</b>: English, Turkish.<br />
Thanks to the Russian translator!
</div></article>
<article class="message-body"><div class="bbWrapper"><img class="bbImage" src="https://example.com/reply.jpg" /></div></article>
</body></html>`

func TestF95GuestPageUsesLatestJSON(t *testing.T) {
	var searches []string
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/threads/", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, f95GuestPage) })
	mux.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) {
		term := r.URL.Query().Get("search")
		searches = append(searches, term)
		if term != "Living" { // первое (самое длинное) слово темы не находит
			fmt.Fprint(w, `{"status":"ok","msg":{"data":[{"thread_id":1,"cover":"x","screens":[]}]}}`)
			return
		}
		fmt.Fprintf(w, `{"status":"ok","msg":{"data":[{"thread_id":295551,"cover":"%[1]s/img/cover.png","screens":["%[1]s/img/a.png","%[1]s/img/cover.png","%[1]s/img/b.png"]}]}}`, srv.URL)
	})
	mux.HandleFunc("/img/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/avif")
		w.Write(avifBytes)
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()

	saved := f95LatestURL
	f95LatestURL = srv.URL + "/latest"
	defer func() { f95LatestURL = saved }()

	pageURL := srv.URL + "/threads/living-with-chainsaw-v0-90-dr-ergenecon.295551/"
	p := &F95Parser{client: srv.Client()}
	dir := t.TempDir()
	g, err := p.Parse(context.Background(), pageURL, dir)
	if err != nil {
		t.Fatal(err)
	}

	if g.Title != "Living with Chainsaw" || g.Version != "v0.90" || g.Author != "Dr.Ergenecon" {
		t.Errorf("текст: %q %q %q", g.Title, g.Version, g.Author)
	}
	if want := []string{"2dcg", "romance"}; !reflect.DeepEqual(g.Tags, want) {
		t.Errorf("tags = %v, want %v", g.Tags, want)
	}
	// Только поле Language: русский упомянут в тексте поста, но языком игры не указан
	if want := []string{"English", "Türkçe"}; !reflect.DeepEqual(g.Languages, want) {
		t.Errorf("languages = %v, want %v", g.Languages, want)
	}
	if want := []string{"Chainsaw", "Living"}; !reflect.DeepEqual(searches, want) {
		t.Errorf("поиски = %v, want %v", searches, want)
	}
	// Обложка не дублируется в скриншотах, расширение соответствует настоящему формату
	if filepath.Base(g.CoverPath) != "cover_0.avif" {
		t.Errorf("cover = %q", g.CoverPath)
	}
	if len(g.Images) != 2 || filepath.Base(g.Images[0]) != "shot_0.avif" {
		t.Errorf("images = %v", g.Images)
	}
	if _, err := os.Stat(g.CoverPath); err != nil {
		t.Error(err)
	}

	// Проверка обновлений (только метаданные) в JSON не ходит
	searches = nil
	g, err = p.Parse(context.Background(), pageURL, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(searches) != 0 || g.Version != "v0.90" {
		t.Errorf("проверка обновлений: поиски %v, версия %q", searches, g.Version)
	}

	// Предпросмотр получает удалённые ссылки через JSON, но не скачивает картинки.
	searches = nil
	g, err = p.Parse(WithPreviewImages(context.Background()), pageURL, "")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(searches, []string{"Chainsaw", "Living"}) || g.Version != "v0.90" || g.CoverPath != srv.URL+"/img/cover.png" || len(g.Images) != 2 {
		t.Errorf("предпросмотр: поиски %v, версия %q", searches, g.Version)
	}
}

func TestF95FormattedOverview(t *testing.T) {
	const page = `<article class="message-body"><div class="bbWrapper">
		<div class="bbCodeBlock"><b>Overview:</b> Quoted game</div>
		<div><strong><span>Overview</span></strong>: An opening line.</div>
		<div><p><b>Welcome to the studio!</b></p>A second paragraph &amp; a detail.</div>
		<br><strong>Developer / Publisher:</strong> Studio
		<br><strong>Downloads:</strong> Download links
	</div></article><article class="message-body"><div class="bbWrapper">
		<b>Overview:</b> Reply text.
	</div></article>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, page)
	}))
	defer srv.Close()

	p := &F95Parser{client: srv.Client()}
	g, err := p.Parse(context.Background(), srv.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	if want := "An opening line.\nWelcome to the studio!\nA second paragraph & a detail."; g.Description != want {
		t.Errorf("description = %q, want %q", g.Description, want)
	}
}

func TestF95PublicImages(t *testing.T) {
	for _, tc := range []struct {
		name, page, cover string
		shots             []string
	}{
		{
			name: "first post",
			page: `<article class="message-body"><div class="bbWrapper">
				<a href="/attachments/cover.12/"><img class="bbImage" src="/uploads/thumb/cover.webp"></a>
				<img class="bbImage" data-src="//cdn.example.org/shot.webp" src="data:image/gif;base64,placeholder">
			</div></article>`,
			cover: "/attachments/cover.12/",
			shots: []string{"https://cdn.example.org/shot.webp"},
		},
		{
			name: "social preview attachment",
			page: `<meta property="og:image" content="https://f95zone.to/styles/logo.png">
			       <meta property="og:image" content="//preview.f95zone.to/2026/11/42_cover.png">`,
			cover: "https://preview.f95zone.to/2026/11/42_cover.png",
		},
		{
			name: "site logo only",
			page: `<meta property="og:image" content="https://f95zone.to/styles/logo.png">`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, tc.page)
			}))
			defer srv.Close()
			p := &F95Parser{client: srv.Client()}
			g, err := p.Parse(context.Background(), srv.URL, "")
			if err != nil {
				t.Fatal(err)
			}
			if want := absoluteURL(tc.cover, srv.URL); g.CoverPath != want || !slices.Equal(g.Images, tc.shots) {
				t.Errorf("cover = %q, shots = %v, want %q and %v", g.CoverPath, g.Images, want, tc.shots)
			}
		})
	}
}

func TestParseSavedF95(t *testing.T) {
	const page = `<html><head>
		<link rel="canonical" href="https://f95zone.to/threads/fictional-game.42/">
		<meta property="og:image" content="https://f95zone.to/assets/images/logo.png">
	</head><body>
		<h1 class="p-title-value">Fictional Game [v1.0] [Studio]</h1>
		<article class="message-body"><div class="bbWrapper">
			<div><img class="bbImage lazyload" data-src="https://attachments.f95zone.to/2026/07/1_cover.png">
			<b>Overview</b>:<br>A short description.</div>
			<br><b>Thread Updated</b>: 2026-11-27
			<a href="https://attachments.f95zone.to/2026/07/2_shot.png">
				<img class="bbImage lazyload" data-src="https://attachments.f95zone.to/2026/07/thumb/2_shot.png">
			</a>
			<img class="bbImage" src="https://example.org/external.png">
		</div></article>
	</body></html>`
	path := filepath.Join(t.TempDir(), "thread.html")
	if err := os.WriteFile(path, []byte(page), 0600); err != nil {
		t.Fatal(err)
	}
	g, source, err := ParseSavedF95(context.Background(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	if source != "https://f95zone.to/threads/fictional-game.42/" || g.Title != "Fictional Game" ||
		g.Description != "A short description." || g.CoverPath != "https://attachments.f95zone.to/2026/07/1_cover.png" ||
		!slices.Equal(g.Images, []string{"https://attachments.f95zone.to/2026/07/2_shot.png"}) {
		t.Fatalf("source=%q, game=%+v", source, g)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(page, "https://f95zone.to/threads/", "https://example.org/threads/", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ParseSavedF95(context.Background(), path, ""); err == nil {
		t.Fatal("non-F95 canonical URL accepted")
	}
}

// Требование входа в Latest Updates не должно ломать разбор первого поста.
func TestF95LatestFailureKeepsText(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/threads/") {
			fmt.Fprint(w, f95GuestPage)
			return
		}
		fmt.Fprint(w, `{"status":"error","msg":"You have to be logged in to see Latest Updates."}`)
	}))
	defer srv.Close()

	saved := f95LatestURL
	f95LatestURL = srv.URL + "/latest"
	defer func() { f95LatestURL = saved }()

	p := &F95Parser{client: srv.Client()}
	g, err := p.Parse(context.Background(), srv.URL+"/threads/x.295551/", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if g.Title != "Living with Chainsaw" || g.Description != "A story about a boy and a chainsaw." || g.CoverPath != "" {
		t.Errorf("title %q, description %q, cover %q", g.Title, g.Description, g.CoverPath)
	}
}

func TestF95Helpers(t *testing.T) {
	for in, want := range map[string]int{
		"https://f95zone.to/threads/living-with-chainsaw-v0-90-dr-ergenecon.295551/": 295551,
		"https://f95zone.to/threads/295551/":                                         295551,
		"https://f95zone.to/threads/some-game.123/post-456":                          123,
		"https://f95zone.to/forums/games.2/":                                         0,
	} {
		if got := f95ThreadID(in); got != want {
			t.Errorf("f95ThreadID(%s) = %d, want %d", in, got, want)
		}
	}
	if got, want := f95SearchTerms("Living with Chainsaw: Part 2 of it, Chainsaw"), []string{"Chainsaw", "Living", "with"}; !reflect.DeepEqual(got, want) {
		t.Errorf("f95SearchTerms = %v, want %v", got, want)
	}
	if got, want := f95FullImage("https://preview.f95zone.to/2026/08/1_a.png"), "https://attachments.f95zone.to/2026/08/1_a.png"; got != want {
		t.Errorf("f95FullImage = %q", got)
	}
}

func TestFixImageExt(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, data, 0644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 8)...)
	jpg := append([]byte("\xff\xd8\xff\xe0"), make([]byte, 12)...)
	webp := []byte("RIFF\x00\x00\x00\x00WEBPVP8 ")

	cases := []struct {
		name string
		data []byte
		want string
	}{
		{"a.png", avifBytes, "a.avif"},
		{"b.jpg", webp, "b.webp"},
		{"c.png", png, "c.png"},
		{"d.jpeg", jpg, "d.jpeg"},
		{"e.jpg", []byte("short"), "e.jpg"}, // не распознано — не трогаем
		{"f.webp", []byte("not an image at all"), "f.webp"},
	}
	for _, c := range cases {
		if got := filepath.Base(fixImageExt(write(c.name, c.data))); got != c.want {
			t.Errorf("fixImageExt(%s) = %s, want %s", c.name, got, c.want)
		}
	}
}
