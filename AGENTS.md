# pLauncher — agent onboarding

Read this first if you're an AI agent picking up this project with no prior context.
It captures the architecture, conventions and non-obvious gotchas so you can be productive immediately.

## What this is

A desktop **game-library launcher** (think a private, local Steam) for someone who downloads
**many adult games from various torrent/visual-novel sites** and wants to *not forget what they
downloaded* and browse their collection nicely. Core jobs:

1. **Scan** folders of games (each game = a subfolder) and auto-add them, auto-detecting the `.exe`.
2. **Parse metadata** (title, version, description, cover, screenshots, tags, languages) from a
   pasted game-page URL of a supported site.
3. **Browse** the library Steam-style: hero banner, horizontal shelves, collections, search,
   sort, tags, favorites, a discreet/“boss-key” mode to hide covers.

The content is adult, so **discretion features matter** and covers/screenshots are private local files.

## Current state (already implemented)

The app is fully working. Done so far:
- **Scanning**: multi-folder scan (`scan_paths`), each top-level subfolder becomes a game; smart `.exe`
  pick (`FindBestExecutable`); native folder drag&drop; "+ single game".
- **Parsers**: f95zone, pornolab (win1251), erotorrent, island-of-pleasure, Steam (official API), VNDB (Kana API).
  Title/version/languages/tags **+ author + engine** from the release title / body fields; cover + up to
  15 screenshots; a "?" popover in the metadata box lists supported sites (`SupportedSources`).
- **Author & Engine fields** (`Game.Author`/`Engine`): parsed per-site (Steam developers; F95/pornolab/island
  body + title; erotorrent dev field). **Engine auto-detection by folder contents** (`scanner.DetectEngine`,
  13 engines) runs on scan/drop and backfills empty engine for existing games on re-scan.
- **Library UI**: flat dark theme (see the Redesign bullet); resizable + collapsible-tree sidebar with game
  icons; grid (default) or shelves view (configurable, drag-reorderable shelves in "edit sections" mode, optional
  hero banner); game page with media viewer + lightbox; sort.
- **Collections**: manual + dynamic-by-tags; CRUD; sidebar groups & a `collection` shelf type come from
  them; drag a game onto a collection to add it (works for dynamic too via pinned `game_ids`).
- **Tags & favorites**: auto-tags from parsing + manual editing; favorites (♥) with shelf/filter.
- **Discreet mode** (👁 in the titlebar / Ctrl+H) blurs all covers and puts game titles/versions under an animated
  Telegram-like «spoiler»: App toggles `html.is-discreet`, elements with class `spoiler` (style.css) become transparent
  with drifting dots. Add `spoiler` to any new place that prints a game title. Games without a cover are listed under the
  sidebar filter «No cover» (`activeFilter === 'nocover'`, shown only when there are any) — a to-do list for parsing.
- **Cover framing** (fill/contain/stretch, focus point, zoom; separate for wide and tall cards), per game, in edit mode.
- **Play sessions and statistics**: detached `cmd.Wait` monitor retains sessions after UI closure. Game detail
  shows eight weekly bars, session count/longest and latest five. The permanent Statistics sidebar entry opens
  library totals, 52 weekly bars, top games, statuses, engines, cached disk size and missing-metadata counts.
  All-time totals retain legacy playtime; period totals use recorded sessions. Hidden games are excluded.
- **Custom UI chrome**: frameless window + custom titlebar (drag, min/max/close, double-click maximize; scan/update-check
  status; search; icon buttons discreet / hidden collections (only if any) / lock (only with PIN) / hotkeys / Settings).
  Frequent actions live at the top of the **sidebar**: «Scan folders» (no scan paths → folder picker), + add game,
  check game updates; then the collection tree, whose game rows show a Play button on hover. Custom context menus
  (`ContextMenu`: opens at the click point and flips near window edges; items support `hint` = shortcut), custom
  confirm dialog (no native popups), toasts.
