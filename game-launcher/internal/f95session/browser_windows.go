package f95session

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/combridge"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

const (
	wmDestroy   = 0x0002
	wmSize      = 0x0005
	wmMove      = 0x0003
	wmClose     = 0x0010
	wmTimer     = 0x0113
	wmShowLogin = 0x8001
)

// The edge package does not expose these WebView2 methods. The indexes are
// fixed by the Win32 COM interfaces, including their three IUnknown slots.
const (
	addNavigationStarting = 7  // ICoreWebView2
	executeScript         = 29 // ICoreWebView2
	addNewWindowRequested = 44 // ICoreWebView2
	closeController       = 24 // ICoreWebView2Controller
	navigationURI         = 3  // ICoreWebView2NavigationStartingEventArgs
	cancelNavigation      = 8  // ICoreWebView2NavigationStartingEventArgs
	handleNewWindow       = 6  // ICoreWebView2NewWindowRequestedEventArgs
	getCookies            = 5  // ICoreWebView2CookieManager
)

func comMethod(object unsafe.Pointer, index int) edge.ComProc {
	return (*[45]edge.ComProc)(*(*unsafe.Pointer)(object))[index]
}

const readDocument = `(() => {
    const root = document.documentElement;
    const result = { url: location.href, loggedIn: root?.dataset.loggedIn === "true",
        forum: root?.hasAttribute("data-logged-in"),
        hasContent: Boolean(document.body?.innerText.trim() || document.querySelector("form, iframe")),
        visible: document.visibilityState === "visible",
        html: "" };
    if (!result.loggedIn || root.dataset.template !== "thread_view") return result;
    const title = document.querySelector("h1.p-title-value");
    const post = document.querySelector("article.message-body");
    if (!title || !post?.querySelector("div.bbWrapper")) return result;
    const tags = document.querySelector(".js-tagList");
    const preview = Array.from(document.querySelectorAll('head meta[property="og:image"]'));
    const body = post.outerHTML;
    if (body.length < 2_000_000) {
        result.html = "<html><head>" + preview.map(m => m.outerHTML).join("") +
            "</head><body>" + title.outerHTML + (tags?.outerHTML || "") + body + "</body></html>";
    }
    return result;
})()`

type windowClass struct {
	size, style             uint32
	proc                    uintptr
	classExtra, windowExtra int32
	instance, icon, cursor  uintptr
	background              uintptr
	menu, name              *uint16
	smallIcon               uintptr
}

type windowMessage struct {
	hwnd           uintptr
	message        uint32
	wparam, lparam uintptr
	time           uint32
	x, y           int32
	private        uint32
}

type document struct {
	URL        string `json:"url"`
	LoggedIn   bool   `json:"loggedIn"`
	Forum      bool   `json:"forum"`
	HasContent bool   `json:"hasContent"`
	Visible    bool   `json:"visible"`
	HTML       string `json:"html"`
}

