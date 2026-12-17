# AP Lite

适用于 macOS 和 Windows 的本地音频播放器。深灰与柔橙色界面只显示播放控制、同步歌词和字幕和播放列表。首次启动使用中文和深色主题。

[下载播放器](https://hughozean.github.io/AP-Lite/) · [GitHub Releases](https://github.com/HughOzean/AP-Lite/releases)

## 运行

- **macOS 13 及以上**：解压 `dist/AP-Lite-macOS-universal.zip`，将 `AP Lite.app` 放入「应用程序」后打开。通用包包含 Apple 芯片和 Intel 两种架构，仅作本地 ad-hoc 签名。
- **Windows x64 安装版**：双击下载的 `.exe` 文件，按提示安装，然后从「开始」菜单打开 AP Lite。[下载 Windows 安装包](https://github.com/HughOzean/AP-Lite/releases/latest/download/AP-Lite-Windows-x64-Setup.exe)
- **Windows x64 便携版**：将 ZIP 完整解压到固定文件夹，运行其中的 `APLite.exe`。[下载便携版 ZIP](https://github.com/HughOzean/AP-Lite/releases/latest/download/AP-Lite-Windows-x64.zip)
- Windows 版使用 Microsoft Edge WebView2 Runtime。若系统提示缺少此组件，可从 [Microsoft 获取 WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)。
- 所有分发包均内置解码器。界面使用系统 WebView，播放时启动本地 FFmpeg 并以流式 PCM 输出到音频设备。

## 播放与歌词

选择「打开文件」或将音频、文件夹、播放列表拖入窗口。支持 WAV、MP3、FLAC、Ogg Vorbis、Opus、Westwood AUD、未加密的 WMA、M4A、AAC 和 AIFF。Westwood AUD 是带有该扩展名的一种具体编码，其他软件也可能使用相同扩展名保存不同的数据。

- 单击列表中的曲目即可播放，进度条支持定位。播放栏提供播放、暂停、上一首、下一首、音量、静音和列表循环。
- 将同名的 `夜航.lrc` 或 `夜航.vtt` 放在 `夜航.flac` 旁边。WebVTT 字幕按每段的开始和结束时间显示，段落之间留空。两种文件同时存在时优先使用 LRC。LRC 支持 UTF-8、带 BOM 的 UTF-16、GB18030/GBK，以及多时间戳与 `[offset:毫秒]`。
- 「自动读取同文件夹音频」默认关闭。打开此项后，打开单曲会同时添加该目录中的其他音频。打开播放列表时按文件中的顺序加载。
- 列表右上角的保存按钮写出 UTF-8 M3U8。再次通过播放器打开该文件即可恢复队列，也可将 M3U8 与 AP Lite 关联后双击打开。同盘文件使用相对路径，可以连同曲目目录一起搬移。找不到的曲目会显示提示。

## 迷你播放条与桌面歌词

- 点击齿轮旁的迷你模式按钮，或按 **⌘/Ctrl + Shift + M**，即可在完整窗口和迷你播放条之间切换。拖住曲名、左侧点阵手柄或空白处即可移动播放条。展开按钮会恢复原窗口位置与大小，切换时保留播放进度与列表。
- 在设置中开启 **桌面悬浮歌词（置顶）**。播放带同名 LRC 歌词或 VTT 字幕的歌曲时，当前歌词会出现在其他普通窗口上方。可直接拖动歌词条调整位置；最小化播放器后歌词仍会更新，暂停时保留当前行，无歌词时自动隐藏。开关会随设置保存。
- 长歌词和字幕会自动换行，VTT 中的分行会保留。悬浮窗会按内容加宽，最多使用当前屏幕约 90% 的宽度，靠近屏幕底部时会向上展开。超出可用高度的字幕可滚动阅读。
- Windows 下可将悬浮字幕拖到任务栏区域。其他置顶窗口或系统界面仍可能遮挡字幕。

## 设置

右上齿轮提供中文/English、深浅色、同文件夹读取及文件关联设置。选择扩展名后点击「设置默认播放器」，再按系统界面确认。Windows 还可启用或关闭「使用 AP Lite 播放」右键项。Windows 11 的经典菜单项可能位于「显示更多选项」中。Windows 便携版建议先放到固定位置，再设置右键菜单和文件关联。

快捷键为 ⌘/Ctrl + O 打开、⌘/Ctrl + S 保存、⌘/Ctrl + 逗号打开设置。焦点在播放器背景时可用空格暂停或继续。

在「设置 → 字幕样式」中可以预览并调整背景颜色和不透明度、字幕文字颜色、文字阴影，以及文字描边的开关和颜色。主窗口和桌面悬浮歌词共用这组设置，重新打开播放器后会保留。

## 自动更新

从 1.1.0 起，正式版在启动后及运行期间定期检查 GitHub Releases。Windows 安装版和便携版共用同一个 ZIP 更新包。播放器在后台下载对应系统的更新包，校验更新清单的 Ed25519 签名及文件的长度和 SHA-256，准备好后在正常退出时安装。也可以在「设置 → 软件更新」检查状态或选择「立即重启并更新」。请将播放器保存在当前用户可写的固定位置。此前没有更新功能的版本，需要从下载页手动安装一次。

## 发布新版本

1. 将 `VERSION` 提升至新的稳定版本号，例如从 `1.1.0` 提升到 `1.1.1`，与要发布的代码一起推送到 `main`。推送代码后，由 HughOzean 在 GitHub Actions 手动选择 main、勾选批准并运行 “Build and publish stable update”。测试工作流也需手动批准。
2. GitHub Actions 编译 macOS 通用包和 Windows x64 包，检查随包解码器，再使用仓库 Secret `APLITE_UPDATE_SIGNING_SEED` 为更新清单签名。发布脚本校验签名公钥与 `build/update-public-key.txt` 一致。
3. 验证通过后，工作流将 Windows `.exe` 安装包、两个平台的 ZIP、对应的 FFmpeg 源代码、`update.json` 和 `update.json.sig` 一起发布到 GitHub Releases。下载页与客户端都读取最新稳定版。发布失败时可从 Actions 重新运行对应工作流。

站点源文件位于 `docs/`。下载页改动合并到 `main` 后，由 HughOzean 手动批准并运行 “Deploy download page” 更新网站。签名私钥应由仓库维护者单独保管。

## 从源码构建

在 macOS 上使用 Go（版本见 go.mod）、Xcode Command Line Tools、GNU Make 和 curl。Windows 解码器交叉编译使用 Zig 0.14.1，可用 ZIG 环境变量指定可执行文件。构建脚本从 FFmpeg 官网获取固定版本并校验 SHA-256；解码器只包含本地音频所需的输入和输出配置。

```sh
scripts/build-decoder.sh darwin-arm64
scripts/build-decoder.sh darwin-amd64
scripts/package.sh mac

scripts/build-decoder.sh windows-amd64
scripts/package.sh windows
```

`dist/` 包含应用、分发压缩包和对应的 FFmpeg 源代码归档。两端均从本地资源加载界面。第三方许可证及 FFmpeg 的构建方法随应用分发。

```sh
go test ./...
APLITE_TEST_AUDIO_DEVICE=1 go test -count=1 ./internal/audio
```

音频集成测试使用 PATH 中的完整版 FFmpeg 生成样本。第二条命令在有音频输出设备的主机上执行静音播放测试。