- **Redesign** (2026-11, by the owner's choice instead of the paused Rust rewrite; the layout part is done, what is left
  are new features, see Roadmap): mockups on the canvas https://claude.ai/artifact/QZNnh6NG3xBRrCTQ58a2wD (private;
  row A3 is the target). Done: sidebar + titlebar; flat theme — the
  palette lives in `tailwind.config.js` (the `slate` and `indigo` scales are **overridden**, so components keep using
  `text-slate-400` / `bg-indigo-500`), `.glass*` / `.aurora-bg` in `style.css` are now flat surfaces (names kept), font
  Inter Variable bundled via `@fontsource-variable/inter` (no network fonts); cards: caption under the cover, shape
  `cardShape` wide 16:9 (default) / tall 3:4 in `lib/view.js` (`cardWidth` = `cardSize` × 1.45 for wide; toggle in
  `LibraryTools`), Epic-style hover (♡/⋯ top, big Play bottom, dark scrim). Smart lists (`activeFilter` updates / nocover /
  missing / nolaunch / nosource) open like any list with a `SmartBanner` (one action for all: check updates, fill in from saved links via
  `bulkReparse`, look for moved folders). Hero is off by default (key `plauncher_hero`). Game page (`GameDetail`): media
  viewer + thumbnail strip left, play card right (stats, version, update, edit/ignore/remove), description + tags, collections,
  details; a game with no cover/description/links shows `MetadataPanel prominent` («Find game info») right under the media.
  Layout per A3: titlebar = logo … search (right, `bind:searchQuery`/`bind:searchInput`; typing resets
  collection/filter/tag — search is library-wide) + icon buttons (👁, hidden collections, 🔒, hotkeys, ⚙). Main view =
  header (title + count + Sort) → chips (All / Favorites / Updates, scoped to the open collection) + «Tags ▾» menu +
  `ViewOptions` popover (grid/shelves via `homeView`, wide/tall, size, select mode, edit sections) → grid. Sidebar: scan row,
  Collections (system «All games» and «Favorites» first; caret toggles the game list, the name opens the collection as a grid via
  `activeCollection`; `'__uncat'` = uncategorized), Smart lists (only when non-empty). Cards: no update badge/ring on the
  cover (⬆ version in the caption), hover = soft top/bottom gradients + glass (blurred) buttons sliding in; `ctxGameId`
  keeps a card in hover state while its ⋯ menu is open (`group-[.is-active]:` variants). Game page media has ‹ › arrows.
  **Personal fields** `Game.Status` ("" | playing | want | finished | dropped; list + colors in `lib/status.js`),
  `Rating` (0–5), `Notes` (`||spoiler||` segments are hidden until revealed): DB columns `status/rating/notes`, read with
  COALESCE; relink merge keeps them; saved via `UpdateGame`. Status chips over the grid use `activeFilter = 'status:<id>'`.
  Game page = two independent columns (no gaps): left media/about/notes/metadata, right play card (Play, ▾ = files + game menu, ♡,
  stats, status, rating, update block «Open page» / «I've updated the game» = re-parse from the update source, sites) +
  collections + details. Scrolling: the library position is remembered when a game opens and restored on close; a new view
  starts at the top, clicking the current view again scrolls smoothly up; a «Back to top» button appears past 1.2 screens.
  **Icons:** no emoji in the UI — line icons from `lib/icons.js` via `components/Icon.svelte` (`<Icon name="trash"/>`);
  context-menu items take `icon: '<name>'` and optional `tone: 'pink' | 'amber'` (danger items are rose). Colour only
  for important actions (favorite, updates, delete). **Tag filter** (`TagFilter.svelte`): `tagFilter = {inc, exc, mode}`
  in App — several tags with «all of them» / «any of them», excluded tags (− button), chips with × and «Clear all».
  **Edit mode** (`GameEditor`, mockup A4) = the game page with editable fields: sticky bar (dirty state, Esc = cancel with
  confirm, Ctrl+S = save), cover kept apart from screenshots in the strip, screenshots reorder by HTML5 drag, «Use as cover»,
  image files dropped onto the window while editing become screenshots (`handleNativeDrop`). Cover block: live wide/tall card
  previews (drag = pan, wheel = zoom) + Horizontal/Vertical/Zoom sliders. `Game.CoverZoom` (DB `cover_zoom`, 0/1 = none, max 3)
  is applied by `coverStyle()` in `lib/util.js` as `transform: scale()` with `transform-origin` = the cover position. The tall card has its own frame (`cover_pos_tall`/`cover_zoom_tall`, used once `cover_pos_tall` is set, otherwise it follows the wide one); `coverStyle(g, shape)`, the editor detaches it on the first edit and offers «Same as wide». Fit mode is shared.
  **Continue playing** (`recentlyPlayed`) skips finished/dropped games and ones hidden via the menu item «Remove from Continue
  playing» (localStorage `plauncher_continue_hidden`: id → last_launched_at at hide time; launching again brings it back).
  Navigation history like a browser (`navStack` in App: game + filter/collection/tag): mouse back/forward, Alt+←/→.
- **Persistence**: configurable data folder (first-run wizard, settings, move-on-change); window size;
  sidebar width; sort/layout/collapsed/lang in localStorage.
- **i18n**: en/ru/es/pt(-BR)/de/fr/zh(-Hans)/uk/ja/pl/tr built-in + user languages from `data/languages/*.json` (README + `_example.json`
  auto-dropped there); language picker on first run and in settings. User-facing backend errors carry a code (`internal/apperr`), see
  Frontend conventions.
- **UX details**: the lightbox fills the content area below the titlebar (Esc/arrows, mouse back/forward); confirm
  dialog accepts Enter **and** Space; right-click on any text input gives a custom cut/copy/paste/select-all
  menu (native context menu stays disabled elsewhere). Esc closes the top layer (menu → modal → editor → game).
- **Relink moved games** (`relink.go`): `Game.FolderMissing` is computed on read (not stored). Missing games
  get a ⚠ badge, a banner on the detail page and a sidebar "Folder not found" entry. `FindMissingGames`
  looks for candidates in scan paths + parents of known game folders: same folder name first, else a unique
  match of the same relative exe (generic names like `Game.exe` are ignored). `RelinkGame` rebases the exe
  path and **merges** a duplicate record that a scan created for the new folder (playtime summed,
  collection membership moved, duplicate deleted).
- **Backup** (`backup.go`): export = zip of a `VACUUM INTO` DB snapshot + `covers/` + `languages/` + manifest;
  import extracts to `<dataDir>/.import-tmp`, validates/migrates the DB, rewrites media paths to `covers/…`,
  swaps files with rollback. Game folders are absolute → after moving to a new PC use relink.
- **Privacy** (`privacy.go`, `hotkey_windows.go`; UI in Settings → Privacy): settings in DB `settings["privacy"]`.
  PIN (PBKDF2-SHA256, 200k iters, 5 tries then 30 s cooldown) → app starts locked; while locked `GetGames/
  SearchGames/GetCollections/FindMissingGames` return nothing and `/media` 404s. Idle auto-lock (frontend timer →
  `Lock`). Panic button = global WinAPI `RegisterHotKey` on its own OS thread; hides/minimizes the window, optionally
  locks; same combo or a second exe launch (SingleInstanceLock) restores. Cover blur mode none/hover/always via
  `lib/privacy.js` stores (`coverBlur`, `blurCls(mode, kind)`); Ctrl+H = discreet (always). Hidden collections
  (`Collection.Hidden`): their games are filtered out of `visibleGames` until Ctrl+Shift+H (asks PIN if set).
- **Settings** are a tabbed modal: `components/settings/{General,Library,Hotkeys,Privacy,Data}Tab.svelte`.
- **Launch-file detection** (`scanner/launchfinder.go`): if a folder has no `.exe`, a second pass looks for
  html (index/game/…), bat/cmd, jar, swf, qsp, rags, love (docs/installers skipped). On Linux/macOS native
  launchers (.sh, .x86_64, .AppImage, .app bundles) win over `.exe`. Re-scan fills an empty `ExecPath` of
  existing games; `DetectLaunchFiles(ids)` does it on demand. `launcher.isDirectExecutable` decides direct exec
  vs OS association (`ShellExecute` / `open` / `xdg-open`).
- **Folder size** (`sizes.go`): `size_bytes/size_checked_at` columns, computed in a background goroutine
  (startup, after scan/drop/relink; stale after 7 days) and written ONLY via `repo.SetGameSize` so UI saves
  never overwrite it. `RecalcGameSize(id)` / `RefreshSizes()`; sort option `size_desc`.
- **Selection & bulk actions**: `lib/view.js` (selection store, Ctrl/Shift-click, geometric arrow-key focus,
  card size store), `lib/bulk.js` (favorite, detect launch, check updates, re-parse, remove) +
  `SelectionBar.svelte`; right-click on a selected card shows bulk items. Backend: `RemoveGames`,
  `SetFavorites`, `DetectLaunchFiles`.
- **Ignored folders** (`ignore.go`, `scanner/ignore.go`): settings key `ignored_paths` (JSON list, compared via
  `NormalizePath`). `ScanFolder` skips them. «Ignore when scanning» = `IgnoreGames(ids)` (adds folders + removes
  games); list managed in Settings → Library (`GetIgnoredPaths/AddIgnoredPath/RemoveIgnoredPath`). An explicit
  drop/«single game» of an ignored folder adds it and un-ignores it.
- **SQLite** is opened with `_pragma=busy_timeout(5000)`: background size calculation writes concurrently with UI.
- **Hotkeys**: handled in `App.svelte#handleKeydown` (+ Enter/Space on focused `GameCard`). `lib/hotkeys.js` holds
  rebindable actions (`HOTKEY_ACTIONS`, defaults + hidden synonyms) and the reference list (`HOTKEY_GROUPS`, F1 window +
  editable list in Settings → Keyboard shortcuts via `HotkeyBinding.svelte`). Combos are strings like `Ctrl+Shift+H` built from
  `e.code` (layout-independent); overrides live in localStorage `plauncher_hotkeys`. Handlers call `hotkeyIs(e|combo, id)`;
  labels use `hkLabel($hotkeys, id)` / `withHotkey(text, $hotkeys, id)` — never hard-code a shortcut in UI text or
  locales (use a `{key}` placeholder). Fixed keys (arrows, Enter, Esc, Backspace, mouse buttons) are not rebindable. F5/Ctrl+R are intercepted (a WebView reload would
  drop state). Card size: slider in `ViewOptions`, Ctrl+wheel, Ctrl +/−/0. The shared F1/settings list also
  includes Alt+←/→ and mouse side buttons (history), Ctrl+S / Esc in edit mode, and Esc/Backspace from preview.
- **Launcher self-update**: check in `updater.go` (GitHub Releases of `updateRepo`, ldflag; public repo since
  2026-09-24), download + install in `updater_install.go`, UI in `lib/update.js` + `UpdateModal.svelte` + the pill in
  `TitleBar`. Flow: `StartLauncherDownload` (event `launcher-download`) → `.new` + `.new.verified` →
  `ApplyLauncherUpdate`: DB copied to `<data>/backups`, exe → `.old`, `.new` → exe, new process started with
  `--after-update`; the old process **waits** for the `.update-check` marker to disappear (`domReady` →
  `confirmUpdateStarted`) and rolls back if the new one exits or hangs (`.update-failed` → toast). On exit a ready
  download becomes `.new.ok` and `applyPendingAtStartup` installs it before the window opens. Auto-restart waits for
  `GetLauncherRestartBlocker` (running game, panic-hidden) and an open editor. Release **asset names are a contract**
  with installed versions (`assetNameFor`). Release body: `## What's new` is what the modal shows (`whatsNew`).
  Test the flow on prereleases: tag `vX.Y.Z-rc.N`, run with `PLAUNCHER_UPDATE_PRERELEASE=1`.
- `GetPortableDataDir` returns "" when the exe folder isn't writable (Program Files, AppImage), so the setup
  wizard hides the portable option.

What's NOT done yet → see "Roadmap" below.

## Stack & layout

- **Wails v2.12** desktop app: **Go** backend + **Svelte 3** + **Tailwind** frontend.
- SQLite via `modernc.org/sqlite` — **pure Go, no CGO** (matters for cross-compiling).
- Everything lives under `game-launcher/`:

```
game-launcher/
  main.go                  Wails setup: frameless window, window-size restore, /media asset handler, appVersion
  app.go                   App struct + most methods bound to JS (the Go<->JS API surface)
  relink.go / backup.go / updater.go   relink moved games / export-import / launcher self-update (also bound)
  appconfig.go             config.json pointer (data dir + window size) in os.UserConfigDir()/pLauncher
  build.ps1                one-command local build (tests → vite → wails build -s), see Build & run
  internal/
    db/db.go               SQLite repo (games + key/value settings table). gameColumns + scanGames helper.
    models/                Game, Collection structs (json tags = JS field names)
    scanner/               ScanFolder (top-level subdirs), FindBestExecutable (scored .exe pick), NewID, NormalizePath
    parser/                one file per site + parser.go (factory, helpers) + extract.go (release-title parsing)
    launcher/launcher.go   launch exe (+ playtime via cmd.Wait goroutine), open folder, find exes
  frontend/src/
    App.svelte             root: library state, derived lists, navigation/history, wiring (~1150 lines)
    components/            Sidebar, TitleBar, GameGrid, GameCard, Shelf, ShelfEditor, Hero, GameDetail, GameEditor,
                           MetadataPanel, SmartBanner, TagFilter, ViewOptions, ViewControls, SelectionBar, Lightbox,
                           ContextMenu, Toast, ConfirmDialog, PinDialog, Icon, SetupWizard, SettingsModal (+ settings/),
                           CollectionModal, RelinkModal, UpdateModal, HotkeysHelp, EmptyLibrary
    lib/ui.js              showToast() + askConfirm() stores (usable from any component)
    lib/util.js            mediaSrc, coverStyle(g, shape), sortGames, fmtPlaytime, localStorage helpers, clickOutside
    lib/shelves.js         shelves (load/build) + buildCol (collection membership)
    lib/inputMenu.js       cut/copy/paste menu for text inputs
    lib/view.js / bulk.js / hotkeys.js / privacy.js   selection, card size/shape, view / bulk actions / hotkey list / blur
    lib/icons.js / status.js   line icons (no emoji in the UI) / play statuses with colours
    i18n.js + locales/{en,ru,es,pt,de,fr,zh,uk,ja,pl,tr}.json
  ../.github/workflows/    ci.yml (vet/test on Windows+Ubuntu 24.04+macOS), release.yml (tag v* → win exe, linux
                           binary+tar.gz, macOS universal .app zip, each with .sha256; names = updater.assetNameFor)
  wails.json               app name "pLauncher", build metadata, icon source = build/appicon.png
```

`frontend/wailsjs/` is **generated** — never edit by hand. After changing exported `App` methods or
model structs run `wails generate module` (regenerates the JS/TS bindings).

## How data is stored

- The **data folder** (DB + `covers/` + `languages/`) is **user-chosen**, not fixed. Its location is
  saved in a tiny pointer file `config.json` in `os.UserConfigDir()/pLauncher/` (it can't live inside
  the data folder itself). First run shows a 2-step wizard (data folder → games folders).
- `app.repo` / `app.dataDir` are **nil/empty until configured** — exported methods must tolerate that
  (see guards in `GetGames`, `ScanLocalFolder`, `AddGamesFromDrop`, etc.).
- Cover/screenshot paths are stored **relative to the data dir** (`covers/<file>`). The frontend renders
  them via `mediaSrc()` → URL `/media/<rel>`, served by `serveMedia` in `main.go` strictly from the data dir.
  Legacy absolute / `data/...` paths are normalized in `app.mediaRel`.
- Scan folders are a **list** (settings key `scan_paths`): `GetScanPaths / AddScanPath / RemoveScanPath / ScanAllFolders`.
- Collections are JSON in the settings table: `GetCollections / SaveCollections`.
- Window size persists via `App.SaveWindowSize` called on JS `resize` (do **not** call WindowGetSize in
  `shutdown` — Wails 2.12 panics with divide-by-zero there).

## Parsers (the fiddly part)

- Factory `parser.GetParser(url)` dispatches by domain. Sites: f95zone, pornolab, erotorrent,
  island-of-pleasure, Steam. Add new ones in the factory **and** in `parser.SupportedSources()`.
- **Title/version/languages/tags come from the “release title”** (`h1.maintitle`/`#topic-title` on
  pornolab, the «Название» field on island) parsed by helpers in `extract.go`
  (`cleanReleaseTitle`, `versionFromTitle`, `parseReleaseLanguages`, `parseReleaseTags`).
  **Do NOT** go back to font-size heuristics for the title — that was the old, broken approach.
- Exception: a selected game in a Pornolab collection takes its own section heading and fields.
  Collection backend and chooser UI are implemented. See `docs/specs/pornolab-collections.md`.
  Sections own an `Описание` field and are separated by `post-hr` or game spoilers. Preserve raw
  `.sp-body[title]` / `.sp-title` support, not just the JavaScript-created `.sp-head`.
- pornolab pages are **windows-1251** (decoded via `charmap`). Image real URLs are in the `title` attr
  of `var.postImg` (the `src` is localized when the page is saved).
- **F95zone hides first-post attachments from guests** ("Log in or register to see attachments"). Latest Updates
  (`f95_latest.go`) can supply guest images when accessible, but it can require login. On Windows, the metadata panel
  supports optional F95zone sign-in through the isolated `internal/f95session` WebView2 profile. The app reads the
  logged-in first post with that session and downloads images through the normal parser. Attachment URLs can have
  a different extension from the actual format, which `fixImageExt` detects.
- **Steam** reads game details from `appdetails` and resolves wide and portrait capsule artwork via
  `IStoreBrowseService/GetItems`. A single successful cover is shared by both card formats.
- Saved samples may be in `C:/Users/user/Downloads/`; the old pornolab1–6 files no longer exist.
  Pornolab collection input: `pornolab-multi-3006469.html` (Windows-1251). Neutral committed fixtures,
  including a single-game regression, live in `game-launcher/internal/parser/testdata/pornolab-*.html`.
  If new `pornolab*.html` samples appear in Downloads, run the optional local regression too. These
  sites are behind Cloudflare/login: work against saved HTML. String logic is in `extract_test.go`.
- Backend errors: plain `fmt.Errorf` for internal ones; anything a user may see goes through
  `apperr.New(code, apperr.P{...}, englishFormat, args...)` → message `[code {json}] English`. The frontend
  (`localizeError` in i18n.js, applied to every `tr()` param, so `tr('toast.error', { err })` just works) shows
  `err.<code>` from the locale, falling back to the English text. Add `err.<code>` to **all** locales.
  Parser helpers: `requestErr` / `httpStatusErr` (403/429/503 → `parse.blocked`) / `readErr`.
  The “description not found” case leaves description empty so the
  UI shows a localized placeholder.

## Frontend conventions & gotchas

- **Localization**: use `{$t('key')}` in markup, `tr('key', {param})` in script. Add every new
  user-facing string to all `locales/*.json` (`locales_test.go` checks keys + placeholders). Built-in languages are bundled into the exe; users can
  drop extra `<code>.json` into `<dataDir>/languages/` (loaded via `GetCustomLocales`).
- **Svelte 3 reactivity trap (important):** a `$:` derived value or a function called in markup only
  recomputes when the **identifiers it textually references** change. Functions like `tr()`, `buildShelf()`,
  `sortGames()` read state that isn't named in the expression, so pass that state in as an argument (see
  `shelfData._lang`, `filterBtn(filter, active)`, `viewTitle = ($langStore, …)`). Forgetting this = stale UI.
