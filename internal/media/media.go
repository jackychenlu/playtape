// Package media holds captured frames and turns them into GIF, MP4 and WebM
// files with ffmpeg.
package media

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Frame is one picture, 4 bytes a pixel in B, G, R, unused order: the order
// X11 hands out, so native capture copies nothing extra.
type Frame struct {
	W, H int
	Pix  []byte
}

// NewFrame allocates a black frame.
func NewFrame(w, h int) *Frame { return &Frame{W: w, H: h, Pix: make([]byte, w*h*4)} }

// At returns the color of one pixel. ok is false outside the frame.
func (f *Frame) At(x, y int) (rgb [3]uint8, ok bool) {
	if x < 0 || y < 0 || x >= f.W || y >= f.H {
		return rgb, false
	}
	p := f.Pix[(y*f.W+x)*4:]
	return [3]uint8{p[2], p[1], p[0]}, true
}

// SamePicture reports whether two frames show the same colors. It ignores the
// unused fourth byte.
func (f *Frame) SamePicture(o *Frame) bool {
	if f.W != o.W || f.H != o.H {
		return false
	}
	if bytes.Equal(f.Pix, o.Pix) {
		return true
	}
	for i := 0; i+3 < len(f.Pix); i += 4 {
		if f.Pix[i] != o.Pix[i] || f.Pix[i+1] != o.Pix[i+1] || f.Pix[i+2] != o.Pix[i+2] {
			return false
		}
	}
	return true
}

// Clone copies a frame.
func (f *Frame) Clone() *Frame {
	return &Frame{W: f.W, H: f.H, Pix: append([]byte(nil), f.Pix...)}
}

// FromImage converts a decoded picture. The result is always w by h; anything
// the picture does not cover stays black.
func FromImage(img image.Image, w, h int) *Frame {
	f := NewFrame(w, h)
	b := img.Bounds()
	for y := 0; y < h && y < b.Dy(); y++ {
		for x := 0; x < w && x < b.Dx(); x++ {
			i := (y*w + x) * 4
			switch m := img.(type) {
			case *image.NRGBA:
				p := m.Pix[y*m.Stride+x*4:]
				f.Pix[i], f.Pix[i+1], f.Pix[i+2] = p[2], p[1], p[0]
			case *image.RGBA:
				p := m.Pix[y*m.Stride+x*4:]
				f.Pix[i], f.Pix[i+1], f.Pix[i+2] = p[2], p[1], p[0]
			default:
				r, g, bl, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
				f.Pix[i], f.Pix[i+1], f.Pix[i+2] = uint8(bl>>8), uint8(g>>8), uint8(r>>8)
			}
		}
	}
	return f
}

