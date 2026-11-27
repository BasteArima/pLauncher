package main

import (
	"context"
	"encoding/json"
	"fmt"
	"game-launcher/internal/apperr"
	"game-launcher/internal/f95session"
	"game-launcher/internal/parser"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"game-launcher/internal/db"
	"game-launcher/internal/launcher"
	"game-launcher/internal/models"
	"game-launcher/internal/scanner"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App — это ядро нашего приложения, связывающее все модули
type App struct {
	desktop         desktopState
	ctx             context.Context
	sessionsMu      sync.Mutex // serializes launch and data replacement
	sessionsStop    context.CancelFunc
	mu              sync.Mutex // защищает (ре)инициализацию репозитория при смене папки
	repo            db.GameRepository
	scanner         *scanner.Scanner
	launcher        fileLauncher
	dataDir         string // абсолютный путь к папке с данными (БД + обложки)
	priv            privacyState
	live            bool // запущено внутри Wails (ctx из OnStartup) — можно слать события
	pornolab        parser.PornolabCache
	f95             f95session.Session
	collectionMu    sync.Mutex
	manualChoices   map[string]ManualGameChoice
	smartSearch     smartSearchState
	collectionApply smartSearchState // independent cancellation for interactive metadata saves
	upd             updateState
	sizesWG         sync.WaitGroup // фоновый пересчёт размеров (closeServices ждёт его)
	sizesStop       atomic.Bool    // просьба прервать пересчёт перед закрытием БД
}

// NewApp создает новое приложение
func NewApp() *App {
	return &App{}
}

// startup вызывается при старте приложения (до показа окна).
// БД инициализируется только если путь к данным уже выбран (есть в конфиге).
// Иначе фронтенд покажет окно первого запуска и вызовет ConfigureDataDir.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.live = true
	a.launcher = launcher.NewController()
	cleanupAfterUpdate()

	cfg := loadConfig()
	if cfg.DataDir != "" {
		if err := a.initServices(cfg.DataDir); err != nil {
			fmt.Printf("Ошибка инициализации данных (%s): %v\n", cfg.DataDir, err)
		} else {
			if a.loadPrivacy().HasPin {
				a.priv.locked = true // с PIN-кодом лаунчер стартует заблокированным
			}
			if err := a.recoverSessions(); err != nil {
				fmt.Printf("Session recovery: %v\n", err)
			}
			a.refreshSizesAsync(false) // досчитать размеры новых/устаревших игр
		}
	}
}

// initServices (пере)открывает БД и сканер для указанной папки данных.
// Безопасно вызывать повторно — старое соединение закрывается.
func (a *App) initServices(dataDir string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.clearCollectionState()

	abs, err := filepath.Abs(dataDir)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Join(abs, "covers"), 0755); err != nil {
		return apperr.New("app.data_create", nil, "couldn't create data folder: %w", err)
	}
	// Папка для пользовательских языков (туда можно класть свои <код>.json)
	langDir := filepath.Join(abs, "languages")
	os.MkdirAll(langDir, 0755)
	writeLanguageHelp(langDir) // README + _example.json как готовый шаблон

	repo, err := db.NewSQLiteRepo(filepath.Join(abs, "games.db"))
	if err != nil {
		return fmt.Errorf("database init error: %w", err)
	}

	// Закрываем предыдущее соединение, если оно было
	if old, ok := a.repo.(*db.SQLiteRepo); ok && old != nil {
		old.Close()
	}

	a.repo = repo
	a.scanner = scanner.NewScanner(repo)
	a.dataDir = abs
	// Кнопка паники — из настроек этой библиотеки (в фоне: a.mu сейчас занят)
	go func() {
		if a.ctx == nil {
			return
		}
		if err := a.applyHotkey(a.loadPrivacy()); err != nil {
			fmt.Printf("Кнопка паники не зарегистрирована: %v\n", err)
		}
	}()
	return nil
}

// shutdown вызывается при закрытии приложения.
// Размер окна тут НЕ читаем: на этапе закрытия окно уже разрушается и
// runtime.WindowGetSize в Wails 2.12 паникует (деление на ноль при DPI=0).
// Размер сохраняется в реальном времени по ресайзу (см. SaveWindowSize).
func (a *App) shutdown(ctx context.Context) {
	a.stopTray()
	a.keepPendingForNextLaunch()
	a.closeServices()
}

// domReady вызывается, когда интерфейс загрузился.
func (a *App) domReady(ctx context.Context) {
	if startFlags.background {
		if a.repo == nil || !a.ensureTray() {
			runtime.WindowShow(ctx)
		}
	}
	confirmUpdateStarted()
	a.watchSessions()
}

// closeServices снимает глобальную горячую клавишу и закрывает БД.
func (a *App) closeServices() {
	a.f95.Cancel()
	a.mu.Lock()
	if a.sessionsStop != nil {
		a.sessionsStop()
		a.sessionsStop = nil
	}
	a.mu.Unlock()
	a.priv.hotkeys.Unregister()
	// Фоновый пересчёт размеров пишет в БД: останавливаем и дожидаемся его до закрытия
	a.sizesStop.Store(true)
	a.sizesWG.Wait()
	a.sizesStop.Store(false)
	if a.repo != nil {
		// Приводим интерфейс к конкретному типу для вызова специфичного метода Close
		if sqliteRepo, ok := a.repo.(*db.SQLiteRepo); ok {
			sqliteRepo.Close()
		}
	}
}