- `visibleGames` is the base list everywhere (home/shelves/collections/grids); it's `games` without hidden
  collections (see Privacy). Use `visibleGames`, not `games`, in derived views.
- UI prefs in `localStorage`: `plauncher_sidebar_w`, `plauncher_shelves`, `plauncher_sort`,
  `plauncher_collapsed`, `plauncher_lang`.
- Window is **frameless**; custom titlebar uses CSS `--wails-draggable`. Native context menu is disabled;
  there's a custom one (`openCtx(e, items)` in App; `gameMenuItems`/`shelfMenuItems` in App, collection menu in Sidebar).
- Global keys: components that own keys (ConfirmDialog, Lightbox) call `preventDefault()`; App's window
  handlers skip events with `e.defaultPrevented` — keep this contract when adding key handlers.
- Drag&drop: external folder drop uses Wails `OnFileDrop` (DOM `file.path` is empty in WebView2). Internal
  game→collection drag is HTML5 DnD; the file-drop overlay is gated on `dataTransfer` containing `Files`.
- **Performance:** never put `backdrop-blur-*` (backdrop-filter) on elements that exist in every card/row, even hidden
  with opacity 0 — with ~600 cards scrolling dropped to ~10 fps. Use `group-hover:backdrop-blur-*` (only the hovered card
  pays) or a solid translucent background. Covers use `loading="lazy" decoding="async"`. Scroll benchmark recipe: headless
  Edge with `--remote-debugging-port` on the mocked UI (`docs/tools/screenshots`), GetGames patched ×50, scroll `<main>`
  60 px per rAF and compare frame times.