// WritePNG saves a frame as a screenshot.
func (f *Frame) WritePNG(path string) error {
	img := image.NewNRGBA(image.Rect(0, 0, f.W, f.H))
	for i := 0; i+3 < len(f.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = f.Pix[i+2], f.Pix[i+1], f.Pix[i], 255
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(out, img); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// FFmpeg is the ffmpeg program to use.
func FFmpeg() string {
	if p := os.Getenv("PLAYTAPE_FFMPEG"); p != "" {
		return p
	}
	return "ffmpeg"
}

// Master collects frames into one lossless file, which every output is then
// made from. That way a tape with three outputs plays the game once.
type Master struct {
	path   string
	fps    int
	cmd    *exec.Cmd
	in     io.WriteCloser
	stderr *bytes.Buffer
	w, h   int
	Frames int
	ass    string // caption file next to path, "" without captions
}

// NewMaster starts a recording inside dir.
func NewMaster(ctx context.Context, dir string, w, h, fps int) (*Master, error) {
	m := &Master{path: filepath.Join(dir, "master.mkv"), fps: fps, w: w, h: h, stderr: &bytes.Buffer{}}
	m.cmd = exec.CommandContext(ctx, FFmpeg(), "-hide_banner", "-loglevel", "error", "-y",
		"-f", "rawvideo", "-pix_fmt", "bgr0", "-s", fmt.Sprintf("%dx%d", w, h), "-r", strconv.Itoa(fps), "-i", "-",
		"-c:v", "libx264rgb", "-qp", "0", "-preset", "ultrafast", m.path)
	m.cmd.Stderr = m.stderr
	var err error
	if m.in, err = m.cmd.StdinPipe(); err != nil {
		return nil, err
	}
	if err := m.cmd.Start(); err != nil {
		return nil, fmt.Errorf("could not start ffmpeg: %w", err)
	}
	return m, nil
}

// Add appends one frame.
func (m *Master) Add(f *Frame) error {
	if f.W != m.w || f.H != m.h {
		return fmt.Errorf("frame is %dx%d, but the recording is %dx%d", f.W, f.H, m.w, m.h)
	}
	if _, err := m.in.Write(f.Pix); err != nil {
		m.cmd.Wait()
		return ffErr("recording", err, m.stderr)
	}
	m.Frames++
	return nil
}

// Close finishes the lossless file.
func (m *Master) Close() error {
	m.in.Close()
	if err := m.cmd.Wait(); err != nil {
		return ffErr("recording", err, m.stderr)
	}
	return nil
}

// filter puts the captions, if any, in front of a filter chain.
func (m *Master) filter(chain string) string {
	if m.ass == "" {
		return chain
	}
	return "ass=" + m.ass + "," + chain
}

// Export writes one output file. The format comes from its extension.
func (m *Master) Export(ctx context.Context, path string, gifFPS, gifWidth int) error {
	// ffmpeg runs in the recording's folder, so that the caption file has a
	// name without characters that mean something to a filter.
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// A window can have an odd size, which yuv420p cannot store.
	const yuv = "crop=trunc(iw/2)*2:trunc(ih/2)*2,scale=out_color_matrix=bt709:out_range=tv,format=yuv420p"
	tags := []string{"-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-color_range", "tv"}
	var args []string
	switch strings.ToLower(filepath.Ext(path)) {
	case ".gif":
		scale := ""
		if gifWidth > 0 && gifWidth != m.w {
			scale = fmt.Sprintf(",scale=%d:-1:flags=lanczos", gifWidth)
		}
		args = []string{"-vf", m.filter(fmt.Sprintf("fps=%d%s,split[a][b];[a]palettegen=stats_mode=diff[p];[b][p]paletteuse=dither=bayer:bayer_scale=4:diff_mode=rectangle", gifFPS, scale)), "-loop", "0"}
	case ".mp4":
		args = append([]string{"-vf", m.filter(yuv), "-c:v", "libx264", "-crf", "18", "-preset", "medium", "-movflags", "+faststart"}, tags...)
	case ".webm":
		args = append([]string{"-vf", m.filter(yuv), "-c:v", "libvpx-vp9", "-crf", "30", "-b:v", "0", "-row-mt", "1", "-cpu-used", "2"}, tags...)
	default:
		return fmt.Errorf("cannot write %s: use .gif, .mp4 or .webm", path)
	}
	all := append([]string{"-hide_banner", "-loglevel", "error", "-y", "-i", m.path, "-an", "-map_metadata", "-1", "-fflags", "+bitexact", "-flags:v", "+bitexact"}, args...)
	cmd := exec.CommandContext(ctx, FFmpeg(), append(all, path)...)
	cmd.Dir = filepath.Dir(m.path)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return ffErr("writing "+filepath.Base(path), err, &stderr)
	}
	return nil
}

func ffErr(what string, err error, stderr *bytes.Buffer) error {
	msg := strings.TrimSpace(stderr.String())
	if msg == "" {
		return fmt.Errorf("ffmpeg failed while %s: %w", what, err)
	}
	return fmt.Errorf("ffmpeg failed while %s: %w\n%s", what, err, msg)
}
