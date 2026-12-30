Write a short script, get a GIF and a video of your game. This is the first release.

繁體中文說明在下面。

## Which file?

| Computer | File | Records |
|---|---|---|
| Linux, 64-bit Intel or AMD | `playtape-linux-x64.tar.gz` | Web games and Linux games |
| Windows 10 or newer, 64-bit | `playtape-windows-x64.zip` | Web games only |
| Mac with Apple silicon, macOS 13 or newer | `playtape-macos-arm64.tar.gz` | Web games only |
| Mac with an Intel processor, macOS 13 or newer | `playtape-macos-x64.tar.gz` | Web games only |

**You also need `ffmpeg`**, plus Chrome for web games or Xvfb for Linux games. Unpack the download, run `playtape doctor` in a terminal to see what is missing, then try the example: `playtape examples/phaser/demo.tape`. The [README](https://github.com/jackychenlu/playtape#quick-start-) has the steps for each system.

## Good to know

- A `Run` line in a script is a shell command, so **only play tapes you trust**.
- The files are **not signed**, so Windows or macOS may warn before the first start. [What to do then](https://github.com/jackychenlu/playtape#-windows-or-macos-warns-about-the-download)
- Each file recorded the Phaser example in real Chrome on its own system on GitHub's servers before this release was made. Other engines are listed under [Status](https://github.com/jackychenlu/playtape#status-).
- Sound is not recorded.

---

寫一小段腳本，就能得到遊戲的 GIF 和影片。這是第一個 release。

下載適合你電腦的檔案（見上表）。Linux 版可以錄網頁遊戲和 Linux 遊戲，Windows 和 Mac 版只能錄網頁遊戲。**另外要先裝 `ffmpeg`**，錄網頁遊戲還需要 Chrome，錄 Linux 遊戲需要 Xvfb。

解壓縮後在終端機執行 `playtape doctor`，它會列出缺了什麼，再用 `playtape examples/phaser/demo.tape` 錄範例。各系統的步驟在 [README](https://github.com/jackychenlu/playtape/blob/main/README.zh-TW.md#快速開始-)。

- 腳本裡的 `Run` 是 shell 指令，**只執行你信得過的 tape**。
- 檔案**沒有簽章**，Windows 或 macOS 第一次打開時可能會警告，[處理方式在這裡](https://github.com/jackychenlu/playtape/blob/main/README.zh-TW.md#-windows-或-macos-跳出警告)。
- 每個檔案都先在 GitHub 的伺服器上，用對應的系統和真的 Chrome 錄過 Phaser 範例。
- 不會錄聲音。
