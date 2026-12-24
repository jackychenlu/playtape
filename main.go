// Command playtape plays a short script against a game and records the result.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/jackychenlu/playtape/internal/director"
	"github.com/jackychenlu/playtape/internal/media"
	"github.com/jackychenlu/playtape/internal/native"
	"github.com/jackychenlu/playtape/internal/tape"
	"github.com/jackychenlu/playtape/internal/web"
)

var version = "0.1.0-dev"

const usage = `playtape plays a short script against your game and records it.

  playtape demo.tape          play the script and write its outputs
  playtape check demo.tape    look for mistakes without opening the game
  playtape doctor             show which programs playtape can find
  playtape version

Options, before the script name:
  -out DIR     write outputs here instead of next to the script
  -strict      fail if nothing moved in the recording
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "playtape:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("playtape", flag.ContinueOnError)
	fs.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	outDir := fs.String("out", "", "")
	strict := fs.Bool("strict", false, "")
	if err := fs.Parse(args); err != nil {
		return err
	}
	switch fs.Arg(0) {
	case "":
		fmt.Print(usage)
		return nil
	case "version":
		fmt.Println("playtape", version)
		return nil
	case "doctor":
		return doctor()
	case "check":
		if fs.NArg() < 2 {
			return errors.New("check needs a script, like: playtape check demo.tape")
		}
		for _, p := range fs.Args()[1:] {
			s, err := tape.Load(p)
			if err != nil {
				return err
			}
			fmt.Printf("%s is fine: %d steps\n", p, len(s.Steps))
		}
		return nil
	}
	if fs.NArg() != 1 {
		return errors.New("give one script at a time; run playtape -h for help")
	}
	s, err := tape.Load(fs.Arg(0))
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return record(ctx, s, *outDir, *strict)
}

type game interface {
	director.Player
	Close() error
}

func record(ctx context.Context, s *tape.Script, outDir string, strict bool) error {
	if outDir == "" {
		outDir = s.Dir
	}
	if len(s.Outputs) > 0 {
		if _, err := exec.LookPath(media.FFmpeg()); err != nil {
			return errors.New("playtape needs ffmpeg to write GIF and video files; install it, or set PLAYTAPE_FFMPEG to its path")
		}
		if s.HasCaptions() && !media.CanCaption(ctx) {
			return errors.New("this ffmpeg cannot draw captions: it was built without libass; use another ffmpeg, or take the Caption lines out")
		}
	}
	tmp, err := os.MkdirTemp("", "playtape-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	began := time.Now()
	var g game
	if s.Web != "" {
		fmt.Println("Opening", s.Web)
		g, err = web.Start(ctx, web.Options{Target: s.Web, Dir: s.Dir, W: s.Width, H: s.Height,
			Seed: s.Seed, RealClock: s.RealClock, Isolated: s.Isolated, Timeout: s.Timeout})
	} else {
		fmt.Println("Starting", s.Run)
		g, err = native.Start(ctx, native.Options{Command: s.Run, Dir: s.Dir, W: s.Width, H: s.Height,
			Seed: s.Seed, Timeout: s.Timeout})
	}
	if err != nil {
		return err
	}
	defer g.Close()

	w, h := g.Size()
	var master *media.Master
	var sink director.Sink
	if len(s.Outputs) > 0 {
		if master, err = media.NewMaster(ctx, tmp, w, h, s.FPS); err != nil {
			return err
		}
		sink = master
	}
	fmt.Printf("Playing %d steps at %dx%d, %d fps\n", len(s.Steps), w, h, s.FPS)
	res, playErr := director.Play(ctx, s, g, sink, outDir)
	if wg, ok := g.(*web.Game); ok {
		for _, e := range wg.Warnings() {
			fmt.Fprintln(os.Stderr, "warning: the page threw:", e)
		}
	}
	g.Close()
	if master != nil {
		if err := master.Close(); err != nil && playErr == nil {
			playErr = err
		}
	}
	if playErr != nil {
		return playErr
	}
	for _, p := range res.Shots {
		report(p)
	}
	if master != nil {
		if res.Frames == 0 {
			return errors.New("nothing was recorded: the script has no visible time; add a Wait, or a Show after Hide")
		}
		if err := master.SetCaptions(res.Captions, s.CaptionFont, s.CaptionSize); err != nil {
			return err
		}
		for _, o := range s.Outputs {
			path := o
			if !filepath.IsAbs(path) {
				path = filepath.Join(outDir, path)
			}
			if err := master.Export(ctx, path, s.GifFPS, s.GifWidth); err != nil {
				return err
			}
			report(path)
		}
		length := time.Duration(res.Frames) * time.Second / time.Duration(s.FPS)
		fmt.Printf("Recorded %s (%d frames) in %s\n", length.Round(10*time.Millisecond), res.Frames, time.Since(began).Round(100*time.Millisecond))
		if res.Repeated > 0 {
			fmt.Fprintf(os.Stderr, "warning: this machine was too slow for %d of %d frames, so they repeat the one before; try a lower FPS or Size\n", res.Repeated, res.Frames)
		}
		if !res.Moved && res.Frames > 1 {
			const still = "every frame of the recording is the same picture; the game may be black, paused or still loading"
			if strict {
				return errors.New(still)
			}
			fmt.Fprintln(os.Stderr, "warning:", still)
		}
	}
	return nil
}

func report(path string) {
	size := ""
	if i, err := os.Stat(path); err == nil {
		size = fmt.Sprintf(" (%.1f MB)", float64(i.Size())/1e6)
		if i.Size() < 1e6 {
			size = fmt.Sprintf(" (%d KB)", (i.Size()+999)/1000)
		}
	}
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, path); err == nil && len(rel) < len(path) {
			path = rel
		}
	}
	fmt.Println("Wrote", path+size)
}

func doctor() error {
	line := func(what, found string, err error) {
		if err != nil {
			fmt.Printf("missing  %-14s %v\n", what, err)
			return
		}
		fmt.Printf("ok       %-14s %s\n", what, found)
	}
	ff, err := exec.LookPath(media.FFmpeg())
	line("ffmpeg", ff, err)
	if err == nil && !media.CanCaption(context.Background()) {
		err = errors.New("this ffmpeg was built without libass")
	}
	line("captions", "ffmpeg with libass", err)
	chrome, err := web.Find()
	line("web games", chrome, err)
	line("native games", "Xvfb", native.Check())
	return nil
}