// =========================================================================
// УПРАВЛЕНИЕ ПАПКОЙ ДАННЫХ
// =========================================================================

// SaveWindowSize сохраняет текущий размер/состояние окна (вызывается с фронта по ресайзу,
// т.к. OnShutdown в режиме разработки срабатывает не всегда).
func (a *App) SaveWindowSize() {
	// На некоторых состояниях окна (свёрнуто/закрывается) Wails может паниковать
	// внутри WindowGetSize — не даём этому уронить процесс.
	defer func() { recover() }()
	if runtime.WindowIsFullscreen(a.ctx) {
		return
	}
	maximised := runtime.WindowIsMaximised(a.ctx)
	w, h := runtime.WindowGetSize(a.ctx)
	cfg := loadConfig()
	if !maximised && w > 0 && h > 0 {
		cfg.WindowWidth = w
		cfg.WindowHeight = h
	}
	cfg.WindowMaximised = maximised
	saveConfig(cfg)
}

// GetAppVersion возвращает версию сборки ("dev" при `wails dev`).
func (a *App) GetAppVersion() string { return appVersion }

// IsConfigured сообщает фронтенду, выбрана ли уже папка для данных.
func (a *App) IsConfigured() bool {
	return a.repo != nil && a.dataDir != ""
}

// GetDataDir возвращает текущую папку данных.
func (a *App) GetDataDir() string { return a.dataDir }

// errNoDataDir — папка данных ещё не выбрана (первый запуск не завершён).
func errNoDataDir() error {
	return apperr.New("app.no_data", nil, "data folder is not selected yet")
}

// GetDefaultDataDir, GetPortableDataDir, GetDocumentsDataDir — варианты для окна выбора.
func (a *App) GetDefaultDataDir() string { return defaultDataDir() }
func (a *App) GetPortableDataDir() string {
	// Папка лаунчера только для чтения (Program Files, AppImage) — portable-вариант не предлагаем
	dir := portableDataDir()
	if !dirWritable(filepath.Dir(dir)) {
		return ""
	}
	return dir
}
func (a *App) GetDocumentsDataDir() string { return documentsDataDir() }

// ConfigureDataDir вызывается при первом запуске: создаёт папку, открывает БД,
// сохраняет путь в конфиг.
func (a *App) ConfigureDataDir(path string) error {
	release, err := a.guardSessionData(path)
	if err != nil {
		return err
	}
	defer release()
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("path cannot be empty")
	}
	if err := a.initServices(path); err != nil {
		return err
	}
	return saveConfig(appConfig{DataDir: a.dataDir})
}

// ChangeDataDir переносит данные в новую папку и переключается на неё.
func (a *App) ChangeDataDir(newPath string) error {
	release, err := a.guardSessionData(newPath)
	if err != nil {
		return err
	}
	defer release()
	if strings.TrimSpace(newPath) == "" {
		return fmt.Errorf("path cannot be empty")
	}
	newAbs, err := filepath.Abs(newPath)
	if err != nil {
		return err
	}
	oldAbs := a.dataDir
	if newAbs == oldAbs {
		return nil
	}

	// Закрываем БД, чтобы снять блокировку файла перед переносом
	a.mu.Lock()
	if old, ok := a.repo.(*db.SQLiteRepo); ok && old != nil {
		old.Close()
	}
	a.repo = nil
	a.mu.Unlock()

	if oldAbs != "" {
		if err := moveDir(oldAbs, newAbs); err != nil {
			// Пытаемся вернуть рабочее состояние на старой папке
			_ = a.initServices(oldAbs)
			return apperr.New("app.data_move", nil, "couldn't move data: %w", err)
		}
	}

	if err := a.initServices(newAbs); err != nil {
		return err
	}
	return saveConfig(appConfig{DataDir: a.dataDir})
}

// SelectDataFolder открывает системный диалог выбора папки для данных.
func (a *App) SelectDataFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите папку для файлов лаунчера",
	})
}

// OpenDataDir открывает папку данных в проводнике.
func (a *App) OpenDataDir() error {
	if a.dataDir == "" {
		return errNoDataDir()
	}
	return a.launcher.OpenFolder(a.dataDir)
}

// ClearData удаляет все игры из БД и содержимое папки covers (файлы обложек).
// Сама папка данных и путь к ней сохраняются.
func (a *App) ClearData() error {
	if a.repo == nil {
		return errNoDataDir()
	}
	if err := a.repo.DeleteAllGames(a.ctx); err != nil {
		return err
	}
	coversDir := filepath.Join(a.dataDir, "covers")
	if err := os.RemoveAll(coversDir); err != nil {
		return err
	}
	return os.MkdirAll(coversDir, 0755)
}

// mediaRel приводит сохранённый путь обложки/скриншота к виду относительно
// папки данных (со слэшами) — это и есть путь, который отдаётся фронтенду
// и обслуживается по URL /media/<путь>.
func (a *App) mediaRel(p string) string {
	if p == "" {
		return ""
	}
	p = filepath.ToSlash(p)
	d := filepath.ToSlash(a.dataDir)
	// Абсолютный путь внутри папки данных -> срезаем префикс
	if d != "" && strings.HasPrefix(strings.ToLower(p), strings.ToLower(d)+"/") {
		return p[len(d)+1:]
	}
	// Легаси: старые записи вида "data/covers/..."
	p = strings.TrimPrefix(p, "./")
	p = strings.TrimPrefix(p, "data/")
	return p
}

