package tape

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func parse(t *testing.T, src string) *Script {
	t.Helper()
	s, err := Parse(strings.NewReader(src), "t.tape")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestParse(t *testing.T) {
	s := parse(t, `
# a comment
Run "love ./my \"game\""   # and another
Output demo.gif
Set FPS 60
Set Seed 7
Press Space
Hold right 1.5s
WaitColor 10 20 #FFcc00 2s
Click 5 6 right
Type "Hi # there"
Speed 2.5x
Caption "跳過去\n# now" top
Caption off
`)
	if s.Run != `love ./my "game"` || s.FPS != 60 || s.Seed != 7 || s.GifFPS != 25 {
		t.Errorf("settings: %+v", s)
	}
	if s.Width != 0 {
		t.Errorf("a native game should keep its own size by default, got %d", s.Width)
	}
	want := []Step{
		{Line: 7, Kind: Press, Key: "Space"},
		{Line: 8, Kind: Hold, Key: "Right", Dur: 1500 * time.Millisecond},
		{Line: 9, Kind: WaitColor, X: 10, Y: 20, Color: [3]uint8{255, 204, 0}, Dur: 2 * time.Second},
		{Line: 10, Kind: Click, X: 5, Y: 6, HasPos: true, Button: "right"},
		{Line: 11, Kind: Type, Text: "Hi # there"},
		{Line: 12, Kind: Speed, Pct: 250},
		{Line: 13, Kind: Caption, Text: "跳過去\n# now", Top: true},
		{Line: 14, Kind: Caption},
	}
	if len(s.Steps) != len(want) {
		t.Fatalf("got %d steps, want %d", len(s.Steps), len(want))
	}
	for i := range want {
		if s.Steps[i] != want[i] {
			t.Errorf("step %d: got %+v, want %+v", i, s.Steps[i], want[i])
		}
	}
}

func TestRepeatNests(t *testing.T) {
	s := parse(t, "Web a.html\nOutput a.gif\nRepeat 2\nPress a\nRepeat 3\nPress b\nEnd\nEnd\nPress c")
	var got string
	for _, st := range s.Steps {
		got += st.Key
	}
	if got != "abbbabbbc" {
		t.Errorf("got %s", got)
	}
	if s.Width != 640 || s.Height != 360 {
		t.Errorf("a web game needs a default size, got %dx%d", s.Width, s.Height)
	}
}

func TestErrorsNameTheLine(t *testing.T) {
	const ok = "Web a.html\nOutput a.gif\n"
	for src, want := range map[string]string{
		ok + "Jump 3":                `t.tape:3: unknown command "Jump"`,
		ok + "Press Banana":          `t.tape:3: unknown key "Banana"`,
		ok + "Wait 5":                "t.tape:3: \"5\" is not a duration",
		ok + "Set Size 641x360":      "even width",
		ok + "Set Loop 3":            "unknown setting",
		ok + "Set Speed 3":           "without Set",
		ok + "Speed 0":               "from 0.1x to 20x",
		ok + "Speed NaN":             "from 0.1x to 20x",
		ok + "Caption a b":           "write it like",
		ok + `Set CaptionFont "A,B"`: "one font name",
		ok + "Repeat 2\nPress a":     "t.tape:3: Repeat without an End",
		ok + "End":                   "End without a Repeat",
		ok + `Type "x`:               "not closed",
		ok + `Type "é"`:              "US-keyboard",
		ok + "Click 1 2 3 4":         "write it like",
		ok + "Repeat 99999\nPress a\nPress b\nEnd": "more than",
		"Output a.gif\nPress a":                    "nothing to open",
		"Web a.html\nPress a":                      "nothing to write",
		"Web a.html\nRun b":                        "opens one game",
		"Web a.html\nOutput a.avi":                 "must end in",
	} {
		_, err := Parse(strings.NewReader(src), "t.tape")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", src, err, want)
		}
	}
}

func TestStroke(t *testing.T) {
	for r := rune(0x20); r < 0x7f; r++ {
		key, shift := Stroke(r)
		if canon, err := Key(key); err != nil || canon != key {
			t.Errorf("%q needs key %q, which is not a key: %v", r, key, err)
		}
		if r == ' ' {
			continue
		}
		got := key
		if shift {
			got = Shifted(key)
		}
		if got != string(r) {
			t.Errorf("%q round-trips to %q", r, got)
		}
	}
}

func TestExamplesParse(t *testing.T) {
	tapes, _ := filepath.Glob("../../examples/*/*.tape")
	if len(tapes) < 4 {
		t.Fatalf("found only %d example tapes", len(tapes))
	}
	for _, p := range tapes {
		if _, err := Load(p); err != nil {
			t.Error(err)
		}
	}
}