- Comments in the code are largely in **Russian** — that's fine, keep them; only user-facing strings are localized.

## Build & run

```
cd game-launcher
.\build.ps1                       # Windows, recommended: go test → vite build → wails build -s
                                  # (on the owner's machine `wails build`/`wails dev` can't find npm in
                                  #  child processes, so the frontend is built via node directly)
wails dev                         # run with hot reload (note: OnShutdown is unreliable in dev)
wails build                       # build for current OS -> build/bin/pLauncher.exe
wails build -platform windows/amd64 [-nsis]
go build ./... && go vet ./... && go test ./...   # backend checks
cd frontend && npm run build      # frontend only
wails generate module             # after changing exported Go methods / structs
```
Cross-OS builds must run **on the target OS** (or CI) — Wails webview bindings are OS-native, even though
the Go/SQLite parts are CGO-free.

**Releases:** move the `[Unreleased]` items of `CHANGELOG.md` under the new version, write
`docs/releases/vX.Y.Z.md` (becomes the GitHub release text; start it with a `## What's new` list), bump `info.productVersion` in `wails.json`, then
`git tag -a vX.Y.Z` + push the tag — `release.yml` builds and publishes. **README screenshots:**
`docs/tools/screenshots/make.ps1` (fictional library + generated artwork, see its README).

