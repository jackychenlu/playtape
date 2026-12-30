<div align="center">

<h1>playtape 📼</h1>

<p align="center">
  <img src="https://img.shields.io/badge/records-web%20games%20%C2%B7%20Linux%20games-b5402f?style=for-the-badge" alt="records: web games · Linux games">
  <img src="https://img.shields.io/badge/writes-GIF%20%C2%B7%20MP4%20%C2%B7%20WebM%20%C2%B7%20PNG-1f2b29?style=for-the-badge" alt="writes: GIF · MP4 · WebM · PNG">
  <img src="https://img.shields.io/badge/go-1.27.5%2B-00add8?style=for-the-badge" alt="go: 1.27.5+">
  <img src="https://img.shields.io/badge/license-MIT-30363d?style=for-the-badge" alt="license: MIT">
</p>

<h3>English | <a href="README.zh-TW.md">繁體中文</a></h3>

Write a short script, get <b>a GIF and a video</b> of your game.

<br>

![Moth Patrol, an Ebitengine example, recorded by playtape](docs/demo.gif)

</div>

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

## Features 🎯

- [x] **Web games**, in headless Chrome or Chromium
- [x] **Linux games with an X11 window**, from any engine, on a hidden display
- [x] **Keys, mouse, typing and dragging**, one command per line
- [x] **Captions, fast forward and slow motion**
- [x] **Several outputs from one run:** GIF, MP4, WebM and single pictures
- [x] **Waits for a color**, to skip logos and loading screens
- [x] **Aims for the same web recording every time**, by replacing the page's clock and random numbers
- [x] **`check` finds mistakes** in a script without opening the game

Sound is not recorded.

## A web game 📺

This is [`examples/phaser/demo.tape`](examples/phaser/demo.tape), a small Phaser 4 game, recorded in Chromium 158:

![A small Phaser game where a yellow block jumps from platform to platform and collects berries](docs/phaser.gif)

## Requirements 📦

| You need | For |
| :-- | :-- |
| Windows 10 or newer, macOS 13 or newer, or Linux | Running playtape. Native games are for Linux only |
| `ffmpeg` | Every recording. Captions need one with libass |
| Chrome or Chromium | Web games |
| `Xvfb` (Debian and Ubuntu: `apt install xvfb`) | Native games |
| Go 1.27.5 or newer | Only for building playtape yourself |

## Quick start 🚀

