// Package web opens a game in headless Chrome and plays it frame by frame.
package web

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackychenlu/playtape/internal/media"
	"github.com/jackychenlu/playtape/internal/tape"
)

//go:embed clock.js
var clockJS string

// Options says what to open and how.
type Options struct {
	Target    string // URL, .html file or folder
	Dir       string // relative targets start here
	W, H      int
	Seed      uint32
	RealClock bool
	Isolated  bool // send the headers that SharedArrayBuffer needs
	Timeout   time.Duration
}

// Game is a page in headless Chrome.
type Game struct {
	o       Options
	chrome  *exec.Cmd
	done    chan struct{}
	profile string
	server  *http.Server
	c       *conn
	session string
	mx, my  int
	button  string
	shift   bool
	closing sync.Once

	mu     sync.Mutex
	errors []string
}

// Start opens the page and waits until it has loaded.
func Start(ctx context.Context, o Options) (_ *Game, err error) {
	g := &Game{o: o, done: make(chan struct{}), button: "none"}
	defer func() {
		if err != nil {
			g.Close()
		}
	}()
	page, err := g.serve()
	if err != nil {
		return nil, err
	}
	endpoint := os.Getenv("PLAYTAPE_CDP")
	if endpoint == "" {
		if endpoint, err = g.launch(); err != nil {
			return nil, err
		}
	}
	if g.c, err = dial(ctx, endpoint); err != nil {
		return nil, fmt.Errorf("could not talk to Chrome: %w", err)
	}
	g.c.onEvent = g.event

	var target struct{ TargetID string }
	if err = g.c.call(ctx, "", "Target.createTarget", m{"url": "about:blank"}, &target); err != nil {
		return nil, err
	}
	var att struct{ SessionID string }
	if err = g.c.call(ctx, "", "Target.attachToTarget", m{"targetId": target.TargetID, "flatten": true}, &att); err != nil {
		return nil, err
	}
	g.session = att.SessionID
	for _, s := range []struct {
		method string
		params m
	}{
		{"Page.enable", nil},
		{"Runtime.enable", nil},
		{"Emulation.setDeviceMetricsOverride", m{"width": o.W, "height": o.H, "deviceScaleFactor": 1, "mobile": false}},
		{"Emulation.setFocusEmulationEnabled", m{"enabled": true}},
	} {
		if err = g.call(ctx, s.method, s.params, nil); err != nil {
			return nil, err
		}
	}
	if !o.RealClock {
		src := strings.Replace(clockJS, "__SEED__", strconv.FormatUint(uint64(o.Seed), 10), 1)
		if err = g.call(ctx, "Page.addScriptToEvaluateOnNewDocument", m{"source": src}, nil); err != nil {
			return nil, err
		}
	}
	loaded := g.c.expect(g.session, "Page.loadEventFired")
	var nav struct{ ErrorText string }
	if err = g.call(ctx, "Page.navigate", m{"url": page}, &nav); err != nil {
		return nil, err
	}
	if nav.ErrorText != "" {
		return nil, fmt.Errorf("could not open %s: %s", page, nav.ErrorText)
	}
	select {
	case <-loaded:
	case <-time.After(o.Timeout):
		return nil, fmt.Errorf("%s did not finish loading within %s", page, o.Timeout)
	case <-g.c.closed:
		return nil, errors.New("Chrome closed while the page was loading")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return g, nil
}

var isURL = regexp.MustCompile(`^https?://`)

// serve returns the address to open, starting a small file server on this
// machine for local games. file:// would block fetch and modules.
func (g *Game) serve() (string, error) {
	if isURL.MatchString(g.o.Target) {
		return g.o.Target, nil
	}
	path := g.o.Target
	if !filepath.IsAbs(path) {
		path = filepath.Join(g.o.Dir, path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("cannot open the game: %w", err)
	}
	root, page := path, ""
	if !info.IsDir() {
		root, page = filepath.Split(path)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	files := http.FileServer(http.Dir(root))
	g.server = &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if g.o.Isolated {
			w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
			w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
		}
		if strings.HasSuffix(r.URL.Path, ".wasm") {
			w.Header().Set("Content-Type", "application/wasm")
		}
		files.ServeHTTP(w, r)
	})}
	go g.server.Serve(ln)
	// The file server sends /index.html on to /, so ask for / directly.
	if page == "index.html" {
		page = ""
	}
	return "http://" + ln.Addr().String() + "/" + url.PathEscape(page), nil
}

// Find returns the Chrome or Chromium to use.
func Find() (string, error) {
	if p := os.Getenv("PLAYTAPE_CHROME"); p != "" {
		return p, nil
	}
	for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome", "msedge"} {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	var fixed []string
	switch runtime.GOOS {
	case "darwin":
		fixed = []string{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "/Applications/Chromium.app/Contents/MacOS/Chromium"}
	case "windows":
		for _, d := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData")} {
			fixed = append(fixed, filepath.Join(d, `Google\Chrome\Application\chrome.exe`))
		}
	}
	for _, p := range fixed {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", errors.New("web games need Chrome or Chromium, and none was found; install one, or set PLAYTAPE_CHROME to its path")
}

