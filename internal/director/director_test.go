package director

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackychenlu/playtape/internal/media"
	"github.com/jackychenlu/playtape/internal/tape"
)

// toy is a game whose only pixel gets brighter every step.
type toy struct {
	t, longest time.Duration
	log        []string
	dead       bool
}

func (g *toy) Size() (int, int) { return 32, 32 }
func (g *toy) Realtime() bool   { return false }
func (g *toy) Step(_ context.Context, d time.Duration) error {
	g.t += d
	g.longest = max(g.longest, d)
	return nil
}
func (g *toy) note(f string, a ...any) error {
	g.log = append(g.log, fmt.Sprintf("%dms ", g.t.Round(time.Millisecond).Milliseconds())+fmt.Sprintf(f, a...))
	return nil
}
func (g *toy) Key(k string, down bool) error    { return g.note("%s %v", k, down) }
func (g *toy) Char(r rune, down bool) error     { return g.note("%c %v", r, down) }
func (g *toy) Mouse(x, y int) error             { return g.note("at %d,%d", x, y) }
func (g *toy) Button(b string, down bool) error { return g.note("%s %v", b, down) }
func (g *toy) Grab(context.Context) (*media.Frame, error) {
	f := media.NewFrame(32, 32)
	f.Pix[2] = byte(g.t / (10 * time.Millisecond))
	return f, nil
}
func (g *toy) Alive() error {
	if g.dead {
		return fmt.Errorf("the game closed")
	}
	return nil
}

type count int

func (c *count) Add(*media.Frame) error { *c++; return nil }

func play(t *testing.T, g *toy, body string) (Result, int, error) {
	t.Helper()
	s, err := tape.Parse(strings.NewReader("Run x\nOutput a.gif\nSet FPS 10\nSet PressTime 100ms\n"+body), "t")
	if err != nil {
		t.Fatal(err)
	}
	var n count
	res, err := Play(context.Background(), s, g, &n, t.TempDir())
	return res, int(n), err
}

func TestTiming(t *testing.T) {
	g := &toy{}
	res, n, err := play(t, g, "Wait 500ms\nHold a 200ms\nPress b\nWait 200ms")
	if err != nil {
		t.Fatal(err)
	}
	if n != 10 || res.Frames != 10 || !res.Moved || res.Repeated != 0 {
		t.Errorf("1 second at 10 fps: wrote %d, %+v", n, res)
	}
	want := "500ms a true|700ms a false|700ms b true|800ms b false"
	if got := strings.Join(g.log, "|"); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestShortWaitsAddUp(t *testing.T) {
	_, n, err := play(t, &toy{}, "Repeat 30\nWait 33ms\nEnd")
	if err != nil || n != 9 { // 990 ms
		t.Errorf("got %d frames, %v", n, err)
	}
}

func TestHide(t *testing.T) {
	g := &toy{}
	_, n, err := play(t, g, "Hide\nWait 1s\nShow\nWait 300ms")
	if err != nil || n != 3 || g.t != 1300*time.Millisecond {
		t.Errorf("wrote %d frames, game ran %s, %v", n, g.t, err)
	}
}

func TestSpeed(t *testing.T) {
	g := &toy{}
	res, n, err := play(t, g, "Wait 200ms\nSpeed 4x\nPress a\nWait 1900ms\nSpeed 0.5x\nWait 500ms\nSpeed 1x\nWait 300ms")
	if err != nil {
		t.Fatal(err)
	}
	// 2 normal, 20 steps with every 4th kept, 10 half steps, 3 normal.
	if n != 2+5+10+3 || res.Frames != n || g.t != 3*time.Second {
		t.Errorf("wrote %d frames, game ran %s", n, g.t)
	}
	// The key is held for as long as the game thinks it is.
	if got := strings.Join(g.log, "|"); got != "200ms a true|300ms a false" {
		t.Errorf("got %s", got)
	}
	if g.longest > 100*time.Millisecond {
		t.Errorf("the game was asked to jump %s at once", g.longest)
	}
}

func TestSpeedAfterPartOfAFrame(t *testing.T) {
	g := &toy{}
	// 90 of 100 ms have passed: nine tenths of a step, also of a short one.
	_, n, err := play(t, g, "Wait 90ms\nSpeed 0.1x\nWait 500us")
	if err != nil || n != 0 || g.t != 0 {
		t.Errorf("wrote %d frames, game ran %s, %v", n, g.t, err)
	}
	g = &toy{}
	_, n, err = play(t, g, "Wait 90ms\nSpeed 0.1x\nWait 1ms\nWait 10ms")
	if err != nil || n != 2 || g.t != 20*time.Millisecond {
		t.Errorf("wrote %d frames, game ran %s, %v", n, g.t, err)
	}
}

func TestCaptions(t *testing.T) {
	res, _, err := play(t, &toy{}, `Wait 100ms
Caption one top
Wait 300ms
Caption two
Hide
Wait 1s
Show
Speed 2x
Wait 400ms
Caption never
Caption off
Wait 200ms
Caption end
Wait 200ms`)
	if err != nil {
		t.Fatal(err)
	}
	want := []media.Caption{{Text: "one", Top: true, From: 1, To: 4}, {Text: "two", From: 4, To: 6}, {Text: "end", From: 7, To: 8}}
	if fmt.Sprint(res.Captions) != fmt.Sprint(want) {
		t.Errorf("got  %v\nwant %v", res.Captions, want)
	}
}

func TestWaitColor(t *testing.T) {
	g := &toy{}
	if _, _, err := play(t, g, "Hide\nWaitColor 0 0 #320000 2s\nShow\nWait 100ms"); err != nil {
		t.Fatal(err)
	}
	if g.t != 600*time.Millisecond { // red reaches 0x32 at 500ms
		t.Errorf("stopped at %s", g.t)
	}
	_, _, err := play(t, &toy{}, "WaitColor 0 0 #00ff00 300ms")
	if err == nil || !strings.Contains(err.Error(), "line 5") || !strings.Contains(err.Error(), "#1e0000") {
		t.Errorf("got %v", err)
	}
}

func TestMoveEndsOnTarget(t *testing.T) {
	g := &toy{}
	if _, _, err := play(t, g, "Move 2 30 400ms\nDrag 2 30 9 9 200ms"); err != nil {
		t.Fatal(err)
	}
	if got := g.log[3]; got != "400ms at 2,30" {
		t.Errorf("move ended with %q in %v", got, g.log)
	}
	if got := g.log[len(g.log)-2:]; !strings.HasSuffix(got[0], "at 9,9") || !strings.HasSuffix(got[1], "left false") {
		t.Errorf("drag ended with %v", got)
	}
}

func TestProblems(t *testing.T) {
	if _, _, err := play(t, &toy{}, "Click 32 5"); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Errorf("click outside: %v", err)
	}
	if _, _, err := play(t, &toy{dead: true}, "Wait 1s"); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Errorf("dead game: %v", err)
	}
}

func TestCursorIsClipped(t *testing.T) {
	f := media.NewFrame(20, 20)
	drawCursor(f, 18, 18) // must not write outside the picture
	if c, _ := f.At(18, 19); c != [3]uint8{0, 0, 0} {
		t.Errorf("got %v", c)
	}
}