func runBrowser(mode, profile, target, title string, allowed func(string) bool) (response, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil && !errors.Is(err, syscall.Errno(1)) {
		return response{}, err
	}
	defer windows.CoUninitialize()

	user := windows.NewLazySystemDLL("user32.dll")
	post := user.NewProc("PostMessageW")
	destroy := user.NewProc("DestroyWindow")
	defWindow := user.NewProc("DefWindowProcW")
	var instance windows.Handle
	if err := windows.GetModuleHandleEx(0, nil, &instance); err != nil {
		return response{}, err
	}
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	icon, _, _ := user.NewProc("LoadIconW").Call(uintptr(instance), 2)
	brush, _, _ := windows.NewLazySystemDLL("gdi32.dll").NewProc("CreateSolidBrush").Call(0x1b1513)
	defer windows.NewLazySystemDLL("gdi32.dll").NewProc("DeleteObject").Call(brush)

	class, _ := windows.UTF16PtrFromString("pLauncherF95Session")
	if title == "" {
		title = "pLauncher · F95zone"
	}
	windowTitle, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return response{}, err
	}
	chromium := edge.NewChromium()
	chromium.DataPath = profile
	chromium.SetGlobalPermission(edge.CoreWebView2PermissionStateDeny)
	var browser *edge.ICoreWebView2
	var inspect func()
	var showLogin func()
	closed, pumping := false, false
	result := response{State: "closed"}
	proc := windows.NewCallback(func(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
		switch msg {
		case wmSize:
			if browser != nil {
				chromium.Resize()
			}
		case wmMove:
			_ = chromium.NotifyParentWindowPositionChanged()
		case wmTimer:
			if inspect != nil {
				inspect()
			}
		case wmShowLogin:
			if showLogin != nil {
				showLogin()
			}
			return 0
		case wmClose:
			closed = true
			chromium.ShuttingDown()
			if controller := chromium.GetController(); controller != nil {
				comMethod(unsafe.Pointer(controller), closeController).Call(uintptr(unsafe.Pointer(controller)))
			}
			destroy.Call(hwnd)
			return 0
		case wmDestroy:
			if pumping {
				user.NewProc("PostQuitMessage").Call(0)
			}
			return 0
		}
		ret, _, _ := defWindow.Call(hwnd, uintptr(msg), wp, lp)
		return ret
	})
	wc := windowClass{
		size: uint32(unsafe.Sizeof(windowClass{})), proc: proc, instance: uintptr(instance),
		name: class, cursor: cursor, icon: icon, smallIcon: icon, background: brush,
	}
	atom, _, winErr := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return response{}, winErr
	}
	defer user.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(class)), uintptr(instance))
	const useDefault = 0x80000000
	hwnd, _, winErr := user.NewProc("CreateWindowExW").Call(
		0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(windowTitle)), 0x00CF0000,
		useDefault, useDefault, 840, 640, 0, 0, uintptr(instance), 0)
	if hwnd == 0 {
		return response{}, winErr
	}
	defer func() {
		if !closed {
			if controller := chromium.GetController(); controller != nil {
				comMethod(unsafe.Pointer(controller), closeController).Call(uintptr(unsafe.Pointer(controller)))
			}
			destroy.Call(hwnd)
		}
	}()
	if !chromium.Embed(hwnd) || chromium.GetController() == nil {
		return response{}, errors.New("could not initialize F95zone WebView")
	}
	settings, err := chromium.GetSettings()
	if err != nil {
		return response{}, err
	}
	for _, configure := range []func(bool) error{
		settings.PutIsWebMessageEnabled, settings.PutAreHostObjectsAllowed, settings.PutAreDevToolsEnabled,
		settings.PutAreDefaultContextMenusEnabled, settings.PutIsStatusBarEnabled,
	} {
		if err := configure(false); err != nil {
			return response{}, err
		}
	}
	_ = chromium.PutIsPasswordAutosaveEnabled(false)
	_ = chromium.PutIsGeneralAutofillEnabled(false)
	if mode == "logout" {
		return response{State: "ok"}, clearCookies(chromium, hwnd, user)
	}
	browser, err = chromium.GetController().GetCoreWebView2()
	if err != nil {
		return response{}, err
	}
	defer browser.Release()

	nav := combridge.New[navigationHandler](allowNavigation{allowed})
	defer nav.Close()
	popup := combridge.New[popupHandler](blockPopups{})
	defer popup.Close()
	var navToken, popupToken int64
	if hr, _, _ := comMethod(unsafe.Pointer(browser), addNavigationStarting).Call(uintptr(unsafe.Pointer(browser)), nav.Ref(), uintptr(unsafe.Pointer(&navToken))); hr != 0 {
		return response{}, syscall.Errno(hr)
	}
	if hr, _, _ := comMethod(unsafe.Pointer(browser), addNewWindowRequested).Call(uintptr(unsafe.Pointer(browser)), popup.Ref(), uintptr(unsafe.Pointer(&popupToken))); hr != 0 {
		return response{}, syscall.Errno(hr)
	}

	started := time.Now()
	finished, reading := false, false
	loginQueued, loginDisplayed := false, false
	_, targetID, _ := ForumThread(target)
	finish := func(state, html string) {
		if !finished && !closed {
			finished = true
			result = response{State: state, HTML: html}
			post.Call(hwnd, wmClose, 0, 0)
		}
	}
	if mode == "login" {
		dark := uint32(1)
		windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute").Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
		showLogin = func() {
			if finished || closed {
				return
			}
			user.NewProc("ShowWindow").Call(hwnd, 5)
			chromium.Resize()
			// Match Wails' first-navigation workaround for WebView2 created in a hidden HWND.
			if err := chromium.Hide(); err != nil {
				finish("blocked", "")
				return
			}
			if err := chromium.Show(); err != nil {
				finish("blocked", "")
				return
			}
			_ = chromium.NotifyParentWindowPositionChanged()
			user.NewProc("SetForegroundWindow").Call(hwnd)
			chromium.Focus()
		}
	}
	onDocument := scriptResult(func(raw string) {
		reading = false
		if closed || finished {
			return
		}
		var doc document
		if json.Unmarshal([]byte(raw), &doc) != nil || !allowed(doc.URL) {
			return
		}
		if mode == "login" {
			if doc.LoggedIn {
				finish("ok", "")
			} else if doc.HasContent {
				if loginQueued {
					loginDisplayed = loginDisplayed || doc.Visible
				} else {
					loginQueued = true
					post.Call(hwnd, wmShowLogin, 0, 0)
				}
			}
			return
		}
		if doc.Forum && !doc.LoggedIn {
			finish("guest", "")
			return
		}
		if _, id, _ := ForumThread(doc.URL); doc.LoggedIn && doc.HTML != "" && id == targetID {
			finish("ok", doc.HTML)
		}
	})
	callback := combridge.New[scriptHandler](onDocument)
	defer callback.Close()
	script, _ := windows.UTF16PtrFromString(readDocument)
	inspect = func() {
		if finished || closed {
			return
		}
		if mode == "fetch" && time.Since(started) > 22*time.Second {
			finish("blocked", "")
			return
		}
		if mode == "login" && !loginDisplayed && time.Since(started) > 30*time.Second {
			finish("blocked", "")
			return
		}
		if reading {
			return
		}
		reading = true
		hr, _, _ := comMethod(unsafe.Pointer(browser), executeScript).Call(uintptr(unsafe.Pointer(browser)), uintptr(unsafe.Pointer(script)), callback.Ref())
		if hr != 0 {
			reading = false
		}
	}
	chromium.NavigationCompletedCallback = func(_ *edge.ICoreWebView2, _ *edge.ICoreWebView2NavigationCompletedEventArgs) { inspect() }
	chromium.Resize()
	if err := browser.Navigate(target); err != nil {
		return response{}, err
	}
	timer, _, winErr := user.NewProc("SetTimer").Call(hwnd, 1, 500, 0)
	if timer == 0 {
		return response{}, winErr
	}
	pumping = true
	err = pumpMessages(user, func() bool { return false })
	return result, err
}