func (g *Game) launch() (string, error) {
	bin, err := Find()
	if err != nil {
		return "", err
	}
	if g.profile, err = os.MkdirTemp("", "playtape-chrome-"); err != nil {
		return "", err
	}
	args := []string{"--headless=new", "--remote-debugging-port=0", "--user-data-dir=" + g.profile,
		"--no-first-run", "--no-default-browser-check", "--disable-extensions", "--mute-audio",
		"--hide-scrollbars", "--force-color-profile=srgb", "--disable-background-timer-throttling",
		"--disable-renderer-backgrounding", "--disable-backgrounding-occluded-windows",
		"--autoplay-policy=no-user-gesture-required", "--enable-unsafe-swiftshader",
		// Otherwise Chrome drops keys and clicks until the page has painted
		// once, and a tape may press something right away.
		"--allow-pre-commit-input",
		fmt.Sprintf("--window-size=%d,%d", g.o.W, g.o.H)}
	// Chrome refuses to sandbox itself as root, which is what most
	// containers run as.
	if os.Geteuid() == 0 || os.Getenv("PLAYTAPE_NO_SANDBOX") == "1" {
		args = append(args, "--no-sandbox")
	}
	g.chrome = exec.Command(bin, append(args, "about:blank")...)
	stderr, err := g.chrome.StderrPipe()
	if err != nil {
		return "", err
	}
	if err := g.chrome.Start(); err != nil {
		g.chrome = nil
		return "", fmt.Errorf("could not start Chrome: %w", err)
	}
	found := make(chan string, 1)
	var log bytes.Buffer
	go func() {
		sc := bufio.NewScanner(stderr)
		for sc.Scan() {
			if _, u, ok := strings.Cut(sc.Text(), "DevTools listening on "); ok {
				found <- strings.TrimSpace(u)
				break
			}
			if log.Len() < 4096 {
				log.WriteString(sc.Text() + "\n")
			}
		}
		io.Copy(io.Discard, stderr)
		g.chrome.Wait()
		close(g.done)
	}()
	select {
	case u := <-found:
		return u, nil
	case <-g.done:
		return "", fmt.Errorf("Chrome stopped right after starting:\n%s", strings.TrimSpace(log.String()))
	case <-time.After(30 * time.Second):
		return "", errors.New("Chrome did not start within 30s")
	}
}

type m = map[string]any

func (g *Game) call(ctx context.Context, method string, params m, out any) error {
	return g.c.call(ctx, g.session, method, params, out)
}

func (g *Game) event(method string, raw json.RawMessage) {
	if method != "Runtime.exceptionThrown" {
		return
	}
	var e struct {
		ExceptionDetails struct {
			Text      string
			Exception struct{ Description string }
		}
	}
	if json.Unmarshal(raw, &e) != nil {
		return
	}
	msg := e.ExceptionDetails.Exception.Description
	if msg == "" {
		msg = e.ExceptionDetails.Text
	}
	msg, _, _ = strings.Cut(msg, "\n")
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.errors) < 5 {
		g.errors = append(g.errors, msg)
	}
}

// Warnings returns the first few uncaught errors the page threw.
func (g *Game) Warnings() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.errors...)
}

func (g *Game) Size() (int, int) { return g.o.W, g.o.H }

func (g *Game) Realtime() bool { return g.o.RealClock }

func (g *Game) Step(ctx context.Context, d time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	var r struct {
		ExceptionDetails *struct{ Text string }
	}
	ms := strconv.FormatFloat(float64(d)/float64(time.Millisecond), 'f', -1, 64)
	err := g.call(ctx, "Runtime.evaluate", m{"expression": "__playtape.step(" + ms + ")", "awaitPromise": true}, &r)
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("the page did not finish a frame within 60s; try Set Clock real")
	}
	if err != nil {
		return err
	}
	if r.ExceptionDetails != nil {
		return fmt.Errorf("the page could not be stepped (%s); try Set Clock real", r.ExceptionDetails.Text)
	}
	return nil
}

type keyInfo struct {
	key, code string
	vk        int
	text      string
}

var special = map[string]keyInfo{
	"Space": {" ", "Space", 32, " "}, "Enter": {"Enter", "Enter", 13, "\r"}, "Escape": {"Escape", "Escape", 27, ""},
	"Tab": {"Tab", "Tab", 9, ""}, "Backspace": {"Backspace", "Backspace", 8, ""}, "Delete": {"Delete", "Delete", 46, ""},
	"Insert": {"Insert", "Insert", 45, ""}, "Home": {"Home", "Home", 36, ""}, "End": {"End", "End", 35, ""},
	"PageUp": {"PageUp", "PageUp", 33, ""}, "PageDown": {"PageDown", "PageDown", 34, ""},
	"Left": {"ArrowLeft", "ArrowLeft", 37, ""}, "Up": {"ArrowUp", "ArrowUp", 38, ""},
	"Right": {"ArrowRight", "ArrowRight", 39, ""}, "Down": {"ArrowDown", "ArrowDown", 40, ""},
	"Shift": {"Shift", "ShiftLeft", 16, ""}, "Ctrl": {"Control", "ControlLeft", 17, ""}, "Alt": {"Alt", "AltLeft", 18, ""},
}

