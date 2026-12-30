<div align="center">

<h1>playtape 📼</h1>

<p align="center">
  <img src="https://img.shields.io/badge/%E9%8C%84%E8%A3%BD-%E7%B6%B2%E9%A0%81%E9%81%8A%E6%88%B2%20%C2%B7%20Linux%20%E9%81%8A%E6%88%B2-b5402f?style=for-the-badge" alt="錄製: 網頁遊戲 · Linux 遊戲">
  <img src="https://img.shields.io/badge/%E8%BC%B8%E5%87%BA-GIF%20%C2%B7%20MP4%20%C2%B7%20WebM%20%C2%B7%20PNG-1f2b29?style=for-the-badge" alt="輸出: GIF · MP4 · WebM · PNG">
  <img src="https://img.shields.io/badge/go-1.27.5%2B-00add8?style=for-the-badge" alt="go: 1.27.5+">
  <img src="https://img.shields.io/badge/%E6%8E%88%E6%AC%8A-MIT-30363d?style=for-the-badge" alt="授權: MIT">
</p>

<h3><a href="README.md">English</a> | 繁體中文</h3>

寫一小段腳本，就能得到遊戲的 <b>GIF 和影片</b>。

<br>

![Moth Patrol，一個用 Ebitengine 做的範例，由 playtape 錄製](docs/demo.gif)

</div>

上面這段是 [`examples/ebitengine/demo.tape`](examples/ebitengine/demo.tape) 錄出來的：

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