func pumpMessages(user *windows.LazyDLL, done func() bool) error {
	get, translate, dispatch := user.NewProc("GetMessageW"), user.NewProc("TranslateMessage"), user.NewProc("DispatchMessageW")
	for !done() {
		var msg windowMessage
		ret, _, winErr := get.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) == -1 {
			return fmt.Errorf("F95zone window message: %w", winErr)
		}
		if ret == 0 {
			break
		}
		translate.Call(uintptr(unsafe.Pointer(&msg)))
		dispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
	return nil
}

func clearCookies(chromium *edge.Chromium, hwnd uintptr, user *windows.LazyDLL) error {
	cookies, err := chromium.GetCookieManager()
	if err != nil {
		return err
	}
	defer cookies.Release()
	if err := cookies.DeleteAllCookies(); err != nil {
		return err
	}
	// Wait for the browser process to apply the deletion before closing it.
	// The callback checks the count without reading cookie names or values.
	done := false
	var clearErr error
	callback := combridge.New[cookieHandler](cookieResult(func(hr uintptr, list *edge.ICoreWebView2CookieList) {
		done = true
		if hr != 0 {
			clearErr = syscall.Errno(hr)
		} else if list == nil {
			clearErr = errors.New("WebView2 did not confirm cookie removal")
		} else if count, err := list.GetCount(); err != nil {
			clearErr = err
		} else if count != 0 {
			clearErr = errors.New("WebView2 still has cookies after sign-out")
		}
	}))
	defer callback.Close()
	hr, _, _ := comMethod(unsafe.Pointer(cookies), getCookies).Call(uintptr(unsafe.Pointer(cookies)), 0, callback.Ref())
	if hr != 0 {
		return syscall.Errno(hr)
	}
	timer, _, err := user.NewProc("SetTimer").Call(hwnd, 1, 250, 0)
	if timer == 0 {
		return err
	}
	defer user.NewProc("KillTimer").Call(hwnd, timer)
	deadline := time.Now().Add(10 * time.Second)
	if err := pumpMessages(user, func() bool { return done || time.Now().After(deadline) }); err != nil {
		return err
	}
	if !done {
		return errors.New("WebView2 sign-out timed out")
	}
	return clearErr
}

