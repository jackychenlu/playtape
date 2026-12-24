// Package tape parses .tape scripts: the short text files that tell playtape
// which game to open, what to press, and what to write out.
package tape

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Kind names one command. The values are the words used in scripts.
type Kind string

const (
	Wait       Kind = "Wait"
	WaitColor  Kind = "WaitColor"
	Press      Kind = "Press"
	Hold       Kind = "Hold"
	KeyDown    Kind = "KeyDown"
	KeyUp      Kind = "KeyUp"
	Type       Kind = "Type"
	Move       Kind = "Move"
	Click      Kind = "Click"
	Drag       Kind = "Drag"
	MouseDown  Kind = "MouseDown"
	MouseUp    Kind = "MouseUp"
	Screenshot Kind = "Screenshot"
	Hide       Kind = "Hide"
	Show       Kind = "Show"
	Speed      Kind = "Speed"
	Caption    Kind = "Caption"
)

// Step is one action, in the order it is played.
type Step struct {
	Line   int
	Kind   Kind
	Key    string        // canonical key name, for key commands
	Text   string        // Type text, Caption text ("" clears it), or the Screenshot path
	Top    bool          // Caption goes at the top instead of the bottom
	Pct    int           // Speed: how fast the recording plays, 100 is normal
	Button string        // left, middle or right
	X, Y   int           // target, for mouse commands and WaitColor
	X2, Y2 int           // Drag end
	HasPos bool          // Click was given a position
	Dur    time.Duration // how long it takes, or the WaitColor timeout
	Color  [3]uint8      // WaitColor
}

// Script is a parsed tape.
type Script struct {
	Dir     string // paths in the script are relative to this
	Outputs []string

	Web string // page to open: a URL, an .html file or a folder
	Run string // shell command that starts a native game

	Width, Height int // 0 means "use the game's own window size" (native only)
	FPS           int
	GifFPS        int
	GifWidth      int // 0 means "same as the recording"
	Seed          uint32
	RealClock     bool
	Isolated      bool
	Cursor        bool
	PressTime     time.Duration
	TypeDelay     time.Duration
	Timeout       time.Duration // how long to wait for the game to appear
	CaptionFont   string        // "" picks a plain font
	CaptionSize   int           // 0 fits the picture

	Steps []Step
}

// HasCaptions reports whether the script writes anything on the picture.
func (s *Script) HasCaptions() bool {
	for _, st := range s.Steps {
		if st.Kind == Caption && st.Text != "" {
			return true
		}
	}
	return false
}

// Error is a problem in a script, tied to the line it is on.
type Error struct {
	File string
	Line int
	Msg  string
}

func (e *Error) Error() string { return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Msg) }

// Load reads and parses a script from disk.
func Load(path string) (*Script, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	s, err := Parse(f, path)
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	s.Dir = abs
	return s, nil
}

const maxSteps = 100_000

type block struct {
	line, count int
	start       int // index in steps where the block began
}

