// Package director plays a script against a game and collects the frames. It
// does not know whether the game is a web page or a native window.
package director

import (
	"context"
	"fmt"
	"math"
	"path/filepath"
	"time"

	"github.com/jackychenlu/playtape/internal/media"
	"github.com/jackychenlu/playtape/internal/tape"
)

// Player is a running game that can be pressed, clicked and looked at.
type Player interface {
	// Size is the size of the captured picture.
	Size() (w, h int)
	// Realtime is true when the game runs on the wall clock. When false, the
	// game only moves when Step is called.
	Realtime() bool
	// Step moves a non-realtime game forward.
	Step(ctx context.Context, d time.Duration) error
	Key(key string, down bool) error
	// Char types one character, with Shift if it needs it.
	Char(r rune, down bool) error
	Mouse(x, y int) error
	Button(button string, down bool) error
	// Grab returns the current picture. The frame may be reused by the next
	// call.
	Grab(ctx context.Context) (*media.Frame, error)
	// Alive returns an error once the game has closed or crashed.
	Alive() error
}

// Sink receives the visible frames.
type Sink interface{ Add(*media.Frame) error }

// Result says what was captured.
type Result struct {
	Frames   int  // frames written
	Repeated int  // written by repeating the last one, because capture was late
	Moved    bool // at least two written frames differ
	Shots    []string
	Captions []media.Caption
}

type director struct {
	ctx     context.Context
	s       *tape.Script
	p       Player
	out     Sink
	shotDir string

	t time.Duration // how far the script has got, in the game's time

	// The part of the script since the last Speed. The game never takes bigger
	// steps than one frame, because a big jump could change what happens in it.
	// Fast parts play every frame and keep some; slow parts take small steps.
	pct     int           // playing speed in percent
	base    time.Duration // when this part began
	ticks   int           // steps the game took in it, shown or hidden
	start   time.Time
	visible bool
	mx, my  int

	caption tape.Step // what is written on the picture now, Text "" for nothing
	since   int       // the frame it appeared on

	first *media.Frame
	last  *media.Frame
	res   Result
}

// Play runs every step. shotDir is the folder that Screenshot paths are
// relative to. out may be nil when the script only takes screenshots.
func Play(ctx context.Context, s *tape.Script, p Player, out Sink, shotDir string) (Result, error) {
	d := &director{ctx: ctx, s: s, p: p, out: out, shotDir: shotDir,
		pct: 100, visible: true}
	w, h := p.Size()
	d.mx, d.my = w/2, h/2
	for _, st := range s.Steps {
		if x, y := max(st.X, st.X2), max(st.Y, st.Y2); x >= w || y >= h {
			return d.res, fmt.Errorf("line %d: %d,%d is outside the %dx%d picture", st.Line, x, y, w, h)
		}
	}
	if s.Cursor {
		// The game has to agree with the arrow that is drawn.
		if err := p.Mouse(d.mx, d.my); err != nil {
			return d.res, err
		}
	}
	d.start = time.Now()
	for _, st := range s.Steps {
		if err := d.step(st); err != nil {
			return d.res, fmt.Errorf("line %d (%s): %w", st.Line, st.Kind, err)
		}
	}
	d.setCaption(tape.Step{})
	return d.res, nil
}

// due is when step n of this part ends, in the game's time.
func (d *director) due(n int) time.Duration {
	return d.base + time.Duration(n)*time.Second*time.Duration(min(d.pct, 100))/time.Duration(100*d.s.FPS)
}

// frame is how long one step of the game is now.
func (d *director) frame() time.Duration { return d.due(1) - d.base }

// kept reports whether step n of this part goes into the recording.
func (d *director) kept(n int) bool {
	return d.pct <= 100 || n*100/d.pct > (n-1)*100/d.pct
}

