package media

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Caption is text on the picture from frame From up to, not including, To.
type Caption struct {
	Text     string
	Top      bool
	From, To int
}

var assFilter = regexp.MustCompile(`(?m)^\s*\S+\s+ass\s`)

// CanCaption reports whether this ffmpeg can draw text with libass.
func CanCaption(ctx context.Context) bool {
	out, err := exec.CommandContext(ctx, FFmpeg(), "-hide_banner", "-filters").Output()
	return err == nil && assFilter.Match(out)
}

const assHead = `[Script Info]
ScriptType: v4.00+
PlayResX: %d
PlayResY: %d
WrapStyle: 0
ScaledBorderAndShadow: yes

[V4+ Styles]
Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding
Style: bottom,%[3]s,%[4]d,&H00FFFFFF,&H00FFFFFF,&H00000000,&H00000000,-1,0,0,0,100,100,0,0,1,%[5]d,0,2,%[6]d,%[6]d,%[6]d,1
Style: top,%[3]s,%[4]d,&H00FFFFFF,&H00FFFFFF,&H00000000,&H00000000,-1,0,0,0,100,100,0,0,1,%[5]d,0,8,%[6]d,%[6]d,%[6]d,1

[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
`

// SetCaptions draws text on every output that is exported after it. font ""
// picks a plain font, and size 0 fits the picture.
func (m *Master) SetCaptions(caps []Caption, font string, size int) error {
	m.ass = ""
	if len(caps) == 0 {
		return nil
	}
	if font == "" {
		font = "sans-serif"
	}
	if size == 0 {
		size = max(14, min(m.h/11, m.w/16))
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, assHead, m.w, m.h, font, size, max(1, size/12), max(4, size/2))
	for _, c := range caps {
		style := "bottom"
		if c.Top {
			style = "top"
		}
		fmt.Fprintf(&b, "Dialogue: 0,%s,%s,%s,,0,0,0,,%s\n", m.stamp(c.From), m.stamp(c.To), style, assText(c.Text))
	}
	const name = "captions.ass"
	if err := os.WriteFile(filepath.Join(filepath.Dir(m.path), name), b.Bytes(), 0o600); err != nil {
		return err
	}
	m.ass = name
	return nil
}

// stamp is the start of a frame. The format only has hundredths of a second;
// rounding down keeps it after the frame before, at up to 60 frames a second.
func (m *Master) stamp(frame int) string {
	cs := frame * 100 / m.fps
	return fmt.Sprintf("%d:%02d:%02d.%02d", cs/360000, cs/6000%60, cs/100%60, cs%100)
}

// assText keeps text from being read as formatting codes.
func assText(s string) string {
	return strings.NewReplacer(
		"\\", "\\\u2060", // a joiner nobody sees, so \N stays two characters
		"{", "\\{", "}", "\\}",
		"\r", "", "\n", "\\N",
	).Replace(s)
}
