//go:build !linux

// Package native runs native games. Only Linux is supported so far.
package native

import (
	"context"
	"errors"
	"time"

	"github.com/jackychenlu/playtape/internal/media"
)

var errOS = errors.New("Run only works on Linux so far; web games work on this system")

type Options struct {
	Command string
	Dir     string
	W, H    int
	Seed    uint32
	Timeout time.Duration
}

type Game struct{}

func Start(context.Context, Options) (*Game, error)      { return nil, errOS }
func (*Game) Size() (int, int)                           { return 0, 0 }
func (*Game) Realtime() bool                             { return true }
func (*Game) Step(context.Context, time.Duration) error  { return errOS }
func (*Game) Key(string, bool) error                     { return errOS }
func (*Game) Char(rune, bool) error                      { return errOS }
func (*Game) Mouse(int, int) error                       { return errOS }
func (*Game) Button(string, bool) error                  { return errOS }
func (*Game) Grab(context.Context) (*media.Frame, error) { return nil, errOS }
func (*Game) Alive() error                               { return errOS }
func (*Game) Close() error                               { return nil }
func Check() error                                       { return errOS }