**Code signing (planned):** the SignPath Foundation application (2026-09-25) was **declined** for lack of public
visibility (stars/forks/contributors, external mentions); they invite a re-application once the project is better
known (paid SignPath is the other option). README keeps "Code signing policy" (status *planned*) + "Privacy policy".
If approved later: add SignPath's GitHub Action to `release.yml`, restore the SignPath attribution in README, drop the
status note, and link the policy from every `docs/releases/vX.Y.Z.md`. macOS notarization needs a paid Apple Developer account.

## Roadmap / suggested improvements (not yet implemented)

Ideas the owner wants to pursue. Roughly ordered by value. Discuss/confirm scope before big ones.

High value (turns the app from a gallery into a real collection tracker):
1. ✅ **DONE — Update checking + per-platform sources block.** `Game.Sources` (`{platform,url,last_version}`)
   + `PrimarySource` + `UpdateAvailable/UpdateVersion/UpdateSource/LastCheckedAt`. Sources are stored on
   parse (`UpdateGameMetadata`→`upsertSource`) and editable per-platform in the editor (★ = primary).
   `Parse(ctx,url,"")` is "metadata-only" (no image download). `CheckGameUpdates`/`CheckSourceUpdate`/
   `CheckAllUpdates` compare **per-source** (string diff after `normVersion`, no semver/cross-site). UI:
   clickable source badges (open / load-into-parser / re-check), amber card ring + ⬆ on home cards, amber
   "update: {v}" badge on detail with **Accept** (re-parse), top-bar "Check all", and an "Updates"
   sidebar filter. NOT done: background/scheduled auto-checks. Steam has no version → can't be tracked.
2. ✅ **DONE — Play status** (playing / want / finished / dropped), status chips over the grid. NOT done: shelves by status.
3. ✅ **DONE — Rating & notes** (0–5 stars, notes with `||spoiler||`).

Privacy (matters for this content):
4. ✅ **DONE — PIN lock, idle auto-lock, global panic hotkey, hidden collections.** NOT done: neutral
   process name/icon.
5. ✅ **DONE — Blur covers until hover / always** (Settings → Privacy).