// Parse reads a script. name is only used in error messages.
func Parse(r io.Reader, name string) (*Script, error) {
	s := &Script{
		FPS:       30,
		Seed:      1,
		PressTime: 80 * time.Millisecond,
		TypeDelay: 60 * time.Millisecond,
		Timeout:   30 * time.Second,
	}
	var blocks []block
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		fail := func(format string, a ...any) error {
			return &Error{File: name, Line: n, Msg: fmt.Sprintf(format, a...)}
		}
		args, err := split(sc.Text())
		if err != nil {
			return nil, fail("%v", err)
		}
		if len(args) == 0 {
			continue
		}
		cmd, args := args[0], args[1:]
		switch cmd {
		case "Output":
			if len(args) != 1 {
				return nil, fail("Output needs one path, like: Output demo.gif")
			}
			switch strings.ToLower(filepath.Ext(args[0])) {
			case ".gif", ".mp4", ".webm":
			default:
				return nil, fail("Output %q: the file must end in .gif, .mp4 or .webm", args[0])
			}
			s.Outputs = append(s.Outputs, args[0])
		case "Web", "Run":
			if len(args) != 1 {
				return nil, fail("%s needs one value; put quotes around it if it has spaces", cmd)
			}
			if s.Web != "" || s.Run != "" {
				return nil, fail("a tape opens one game, and an earlier line already did")
			}
			if cmd == "Web" {
				s.Web = args[0]
			} else {
				s.Run = args[0]
			}
		case "Set":
			if len(args) != 2 {
				return nil, fail("Set needs a name and a value, like: Set FPS 30")
			}
			if err := s.set(args[0], args[1]); err != nil {
				return nil, fail("%v", err)
			}
		case "Repeat":
			if len(args) != 1 {
				return nil, fail("Repeat needs a count, like: Repeat 3")
			}
			c, err := strconv.Atoi(args[0])
			if err != nil || c < 1 {
				return nil, fail("Repeat count must be a whole number of 1 or more, not %q", args[0])
			}
			blocks = append(blocks, block{n, c, len(s.Steps)})
		case "End":
			if len(blocks) == 0 {
				return nil, fail("End without a Repeat")
			}
			b := blocks[len(blocks)-1]
			blocks = blocks[:len(blocks)-1]
			body := append([]Step(nil), s.Steps[b.start:]...)
			if len(s.Steps)+len(body)*(b.count-1) > maxSteps {
				return nil, fail("Repeat makes more than %d steps", maxSteps)
			}
			for i := 1; i < b.count; i++ {
				s.Steps = append(s.Steps, body...)
			}
		default:
			st, err := parseStep(Kind(cmd), args)
			if err != nil {
				return nil, fail("%v", err)
			}
			st.Line = n
			s.Steps = append(s.Steps, st)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	fail := func(line int, msg string) error { return &Error{File: name, Line: line, Msg: msg} }
	if len(blocks) > 0 {
		return nil, fail(blocks[len(blocks)-1].line, "Repeat without an End")
	}
	if s.Web == "" && s.Run == "" {
		return nil, fail(n, `nothing to open: add a line like  Web game/index.html  or  Run "./mygame"`)
	}
	if s.Web != "" && s.Width == 0 {
		s.Width, s.Height = 640, 360
	}
	shots := false
	for _, st := range s.Steps {
		shots = shots || st.Kind == Screenshot
	}
	if len(s.Outputs) == 0 && !shots {
		return nil, fail(n, "nothing to write: add an Output or a Screenshot line")
	}
	if s.GifFPS == 0 {
		s.GifFPS = min(s.FPS, 25)
	}
	return s, nil
}

func (s *Script) set(name, v string) error {
	num := func(lo, hi int) (int, error) {
		n, err := strconv.Atoi(v)
		if err != nil || n < lo || n > hi {
			return 0, fmt.Errorf("%s must be a whole number from %d to %d, not %q", name, lo, hi, v)
		}
		return n, nil
	}
	onOff := func() (bool, error) {
		if v != "on" && v != "off" {
			return false, fmt.Errorf("%s must be on or off, not %q", name, v)
		}
		return v == "on", nil
	}
	var err error
	switch name {
	case "Size":
		s.Width, s.Height, err = parseSize(v)
	case "FPS":
		s.FPS, err = num(1, 60)
	case "GifFPS":
		s.GifFPS, err = num(1, 50)
	case "GifWidth":
		s.GifWidth, err = num(16, 3840)
	case "Seed":
		var n uint64
		if n, err = strconv.ParseUint(v, 10, 32); err != nil {
			return fmt.Errorf("Seed must be a whole number from 0 to 4294967295, not %q", v)
		}
		s.Seed = uint32(n)
	case "Clock":
		switch v {
		case "virtual":
			s.RealClock = false
		case "real":
			s.RealClock = true
		default:
			err = fmt.Errorf("Clock must be virtual or real, not %q", v)
		}
	case "Isolated":
		s.Isolated, err = onOff()
	case "Cursor":
		s.Cursor, err = onOff()
	case "PressTime":
		s.PressTime, err = parseDur(v)
	case "TypeDelay":
		s.TypeDelay, err = parseDur(v)
	case "Timeout":
		s.Timeout, err = parseDur(v)
	case "CaptionFont":
		if v == "" || strings.ContainsAny(v, ",\\{}") {
			return fmt.Errorf("CaptionFont must be one font name, like \"Noto Sans TC\", not %q", v)
		}
		s.CaptionFont = v
	case "CaptionSize":
		s.CaptionSize, err = num(8, 400)
	case "Speed", "Caption":
		err = fmt.Errorf("%s is a command of its own; write it without Set", name)
	default:
		err = fmt.Errorf("unknown setting %q; try Size, FPS, GifFPS, GifWidth, Seed, Clock, Cursor, PressTime, TypeDelay, Timeout, Isolated, CaptionFont or CaptionSize", name)
	}
	return err
}

func parseSize(v string) (int, int, error) {
	ws, hs, ok := strings.Cut(v, "x")
	w, e1 := strconv.Atoi(ws)
	h, e2 := strconv.Atoi(hs)
	if !ok || e1 != nil || e2 != nil || w < 16 || h < 16 || w > 3840 || h > 2160 {
		return 0, 0, fmt.Errorf("Size must look like 640x360, up to 3840x2160, not %q", v)
	}
	if w%2 != 0 || h%2 != 0 {
		return 0, 0, fmt.Errorf("Size %s: MP4 needs an even width and height", v)
	}
	return w, h, nil
}

func parseDur(v string) (time.Duration, error) {
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("%q is not a duration; write it like 500ms or 1.5s", v)
	}
	if d > 10*time.Minute {
		return 0, fmt.Errorf("%s is longer than the 10 minute limit for one step", v)
	}
	return d, nil
}

