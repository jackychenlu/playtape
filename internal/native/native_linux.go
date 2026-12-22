// Package native runs a Linux game inside its own hidden X display, presses
// its keys and reads its pixels. The game never touches the real desktop.
package native

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/shm"
	"github.com/jezek/xgb/xproto"
	"github.com/jezek/xgb/xtest"
	"golang.org/x/sys/unix"

	"github.com/jackychenlu/playtape/internal/media"
	"github.com/jackychenlu/playtape/internal/tape"
)

// Game is a native game on a private X display.
type Game struct {
	xvfb, cmd *exec.Cmd
	xvfbDone  chan struct{}
	done      chan struct{}
	exitErr   error
	closing   sync.Once
	log       *tail

	x        *xgb.Conn
	root     xproto.Window
	win      xproto.Window
	wx, wy   int
	w, h     int
	keycodes map[string]xproto.Keycode
	frame    *media.Frame

	useShm  bool
	seg     shm.Seg
	shmData []byte
}

// Options says what to start and how.
type Options struct {
	Command string
	Dir     string
	W, H    int // 0 keeps the size the game picks
	Seed    uint32
	Timeout time.Duration
}

// Start opens the display, starts the game and waits for its window.
func Start(ctx context.Context, o Options) (_ *Game, err error) {
	g := &Game{log: &tail{}, done: make(chan struct{})}
	defer func() {
		if err != nil {
			g.Close()
		}
	}()
	xgb.Logger.SetOutput(io.Discard) // it reports normal shutdown as an error
	display, err := g.startXvfb(max(1920, o.W), max(1080, o.H))
	if err != nil {
		return nil, err
	}
	if g.x, err = xgb.NewConnDisplay(display); err != nil {
		return nil, fmt.Errorf("could not connect to the hidden display: %w", err)
	}
	if err = xtest.Init(g.x); err != nil {
		return nil, fmt.Errorf("the hidden display has no XTEST support: %w", err)
	}
	g.useShm = shm.Init(g.x) == nil
	setup := xproto.Setup(g.x)
	g.root = setup.DefaultScreen(g.x).Root
	if err = g.loadKeys(setup); err != nil {
		return nil, err
	}

	g.cmd = exec.Command("sh", "-c", o.Command)
	g.cmd.Dir = o.Dir
	g.cmd.Env = gameEnv(display, o.Seed)
	g.cmd.Stdout, g.cmd.Stderr = g.log, g.log
	g.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	g.cmd.WaitDelay = time.Second
	if err = g.cmd.Start(); err != nil {
		return nil, fmt.Errorf("could not start the game: %w", err)
	}
	go func() { g.exitErr = g.cmd.Wait(); close(g.done) }()

	if err = g.findWindow(ctx, o); err != nil {
		return nil, err
	}
	g.frame = media.NewFrame(g.w, g.h)
	if g.useShm {
		g.useShm = g.attachShm() == nil
	}
	return g, nil
}

func (g *Game) startXvfb(w, h int) (string, error) {
	r, wr, err := os.Pipe()
	if err != nil {
		return "", err
	}
	defer r.Close()
	var errs tail
	g.xvfb = exec.Command("Xvfb", "-displayfd", "3", "-screen", "0", fmt.Sprintf("%dx%dx24", w, h),
		"-nolisten", "tcp", "-noreset", "+extension", "GLX")
	g.xvfb.ExtraFiles = []*os.File{wr}
	g.xvfb.Stderr = &errs
	// Its own group, so Ctrl-C in the terminal reaches us first and we can
	// shut things down in order.
	g.xvfb.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	err = g.xvfb.Start()
	wr.Close()
	if err != nil {
		g.xvfb = nil
		return "", fmt.Errorf("native games need Xvfb, which did not start: %w", err)
	}
	g.xvfbDone = make(chan struct{})
	go func() { g.xvfb.Wait(); close(g.xvfbDone) }()
	r.SetReadDeadline(time.Now().Add(20 * time.Second))
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("Xvfb did not come up: %w\n%s", err, errs.String())
	}
	return ":" + strings.TrimSpace(line), nil
}

// gameEnv points the game at the hidden display only, and quiets sound, which
// playtape does not record.
func gameEnv(display string, seed uint32) []string {
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case "DISPLAY", "WAYLAND_DISPLAY", "XDG_SESSION_TYPE", "PLAYTAPE", "PLAYTAPE_SEED":
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "DISPLAY="+display, "XDG_SESSION_TYPE=x11", "PLAYTAPE=1",
		"PLAYTAPE_SEED="+strconv.FormatUint(uint64(seed), 10))
	for k, v := range map[string]string{
		"SDL_VIDEODRIVER": "x11", "SDL_VIDEO_DRIVER": "x11",
		"SDL_AUDIODRIVER": "dummy", "SDL_AUDIO_DRIVER": "dummy", "ALSOFT_DRIVERS": "null",
	} {
		if os.Getenv(k) == "" {
			env = append(env, k+"="+v)
		}
	}
	return env
}