Polish / convenience:
6. ✅ **DONE — Auto-detect engine** from folder contents (`scanner.DetectEngine`, 13 engines:
   Ren'Py/Unity/Unreal/Godot/RPG Maker/Game Maker/Construct/Wolf RPG/KiriKiri/TyranoBuilder/Flash/QSP/HTML).
   Runs on scan/drop, fills `Game.Engine` only when empty, backfills existing games on re-scan.
7. ✅ **DONE — Multiple launch files**: primary + eight extras, labels, bounded discovery, untracked extras,
   relink/backup, editor and combined Play menu. See `docs/specs/launch-files.md`.
8. ✅ **DONE — Relink moved games** (see "Current state").
9. ✅ **DONE — Backup/export library** (zip). NOT done: a "library health" dashboard (no cover / no
   description / no exe as actionable lists).
10. ✅ **DONE — Multi-tag filter** (all/any, exclude). NOT done: a permanent tag blacklist (hide unwanted genres).
11. ✅ **DONE — Localized errors via codes** (`internal/apperr` + `localizeError` in i18n.js).
12. ✅ **DONE — Self-update + CI releases for Windows/Linux/macOS.** Self-update installs on Windows & Linux;
    macOS (unsigned .app) only links to the release page. Linux builds need `-tags webkit2_41` (WebKitGTK 4.1).
    CI runs on push; logs need a GitHub login (annotations are readable via the public API).

Owner's note: #1 (update checking) and #2 (statuses) are expected to give the biggest payoff.

### Next up (left from the redesign mockups, agreed order)

1. ✅ **DONE — Find game info by name** — search Steam / F95zone / VNDB by the folder name, pick a result, preview, save.
   Full spec: [`docs/specs/find-by-name.md`](docs/specs/find-by-name.md). Adds a VNDB parser.
2. ✅ **DONE — Play sessions + Stats tab.** Durable recording, game-page Sessions and the sidebar Statistics
   view are implemented. Real-library acceptance remains manual; headless UI checks use fictional data.
   Full spec: [`docs/specs/play-sessions-stats.md`](docs/specs/play-sessions-stats.md).
3. ✅ **DONE — Multiple launch files** (#7 above): backend and editor list implemented;
   Play / chevron / favourite, with the always-visible chevron combining file rows and all old ellipsis actions.
   Specification and confirmed decisions: [`docs/specs/launch-files.md`](docs/specs/launch-files.md).
4. ✅ **DONE — More smart lists**: «No launch file» and «No source link», with visible-library detection
   and sequential confident name lookup, progress/Stop and privacy cancellation.
   Delivery notes: [`docs/specs/smart-lists.md`](docs/specs/smart-lists.md).
5. ✅ **DONE — Small game-page polish:** hotkey reference, update-discovery and note-edit dates, originating
   list/position and neighbouring-game navigation. README screenshots refreshed before release
   via `docs/tools/screenshots/make.ps1` (2026-11-07), including the new feature states.

**Ideas, not agreed (don't start without the owner):** a dense list view like mockup B (title, status, version,
engine, played, last played, size; sortable headers).

## Working agreements (for any agent)

- **Commits**: no `Co-Authored-By` trailers and no "Generated with …" lines, ever. Commit when asked or at the end of a
  finished step; **never push** unless the owner says so. Short English commit subject, body explains why.
- Answer the owner in **Russian**; code comments may be Russian; docs and commit messages are English.
- Every user-facing string goes into **all 11 locales** (`locales_test.go` fails otherwise). When patching JSON or
  Svelte files from scripts, keep UTF-8 and the file's line endings (most files are CRLF in the working tree).
- Verify UI changes without the real window: `node docs/tools/screenshots/build-ui.cjs` (needs `frontend/dist`) →
  serve `docs/tools/screenshots/out/ui` on port 5393 (`python -m http.server 5393`) → headless Edge with
  `--remote-debugging-port` and a small CDP script (click, screenshot, read state). New bound methods need a mock in
  `build-ui.cjs`.
- The owner tests the built exe on the real library; say plainly what was and wasn't checked.
- **UI follows the mockups in [`docs/design/`](docs/design/README.md)** when one exists for the screen: match the
  layout and density, not just the behaviour; compare a mock-UI screenshot with the mockup before finishing.
  Mockups that aren't exported there are on the owner's private canvas: ask for an export instead of guessing.

## More detail

Durable project notes live in the agent memory dir
`~/.claude/projects/<this project>/memory/` (parser-design, data-dir-architecture,
ui-state-and-collections-plan). The code comments and `extract_test.go` are also good references.

### Pornolab collections (2026-11-09)

`internal/parser/pornolab_collections.go` extracts only the chosen game's fields/media. Ordinary
single-game parsing remains in `parseLegacy`; unselected collections require manual choice except
for legacy whole-release update checks. `GameSource.selected_title` is persisted in existing source
JSON with `#game=N`. Reordered games resolve by unique original title, independently of Game.Title;
missing, unnamed or duplicate saved identities require reselection. Source edits preserve identity
only for unchanged URLs. Backup/import and relink retain the complete source record.

App methods: `ResolvePornolabCollection(gameID, url, refresh)`,
`PreviewPornolabGame(gameID, url, snapshot, index)`, `ApplyPornolabGame(gameID, url, snapshot, index, token)`,
`ReparseGameInfo(token, gameID)` and `GetManualGameChoices()`. Resolve returns all ranked candidates
with document-order indices, a fallback-title flag and description excerpt. Snapshot is opaque to
the frontend; return it unchanged with the original index. `collection.game_number` formats Game N.
Reparse uses Begin/StopSmartSearch tokens and returns applied/manual flags; the manual handoff is
in memory and cleared on privacy transitions. Existing ApplySmartGameInfo returns false for manual
collection choices. `bulkReparse` uses this tokenized contract; never restore the old direct
UpdateGameMetadata loop, which cannot distinguish manual selection from failures.

`MetadataPanel` inspects Pornolab links in both layouts (including name-field URL handoff).
`CollectionChoices` renders all candidates, uses Go's ranking/Best flag and original section index,
then opens App's existing read-only preview. Save obtains BeginPornolabApply's token and passes it
to ApplyPornolabGame. StopPornolabApply cancels on navigation/lock/panic; a late Begin response is
stopped before Apply can run. This token is independent of smart-list batches and the page cache.
Image downloads (including Fastpic fallback) use the operation context. Collection errors reopen
Resolve with refresh=false; normal errors retain the current stage. Saved selections resolve by
selected_title, never the edited library title. Lock/panic, tab edits and navigation reject stale replies.
`lib/collectionChoices.js` keeps manual IDs and candidate payloads in memory, scoped to visibleGames.
The actionable summary and persistent library-header link open the manual filter; opening an affected
game restores its chooser or name-search results. Successful application removes it from that list.
Privacy clears payloads, IDs and actionable toasts. Update-check replies share the panel request
generation: a stale failure cannot replace a newer link with reselection. A URL transferred from the
name tab clears choices for the previous release. All chooser strings exist in all 11 locales.
Update checks merge only update state into the current library record and reject replaced sources;
never save the pre-request Game wholesale. A cancelled shared page fetch is retried for an independent
live waiter. Manual handoffs strip malformed selection fragments and inherit batch cancellation.
`test-pornolab-collections.cjs` uses fictional local media and controlled replies; see the screenshot
README for scenarios. Do not test this UI against the owner's real library.

The App-owned page cache expires after ten idle minutes, retains at most five 4 MiB pages and clones
DOMs per extraction. Expiry fetches silently; changed membership returns `parse.collection_changed`.
Resolve again with `refresh=false` to show the already fetched list. Unique-title reorder and changed
versions/media do not require a new choice; ambiguous changed data does. Update checks always refresh
the page, also refreshing cached data so accepting an update cannot apply an older cached version.
Lock/panic/data-folder initialization invalidate cached pages and pending operations. Collection media
downloads are isolated until a successful save. Do not bypass these guards in the frontend.

Neutral Windows-1251 fixtures cover two/three games, outer game spoilers, single-game regression,
missing/duplicate headings and missing covers. Additional tests use local HTTP servers for caching,
updates and cancellation. The saved original topic 3006469 is checked locally without network access;
the optional Downloads single-game regression skips when no additional samples exist.

### Find game info by name (2026-11-06)

The full `docs/specs/find-by-name.md` flow is implemented. `search.go` exposes
SuggestSearchName, SearchGameInfo, PreviewGameInfo and ApplyGameInfo. Scanner cleanup does not change scan
titles. Search runs F95zone/Steam/VNDB concurrently with independent 10-second timeouts and partial failures.
`Parse(ctx, url, "")` now returns remote media URLs without downloads; update checks must never persist them.
VNDB links use the Kana API, discard description spoilers and select the top 15 non-spoiler tags.
Anonymous live Steam storesearch returned Being a DIK seasons and guides; do not assume all adult titles are
indexed everywhere. Verified F95 fields and live JSON fixtures are documented in the spec and testdata README.

`MetadataPanel` now has name/link tabs; `FindByName.svelte` owns suggestions, source preferences and results.
`App.gameInfoPreview` holds a separate merged Game for the read-only `GameDetail preview` prop. The metadata
panel stays mounted but hidden during preview, preserving results on Esc/mouse-back. The sticky bar saves via
ApplyGameInfo, reloads the library and clears preview. Request generations discard late responses after
navigation, lock or panic. Ctrl+Enter cannot launch from preview. Native mouse back/forward defaults are also
cancelled on mouseup/auxclick so Chromium does not navigate away after the application's history action.
`mediaSrc` accepts HTTP(S) URLs for preview media; blur applies to result thumbnails, preview and lightbox.
Preferences: `plauncher_find_sources` (source array), `plauncher_noinfo_dismissed` (game-ID array); dismissed
prominent panels become compact and remain reachable. Do not unmount FindByName on entering preview.

Name/link tab contract (2026-11-09): each entry into name search calls SuggestSearchName again and resets
only the editable query; results and searchedQuery stay intact, and no search runs automatically.
FindByName stays mounted, with an active prop and suggestion generation guards for late replies.
MetadataPanel owns the independent link draft and binds the name query. HTTP(S) or bare-domain input
is recognized by lib/util.js searchInputURL (bare domains get https://); submitting routes to the same
onParse handler as Paste a link, even with no name-search sources selected. Manually switching to the
link tab transfers a URL from the name field without parsing. Unsupported sites remain backend errors.

Headless regression: `docs/tools/screenshots/test-find.cjs` against the `?shot=find` mock on :5393 and dedicated
Edge CDP on :9334. See its README for setup. The mock has two candidates per source, one failed source by
default, remote preview URLs and actual in-memory apply behavior. Real-library validation remains manual.

### Play sessions backend (2026-11-06)

`internal/launcher/monitor.go` owns direct launches and `cmd.Wait`, in the same executable's internal
`--play-session-monitor <dataDir> <sessionID>` mode before Wails/updater initialization. OS-associated files
stay untracked. The UI can exit; the monitor persists 30-second checkpoints and commits the final seconds.
A dead monitor is recovered only to its last durable checkpoint, marked interrupted. Threshold: >= 60 s.
Finalization and the integer-minute increment are one idempotent DB transaction. `SaveGame` no longer updates
`time_played` or `last_launched_at` for existing games: use tracking operations, never an editor's old copy.

`play_sessions` / `pending_sessions` have foreign keys with cascade deletion, enabled on every connection.
Relink uses `SaveRelink` to move completed/pending sessions, sum the latest totals, move collection membership
and delete the duplicate atomically. Backup snapshots include both tables; imported pending rows are finalized
at snapshot checkpoints, never reattached to a process. Session history is never backfilled from legacy totals.

`internal/sessionlock` uses OS-owned lifetime locks, not PID/heartbeat guesses. Locks live outside the movable
library under the user's cache directory (`pLauncher/session-locks/<path hash>`); never unlink lock files while
processes might hold them. Launch/monitor startup and import/data moves/update installation share a lifecycle
gate. Active monitors block these operations even if their game has been deleted; normal UI close stays allowed.
Recovery runs on startup and in the UI's two-second session watcher; it continues while locked, without events.

App methods: `GetGameSessions(gameID, visibleGameIDs, timeZone)`, `GetLibraryStats(visibleGameIDs, period,
timeZone)` and `GetSessionRevision()`. Periods: `week`, `month`, `all`; zones are IANA names, with bundled tzdata.
Pass IDs from `visibleGames`, never the whole or currently filtered library. Empty scope means no games.
Locked/unconfigured calls return null; late locked responses are discarded. Frontend invalidates its own
responses on reveal/hide/navigation. Stats use Monday weeks, calendar months and 52 rolling weekly buckets;
intervals crossing boundaries are split in local time, including DST. All-time totals use stored minutes.
`GameSessions.tracking_supported` exposes direct-process tracking capability. `sessions-updated` and
`games-updated` are payload-free revision notifications; `session-recording-error` / GetSessionRevision errors
use apperr and all 11 locales. App handles these events and suppresses recording-error toasts while locked.

Windows process tests use real detached helper processes and an accelerated duration clock. Optional
`TestBuiltMonitorEntry` in internal/launcher accepts `PLAUNCHER_BUILT_EXE` and verifies the packaged binary's
windowless monitor entry with a short helper launch. Vet/test/build and that smoke check passed. Linux/Darwin
monitor packages compiled but were not executed. No actual user games or library were launched;
interactive real-game verification remains manual.


### Play sessions interface (2026-11-06)

`Statistics.svelte` is a main-area destination (`mainView`, included in `navStack`), opened from the permanent
sidebar row below scan/add/update. App owns `statsPeriod` (month by default) and scroll restoration when a top
game opens and closes. The view covers the entire `visibleGames` list, independent of collection/tag/search.
Library title search now filters locally: never replace `games` with search results, because hidden dynamic
collections and statistics need the complete library. Text-only top-game rows need no additional media blur.

`GameSessions.svelte` sits after About and before Notes; metadata previews and the editor omit it. Shared
`WeeklyBars.svelte` uses CSS bars with accessible date/duration labels, focus tooltips and arrow/Home/End keys.
The 52-week chart scrolls horizontally at narrow widths. Dates, durations, numbers and units use Intl; all
40 new labels/explanations exist in the 11 locales. Keep explicit language/calendar dependencies for Svelte 3.

`lib/statistics.js` owns request generations. Visibility IDs, reveal/hide and a privacy epoch form the scope
key: changed scopes clear cached data immediately; inactive/destroyed components invalidate pending replies.
Game IDs are part of session keys. Events refresh sessions and totals, including refreshed game metadata.
Calendar identity includes local date and IANA zone; focus, returning to Statistics and a 30-second timer
refresh it. All-time totals still come from backend `time_played`, never synthesized session history.

Headless regression: `docs/tools/screenshots/test-stats.cjs` with `?shot=stats`; fixture and controls live in
`stats-fixture.cjs`, wired through `build-ui.cjs`. Both stats/find scripts accept UI_PORT/CDP_PORT for isolated
servers and Edge profiles. The 48 stats checks cover exact mock totals, navigation/scroll, hidden membership,
late replies, lock/panic, errors/retries, calendar changes, languages, narrow layout and editor omission;
35 find checks include preview omission and the original search/save flow. Vet/test/build passed on Windows.
Mock tests are not real-library or real-game acceptance tests.

### Game-page dates and list navigation (2026-11-07)

`Game.UpdateFoundAt` / `update_found_at` records discovery of the currently flagged version/source.
`applySourceVersion` preserves it on identical rechecks, replaces it for a different version/source and
clears it with the update flag; accepting metadata also clears it. Legacy unknown dates remain zero until
an update is observed again. `Game.NotesUpdatedAt` / `notes_updated_at` is owned by the SQLite UPSERT:
only a text change (including clearing a note) updates it, never a favourite/rating/editor metadata save.
Relink copies a duplicate's original note/date together. Both columns migrate with ALTER TABLE and read
with COALESCE; old unknown dates are omitted in the UI. GameDetail formats dates with Intl and explicit
language/calendar dependencies.

`App.gameList` snapshots source-list IDs and its label context when opening from a grid, shelf or sidebar
collection. Neighbour arrows keep that order, exclude games no longer in visibleGames, stop at either end
and record ordinary history entries. History retains this context, search text and sort; translated labels
react to language changes. Changes to status/favourites do not reshuffle the captured list mid-browse.
Hero/statistics/direct opens have no list context. The row is hidden in editor/metadata preview.

`docs/tools/screenshots/test-game-page.cjs` checks dates, note saves, update acceptance, F1/settings,
editor hotkeys, list order, boundaries, history, search, collections and hidden membership. Run with the
same UI_PORT/CDP_PORT setup as test-find/test-stats. Mock screenshots include the full 1016px window and
an equivalent 1016px main-area crop for comparison with game-page.png. The existing app has a sidebar,
larger typography/spacing and a metadata panel; at a 1016px full window the columns stack. The new row,
update date and note footer follow the board's placement. README images are intentionally unchanged.

### Multiple launch files — backend (2026-11-07)

`Game.ExecPath` stays primary; `ExecLabel` and `LaunchFiles []{path,label}` store its optional label and
ordered extras. SQLite adds `exec_label/launch_files` via ALTER TABLE and COALESCE reads. SaveGame validates
normalized path identity (case-insensitive on Windows), blank/NUL paths, duplicates and eight-extra capacity
under a writer transaction. Missing files are valid saved references. Relink merges atomically, preserving
survivor labels/order and overflow; overflow lists can be edited/reduced, not extended with new paths.
Legacy nil extras preserve saved data; send `[]` to clear. Do not put the primary in the extras array.

`internal/launchfiles` handles inference, validation, rebasing/consolidation and bounded discovery (root +
two levels, 10k entries, 200 candidates, 5 seconds, partial-result reason). It skips symlinks/assets, allows
hinted documents in docs, and never executes candidates. Scanner/DetectLaunchFiles consolidate a detected
primary already present among extras, keeping its label. Extra relink paths retain missing targets;
only the primary keeps best-executable fallback. A changed primary fallback clears the old path's label.

New App methods: `FindLaunchFileCandidates`, `GetLaunchFileAvailability`, `GetLaunchFileLabel`,
`SelectLaunchFile`, `LaunchGameFile`. Labels return translation keys for automatic text; explicit labels
stay literal. Calls guard unconfigured/locked state and suppress late locked results. Legacy Launch routes
through saved-list membership and primary-only accounting; caller working directories are ignored.
Direct extras detach and reap without a session monitor, timestamp or restart blocker. Primary dispatch
keeps durable monitoring; PDF/TXT use OS associations even with exec bits. Windows uses ShellExecute,
without cmd interpolation. UpdateGame/RelinkGame serialize with launch role resolution through sessionsMu.

The UI was delivered in step 2 below: it builds star swaps/first-add promotion in a draft and saves the complete list.
Backend saves of an empty primary never promote an extra. See the spec's confirmed combined-menu rules.
Bindings are regenerated. Mock APIs and fixtures are wired through build-ui.cjs/launch-files-fixture.cjs.
Windows vet/test/build and 39 headless game-page regression checks passed with fictional data. Tests use
harmless detached helpers and fake document openers. Linux/macOS packages were compiled only; native dialogs,
real document associations, Windows ACL denial and real games/library remain untested. UI acceptance is below.

### Multiple launch files — interface (2026-11-07)

GameDetail uses LaunchGameFile for Play and Details links. The chevron is always visible; it combines
file rows (only when count > 1) with gameMenuItems, without changing card context menus. Availability is
fetched on page/menu open and window focus; request counters plus destruction/preview guards discard late
results. Menu rows show filename/path, primary star and missing status without disabling error reporting.
ContextMenu has opt-in keyboard focus/navigation, secondary text and muted file rows; ordinary menus retain
their layout. A pending chevron request consumes Escape on its focused button before App's window handler.

LaunchFilesEditor is bound to the GameEditor draft, inside its current right card. It swaps primary/extra
paths and labels, leaves primary empty on removal and makes the first newly added file primary if needed.
No direct path typing: SelectLaunchFile starts in the saved folder; FindLaunchFileCandidates supplies the
inline checkbox picker. GetLaunchFileLabel supplies automatic placeholder keys, with explicit $t dependencies.
lib/launchFiles.js holds presentation/path identity and remaining-slot helpers. Empty labels remain empty in
storage, custom labels stay literal. Picker selections only enter the draft after Add selected; all fields
participate in App's dirty snapshot, Ctrl+S and Esc/discard. startEdit clones the snapshot so edits cannot
leak through the library list after cancellation. Late dialog/search replies cannot edit a
destroyed component. Missing primary Play opens this block. Eight extras is the addition limit; merge overflow
remains editable/removable. All twenty UI strings exist in eleven locales; new icons are in lib/icons.js.

Run test-launch-files.cjs with the normal UI_PORT/CDP_PORT setup, alongside test-find/test-stats/test-game-page.
launch-files-fixture.cjs exposes missing files, capacity/overflow, delays, failures and partial/empty results;
no actual files launch. Windows vet/test/build and 201 headless assertions passed (69 launch, 42 find,
51 stats, 39 game-page). compare-launch-files.py compares the right-column capture at equal displayed width;
the spec records the remaining typography/spacing, card-inset, update-wrap and Details-order differences.
No private editor mockup exists; the new block follows GameEditor. Native dialogs, document associations,
Linux/macOS UI and the owner's real library/games still require manual acceptance. README images are unchanged.

### More smart lists (2026-11-07)

`Game.LaunchMissing` is computed in normalizeGames for GetGames/SearchGames, never persisted.
It excludes missing folders; DetectLaunchFiles still fills only empty primaries. `nolaunch` and
`nosource` are ordinary App filters using visibleGames, with sidebar counts and SmartBanner actions.
`lib/smartLists.js` owns the sequential queue, one-second pacing and in-memory manual-result cache;
FindByName/MetadataPanel restore that cache. Search sites come from plauncher_find_sources.
Go's parser.ConfidentSearchURL reuses ranking normalization; Best plus exact title is required,
and conflicting confident identities are rejected. Existing tied exact hits are intentionally manual.
BeginSmartSearch/StopSmartSearch/ApplySmartGameInfo guard metadata application with a run token.
Privacy cancellation and DB commits share a mutex; per-application media folders isolate downloads.
Never replace this with only a frontend late-response check: an in-flight parse can still save.
Leaving the view continues the queue; privacy/scope removal stops it and clears cached results.
See docs/specs/smart-lists.md for counting semantics, tests and acceptance limits. The mock's
smart-lists-fixture.cjs and test-smart-lists.cjs exercise the batch without external sites or games.

Windows validation: vet/test/build.ps1 and all six headless scripts passed (293 assertions, including
43 smart-list checks). Live services, real library/native window and Linux/macOS remain untested.

### README screenshots and banner (2026-11-07)

`docs/tools/screenshots/make.ps1` renders the README images from the mock UI with a fictional library.
Library covers are generated as **wide 16:9 banners** (`art.cjs` → `<id>-wide.svg`), because the default card
is wide and the old 2:3 posters lost their titles in it; the posters (`<id>.svg`) remain for tall cards and art.
`x01/x02-wide.svg` are the fictional «Moonlit Harbor» search results. Default shots: home, detail, discreet,
bulk, settings, find, stats, launch (editor/smart on request: `-Shots editor,smart`). The banner is
`banner.html` (1280×640, also `social-preview.png`, which is uploaded by hand in the repo settings).

README image URLs are plain relative paths. Do not add `?v=` cache-busting: GitHub serves them through a
302 to raw.githubusercontent.com that drops the query, and raw files are cached only for 5 minutes anyway.
After pushing new images, a hard refresh (Ctrl+F5) shows them. Inspect every capture before committing.