// normalizeGames переводит пути медиа всех игр в относительный вид для фронтенда
// и помечает игры, чьей папки нет на диске (для перепривязки).
func (a *App) normalizeGames(games []*models.Game) []*models.Game {
	var workers sync.WaitGroup
	jobs := make(chan *models.Game)
	for range min(8, len(games)) {
		workers.Go(func() {
			for g := range jobs {
				g.CoverPath = a.mediaRel(g.CoverPath)
				g.CoverPathTall = a.mediaRel(g.CoverPathTall)
				for i, img := range g.Images {
					g.Images[i] = a.mediaRel(img)
				}
				g.FolderMissing = folderMissing(g.FolderPath)
				g.LaunchMissing = !g.FolderMissing && launchFileMissing(g.ExecPath)
			}
		})
	}
	for _, g := range games {
		jobs <- g
	}
	close(jobs)
	workers.Wait()
	return games
}

// =========================================================================
// ЭКСПОРТИРУЕМЫЕ МЕТОДЫ (Они автоматически станут доступны в JavaScript)
// =========================================================================

// GetGames возвращает список всех игр для отрисовки в UI
func (a *App) GetGames() ([]*models.Game, error) {
	if a.repo == nil || a.isLocked() {
		return []*models.Game{}, nil
	}
	games, err := a.repo.GetAllGames(a.ctx)
	if err != nil {
		return nil, err
	}
	return a.normalizeGames(games), nil
}

// ScanLocalFolder сканирует верхний слой подпапок выбранной папки и добавляет
// каждую как игру (с авто-поиском .exe и подхватом старого data.json, если он есть).
func (a *App) ScanLocalFolder(rootPath string) (int, error) {
	if a.scanner == nil {
		return 0, errNoDataDir()
	}
	n, err := a.scanner.ScanFolder(a.ctx, rootPath)
	a.refreshSizesAsync(false)
	return n, err
}

// Launch запускает игру
func (a *App) Launch(gameID string, exePath string, folderPath string) error {
	// Legacy signature; working directory and tracking role come from the saved game.
	return a.LaunchGameFile(gameID, exePath)
}

// OpenFolder просто открывает папку с игрой в проводнике
func (a *App) OpenFolder(folderPath string) error {
	return a.launcher.OpenFolder(folderPath)
}

// OpenURL открывает ссылку во внешнем браузере по умолчанию.
func (a *App) OpenURL(link string) {
	if link != "" {
		runtime.BrowserOpenURL(a.ctx, link)
	}
}

// FindExecutables ищет все .exe файлы в папке (чтобы пользователь мог выбрать нужный)
func (a *App) FindExecutables(folderPath string) ([]string, error) {
	return a.launcher.FindExecutables(folderPath)
}

// UpdateGameMetadata скачивает данные по ссылке и обновляет существующую игру
func (a *App) UpdateGameMetadata(gameID string, url string) error {
	if a.repo == nil || a.isLocked() {
		return nil
	}
	return a.updateGameMetadata(gameID, url, false)
}

func (a *App) updateGameMetadata(gameID, url string, folderVersion bool) error {
	return a.updateGameMetadataContext(a.ctx, gameID, url, folderVersion, "", func(g *models.Game) error { return a.repo.SaveGame(a.ctx, g) })
}

