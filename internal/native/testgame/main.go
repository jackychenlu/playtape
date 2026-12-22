//go:build linux

// Command testgame is the smallest X11 "game": a 200x100 window that shows
// what is being pressed as a color. playtape's tests play it.
package main

import (
	"log"
	"os"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

func main() {
	x, err := xgb.NewConn()
	if err != nil {
		log.Fatal(err)
	}
	screen := xproto.Setup(x).DefaultScreen(x)
	win, _ := xproto.NewWindowId(x)
	xproto.CreateWindow(x, screen.RootDepth, win, screen.Root, 30, 40, 200, 100, 0,
		xproto.WindowClassInputOutput, screen.RootVisual, xproto.CwBackPixel|xproto.CwEventMask,
		[]uint32{0x0000ff, xproto.EventMaskKeyPress | xproto.EventMaskKeyRelease | xproto.EventMaskButtonPress | xproto.EventMaskButtonRelease})
	xproto.MapWindow(x, win)
	show := func(color uint32) {
		xproto.ChangeWindowAttributes(x, win, xproto.CwBackPixel, []uint32{color})
		xproto.ClearArea(x, false, win, 0, 0, 0, 0)
	}
	for {
		ev, err := x.WaitForEvent()
		if ev == nil && err == nil {
			return
		}
		switch e := ev.(type) {
		case xproto.KeyPressEvent:
			if e.Detail == 9 { // Escape
				log.Print("bye")
				os.Exit(4)
			}
			show(0xff0000)
		case xproto.ButtonPressEvent:
			// Red and green hold the position the click arrived at.
			show(uint32(e.EventX)<<16 | uint32(e.EventY)<<8)
		case xproto.KeyReleaseEvent, xproto.ButtonReleaseEvent:
			show(0x0000ff)
		}
	}
}