playtape 會打開遊戲、按鍵、移動滑鼠，並錄下畫面。遊戲改了之後，再執行一次腳本就好，不用重新手動錄。點子來自替終端機做這件事的 [vhs](https://github.com/charmbracelet/vhs)。

## 功能特色 🎯

- [x] **網頁遊戲**，在沒有視窗的 Chrome 或 Chromium 裡執行
- [x] **有 X11 視窗的 Linux 遊戲**，任何引擎都行，在看不見的螢幕上執行
- [x] **按鍵、滑鼠、打字和拖曳**，一行一個指令
- [x] **字幕、快轉和慢動作**
- [x] **一次執行，多種輸出：** GIF、MP4、WebM 和單張圖片
- [x] **等某個顏色出現**，跳過標誌和載入畫面
- [x] **盡量讓網頁遊戲每次錄出來都一樣**，做法是換掉頁面的時鐘和亂數
- [x] **`check` 會找出腳本的錯誤**，不用打開遊戲

不會錄聲音。

## 網頁遊戲 📺

這是 [`examples/phaser/demo.tape`](examples/phaser/demo.tape)，一個小小的 Phaser 4 遊戲，在 Chromium 158 裡錄的：

![小小的 Phaser 遊戲：黃色方塊在平台之間跳躍，收集莓果](docs/phaser.gif)

## 環境需求 📦

| 需要 | 用途 |
| :-- | :-- |
| Windows 10 以上、macOS 13 以上，或 Linux | 執行 playtape。原生遊戲只能在 Linux 上錄 |
| `ffmpeg` | 每次錄製都要用。字幕需要有 libass 的版本 |
| Chrome 或 Chromium | 網頁遊戲 |
| `Xvfb`（Debian 和 Ubuntu：`apt install xvfb`） | 原生遊戲 |
| Go 1.27.5 以上 | 只有自己編譯時需要 |

## 快速開始 🚀

到[最新的 release](https://github.com/jackychenlu/playtape/releases/latest) 下載適合你電腦的檔案：

| 電腦 | 檔案 |
|---|---|
| Linux，64 位元 Intel 或 AMD | `playtape-linux-x64.tar.gz` |
| Windows 64 位元 | `playtape-windows-x64.zip` |
| Apple 晶片的 Mac | `playtape-macos-arm64.tar.gz` |
| Intel 處理器的 Mac | `playtape-macos-x64.tar.gz` |

在 Linux 和 macOS 上用終端機執行，這裡以 Linux 為例：

```sh
mkdir playtape && cd playtape
curl -LO https://github.com/jackychenlu/playtape/releases/latest/download/playtape-linux-x64.tar.gz
tar -xzf playtape-linux-x64.tar.gz
./playtape doctor
```

在 Windows 上，解壓縮後在那個資料夾打開終端機，執行 `.\playtape.exe doctor`。它沒有自己的視窗，直接點兩下不會有作用。如果系統跳出警告，請看[常見問題](#-windows-或-macos-跳出警告)。

`doctor` 會列出找到了什麼、缺了什麼：

![playtape doctor 找到 ffmpeg、字幕功能、網頁遊戲用的瀏覽器，和原生遊戲用的 Xvfb](docs/doctor.png)

接著錄你的第一段影片。範例就在下載檔裡，結果會寫在腳本旁邊：

```
./playtape examples/phaser/demo.tape
```

想自己編譯的話，先 `git clone https://github.com/jackychenlu/playtape`，再到那個資料夾執行 `go build -o playtape .`。

## 使用 🎮

```
playtape demo.tape                 執行腳本，寫出結果
playtape check demo.tape           不打開遊戲，只找錯誤
playtape -out 資料夾 demo.tape     把結果寫到別的地方
playtape -strict demo.tape         錄到的畫面都沒有動就算失敗
```

`Run` 那一行是 shell 指令，所以只執行你信得過的 tape。

## 運作方式 🧭

```mermaid
flowchart LR
    T["demo.tape"] --> K{"哪一種<br>遊戲？"}
    K -->|"Web"| B["沒有視窗的 Chrome<br>用 playtape 自己的時鐘"]
    K -->|"Run"| X["看不見的 X11 螢幕<br>照真實時間"]
    B --> F["畫一格，<br>按下一個鍵或移動，<br>再畫一格"]
    X --> R["按鍵和滑鼠<br>同時擷取畫面"]
    F --> M["ffmpeg<br>字幕、速度"]
    R --> M
    M --> O["GIF、MP4、WebM"]
```

## 腳本 📜

一行一個指令。`#` 開頭是註解。路徑以腳本的位置為準。

**開啟和輸出**

| 指令 | |
|---|---|
| `Web game/index.html` | 一個頁面、資料夾或網址。本機檔案會用一個小的本機伺服器打開 |
| `Run "./mygame --windowed"` | 原生遊戲，用 `sh` 啟動 |
| `Output demo.gif` | `.gif`、`.mp4` 或 `.webm`。可以重複寫好幾個檔案，遊戲只會玩一次 |

**操作**

| 指令 | |
|---|---|
| `Wait 1.5s` | 讓遊戲繼續跑 |
| `Press Space` | 按下再放開 |
| `Hold Right 800ms` | 按住一個鍵，再放開 |
| `KeyDown Right` / `KeyUp Right` | 同時按住好幾個鍵時用 |
| `Type "hello"` | 美式鍵盤打得出來的字元 |
| `Move 320 180 500ms` | 移動滑鼠。沒寫時間就直接跳過去 |
| `Click` / `Click 320 180 right` | 在目前位置點，或在指定位置點 |
| `Drag 100 100 300 200 600ms` | 用左鍵拖曳 |
| `MouseDown left` / `MouseUp left` | 只按下，或只放開 |
| `Repeat 3` ... `End` | 把中間的幾行再執行幾次 |

按鍵：字母、數字、標點符號、`Space` `Enter` `Escape` `Tab` `Backspace`
`Delete` `Insert` `Home` `End` `PageUp` `PageDown` `Up` `Down` `Left` `Right`
`Shift` `Ctrl` `Alt`，以及 `F1` 到 `F12`。

**鏡頭**

| 指令 | |
|---|---|
| `Caption "Dodge the moths"` | 在畫面上寫字，直到下一個 `Caption`。加 `top` 會放在上方，`\n` 是換行 |
| `Caption off` | 把字拿掉 |
| `Speed 4x` / `Speed 0.5x` | 從這裡開始快轉或慢動作，0.1x 到 20x。`Speed 1x` 恢復正常 |
| `Hide` / `Show` | 暫停和繼續錄製，遊戲不會停 |
| `Screenshot title.png` | 存一張圖片 |
| `WaitColor 630 8 #1f2b29 20s` | 等某個像素變成這個顏色，適合用來跳過標誌和載入畫面 |

`Speed` 改的是錄出來的影片，不是遊戲：`Hold Right 2s` 一樣是在遊戲裡按住兩秒，在 `4x` 的片段裡只占半秒。網頁遊戲的慢動作有真正的中間畫面。原生遊戲則要擷取得更快，所以在慢的電腦上會重複畫面。

字幕由 ffmpeg 畫上去，需要 libass；`playtape doctor` 會告訴你有沒有。`Screenshot` 的圖片上不會有字幕。

**設定**

| 設定 | 預設 | |
|---|---|---|
| `Set Size 640x360` | 網頁：640x360，原生：視窗的大小 | |
| `Set FPS 30` | 30 | 1 到 60 |
| `Set GifFPS 20` | 和 FPS 一樣，最多 25 | |
| `Set GifWidth 480` | 和錄製的一樣 | 讓 GIF 變小 |
| `Set Seed 7` | 1 | 見下文 |
| `Set Cursor on` | off | 畫出滑鼠游標 |
| `Set CaptionSize 32` | 配合畫面 | 一行字的高度，單位是像素 |
| `Set CaptionFont "Noto Sans TC"` | 一般字型 | 這台電腦上裝好的字型 |
| `Set PressTime 80ms` | 80ms | `Press` 和 `Click` 按住多久 |
| `Set TypeDelay 60ms` | 60ms | 每個字元花多久 |
| `Set Timeout 30s` | 30s | 最多等多久讓遊戲出現 |
| `Set Clock real` | virtual | 只用於網頁，見下文 |
| `Set Isolated on` | off | 只用於網頁：`SharedArrayBuffer` 需要的標頭 |

## 同一份腳本，錄出來會一樣嗎？ 🔁

**網頁遊戲：這正是目標。** playtape 會換掉頁面的時鐘、計時器、動畫影格和 `Math.random`，讓遊戲一次只前進一格。慢的電腦會花比較久，但不應該掉格。在模擬的瀏覽器裡，Phaser 範例執行兩次，得到的檔案完全相同。Web Worker、音訊時鐘、影片和 `event.timeStamp` 仍然照真實時間走。如果遊戲因為時鐘被換掉而出問題，請用 `Set Clock real`。

**原生遊戲：很接近，但不會完全相同。** 它們照真實時間執行，所以每次開始和結束的時刻都會差一點。每個原生範例都執行過兩次，畫面上發生的事一樣，但沒有任何一格完全相同。

你的遊戲可以幫忙。playtape 會把 `PLAYTAPE_SEED` 設成 tape 的種子，有這個變數時，請用它產生亂數。它也會設定 `PLAYTAPE=1`，你可以拿來跳過選單。

擷取跟不上時，playtape 會重複前一格來維持正確的速度，並告訴你重複了幾格。沒有顯示卡、畫面又大的時候就會這樣：在 4 核心的電腦上以 60 fps 測試 1280x720，180 格裡重複了 18 格。

## 目前狀態 ✅

這是第一個版本。試過和沒試過的如下：

| | |
|---|---|
| LÖVE 11.5、Godot 3.5、Ebitengine 2 | 在 Ubuntu 24.04 上用軟體繪圖錄過 |
| Phaser 4 | 在 Linux 上用沒有視窗的 Chromium 158 錄過（4.7 秒、142 格），測試則用模擬的瀏覽器（jsdom、2D canvas） |
| 字幕、快轉、慢動作 | Ebitengine 和 Phaser 的範例，後者用模擬的瀏覽器 |
| WebGL、CSS 動畫、`Set Clock real`、`Set Isolated on` | 寫好了，還沒在真的瀏覽器裡試過 |
| Godot 4、Unity、Unreal、SDL 和其他 | 沒試過 |
| Windows 和 macOS | 不能錄原生遊戲。Phaser 範例已經在 GitHub 的 Windows Server 2025、Apple 晶片的 macOS 和 Intel 的 macOS 15 上，用真的 Chrome 錄過 |

## 範例 🧪

四個遊戲都是為這個 repo 寫的，圖形由程式畫出，沒有用外部的美術或聲音。`examples/phaser` 附了一份 [Phaser](https://phaser.io) 4.3.0（MIT，見裡面的 `PHASER-LICENSE.md`）。

| 資料夾 | 需要 |
|---|---|
| `examples/phaser` | Chrome 或 Chromium |
| `examples/love` | `apt install love` |
| `examples/godot3` | `apt install godot3` |
| `examples/ebitengine` | Go，以及 X11 和 OpenGL 的標頭檔 |

## 常見問題 🤔

### ❓ Windows 或 macOS 跳出警告

這些檔案沒有用付費憑證簽章，所以系統不知道是誰做的。檔案由 GitHub 直接用這個 repo 的程式碼編譯，release 裡的 `SHA256SUMS.txt` 列出每個檔案的檢查碼。

- **Windows：** 按 **其他資訊**，再按 **仍要執行**。如果開著[智慧型應用程式控制](https://support.microsoft.com/windows/smart-app-control-faq-285ea03d-fa88-4d56-882e-6698afdb7003)，Windows 會擋下沒有簽章的程式，也不能只放行其中一個。
- **macOS：** 用瀏覽器下載的檔案才會這樣，照上面用 `curl` 下載就不會。先試著打開一次，再到 **系統設定 > 隱私權與安全性** 按 **強制打開**。

### ❓ 錄出來是黑的，或什麼都沒動

遊戲可能還在載入。加一個 `Wait`，或用 `WaitColor` 指定遊戲開始後才會出現的像素。加上 `-strict`，畫面都沒動時就會算失敗。

### ❓ 影片一頓一頓的

原生遊戲的畫面太大，電腦又沒有顯示卡時，playtape 會重複畫面，並告訴你重複了幾格。請把 `Set Size` 調小，或把 `Set FPS` 調低。

### ❓ 遊戲在錄製時怪怪的

它可能不適應被換掉的時鐘，試試 `Set Clock real`。

### ❓ 執行別人的 tape 安全嗎？

`Run` 那一行是 shell 指令，所以只執行你信得過的 tape。

## 開發 🛠️

```
go test ./...
```

需要 `ffmpeg`、`Xvfb` 或瀏覽器的測試，沒有裝時會略過。沒有瀏覽器時，在 `internal/web/fakechrome` 執行 `npm ci` 會裝一個小型替代品。它沒有版面配置、CSS 或 WebGL，所以不能證明遊戲在 Chrome 裡錄得好。

## 授權 📝

[MIT](LICENSE)。`examples/phaser` 附的 Phaser 採它自己的 MIT 授權，見裡面的 `PHASER-LICENSE.md`。
