//go:build linux

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackychenlu/playtape/internal/tape"
)

func need(t *testing.T, programs ...string) {
	t.Helper()
	for _, p := range programs {
		if _, err := exec.LookPath(p); err != nil {
			t.Skipf("%s is not installed", p)
		}
	}
}

// play records a tape against the tiny test game and returns the output folder.
func play(t *testing.T, body string, strict bool) (string, error) {
	t.Helper()
	need(t, "Xvfb", "ffmpeg", "ffprobe")
	dir := t.TempDir()
	bin := filepath.Join(dir, "testgame")
	if out, err := exec.Command("go", "build", "-o", bin, "./internal/native/testgame").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	s, err := tape.Parse(strings.NewReader("Run ./testgame\n"+body), "t.tape")
	if err != nil {
		t.Fatal(err)
	}
	s.Dir = dir
	return dir, record(context.Background(), s, dir, strict)
}

func probe(t *testing.T, path, entry string) string {
	t.Helper()
	out, err := exec.Command("ffprobe", "-v", "error", "-count_frames", "-select_streams", "v:0",
		"-show_entries", "stream="+entry, "-of", "csv=p=0", path).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestNativeEndToEnd(t *testing.T) {
	dir, err := play(t, `
Output a.gif
Output sub/a.mp4
Output a.webm
WaitColor 5 5 #0000ff
KeyDown a
WaitColor 199 99 #ff0000 5s
KeyUp a
WaitColor 5 5 #0000ff 5s
Move 120 60
MouseDown
WaitColor 5 5 #783c00 5s
Screenshot click.png
MouseUp
Type "Hi!"
Wait 500ms
`, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"a.gif", "sub/a.mp4", "a.webm"} {
		if got := probe(t, filepath.Join(dir, f), "width,height"); got != "200,100" {
			t.Errorf("%s is %s", f, got)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "click.png")); err != nil {
		t.Error(err)
	}
}

func TestLengthIsRight(t *testing.T) {
	dir, err := play(t, "Output a.mp4\nSet FPS 20\nHide\nWait 300ms\nShow\nHold a 700ms\nWait 800ms", true)
	if err != nil {
		t.Fatal(err)
	}
	if got := probe(t, filepath.Join(dir, "a.mp4"), "nb_read_frames"); got != "30" {
		t.Errorf("1.5s at 20 fps should be 30 frames, got %s", got)
	}
}

func TestSpeedAndCaption(t *testing.T) {
	dir, err := play(t, "Output a.mp4\nSet FPS 20\nSpeed 2x\nWait 400ms\nHold a 600ms\nCaption \"Slow now\"\nSpeed 0.5x\nHold a 500ms", true)
	if err != nil {
		t.Fatal(err)
	}
	if got := probe(t, filepath.Join(dir, "a.mp4"), "nb_read_frames"); got != "30" {
		t.Errorf("1s at 2x and 0.5s at 0.5x should be 1.5s, 30 frames, got %s", got)
	}
}

func TestStillRecordingFailsWhenStrict(t *testing.T) {
	_, err := play(t, "Output a.gif\nWait 500ms", true)
	if err == nil || !strings.Contains(err.Error(), "same picture") {
		t.Errorf("got %v", err)
	}
}

func TestGameQuitsEarly(t *testing.T) {
	_, err := play(t, "Output a.gif\nPress Escape\nWait 3s", false)
	if err == nil || !strings.Contains(err.Error(), "exit status 4") || !strings.Contains(err.Error(), "bye") {
		t.Errorf("the error should say how the game ended and what it printed, got %v", err)
	}
}