func (a *App) updateGameMetadataContext(ctx context.Context, gameID, url string, folderVersion bool, saveDir string, save func(*models.Game) error) error {
	targetGame, err := a.gameByID(gameID)
	if err != nil {
		return err
	}

	// 2. Инициализируем парсер
	p, err := parser.GetParser(url, "")
	if err != nil {
		return err
	}

	isCollectionSource := parser.SourceName(url) == "Pornolab"
	useF95Session := a.usesF95Session(url)
	if useF95Session {
		var cancel context.CancelFunc
		ctx, cancel = a.f95.Context(ctx)
		defer cancel()
	}
	if (isCollectionSource || useF95Session) && a.collectionPrivate() {
		return context.Canceled
	}
	// Isolate authenticated and collection downloads until the library write succeeds.
	ownedMedia, metadataSaved := false, false
	if (isCollectionSource || useF95Session || targetGame.CoverPathTall != "") && saveDir == "" {
		prefix := "metadata-"
		if isCollectionSource {
			prefix = "collection-"
		}
		if useF95Session {
			prefix = "f95-"
		}
		saveDir, err = os.MkdirTemp(filepath.Join(a.dataDir, "covers"), prefix)
		if err != nil {
			return apperr.New("app.library_save", nil, "couldn't save game info: %w", err)
		}
		ownedMedia = true
	}
	defer func() {
		if ownedMedia && !metadataSaved {
			_ = os.RemoveAll(saveDir)
		}
	}()
	// 3. Скачиваем данные в подпапку обложек внутри папки данных
	if saveDir == "" {
		saveDir = filepath.Join(a.dataDir, "covers", targetGame.ID)
	}
	if isCollectionSource {
		var cancel context.CancelFunc
		ctx, cancel = a.pornolab.Context(ctx)
		defer cancel()
		opts := parser.PornolabContextOptions(ctx)
		opts.Cache = &a.pornolab
		if opts.Snapshot == "" {
			for _, src := range targetGame.Sources {
				if src.URL == url {
					opts.SelectedTitle = src.SelectedTitle
					_, index, _ := parser.PornolabURL(url)
					opts.SavedSelection = index > 0
					break
				}
			}
		}
		ctx = parser.WithPornolab(ctx, opts)
	}
	parsedData, err := a.parseGameInfo(ctx, p, url, saveDir, useF95Session)
	// Не публикуем и не сохраняем результат, если приложение заблокировали во время запроса.
	if a.isLocked() || (useF95Session && a.collectionPrivate()) {
		return nil
	}
	if err != nil {
		return gameInfoParseErr(err)
	}
	// Preserve edits made while parsing; a removed game must not be resurrected.
	targetGame, err = a.gameByID(gameID)
	if err != nil {
		return err
	}
	// 4. Обновляем поля игры новыми данными
	if parsedData.Title != "" {
		targetGame.Title = parsedData.Title
	}
	if parsedData.Version != "" {
		targetGame.Version = parsedData.Version
	} else if folderVersion && targetGame.Version == "" {
		targetGame.Version = folderSearchName(targetGame.FolderPath).Version
	}
	if parsedData.Description != "" {
		targetGame.Description = parsedData.Description
	}
	if len(parsedData.Languages) > 0 {
		targetGame.Languages = parsedData.Languages
	}
	// Теги дополняем, а не заменяем: добавленные вручную не должны пропадать при обновлении
	targetGame.Tags = mergeTags(targetGame.Tags, parsedData.Tags)
	if parsedData.Author != "" {
		targetGame.Author = parsedData.Author
	}
	if parsedData.Engine != "" {
		targetGame.Engine = parsedData.Engine
	}
	if parsedData.CoverPath != "" && targetGame.CoverPathTall == "" {
		targetGame.CoverPath = a.mediaRel(parsedData.CoverPath)
		targetGame.CoverPathTall = a.mediaRel(parsedData.CoverPathTall)
	}
	if len(parsedData.Images) > 0 {
		rel := make([]string, 0, len(parsedData.Images))
		for _, img := range parsedData.Images {
			rel = append(rel, a.mediaRel(img))
		}
		targetGame.Images = rel
	}

	// 5. Запоминаем источник: площадка + ссылка + принятая версия (база для сравнения).
	//    Раз пользователь только что распарсил/принял версию — сбрасываем флаг обновления.
	if len(parsedData.Sources) > 0 && isCollectionSource {
		url = parsedData.Sources[0].URL
	}
	upsertSource(targetGame, parser.SourceName(url), url, parsedData.Version)
	if len(parsedData.Sources) > 0 && isCollectionSource {
		for i := range targetGame.Sources {
			if targetGame.Sources[i].Source == "Pornolab" {
				targetGame.Sources[i].SelectedTitle = parsedData.Sources[0].SelectedTitle
			}
		}
	}
	targetGame.UpdateAvailable = false
	targetGame.UpdateVersion = ""
	targetGame.UpdateSource = ""
	targetGame.UpdateFoundAt = 0

	// 6. Сохраняем обновленную игру обратно в БД
	if ctx.Err() != nil {
		return nil
	}
	if isCollectionSource || useF95Session {
		a.collectionMu.Lock()
		defer a.collectionMu.Unlock()
		if ctx.Err() != nil || (isCollectionSource && !a.pornolab.Valid(ctx)) || a.collectionPrivate() {
			return context.Canceled
		}
	}
	if err := save(targetGame); err != nil {
		return apperr.New("app.library_save", nil, "couldn't save game info: %w", err)
	}
	metadataSaved = true
	return nil
}

// upsertSource добавляет/обновляет ссылку игры на площадку и базовую версию.
// Если площадка определена и основной источник ещё не задан — делает её основной.
func upsertSource(game *models.Game, platform, url, version string) {
	if platform == "" {
		platform = url // неизвестная площадка — ключуем по самой ссылке
	}
	for i := range game.Sources {
		if game.Sources[i].Source == platform {
			if game.Sources[i].URL != url {
				game.Sources[i].SelectedTitle = ""
			}
			game.Sources[i].URL = url
			game.Sources[i].LastVersion = version
			if game.PrimarySource == "" {
				game.PrimarySource = platform
			}
			return
		}
	}
	game.Sources = append(game.Sources, models.GameSource{Source: platform, URL: url, LastVersion: version})
	if game.PrimarySource == "" {
		game.PrimarySource = platform
	}
}

// --- ПРОВЕРКА ОБНОВЛЕНИЙ ---

// normVersion нормализует строку версии для сравнения (регистр/пробелы).
func normVersion(v string) string {
	return strings.ToLower(strings.Join(strings.Fields(v), " "))
}

// primarySourceIndex возвращает индекс основной площадки со ссылкой,
// иначе индекс первой площадки со ссылкой, иначе -1.
func primarySourceIndex(g *models.Game) int {
	for i := range g.Sources {
		if g.Sources[i].Source == g.PrimarySource && g.Sources[i].URL != "" {
			return i
		}
	}
	for i := range g.Sources {
		if g.Sources[i].URL != "" {
			return i
		}
	}
	return -1
}