Download the file for your computer from the [latest release](https://github.com/jackychenlu/playtape/releases/latest):

| Computer | File |
|---|---|
| Linux, 64-bit Intel or AMD | `playtape-linux-x64.tar.gz` |
| Windows, 64-bit | `playtape-windows-x64.zip` |
| Mac with Apple silicon | `playtape-macos-arm64.tar.gz` |
| Mac with an Intel processor | `playtape-macos-x64.tar.gz` |

On Linux and macOS, in a terminal, here for Linux:

```sh
mkdir playtape && cd playtape
curl -LO https://github.com/jackychenlu/playtape/releases/latest/download/playtape-linux-x64.tar.gz
tar -xzf playtape-linux-x64.tar.gz
./playtape doctor
```

On Windows, unpack the zip, open a terminal in that folder and run `.\playtape.exe doctor`. It has no window of its own, so a double-click does nothing useful. If your system warns about the file, see [the questions](#-windows-or-macos-warns-about-the-download).

`doctor` lists what it found and what is missing:

![playtape doctor found ffmpeg, captions, a browser for web games and Xvfb for native games](docs/doctor.png)

Then record your first clip. The example is in the download, and the result is written next to the script:

```
./playtape examples/phaser/demo.tape
```

To build it yourself instead: `git clone https://github.com/jackychenlu/playtape`, then `go build -o playtape .` in that folder.

## Use 🎮

```
playtape demo.tape                 play the script, write its outputs
playtape check demo.tape           look for mistakes without opening the game
playtape -out DIR demo.tape        write outputs somewhere else
playtape -strict demo.tape         fail if nothing moved in the recording
```

A `Run` line is a shell command, so only play tapes you trust.

## How it works 🧭

```mermaid
flowchart LR
    T["demo.tape"] --> K{"Which kind<br>of game?"}
    K -->|"Web"| B["Headless Chrome<br>with playtape's own clock"]
    K -->|"Run"| X["Hidden X11 display<br>on real time"]
    B --> F["One frame,<br>next key or move,<br>next frame"]
    X --> R["Keys and mouse<br>while the screen<br>is captured"]
    F --> M["ffmpeg<br>captions, speed"]
    R --> M
    M --> O["GIF, MP4, WebM"]
```

## Script 📜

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

## Will the same script give the same recording? 🔁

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

## Status ✅

This is a first version. What has and has not been tried:

| | |
|---|---|
| LÖVE 11.5, Godot 3.5, Ebitengine 2 | Recorded on Ubuntu 24.04, software rendering |
| Phaser 4 | Recorded in headless Chromium 158 on Linux (4.7 seconds, 142 frames), and in a simulated browser (jsdom, 2D canvas) for the tests |
| Captions, fast forward, slow motion | The Ebitengine and Phaser examples, the second one in the simulated browser |
| WebGL, CSS animations, `Set Clock real`, `Set Isolated on` | Written, not yet tried in a real browser |
| Godot 4, Unity, Unreal, SDL and others | Not tried |
| Windows and macOS | Native games do not work there. The Phaser example was recorded in real Chrome on Windows Server 2025, macOS on Apple silicon and macOS 15 on Intel, on GitHub's servers |

## Examples 🧪

All four games are written for this repository and drawn in code, with no
outside art or sound. `examples/phaser` includes a copy of
[Phaser](https://phaser.io) 4.3.0 (MIT, see `PHASER-LICENSE.md` there).

| Folder | Needs |
|---|---|
| `examples/phaser` | Chrome or Chromium |
| `examples/love` | `apt install love` |
| `examples/godot3` | `apt install godot3` |
| `examples/ebitengine` | Go and the X11 and OpenGL headers |

## Questions 🤔

### ❓ Windows or macOS warns about the download

The files are not signed with a paid certificate, so the system does not know who made them. GitHub builds them from the code in this repository, and `SHA256SUMS.txt` in the release lists their checksums.

- **Windows:** choose **More info**, then **Run anyway**. With [Smart App Control](https://support.microsoft.com/windows/smart-app-control-faq-285ea03d-fa88-4d56-882e-6698afdb7003) turned on, Windows blocks unsigned programs and allows no exception for a single one.
- **macOS:** this happens with files downloaded in a browser, not with `curl` as above. Try to open it once, then choose **Open Anyway** under **System Settings > Privacy & Security**.

### ❓ The recording is black, or nothing moves

The game may still be loading. Add a `Wait`, or `WaitColor` with a pixel that is there once the game has started. `-strict` makes the run fail when nothing moved.

### ❓ The clip stutters

A native game that is too large for a computer without a graphics card makes playtape repeat frames, and it tells you how many. Use a smaller `Set Size` or a lower `Set FPS`.

### ❓ The game behaves oddly in the recording

It may not like the replaced clock. Try `Set Clock real`.

### ❓ Is it safe to run someone else's tape?

A `Run` line is a shell command, so only play tapes you trust.

## Development 🛠️

```
go test ./...
```

Tests that need `ffmpeg`, `Xvfb` or a browser are skipped when it is missing.
Without a browser, `npm ci` in `internal/web/fakechrome` installs a small
stand-in for it. The stand-in has no layout, CSS or WebGL, so it does not prove
that a game records well in Chrome.

## License 📝

[MIT](LICENSE). `examples/phaser` includes a copy of Phaser under its own MIT license, see `PHASER-LICENSE.md` there.
