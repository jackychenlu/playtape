package web

import (
	"context"
	"testing"
	"time"
)

// Temporary: which of these lets the first key through in a real Chrome?
func TestProbe(t *testing.T) {
	chrome(t)
	ctx := context.Background()
	for name, before := range map[string]func(*Game) error{
		"nothing": func(*Game) error { return nil },
		"sleep":   func(*Game) error { time.Sleep(2 * time.Second); return nil },
		"grab":    func(g *Game) error { _, err := g.Grab(ctx); return err },
		"front":   func(g *Game) error { return g.call(ctx, "Page.bringToFront", nil, nil) },
		"step":    func(g *Game) error { return g.Step(ctx, 10*time.Millisecond) },
		"two steps": func(g *Game) error {
			g.Step(ctx, 10*time.Millisecond)
			return g.Step(ctx, 10*time.Millisecond)
		},
	} {
		g := open(t, 1)
		t.Log(name, "err", before(g))
		var r struct{ Result struct{ Value any } }
		g.call(ctx, "Runtime.evaluate", m{"expression": "[document.visibilityState, document.hasFocus(), performance.getEntriesByType('paint').length, navigator.userAgent].join(' ')"}, &r)
		g.Key("Left", true)
		g.Key("Left", false)
		g.Mouse(12, 34)
		g.Button("left", true)
		now := read(t, g)
		time.Sleep(200 * time.Millisecond)
		later := read(t, g)
		g.Step(ctx, 10*time.Millisecond)
		stepped := read(t, g)
		t.Logf("%s: %v | now %v %v | 200ms later %v %v | after a step %v %v", name, r.Result.Value, now.Keys, now.Mouse, later.Keys, later.Mouse, stepped.Keys, stepped.Mouse)
		g.Close()
	}
	t.Fail()
}