// checkSourceAt перепарсивает версию источника g.Sources[idx] и обновляет флаги
// обновления. Версии сравниваются ТОЛЬКО в рамках одной площадки (форматы разные).
// Возвращает true, если найдена новая версия. Картинки не качаются (saveDir="").
func (a *App) checkSourceAt(g *models.Game, idx int) (bool, error) {
	src := &g.Sources[idx]
	if src.URL == "" {
		return false, nil
	}
	p, err := parser.GetParser(src.URL, "")
	if err != nil {
		return false, err
	}
	ctx := a.ctx
	if src.Source == "Pornolab" || parser.SourceName(src.URL) == "Pornolab" {
		if a.collectionPrivate() {
			return false, context.Canceled
		}
		var cancel context.CancelFunc
		ctx, cancel = a.pornolab.Context(ctx)
		defer cancel()
		_, index, _ := parser.PornolabURL(src.URL)
		ctx = parser.WithPornolab(ctx, parser.PornolabOptions{Cache: &a.pornolab, Fresh: true, LegacyUpdate: true, SelectedTitle: src.SelectedTitle, SavedSelection: index > 0})
	}
	parsed, err := p.Parse(ctx, src.URL, "")
	if err != nil {
		return false, err
	}
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	if parser.SourceName(src.URL) == "Pornolab" && (!a.pornolab.Valid(ctx) || a.collectionPrivate()) {
		return false, context.Canceled
	}
	if len(parsed.Sources) > 0 {
		src.URL = parsed.Sources[0].URL
		src.SelectedTitle = parsed.Sources[0].SelectedTitle
	}
	return applySourceVersion(g, idx, parsed.Version, time.Now().Unix()), nil
}

// Дату обнаружения сохраняем при повторной проверке той же версии и площадки.
func applySourceVersion(g *models.Game, idx int, version string, now int64) bool {
	src := &g.Sources[idx]
	g.LastCheckedAt = now

	// Preview возвращает удалённые картинки; при проверке используем исключительно версию.
	newVer := strings.TrimSpace(version)
	if newVer == "" {
		return false // версию не удалось определить (напр. Steam) — не трогаем
	}
	if src.LastVersion == "" {
		src.LastVersion = newVer // первая проверка — фиксируем базу без флага
		return false
	}
	if normVersion(newVer) != normVersion(src.LastVersion) {
		if !g.UpdateAvailable || g.UpdateFoundAt == 0 || g.UpdateSource != src.Source || normVersion(g.UpdateVersion) != normVersion(newVer) {
			g.UpdateFoundAt = now
		}
		g.UpdateAvailable = true
		g.UpdateVersion = newVer
		g.UpdateSource = src.Source
		return true
	}
	// версия совпала с базой: снимаем флаг, если он стоял из-за этой же площадки
	if g.UpdateSource == src.Source {
		g.UpdateAvailable = false
		g.UpdateVersion = ""
		g.UpdateSource = ""
		g.UpdateFoundAt = 0
	}
	return false
}

// gameByID достаёт игру из БД по ID.
func (a *App) gameByID(id string) (*models.Game, error) {
	games, err := a.repo.GetAllGames(a.ctx)
	if err != nil {
		return nil, apperr.New("app.library_read", nil, "couldn't read the game library: %w", err)
	}
	for _, g := range games {
		if g.ID == id {
			return g, nil
		}
	}
	return nil, apperr.New("app.game_not_found", nil, "game not found in the library")
}

// Merge only update state into a fresh record. A response cannot resurrect a deleted
// game or replace a source the user edited/accepted while the request was running.
func (a *App) checkAndSaveSource(g *models.Game, idx int) (*models.Game, bool, error) {
	original := g.Sources[idx]
	ctx := a.ctx
	pornolab := parser.SourceName(original.URL) == "Pornolab"
	if pornolab {
		var cancel context.CancelFunc
		ctx, cancel = a.pornolab.Context(ctx)
		defer cancel()
	}
	changed, err := a.checkSourceAt(g, idx)
	if err != nil {
		return nil, false, err
	}
	if pornolab {
		a.collectionMu.Lock()
		defer a.collectionMu.Unlock()
		if !a.pornolab.Valid(ctx) || a.collectionPrivate() {
			return nil, false, context.Canceled
		}
	}
	current, err := a.gameByID(g.ID)
	if err != nil {
		return nil, false, err
	}
	for i, source := range current.Sources {
		if source != original {
			continue
		}
		current.Sources[i] = g.Sources[idx]
		current.LastCheckedAt = g.LastCheckedAt
		current.UpdateAvailable, current.UpdateVersion, current.UpdateSource, current.UpdateFoundAt = g.UpdateAvailable, g.UpdateVersion, g.UpdateSource, g.UpdateFoundAt
		if err := a.repo.SaveGame(ctx, current); err != nil {
			return nil, false, err
		}
		return current, changed, nil
	}
	return current, false, nil
}

// CheckGameUpdates проверяет основную площадку игры и возвращает обновлённую запись.
func (a *App) CheckGameUpdates(gameID string) (*models.Game, error) {
	if a.repo == nil {
		return nil, errNoDataDir()
	}
	g, err := a.gameByID(gameID)
	if err != nil {
		return nil, err
	}
	idx := primarySourceIndex(g)
	if idx < 0 {
		return g, nil // нет ссылок — проверять нечего
	}
	current, _, err := a.checkAndSaveSource(g, idx)
	return current, err
}