var symbols = map[string]keyInfo{
	"`": {code: "Backquote", vk: 192}, "-": {code: "Minus", vk: 189}, "=": {code: "Equal", vk: 187},
	"[": {code: "BracketLeft", vk: 219}, "]": {code: "BracketRight", vk: 221}, "\\": {code: "Backslash", vk: 220},
	";": {code: "Semicolon", vk: 186}, "'": {code: "Quote", vk: 222}, ",": {code: "Comma", vk: 188},
	".": {code: "Period", vk: 190}, "/": {code: "Slash", vk: 191},
}

func lookup(key string, shift bool) keyInfo {
	if k, ok := special[key]; ok {
		return k
	}
	if len(key) > 1 { // F1 to F12
		n, _ := strconv.Atoi(key[1:])
		return keyInfo{key, key, 111 + n, ""}
	}
	var k keyInfo
	switch c := key[0]; {
	case c >= 'a' && c <= 'z':
		k = keyInfo{code: "Key" + strings.ToUpper(key), vk: int(c) - 32}
	case c >= '0' && c <= '9':
		k = keyInfo{code: "Digit" + key, vk: int(c)}
	default:
		k = symbols[key]
	}
	k.key = key
	if shift {
		k.key = tape.Shifted(key)
	}
	k.text = k.key
	return k
}

func (g *Game) Key(key string, down bool) error {
	if key == "Shift" {
		g.shift = down
	}
	k := lookup(key, g.shift)
	p := m{"type": "keyUp", "key": k.key, "code": k.code, "windowsVirtualKeyCode": k.vk, "nativeVirtualKeyCode": k.vk}
	if g.shift {
		p["modifiers"] = 8
	}
	if down {
		p["type"] = "rawKeyDown"
		if k.text != "" {
			p["type"], p["text"], p["unmodifiedText"] = "keyDown", k.text, k.text
		}
	}
	return g.input("Input.dispatchKeyEvent", p)
}

func (g *Game) Char(r rune, down bool) error {
	key, shift := tape.Stroke(r)
	if shift && down {
		if err := g.Key("Shift", true); err != nil {
			return err
		}
	}
	if err := g.Key(key, down); err != nil {
		return err
	}
	if shift && !down {
		return g.Key("Shift", false)
	}
	return nil
}

func (g *Game) Mouse(x, y int) error {
	g.mx, g.my = x, y
	return g.input("Input.dispatchMouseEvent", m{"type": "mouseMoved", "x": x, "y": y, "button": g.button, "buttons": buttons[g.button]})
}

var buttons = map[string]int{"none": 0, "left": 1, "right": 2, "middle": 4}

func (g *Game) Button(b string, down bool) error {
	p := m{"type": "mouseReleased", "x": g.mx, "y": g.my, "button": b, "buttons": 0, "clickCount": 1}
	g.button = "none"
	if down {
		p["type"], p["buttons"] = "mousePressed", buttons[b]
		g.button = b
	}
	return g.input("Input.dispatchMouseEvent", p)
}

func (g *Game) input(method string, p m) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return g.call(ctx, method, p, nil)
}

func (g *Game) Grab(ctx context.Context) (*media.Frame, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var r struct{ Data string }
	if err := g.call(ctx, "Page.captureScreenshot", m{"format": "png", "optimizeForSpeed": true}, &r); err != nil {
		return nil, fmt.Errorf("could not capture the page: %w", err)
	}
	raw, err := base64.StdEncoding.DecodeString(r.Data)
	if err != nil {
		return nil, err
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	return media.FromImage(img, g.o.W, g.o.H), nil
}

func (g *Game) Alive() error {
	select {
	case <-g.c.closed:
		return errors.New("Chrome closed")
	default:
		return nil
	}
}

// Close shuts the page, Chrome and the file server.
func (g *Game) Close() error {
	g.closing.Do(g.close)
	return nil
}

func (g *Game) close() {
	if g.c != nil {
		if g.chrome != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			g.c.call(ctx, "", "Browser.close", nil, nil)
			cancel()
		}
		g.c.close()
	}
	if g.chrome != nil {
		select {
		case <-g.done:
		case <-time.After(3 * time.Second):
			g.chrome.Process.Kill()
			<-g.done
		}
	}
	if g.server != nil {
		g.server.Close()
	}
	if g.profile != "" {
		os.RemoveAll(g.profile)
	}
}
