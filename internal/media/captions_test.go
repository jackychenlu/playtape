package media

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
)

// decode returns frame n of a file as gray pixels.
func decode(t *testing.T, path string, n, size int) []byte {
	t.Helper()
	out, err := exec.Command("ffmpeg", "-v", "error", "-i", path, "-f", "rawvideo", "-pix_fmt", "gray", "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < (n+1)*size {
		t.Fatalf("%s has only %d frames", path, len(out)/size)
	}
	return out[n*size : (n+1)*size]
}

func bright(pix []byte) (n int) {
	for _, p := range pix {
		if p > 200 {
			n++
		}
	}
	return n
}

func TestCaptionsAreOnTheRightFrames(t *testing.T) {
	ctx := context.Background()
	if _, err := exec.LookPath("ffmpeg"); err != nil || !CanCaption(ctx) {
		t.Skip("needs an ffmpeg with libass")
	}
	const w, h = 320, 180
	for _, fps := range []int{7, 30, 60} {
		dir := t.TempDir()
		m, err := NewMaster(ctx, dir, w, h, fps)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 20; i++ {
			if err := m.Add(NewFrame(w, h)); err != nil {
				t.Fatal(err)
			}
		}
		if err := m.Close(); err != nil {
			t.Fatal(err)
		}
		caps := []Caption{{Text: "Jump!", From: 3, To: 8}, {Text: `{\pos(0,0)} C:\new 跳`, Top: true, From: 11, To: 13}}
		if err := m.SetCaptions(caps, "", 0); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(dir, "it's a [test], ok.mp4")
		if err := m.Export(ctx, out, fps, 0); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 20; i++ {
			pix := decode(t, out, i, w*h)
			top, bottom := bright(pix[:w*h/2]) > 0, bright(pix[w*h/2:]) > 0
			if top != (i >= 11 && i < 13) || bottom != (i >= 3 && i < 8) {
				t.Errorf("%d fps, frame %d: text at the top %v, at the bottom %v", fps, i, top, bottom)
			}
		}
		if err := m.Export(ctx, filepath.Join(dir, "a.gif"), fps, 160); err != nil {
			t.Error(err)
		}
	}
}
