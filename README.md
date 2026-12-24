# playtape

Write a short script, get a GIF and a video of your game.

![Moth Patrol, an Ebitengine example, recorded by playtape](docs/demo.gif)

The clip above is [`examples/ebitengine/demo.tape`](examples/ebitengine/demo.tape):

```
Run "go run ."
Set Size 640x360
Set Seed 3
Set Cursor on

Output demo.gif
Output demo.mp4

Wait 800ms
Move 190 302 400ms
Click
```

playtape opens the game, presses the keys, moves the mouse and records the
picture. When the game changes, run the script again instead of recording by
hand. The idea comes from [vhs](https://github.com/charmbracelet/vhs), which
does this for terminals.

It plays two kinds of games:

- **Web games**, in headless Chrome or Chromium.
- **Linux games with an X11 window**, from any engine, on a hidden display.

## Status

This is a first version. What has and has not been tried:

| | |
|---|---|
| LÖVE 11.5, Godot 3.5, Ebitengine 2 | Recorded on Ubuntu 24.04, software rendering |
| Phaser 4 | Recorded in a **simulated browser** (jsdom, 2D canvas). Not yet in real Chrome |
| Captions, fast forward, slow motion | The Ebitengine and Phaser examples, the second one in the simulated browser |
| WebGL, CSS animations, `Set Clock real`, `Set Isolated on` | Written, not yet tried in a real browser |
| Godot 4, Unity, Unreal, SDL and others | Not tried |
| Windows and macOS | Native games do not work there. Web games are untested |

Sound is not recorded.

## Install

You need Go 1.27.5 or newer, `ffmpeg`, and:

- for web games, Chrome or Chromium
- for native games, `Xvfb` (Debian and Ubuntu: `apt install xvfb`)

```
git clone https://github.com/jackychenlu/playtape
cd playtape
go build -o playtape .
./playtape doctor
```

`doctor` lists what it found and what is missing.

## Use

```
playtape demo.tape                 play the script, write its outputs
playtape check demo.tape           look for mistakes without opening the game
playtape -out DIR demo.tape        write outputs somewhere else
playtape -strict demo.tape         fail if nothing moved in the recording
```

A `Run` line is a shell command, so only play tapes you trust.

## Script

One command per line. `#` starts a comment. Paths are relative to the script.

**Open and write**

| Command | |
|---|---|
| `Web game/index.html` | A page, a folder or a URL. Local files get a small local server |
| `Run "./mygame --windowed"` | A native game, started with `sh` |
| `Output demo.gif` | `.gif`, `.mp4` or `.webm`. Repeat for more files; the game is played once |

**Play**

| Command | |
|---|---|
| `Wait 1.5s` | Let the game run |
| `Press Space` | Press and release |
| `Hold Right 800ms` | Hold a key, then release it |
| `KeyDown Right` / `KeyUp Right` | For holding several keys at once |
| `Type "hello"` | US keyboard characters |
| `Move 320 180 500ms` | Move the mouse. Without a time it jumps |
| `Click` / `Click 320 180 right` | Click here, or there |
| `Drag 100 100 300 200 600ms` | Drag with the left button |
| `MouseDown left` / `MouseUp left` | Half a click |
| `Repeat 3` ... `End` | Play the lines between them again |

Keys: letters, digits, punctuation, `Space` `Enter` `Escape` `Tab` `Backspace`
`Delete` `Insert` `Home` `End` `PageUp` `PageDown` `Up` `Down` `Left` `Right`
`Shift` `Ctrl` `Alt` and `F1` to `F12`.

**Camera**

| Command | |
|---|---|
| `Caption "Dodge the moths"` | Write on the picture until the next `Caption`. Add `top` to put it at the top, and `\n` for a new line |
| `Caption off` | Take the text away |
| `Speed 4x` / `Speed 0.5x` | Fast forward or slow motion from here on, 0.1x to 20x. `Speed 1x` goes back |
| `Hide` / `Show` | Stop and resume recording. The game keeps running |
| `Screenshot title.png` | Save one picture |
| `WaitColor 630 8 #1f2b29 20s` | Wait until a pixel has this color. Good for skipping logos and loading screens |

`Speed` changes the recording, not the game: `Hold Right 2s` still holds the key
for two seconds of the game, and takes half a second in a clip at `4x`. Slow
motion of a web game has real in-between frames. A native game has to be captured
faster instead, so on a slow machine it repeats frames.

Captions are drawn by ffmpeg, which needs libass for that; `playtape doctor` says
whether yours has it. They are not on `Screenshot` pictures.

**Settings**

| Setting | Default | |
|---|---|---|
| `Set Size 640x360` | web: 640x360, native: the window's size | |
| `Set FPS 30` | 30 | 1 to 60 |
| `Set GifFPS 20` | FPS, at most 25 | |
| `Set GifWidth 480` | same as the recording | Makes smaller GIFs |
| `Set Seed 7` | 1 | See below |
| `Set Cursor on` | off | Draw a mouse arrow |
| `Set CaptionSize 32` | fits the picture | Height of a line in pixels |
| `Set CaptionFont "Noto Sans TC"` | a plain font | A font installed on this computer |
| `Set PressTime 80ms` | 80ms | How long `Press` and `Click` hold |
| `Set TypeDelay 60ms` | 60ms | Time per character |
| `Set Timeout 30s` | 30s | How long to wait for the game to appear |
| `Set Clock real` | virtual | Web only, see below |
| `Set Isolated on` | off | Web only: the headers `SharedArrayBuffer` needs |

## Will the same script give the same recording?

**Web games: that is the goal.** playtape replaces the page's clock, timers,
animation frames and `Math.random`, and moves the game one frame at a time. A
slow machine takes longer but should not drop frames. In the simulated browser,
two runs of the Phaser example gave identical files. Web Workers, audio clocks,
videos and `event.timeStamp` still run on real time. If a game breaks on the
replaced clock, use `Set Clock real`.

**Native games: close, not identical.** They run on real time, so each run
starts and lands on slightly different moments. In two runs of each native
example the same things happened on screen, but no frame matched exactly.

Your game can help. playtape sets `PLAYTAPE_SEED` to the tape's seed; use it for
your random numbers when it is there. `PLAYTAPE=1` is also set, in case you want
to skip a menu.

When capture falls behind, playtape repeats a frame to keep the speed right and
tells you how many. Expect that at large sizes without a graphics card: a
1280x720 test at 60 fps on a 4-core machine repeated 18 of 180 frames.

## Examples

All four games are written for this repository and drawn in code, with no
outside art or sound. `examples/phaser` includes a copy of
[Phaser](https://phaser.io) 4.3.0 (MIT, see `PHASER-LICENSE.md` there).

| Folder | Needs |
|---|---|
| `examples/phaser` | Chrome or Chromium |
| `examples/love` | `apt install love` |
| `examples/godot3` | `apt install godot3` |
| `examples/ebitengine` | Go and the X11 and OpenGL headers |

## Tests

```
go test ./...
```

Tests that need `ffmpeg`, `Xvfb` or a browser are skipped when it is missing.
Without a browser, `npm ci` in `internal/web/fakechrome` installs a small
stand-in for it. The stand-in has no layout, CSS or WebGL, so it does not prove
that a game records well in Chrome.

## License

[MIT](LICENSE). `examples/phaser` includes a copy of Phaser under its own MIT license, see `PHASER-LICENSE.md` there.