// CheckSourceUpdate проверяет конкретную площадку игры (ручная проверка из бейджа).
func (a *App) CheckSourceUpdate(gameID, platform string) (*models.Game, error) {
	if a.repo == nil {
		return nil, errNoDataDir()
	}
	g, err := a.gameByID(gameID)
	if err != nil {
		return nil, err
	}
	for i := range g.Sources {
		if g.Sources[i].Source == platform {
			current, _, err := a.checkAndSaveSource(g, i)
			return current, err
		}
	}
	return g, nil
}

// CheckAllUpdates проверяет основную площадку у всех игр; возвращает число игр,
// у которых найдено обновление.
func (a *App) CheckAllUpdates() (int, error) {
	if a.repo == nil {
		return 0, errNoDataDir()
	}
	games, err := a.repo.GetAllGames(a.ctx)
	if err != nil {
		return 0, err
	}
	found := 0
	for _, g := range games {
		idx := primarySourceIndex(g)
		if idx < 0 {
			continue
		}
		_, changed, err := a.checkAndSaveSource(g, idx)
		if err != nil {
			fmt.Printf("проверка обновлений %s: %v\n", g.Title, err)
			continue
		}
		if changed {
			found++
		}
	}
	return found, nil
}

// RemoveGame удаляет игру из базы данных лаунчера (файлы на диске остаются)
func (a *App) RemoveGame(id string) error {
	return a.repo.DeleteGame(a.ctx, id)
}

// RemoveMissingGames удаляет из библиотеки игры, чьей папки больше нет на диске.
// Игры с пустым FolderPath (нельзя проверить) не трогаем. Возвращает число удалённых.
func (a *App) RemoveMissingGames() (int, error) {
	if a.repo == nil {
		return 0, nil
	}
	games, err := a.repo.GetAllGames(a.ctx)
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, g := range games {
		if folderMissing(g.FolderPath) {
			if delErr := a.repo.DeleteGame(a.ctx, g.ID); delErr != nil {
				fmt.Printf("RemoveMissingGames: не удалось удалить %s: %v\n", g.ID, delErr)
				continue
			}
			removed++
		}
	}
	return removed, nil
}

// SelectFolder открывает системное окно выбора папки
func (a *App) SelectFolder() (string, error) {
	options := runtime.OpenDialogOptions{
		Title: "Выберите корневую папку с играми",
	}
	// Открывает диалог выбора папки (Directory)
	return runtime.OpenDirectoryDialog(a.ctx, options)
}

// GetScanPaths возвращает список папок для сканирования (с миграцией старого scan_path).
func (a *App) GetScanPaths() ([]string, error) {
	if a.repo == nil {
		return []string{}, nil
	}
	raw, _ := a.repo.GetSetting(a.ctx, "scan_paths")
	var paths []string
	if raw != "" {
		json.Unmarshal([]byte(raw), &paths)
	}
	// Миграция: одиночный scan_path -> список
	if len(paths) == 0 {
		if old, _ := a.repo.GetSetting(a.ctx, "scan_path"); old != "" {
			paths = []string{old}
			a.saveScanPaths(paths)
		}
	}
	if paths == nil {
		paths = []string{}
	}
	return paths, nil
}

func (a *App) saveScanPaths(paths []string) error {
	data, _ := json.Marshal(paths)
	return a.repo.SetSetting(a.ctx, "scan_paths", string(data))
}

// AddScanPath добавляет папку в список (без дубликатов).
func (a *App) AddScanPath(path string) error {
	if a.repo == nil {
		return errNoDataDir()
	}
	if strings.TrimSpace(path) == "" {
		return nil
	}
	paths, _ := a.GetScanPaths()
	norm := scanner.NormalizePath(path)
	for _, p := range paths {
		if scanner.NormalizePath(p) == norm {
			return nil // уже есть
		}
	}
	return a.saveScanPaths(append(paths, path))
}

// RemoveScanPath убирает папку из списка (игры в библиотеке остаются).
func (a *App) RemoveScanPath(path string) error {
	if a.repo == nil {
		return nil
	}
	paths, _ := a.GetScanPaths()
	out := make([]string, 0, len(paths))
	norm := scanner.NormalizePath(path)
	for _, p := range paths {
		if scanner.NormalizePath(p) != norm {
			out = append(out, p)
		}
	}
	return a.saveScanPaths(out)
}

// ScanAllFolders сканирует все сохранённые папки, возвращает число добавленных игр.
func (a *App) ScanAllFolders() (int, error) {
	if a.scanner == nil {
		return 0, errNoDataDir()
	}
	paths, _ := a.GetScanPaths()
	total := 0
	for _, p := range paths {
		n, err := a.scanner.ScanFolder(a.ctx, p)
		if err != nil {
			fmt.Printf("Ошибка сканирования %s: %v\n", p, err)
			continue
		}
		total += n
	}
	a.refreshSizesAsync(false)
	return total, nil
}