func (d *director) setCaption(st tape.Step) {
	if d.caption.Text != "" && d.res.Frames > d.since {
		d.res.Captions = append(d.res.Captions, media.Caption{
			Text: d.caption.Text, Top: d.caption.Top, From: d.since, To: d.res.Frames})
	}
	d.caption, d.since = st, d.res.Frames
}

func (d *director) step(st tape.Step) error {
	if err := d.p.Alive(); err != nil {
		return err
	}
	switch st.Kind {
	case tape.Wait:
		return d.wait(st.Dur)
	case tape.WaitColor:
		return d.waitColor(st)
	case tape.Press:
		return d.hold(st.Key, d.s.PressTime)
	case tape.Hold:
		return d.hold(st.Key, st.Dur)
	case tape.KeyDown, tape.KeyUp:
		return d.p.Key(st.Key, st.Kind == tape.KeyDown)
	case tape.Type:
		for _, r := range st.Text {
			if err := d.p.Char(r, true); err != nil {
				return err
			}
			if err := d.wait(d.s.TypeDelay / 2); err != nil {
				return err
			}
			if err := d.p.Char(r, false); err != nil {
				return err
			}
			if err := d.wait(d.s.TypeDelay - d.s.TypeDelay/2); err != nil {
				return err
			}
		}
		return nil
	case tape.Move:
		return d.move(st.X, st.Y, st.Dur)
	case tape.Click:
		if st.HasPos {
			if err := d.move(st.X, st.Y, 0); err != nil {
				return err
			}
		}
		if err := d.p.Button(st.Button, true); err != nil {
			return err
		}
		if err := d.wait(d.s.PressTime); err != nil {
			return err
		}
		return d.p.Button(st.Button, false)
	case tape.Drag:
		if err := d.move(st.X, st.Y, 0); err != nil {
			return err
		}
		if err := d.p.Button(st.Button, true); err != nil {
			return err
		}
		if err := d.wait(d.frame()); err != nil {
			return err
		}
		if err := d.move(st.X2, st.Y2, st.Dur); err != nil {
			return err
		}
		return d.p.Button(st.Button, false)
	case tape.MouseDown, tape.MouseUp:
		return d.p.Button(st.Button, st.Kind == tape.MouseDown)
	case tape.Screenshot:
		f, err := d.p.Grab(d.ctx)
		if err != nil {
			return err
		}
		path := st.Text
		if !filepath.IsAbs(path) {
			path = filepath.Join(d.shotDir, path)
		}
		if err := f.WritePNG(path); err != nil {
			return err
		}
		d.res.Shots = append(d.res.Shots, path)
		return nil
	case tape.Hide:
		d.visible = false
		return nil
	case tape.Show:
		d.visible = true
		return nil
	case tape.Speed:
		// Time that did not fill a step yet fills the same share of a new one.
		// Kept as it is, it could be worth several of the shorter steps at once.
		left, old := d.t-d.due(d.ticks), d.frame()
		d.base, d.ticks, d.pct = d.due(d.ticks), 0, st.Pct
		d.t = d.base + left*d.frame()/old
		return nil
	case tape.Caption:
		d.setCaption(st)
		return nil
	}
	return fmt.Errorf("playtape bug: no code for this command")
}

func (d *director) hold(key string, dur time.Duration) error {
	if err := d.p.Key(key, true); err != nil {
		return err
	}
	if err := d.wait(dur); err != nil {
		return err
	}
	return d.p.Key(key, false)
}

func (d *director) move(x, y int, dur time.Duration) error {
	x0, y0 := d.mx, d.my
	begin, end := d.t, d.t+dur
	for dur > 0 && d.t+d.frame() < end {
		if err := d.wait(d.frame()); err != nil {
			return err
		}
		k := float64(d.t-begin) / float64(dur)
		k = (1 - math.Cos(math.Pi*k)) / 2 // start and stop gently, like a hand
		if err := d.mouse(x0+int(math.Round(k*float64(x-x0))), y0+int(math.Round(k*float64(y-y0)))); err != nil {
			return err
		}
	}
	if err := d.wait(end - d.t); err != nil {
		return err
	}
	return d.mouse(x, y)
}