type scriptHandler interface {
	combridge.IUnknown
	completed(string)
}

type scriptResult func(string)

func (f scriptResult) completed(value string) { f(value) }

type navigationHandler interface {
	combridge.IUnknown
	canNavigate(string) bool
}

type allowNavigation struct{ allowed func(string) bool }

func (n allowNavigation) canNavigate(url string) bool { return n.allowed(url) }

type popupHandler interface {
	combridge.IUnknown
	handlePopup()
}

type blockPopups struct{}

func (blockPopups) handlePopup() {}

type cookieHandler interface {
	combridge.IUnknown
	completed(uintptr, *edge.ICoreWebView2CookieList)
}

type cookieResult func(uintptr, *edge.ICoreWebView2CookieList)

func (f cookieResult) completed(hr uintptr, list *edge.ICoreWebView2CookieList) { f(hr, list) }

func init() {
	combridge.RegisterVTable[combridge.IUnknown, navigationHandler]("{9adbe429-f36d-432b-9ddc-f8881fbd76e3}",
		func(this uintptr, _ *edge.ICoreWebView2, args unsafe.Pointer) uintptr {
			var uri *uint16
			hr, _, _ := comMethod(args, navigationURI).Call(uintptr(args), uintptr(unsafe.Pointer(&uri)))
			allowed := hr == 0 && uri != nil && combridge.Resolve[navigationHandler](this).canNavigate(windows.UTF16PtrToString(uri))
			windows.CoTaskMemFree(unsafe.Pointer(uri))
			if !allowed {
				comMethod(args, cancelNavigation).Call(uintptr(args), 1)
			}
			return 0
		})
	combridge.RegisterVTable[combridge.IUnknown, popupHandler]("{d4c185fe-c81c-4989-97af-2d3fa7ab5651}",
		func(this uintptr, _ *edge.ICoreWebView2, args unsafe.Pointer) uintptr {
			combridge.Resolve[popupHandler](this).handlePopup()
			comMethod(args, handleNewWindow).Call(uintptr(args), 1)
			return 0
		})
	combridge.RegisterVTable[combridge.IUnknown, scriptHandler]("{49511172-cc67-4bca-9923-137112f4c4cc}",
		func(this, hr uintptr, value *uint16) uintptr {
			raw := ""
			if hr == 0 && value != nil {
				raw = windows.UTF16PtrToString(value)
			}
			combridge.Resolve[scriptHandler](this).completed(raw)
			return 0
		})
	combridge.RegisterVTable[combridge.IUnknown, cookieHandler]("{0ad3d432-69e9-4223-9cc4-460c20bdcef5}",
		func(this, hr uintptr, list *edge.ICoreWebView2CookieList) uintptr {
			combridge.Resolve[cookieHandler](this).completed(hr, list)
			return 0
		})
}