// GetCustomLocales читает пользовательские языки из <dataDir>/languages/*.json.
// Имя файла = код языка (например de.json -> "de"). Внутри — плоский словарь
// ключ->перевод, плюс ключ "__name" с названием языка для меню.
func (a *App) GetCustomLocales() (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	if a.dataDir == "" {
		return out, nil
	}
	dir := filepath.Join(a.dataDir, "languages")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out, nil // папки ещё нет — ничего страшного
	}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), "_") || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var dict map[string]string
		if json.Unmarshal(data, &dict) != nil {
			continue
		}
		code := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		out[code] = dict
	}
	return out, nil
}

// OpenLanguagesFolder открывает папку с пользовательскими языками.
func (a *App) OpenLanguagesFolder() error {
	if a.dataDir == "" {
		return errNoDataDir()
	}
	dir := filepath.Join(a.dataDir, "languages")
	os.MkdirAll(dir, 0755)
	return a.launcher.OpenFolder(dir)
}

// GetSupportedSources возвращает список поддерживаемых парсеров для показа в UI.
func (a *App) GetSupportedSources() []parser.Source {
	return parser.SupportedSources()
}

// GetCollections возвращает сохранённые коллекции (хранятся JSON-ом в settings).
func (a *App) GetCollections() ([]models.Collection, error) {
	if a.repo == nil || a.isLocked() {
		return []models.Collection{}, nil
	}
	raw, err := a.repo.GetSetting(a.ctx, "collections")
	if err != nil || raw == "" {
		return []models.Collection{}, nil
	}
	var cols []models.Collection
	if err := json.Unmarshal([]byte(raw), &cols); err != nil {
		return []models.Collection{}, nil
	}
	return cols, nil
}

// SaveCollections сохраняет весь набор коллекций.
func (a *App) SaveCollections(cols []models.Collection) error {
	if a.repo == nil {
		return errNoDataDir()
	}
	data, _ := json.Marshal(cols)
	return a.repo.SetSetting(a.ctx, "collections", string(data))
}

// SearchGames вызывает поиск по базе данных. Если запрос пустой, отдает все игры.
func (a *App) SearchGames(query string) ([]*models.Game, error) {
	if a.repo == nil || a.isLocked() {
		return []*models.Game{}, nil
	}
	var (
		games []*models.Game
		err   error
	)
	if query == "" {
		games, err = a.repo.GetAllGames(a.ctx)
	} else {
		games, err = a.repo.SearchGames(a.ctx, query)
	}
	if err != nil {
		return nil, err
	}
	return a.normalizeGames(games), nil
}

// UpdateGame сохраняет вручную отредактированную игру в БД
func (a *App) UpdateGame(game models.Game) error {
	a.sessionsMu.Lock()
	defer a.sessionsMu.Unlock()
	if a.repo == nil || a.isLocked() {
		return nil
	}
	old, err := a.gameByID(game.ID)
	if err != nil {
		return err
	}
	for i := range game.Sources {
		source := &game.Sources[i]
		if source.Source != "Pornolab" {
			continue
		}
		source.SelectedTitle = ""
		for _, previous := range old.Sources {
			if previous.Source == source.Source && previous.URL == source.URL {
				source.SelectedTitle = previous.SelectedTitle
				break
			}
		}
	}
	if err := a.repo.SaveGame(a.ctx, &game); err != nil {
		if apperr.Code(err) != "" {
			return err
		}
		return apperr.New("app.library_save", nil, "couldn't save game: %w", err)
	}
	return nil
}

// SelectCoverImage открывает системное окно для выбора локальной картинки
func (a *App) SelectCoverImage() (string, error) {
	options := runtime.OpenDialogOptions{
		Title: "Выберите обложку для игры",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Изображения (*.jpg, *.png, *.webp, *.avif)",
				Pattern:     "*.jpg;*.jpeg;*.png;*.webp;*.avif;*.gif",
			},
		},
	}
	return runtime.OpenFileDialog(a.ctx, options)
}

// CopyCoverToData копирует выбранную обложку в <dataDir>/covers и возвращает
// путь ОТНОСИТЕЛЬНО папки данных (вида "covers/<имя>") для хранения в БД.
func (a *App) CopyCoverToData(gameID string, sourcePath string) (string, error) {
	ext := filepath.Ext(sourcePath)
	if ext == "" {
		ext = ".jpg"
	}
	fileName := fmt.Sprintf("%s_cover_%d%s", gameID, time.Now().UnixNano(), ext)
	return a.copyIntoCovers(sourcePath, fileName)
}

// copyIntoCovers копирует файл в <dataDir>/covers/<fileName>, возвращает
// относительный путь "covers/<fileName>".
func (a *App) copyIntoCovers(sourcePath, fileName string) (string, error) {
	if a.dataDir == "" {
		return "", errNoDataDir()
	}
	coversDir := filepath.Join(a.dataDir, "covers")
	if err := os.MkdirAll(coversDir, 0755); err != nil {
		return "", fmt.Errorf("couldn't create covers folder: %w", err)
	}
	destPath := filepath.Join(coversDir, fileName)

	src, err := os.Open(sourcePath)
	if err != nil {
		return "", err
	}
	defer src.Close()

	dst, err := os.Create(destPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}

	return "covers/" + fileName, nil
}