// findWindow waits for the largest visible window, puts it in the corner,
// gives it the keyboard, and waits for its size to settle.
func (g *Game) findWindow(ctx context.Context, o Options) error {
	deadline := time.Now().Add(o.Timeout)
	var last [2]int
	steady := 0
	for time.Now().Before(deadline) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := g.Alive(); err != nil {
			return err
		}
		win, w, h := g.largestWindow()
		if win == 0 {
			time.Sleep(50 * time.Millisecond)
			continue
		}
		if win != g.win {
			g.win, steady = win, 0
			vals := []uint32{0, 0}
			mask := uint16(xproto.ConfigWindowX | xproto.ConfigWindowY)
			if o.W > 0 {
				mask |= xproto.ConfigWindowWidth | xproto.ConfigWindowHeight
				vals = append(vals, uint32(o.W), uint32(o.H))
			}
			xproto.ConfigureWindow(g.x, win, mask, vals)
		}
		// No window manager runs here, so nobody else hands out focus.
		xproto.SetInputFocus(g.x, xproto.InputFocusParent, win, xproto.TimeCurrentTime)
		if last == [2]int{w, h} {
			steady++
		} else {
			steady = 0
		}
		last = [2]int{w, h}
		if steady >= 6 {
			if o.W > 0 && (w != o.W || h != o.H) {
				return fmt.Errorf("the game kept its window at %dx%d instead of %dx%d; remove Set Size, or start the game at that size", w, h, o.W, o.H)
			}
			g.w, g.h = w, h
			geo, err := xproto.GetGeometry(g.x, xproto.Drawable(win)).Reply()
			if err != nil {
				return fmt.Errorf("the game window went away: %w", err)
			}
			g.wx, g.wy = int(geo.X), int(geo.Y)
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("no game window appeared within %s%s", o.Timeout, g.log.Quote())
}

func (g *Game) largestWindow() (win xproto.Window, w, h int) {
	tree, err := xproto.QueryTree(g.x, g.root).Reply()
	if err != nil {
		return 0, 0, 0
	}
	for _, c := range tree.Children {
		at, err := xproto.GetWindowAttributes(g.x, c).Reply()
		if err != nil || at.MapState != xproto.MapStateViewable || at.Class != xproto.WindowClassInputOutput {
			continue
		}
		geo, err := xproto.GetGeometry(g.x, xproto.Drawable(c)).Reply()
		if err != nil || geo.Width < 32 || geo.Height < 32 {
			continue
		}
		if int(geo.Width)*int(geo.Height) > w*h {
			win, w, h = c, int(geo.Width), int(geo.Height)
		}
	}
	return win, w, h
}

// X names for the keys that are not single characters.
var keysyms = map[string]xproto.Keysym{
	"Space": 0x20, "Enter": 0xff0d, "Escape": 0xff1b, "Tab": 0xff09, "Backspace": 0xff08,
	"Delete": 0xffff, "Insert": 0xff63, "Home": 0xff50, "End": 0xff57, "PageUp": 0xff55, "PageDown": 0xff56,
	"Left": 0xff51, "Up": 0xff52, "Right": 0xff53, "Down": 0xff54,
	"Shift": 0xffe1, "Ctrl": 0xffe3, "Alt": 0xffe9,
}

func (g *Game) loadKeys(s *xproto.SetupInfo) error {
	n := byte(s.MaxKeycode - s.MinKeycode + 1)
	m, err := xproto.GetKeyboardMapping(g.x, s.MinKeycode, n).Reply()
	if err != nil {
		return fmt.Errorf("could not read the keyboard layout: %w", err)
	}
	per := int(m.KeysymsPerKeycode)
	bySym := map[xproto.Keysym]xproto.Keycode{}
	for i := 0; i < int(n); i++ {
		sym := m.Keysyms[i*per]
		if _, ok := bySym[sym]; !ok && sym != 0 {
			bySym[sym] = s.MinKeycode + xproto.Keycode(i)
		}
	}
	g.keycodes = map[string]xproto.Keycode{}
	add := func(name string, sym xproto.Keysym) {
		if c, ok := bySym[sym]; ok {
			g.keycodes[name] = c
		}
	}
	for name, sym := range keysyms {
		add(name, sym)
	}
	for i := 1; i <= 12; i++ {
		add(fmt.Sprintf("F%d", i), xproto.Keysym(0xffbe+i-1))
	}
	for c := xproto.Keysym(0x21); c < 0x7f; c++ {
		add(string(rune(c)), c)
	}
	return nil
}

func (g *Game) attachShm() error {
	size := g.w * g.h * 4
	id, err := unix.SysvShmGet(unix.IPC_PRIVATE, size, unix.IPC_CREAT|0o600)
	if err != nil {
		return err
	}
	// Marked for removal now, so it is freed even if we crash later.
	defer unix.SysvShmCtl(id, unix.IPC_RMID, nil)
	data, err := unix.SysvShmAttach(id, 0, 0)
	if err != nil {
		return err
	}
	if g.seg, err = shm.NewSegId(g.x); err == nil {
		err = shm.AttachChecked(g.x, g.seg, uint32(id), false).Check()
	}
	if err != nil {
		unix.SysvShmDetach(data)
		return err
	}
	g.shmData = data
	return nil
}

func (g *Game) Size() (int, int) { return g.w, g.h }

func (g *Game) Realtime() bool { return true }

func (g *Game) Step(context.Context, time.Duration) error { return nil }

func (g *Game) fake(kind, detail byte, x, y int) error {
	return xtest.FakeInputChecked(g.x, kind, detail, 0, g.root, int16(x), int16(y), 0).Check()
}

func (g *Game) Key(key string, down bool) error {
	c, ok := g.keycodes[key]
	if !ok {
		return fmt.Errorf("the hidden display has no %q key", key)
	}
	kind := byte(xproto.KeyRelease)
	if down {
		kind = xproto.KeyPress
	}
	return g.fake(kind, byte(c), 0, 0)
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
	return g.fake(xproto.MotionNotify, 0, g.wx+x, g.wy+y)
}

func (g *Game) Button(b string, down bool) error {
	kind := byte(xproto.ButtonRelease)
	if down {
		kind = xproto.ButtonPress
	}
	return g.fake(kind, map[string]byte{"left": 1, "middle": 2, "right": 3}[b], 0, 0)
}

func (g *Game) Grab(context.Context) (*media.Frame, error) {
	x, y, w, h := int16(g.wx), int16(g.wy), uint16(g.w), uint16(g.h)
	if g.useShm {
		_, err := shm.GetImage(g.x, xproto.Drawable(g.root), x, y, w, h, ^uint32(0), xproto.ImageFormatZPixmap, g.seg, 0).Reply()
		if err != nil {
			return nil, g.grabErr(err)
		}
		copy(g.frame.Pix, g.shmData)
		return g.frame, nil
	}
	r, err := xproto.GetImage(g.x, xproto.ImageFormatZPixmap, xproto.Drawable(g.root), x, y, w, h, ^uint32(0)).Reply()
	if err != nil {
		return nil, g.grabErr(err)
	}
	copy(g.frame.Pix, r.Data)
	return g.frame, nil
}

func (g *Game) grabErr(err error) error {
	if gone := g.Alive(); gone != nil {
		return gone
	}
	return fmt.Errorf("could not read the game's picture: %w", err)
}

func (g *Game) Alive() error {
	select {
	case <-g.done:
		how := "the game closed"
		var ee *exec.ExitError
		if errors.As(g.exitErr, &ee) {
			how = "the game stopped with " + ee.Error()
		}
		return errors.New(how + g.log.Quote())
	case <-g.xvfbDone:
		return errors.New("the hidden display closed")
	default:
		return nil
	}
}

// Close stops the game and the display.
func (g *Game) Close() error {
	g.closing.Do(g.close)
	return nil
}

func (g *Game) close() {
	if g.cmd != nil && g.cmd.Process != nil {
		stop(g.cmd, g.done)
	}
	if g.x != nil {
		g.x.Close()
	}
	if g.shmData != nil {
		unix.SysvShmDetach(g.shmData)
		g.shmData = nil
	}
	if g.xvfb != nil {
		stop(g.xvfb, g.xvfbDone)
	}
}

// stop ends a process and everything it started: politely, then not.
func stop(c *exec.Cmd, done chan struct{}) {
	syscall.Kill(-c.Process.Pid, syscall.SIGTERM)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
	syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
	<-done
}

// tail keeps the end of what a program printed, for error messages.
type tail struct {
	mu  sync.Mutex
	buf []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > 4096 {
		t.buf = append([]byte(nil), t.buf[len(t.buf)-4096:]...)
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(string(t.buf))
}

func (t *tail) Quote() string {
	if s := t.String(); s != "" {
		return "; its last output was:\n" + s
	}
	return ""
}

// Check reports what is missing for native games.
func Check() error {
	if _, err := exec.LookPath("Xvfb"); err != nil {
		return errors.New("Xvfb is not installed (Debian and Ubuntu: apt install xvfb)")
	}
	return nil
}