func parseStep(k Kind, a []string) (Step, error) {
	st := Step{Kind: k}
	usage := func(u string) error { return fmt.Errorf("write it like: %s", u) }
	var err error
	pos := func(xs, ys string) (int, int, error) {
		x, e1 := strconv.Atoi(xs)
		y, e2 := strconv.Atoi(ys)
		if e1 != nil || e2 != nil || x < 0 || y < 0 {
			return 0, 0, fmt.Errorf("%q %q is not a position; use two whole numbers", xs, ys)
		}
		return x, y, nil
	}
	button := func(v string) (string, error) {
		if v == "left" || v == "middle" || v == "right" {
			return v, nil
		}
		return "", fmt.Errorf("unknown mouse button %q; use left, middle or right", v)
	}
	switch k {
	case Wait:
		if len(a) != 1 {
			return st, usage("Wait 1s")
		}
		st.Dur, err = parseDur(a[0])
	case WaitColor:
		if len(a) != 3 && len(a) != 4 {
			return st, usage("WaitColor 320 180 #ffcc00 10s")
		}
		if st.X, st.Y, err = pos(a[0], a[1]); err != nil {
			return st, err
		}
		if st.Color, err = parseColor(a[2]); err != nil {
			return st, err
		}
		st.Dur = 10 * time.Second
		if len(a) == 4 {
			st.Dur, err = parseDur(a[3])
		}
	case Press, KeyDown, KeyUp:
		if len(a) != 1 {
			return st, usage(string(k) + " Space")
		}
		st.Key, err = Key(a[0])
	case Hold:
		if len(a) != 2 {
			return st, usage("Hold Right 800ms")
		}
		if st.Key, err = Key(a[0]); err != nil {
			return st, err
		}
		st.Dur, err = parseDur(a[1])
	case Type:
		if len(a) != 1 {
			return st, usage(`Type "hello"`)
		}
		for _, r := range a[0] {
			if r < 0x20 || r > 0x7e {
				return st, fmt.Errorf("Type can only send plain US-keyboard characters, not %q", r)
			}
		}
		st.Text = a[0]
	case Move:
		if len(a) != 2 && len(a) != 3 {
			return st, usage("Move 320 180 500ms")
		}
		if st.X, st.Y, err = pos(a[0], a[1]); err == nil && len(a) == 3 {
			st.Dur, err = parseDur(a[2])
		}
	case Click:
		st.Button = "left"
		if len(a) > 3 {
			return st, usage("Click 320 180 right")
		}
		if len(a) >= 2 {
			if st.X, st.Y, err = pos(a[0], a[1]); err != nil {
				return st, err
			}
			st.HasPos = true
			a = a[2:]
		}
		if len(a) == 1 {
			st.Button, err = button(a[0])
		}
	case Drag:
		if len(a) != 5 {
			return st, usage("Drag 100 100 300 200 600ms")
		}
		st.Button = "left"
		if st.X, st.Y, err = pos(a[0], a[1]); err != nil {
			return st, err
		}
		if st.X2, st.Y2, err = pos(a[2], a[3]); err != nil {
			return st, err
		}
		st.Dur, err = parseDur(a[4])
	case MouseDown, MouseUp:
		st.Button = "left"
		if len(a) > 1 {
			return st, usage(string(k) + " left")
		}
		if len(a) == 1 {
			st.Button, err = button(a[0])
		}
	case Screenshot:
		if len(a) != 1 || strings.ToLower(filepath.Ext(a[0])) != ".png" {
			return st, usage("Screenshot title.png")
		}
		st.Text = a[0]
	case Hide, Show:
		if len(a) != 0 {
			return st, fmt.Errorf("%s takes no value", k)
		}
	case Speed:
		if len(a) != 1 {
			return st, usage("Speed 4x")
		}
		st.Pct, err = parseSpeed(a[0])
	case Caption:
		if len(a) == 2 && (a[1] == "top" || a[1] == "bottom") {
			st.Top = a[1] == "top"
			a = a[:1]
		}
		if len(a) != 1 {
			return st, usage(`Caption "Dodge the moths" top, or Caption off`)
		}
		if a[0] != "off" {
			st.Text = strings.TrimSpace(strings.ReplaceAll(a[0], `\n`, "\n"))
		}
	default:
		return st, fmt.Errorf("unknown command %q", k)
	}
	return st, err
}