// AddGamesFromDrop принимает пути перетаскиваемых папок и добавляет их в БД, если их там нет
func (a *App) AddGamesFromDrop(paths []string) (int, error) {
	if a.repo == nil {
		return 0, errNoDataDir()
	}
	games, err := a.repo.GetAllGames(a.ctx)
	if err != nil {
		return 0, err
	}

	// Дедуп по нормализованному пути (а не по ID), чтобы переезд папки не плодил дубликаты.
	existingPaths := make(map[string]bool)
	for _, g := range games {
		existingPaths[scanner.NormalizePath(g.FolderPath)] = true
	}

	addedCount := 0
	for _, p := range paths {
		fmt.Printf("Попытка добавить путь: '%s'\n", p)

		if p == "" || p == "undefined" {
			fmt.Println("❌ Ошибка: путь пустой. Браузер заблокировал передачу абсолютного пути.")
			continue
		}

		info, err := os.Stat(p)
		if err != nil {
			fmt.Printf("❌ Ошибка os.Stat (папка не найдена): %v\n", err)
			continue
		}
		if !info.IsDir() {
			fmt.Printf("❌ Ошибка: Это не папка, а файл: %s\n", p)
			continue
		}

		if existingPaths[scanner.NormalizePath(p)] {
			fmt.Printf("⚠️ Пропуск: Игра уже существует в БД: %s\n", p)
			continue
		}
		// Папку добавляют явно — значит, она больше не должна игнорироваться сканом
		a.unignore(p)

		newGame := &models.Game{
			ID:         scanner.NewID(),
			Title:      filepath.Base(p),
			FolderPath: p,
			Languages:  []string{}, // Инициализируем пустые массивы
			Images:     []string{},
			ExecPath:   scanner.FindBestExecutable(p),
			Engine:     scanner.DetectEngine(p),
			AddedAt:    time.Now().Unix(),
		}

		if err := a.repo.SaveGame(a.ctx, newGame); err == nil {
			fmt.Printf("✅ Успешно добавлено: %s\n", p)
			existingPaths[scanner.NormalizePath(p)] = true
			addedCount++
		} else {
			fmt.Printf("❌ Ошибка сохранения в БД: %v\n", err)
		}
	}

	if addedCount > 0 {
		a.refreshSizesAsync(false)
	}
	return addedCount, nil
}

// AddSingleGameManual вызывает диалог выбора папки и добавляет её как игру
func (a *App) AddSingleGameManual() error {
	options := runtime.OpenDialogOptions{
		Title: "Выберите папку с игрой",
	}
	// Открываем диалог
	path, err := runtime.OpenDirectoryDialog(a.ctx, options)
	if err != nil {
		return err
	}
	if path == "" {
		return nil // Пользователь закрыл окно
	}

	// Вызываем наш же метод обработки массива путей
	added, err := a.AddGamesFromDrop([]string{path})
	if err != nil {
		return err
	}
	if added == 0 {
		return apperr.New("app.game_exists", nil, "game is already in the library")
	}
	return nil
}

// SelectScreenshots открывает диалог для выбора нескольких картинок
func (a *App) SelectScreenshots() ([]string, error) {
	options := runtime.OpenDialogOptions{
		Title: "Выберите скриншоты",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Изображения",
				Pattern:     "*.jpg;*.jpeg;*.png;*.webp;*.avif;*.gif",
			},
		},
	}
	// OpenMultipleFilesDialog позволяет выбрать сразу несколько файлов!
	return runtime.OpenMultipleFilesDialog(a.ctx, options)
}

// (поиск .exe вынесен в пакет scanner — scanner.FindBestExecutable)

// CopyScreenshotToData копирует скриншот в <dataDir>/covers и возвращает
// относительный путь "covers/<имя>".
func (a *App) CopyScreenshotToData(gameID string, sourcePath string) (string, error) {
	ext := filepath.Ext(sourcePath)
	// Уникальное имя на основе наносекунд, чтобы пакетное добавление не затирало файлы.
	fileName := fmt.Sprintf("%s_scr_%d%s", gameID, time.Now().UnixNano(), ext)
	return a.copyIntoCovers(sourcePath, fileName)
}

// SelectExecutable открывает диалог выбора файла запуска игры, начиная с указанной папки.
// Первичный фильтр — популярные форматы запускалок разных движков; затем — все файлы.
func (a *App) SelectExecutable(startDir string) (string, error) {
	options := runtime.OpenDialogOptions{
		Title:            "Выберите файл запуска игры",
		DefaultDirectory: startDir, // Открываем сразу папку с игрой!
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Файлы запуска (exe, bat, html, swf, jar, qsp, py, love, app, sh…)",
				Pattern:     "*.pdf;*.txt;*.exe;*.bat;*.cmd;*.lnk;*.html;*.htm;*.swf;*.jar;*.qsp;*.rags;*.url;*.py;*.pyw;*.love;*.app;*.sh;*.msi;*.appimage;*.x86_64;*.x86",
			},
			{
				DisplayName: "Все файлы (*.*)",
				Pattern:     "*.*",
			},
		},
	}
	// OpenFileDialog возвращает путь к одному выбранному файлу
	return runtime.OpenFileDialog(a.ctx, options)
}

// mergeTags добавляет к тегам новые, без дублей (регистр не важен).
func mergeTags(have, add []string) []string {
	seen := make(map[string]bool, len(have))
	for _, t := range have {
		seen[strings.ToLower(t)] = true
	}
	for _, t := range add {
		if k := strings.ToLower(t); !seen[k] {
			seen[k] = true
			have = append(have, t)
		}
	}
	return have
}