func (d *director) mouse(x, y int) error {
	d.mx, d.my = x, y
	return d.p.Mouse(x, y)
}

// wait lets the game run for dur, capturing on the way. Leftover time shorter
// than a frame is carried over, so many short waits add up correctly.
func (d *director) wait(dur time.Duration) error {
	d.t += dur
	for d.due(d.ticks+1) <= d.t {
		if _, err := d.tick(false); err != nil {
			return err
		}
	}
	return nil
}

func (d *director) waitColor(st tape.Step) error {
	var seen [3]uint8
	for end := d.t + st.Dur; d.t < end; {
		d.t = max(d.t, d.due(d.ticks+1))
		f, err := d.tick(true)
		if err != nil {
			return err
		}
		seen, _ = f.At(st.X, st.Y)
		if near(seen, st.Color) {
			return nil
		}
	}
	return fmt.Errorf("%d,%d did not become #%02x%02x%02x within %s; it was last #%02x%02x%02x",
		st.X, st.Y, st.Color[0], st.Color[1], st.Color[2], st.Dur, seen[0], seen[1], seen[2])
}

func near(a, b [3]uint8) bool {
	for i := range a {
		if d := int(a[i]) - int(b[i]); d > 4 || d < -4 {
			return false
		}
	}
	return true
}

// tick plays one step, and captures it if it is recorded or look is set.
func (d *director) tick(look bool) (*media.Frame, error) {
	if err := d.ctx.Err(); err != nil {
		return nil, err
	}
	step := d.frame()
	d.ticks++
	record := d.visible && d.kept(d.ticks)
	if d.p.Realtime() {
		late := time.Since(d.start.Add(d.due(d.ticks)))
		if late > step && record && d.last != nil && !look {
			// Too slow to capture this one. Repeat the last picture, so the
			// recording still plays at the right speed.
			d.res.Repeated++
			return d.last, d.add(d.last)
		}
		if late < 0 {
			select {
			case <-time.After(-late):
			case <-d.ctx.Done():
				return nil, d.ctx.Err()
			}
		}
	} else if err := d.p.Step(d.ctx, step); err != nil {
		return nil, err
	}
	if err := d.p.Alive(); err != nil {
		return nil, err
	}
	if !record && !look {
		return nil, nil
	}
	f, err := d.p.Grab(d.ctx)
	if err != nil {
		return nil, err
	}
	if !record {
		return f, nil
	}
	shown := f
	if d.first == nil {
		d.first = f.Clone()
	} else if !d.res.Moved && !d.first.SamePicture(f) {
		d.res.Moved = true
	}
	if d.s.Cursor {
		shown = f.Clone()
		drawCursor(shown, d.mx, d.my)
	}
	d.last = shown
	return f, d.add(shown)
}

func (d *director) add(f *media.Frame) error {
	d.res.Frames++
	if d.out == nil {
		return nil
	}
	return d.out.Add(f)
}

// An arrow, 12 by 19: # is black, . is white.
var arrow = []string{
	"#",
	"##",
	"#.#",
	"#..#",
	"#...#",
	"#....#",
	"#.....#",
	"#......#",
	"#.......#",
	"#........#",
	"#.........#",
	"#......#####",
	"#...#..#",
	"#..##..#",
	"#.#  #..#",
	"##   #..#",
	"#     #..#",
	"      #..#",
	"       ##",
}

func drawCursor(f *media.Frame, x, y int) {
	for dy, row := range arrow {
		for dx, c := range row {
			px, py := x+dx, y+dy
			if c == ' ' || px >= f.W || py >= f.H {
				continue
			}
			v := byte(0)
			if c == '.' {
				v = 255
			}
			p := f.Pix[(py*f.W+px)*4:]
			p[0], p[1], p[2] = v, v, v
		}
	}
}