// parseSpeed reads 4x, 4 or 0.5x as a percentage.
func parseSpeed(v string) (int, error) {
	f, err := strconv.ParseFloat(strings.TrimSuffix(v, "x"), 64)
	if err != nil || !(f >= 0.1 && f <= 20) {
		return 0, fmt.Errorf("Speed must be from 0.1x to 20x, not %q", v)
	}
	return int(math.Round(f * 100)), nil
}

func parseColor(v string) ([3]uint8, error) {
	h := strings.TrimPrefix(v, "#")
	n, err := strconv.ParseUint(h, 16, 32)
	if err != nil || len(h) != 6 {
		return [3]uint8{}, fmt.Errorf("%q is not a color; write it like #ffcc00", v)
	}
	return [3]uint8{uint8(n >> 16), uint8(n >> 8), uint8(n)}, nil
}

// split breaks a line into words. Double quotes keep spaces together and
// understand \" and \\. A # starts a comment at the start of a line, or when
// it stands alone, so colors like #ffcc00 still work.
func split(line string) ([]string, error) {
	var out []string
	i := 0
	for {
		for i < len(line) && (line[i] == ' ' || line[i] == '\t' || line[i] == '\r') {
			i++
		}
		if i >= len(line) {
			return out, nil
		}
		if line[i] == '#' && (len(out) == 0 || i+1 == len(line) || line[i+1] == ' ') {
			return out, nil
		}
		var b strings.Builder
		if line[i] == '"' {
			i++
			closed := false
			for i < len(line) {
				c := line[i]
				if c == '\\' && i+1 < len(line) && (line[i+1] == '"' || line[i+1] == '\\') {
					b.WriteByte(line[i+1])
					i += 2
					continue
				}
				i++
				if c == '"' {
					closed = true
					break
				}
				b.WriteByte(c)
			}
			if !closed {
				return nil, fmt.Errorf("a quote is not closed")
			}
		} else {
			for i < len(line) && line[i] != ' ' && line[i] != '\t' && line[i] != '\r' {
				b.WriteByte(line[i])
				i++
			}
		}
		out = append(out, b.String())
	}
}
