package web

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// chrome picks a browser: the real one if there is one, or the stand-in from
// fakechrome, which needs "npm ci" in that folder first.
func chrome(t *testing.T) {
	t.Helper()
	if _, err := Find(); err == nil {
		return
	}
	if _, err := os.Stat("fakechrome/node_modules"); err != nil {
		t.Skip("no Chrome, and fakechrome is not installed (run npm ci in internal/web/fakechrome)")
	}
	p, err := filepath.Abs("fakechrome/fakechrome.mjs")
	if err != nil {
		t.Fatal(err)
	}
	t.Log("using the stand-in, not a real browser")
	t.Setenv("PLAYTAPE_CHROME", p)
}

type seen struct {
	Raf    []float64
	Timers []string
	Keys   []string
	Mouse  []string
	Random []float64
	Start  int64
}

func open(t *testing.T, seed uint32) *Game {
	t.Helper()
	g, err := Start(context.Background(), Options{Target: "testdata/clock.html", W: 96, H: 64, Seed: seed, Timeout: 20 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { g.Close() })
	return g
}

func read(t *testing.T, g *Game) seen {
	t.Helper()
	var r struct{ Result struct{ Value string } }
	if err := g.call(context.Background(), "Runtime.evaluate", m{"expression": "JSON.stringify(seen)", "awaitPromise": true}, &r); err != nil {
		t.Fatal(err)
	}
	var s seen
	if err := json.Unmarshal([]byte(r.Result.Value), &s); err != nil {
		t.Fatalf("%v in %q", err, r.Result.Value)
	}
	return s
}

func TestVirtualClock(t *testing.T) {
	chrome(t)
	ctx := context.Background()
	g := open(t, 7)
	if s := read(t, g); len(s.Raf) != 0 || !reflect.DeepEqual(s.Timers, []string{"promise"}) {
		t.Errorf("the game moved before the first step: %+v", s)
	}
	for range 3 {
		if err := g.Step(ctx, 50*time.Millisecond); err != nil {
			t.Fatal(err)
		}
		time.Sleep(30 * time.Millisecond) // real time passing must not matter
	}
	s := read(t, g)
	if !reflect.DeepEqual(s.Raf, []float64{50, 100, 150}) {
		t.Errorf("animation frames at %v", s.Raf)
	}
	want := []string{"promise", "early 20", "every 40", "late 70", "every 80", "every 120"}
	if !reflect.DeepEqual(s.Timers, want) {
		t.Errorf("timers ran as %v, want %v", s.Timers, want)
	}
	if s.Start != time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli() {
		t.Errorf("Date started at %d", s.Start)
	}
	f, err := g.Grab(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if c, _ := f.At(10, 10); c != [3]uint8{150, 20, 200} {
		t.Errorf("the picture is not the last frame drawn: %v", c)
	}
	if c, _ := f.At(80, 60); c != [3]uint8{0, 0, 0} {
		t.Errorf("outside the canvas: %v", c)
	}

	again, other := read(t, open(t, 7)), read(t, open(t, 8))
	if !reflect.DeepEqual(again.Random, s.Random) {
		t.Errorf("the same seed gave %v, then %v", s.Random, again.Random)
	}
	if reflect.DeepEqual(other.Random, s.Random) {
		t.Error("another seed gave the same numbers")
	}
}

func TestInput(t *testing.T) {
	chrome(t)
	g := open(t, 1)
	for _, err := range []error{
		g.Key("Left", true), g.Key("Left", false), g.Char('A', true), g.Char('A', false),
		g.Key("F2", true), g.Mouse(12, 34), g.Button("right", true), // not F5, which reloads the page in a real Chrome
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	s := read(t, g)
	want := "+ArrowLeft ArrowLeft 37|-ArrowLeft|+ShiftLeft Shift 16|+KeyA A 65|-KeyA|-ShiftLeft|+F2 F2 113"
	if got := strings.Join(s.Keys, "|"); got != want {
		t.Errorf("keys\n got %s\nwant %s", got, want)
	}
	if !reflect.DeepEqual(s.Mouse, []string{"12,34,2"}) {
		t.Errorf("mouse: %v", s.Mouse)
	}
}

func TestMissingPage(t *testing.T) {
	_, err := Start(context.Background(), Options{Target: "testdata/nope.html", W: 96, H: 64})
	if err == nil || !strings.Contains(err.Error(), "cannot open the game") {
		t.Errorf("got %v", err)
	}
}
