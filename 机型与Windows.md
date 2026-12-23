# Kindle 机型与 Windows 使用指南

**先确定机型，再决定是否复制 Kindle 程序。** 本测试版有 12 个电脑制图选项。下表前 8 项已有相应的界面与触摸布局，可以在满足运行条件的设备上试用。后 4 项只生成图片。所有机型均待本版管理器实机验收。

| 机型 | 制图代号 | 建议竖图像素 | 本版用途与限制 |
| --- | --- | --- | --- |
| Paperwhite 6（KPW6） | pw6 | 1272 × 1696 | 保留原界面，已做像素回归测试 |
| Paperwhite 5（KPW5） | pw5 | 1236 × 1648 | 等比缩放，待实机 |
| 青春版 2022 / 2024（Kindle 基础版第 11 代） | k11 | 1072 × 1448 | 上下留白，待实机 |
| 青春版 2026（普通 Kindle 16 GB） | k12 | 1072 × 1448 | 共用基础版布局，需核实具体固件、启动器和插件 |
| Oasis 3（KO3，2019，第 10 代） | ko3 | 1264 × 1680 | 左右各留 2 像素，需检查握持方向、触摸和唤醒 |
| Paperwhite 4（KPW4，2018，第 10 代） | pw4 | 1072 × 1448 | 与基础版共用布局，需核实插件与可用内存 |
| 7 英寸 Colorsoft（KC / KC1，2024 / 2025） | kc | 1272 × 1696 | 彩色制图，界面灰度，待核对彩色锁屏 |
| 7 英寸 Colorsoft（KC2，2026） | kc2 | 1272 × 1696 | 彩色制图，界面灰度，需另验新固件和插件 |
| Paperwhite 3（KPW3，第 7 代） | pw3 | 1072 × 1448 | 仅电脑制图 |
| Voyage（KV，第 7 代） | kv | 1072 × 1448 | 仅电脑制图 |
| Paperwhite 2（KPW2） | pw2 | 758 × 1024 | 仅电脑制图 |
| Paperwhite 初代（KPW1） | pw1 | 758 × 1024 | 仅电脑制图 |

代号供本工具选尺寸使用。可直接输入 `2022`、`2024`、`2026`、`KO3`、`KC1`、`KV` 或带数字的 `KPW4` 等，不区分大小写。单写 `KPW` 无法确定尺寸。2026 青春版在这里仅指普通 16 GB 款。未把 Aluminum、Scribe 或 Scribe Colorsoft 列入试用范围。

## 哪些 Kindle 可以尝试启动

1. 查看设备信息中的型号和实际固件。设备须已越狱、兼容 `kindlehf`，运行 5.16.3 或更高版本，能从书库运行 Scriptlet，且已装好并能独立使用 Custom Screensaver 0.6.1。管理器还需要 Linux ARMv7、X11、LIPC 和插件的 `screensaver_draw`。本项目不含插件。任何一项不确定时，先只在电脑上制图，无需为测试更换固件。
2. [Amazon 固件表](https://digprjsurvey.amazon.com/csad/help/node/GKMQC26VQQMM8XSW?theme=light)列出的 KPW4 为 5.18.1.1.1，KO3 为 5.18.2.1.1。这说明有符合最低版本要求的官方固件，仍要核对自己机器上的版本和插件。KPW3 为 5.16.2.1.1，KV 为 5.13.6，KPW2 为 5.12.2.2，KPW1 为 5.6.1.1，均低于[当前插件下限](https://github.com/chengandre/kindle-custom-screensaver#requirements)。请勿向这四款复制本版设备程序。旧系统如需直接管理锁屏，需另做兼容的启动、绘制及屏保切换方案。
3. [上游测试表](https://github.com/chengandre/kindle-custom-screensaver#tested-devices)列出了 Kindle 11 / 12、PW5 / PW6 和 Colorsoft 16 GB 的部分固件。该表只记录插件测试，不能据此认定本管理器已在同系列所有机器上运行。KC 的最终显示依赖插件和固件，[上游版本记录](https://github.com/chengandre/kindle-custom-screensaver/releases)说明了彩色支持。管理器缩略图、大图和书页预览均为灰度，设为锁屏和轮换时按字节复制图片。
4. 程序只根据 X11 窗口尺寸选择布局，不猜具体机型。四种尺寸及其宽高互换坐标通过模拟测试。宽高互换用于处理底层坐标旋转，使用时仍请竖握。已识别的过旧固件、缺失的插件关键文件和未知视口会报错。无法解析固件号时仍会检查插件文件，文件存在无法证明插件能正常运行。

机型和年份可对照 [Amazon 机型表](https://digprjsurvey.amazon.com/csad/help/node/GK33S847NN4V6Y83)、[Amazon 2026 年产品说明](https://www.aboutamazon.jp/news/devices/kindle-series-2026)和[书伴代系表](https://bookfere.com/post/149.html)。制图尺寸参考 [Kindle Comic Converter 设备表](https://github.com/ciromattia/kcc/blob/master/kindlecomicconverter/image.py#L97-L113)和 [PC Watch 对两代 Colorsoft 的比较](https://pc.watch.impress.co.jp/docs/column/ebook/2159123.html)。

## Windows 制图

1. 解压[测试包](README.md#下载测试包)，在电脑上双击 `Kindle-Wallpaper.exe`。也可以把 PNG 或 JPEG 拖到程序图标上。拿到源码时，在已装 Go 1.23 或更高版本的 Windows 电脑上从项目根目录运行 `.\build-windows.cmd`。使用已构建好的助手无需安装 Go。
2. 输入序号或机型代号，选择是否居中裁剪、白底转透明，在系统文件框多选图片。默认保留完整画面、透明补边。KC / KC2 生成彩色 PNG，其余生成灰度 PNG。原图不变。同名同内容跳过，内容不同追加编号。每张输入图限 128 MiB、5000 万像素、单边 32768 像素。有 EXIF 方向的照片请先确认方向。
3. 默认输出在 `%USERPROFILE%\Kindle-Wallpapers\机型代号\Wallpapers-PW6`。KPW1 / 2 / 3 和 KV 则导出至 `%USERPROFILE%\Kindle-Wallpapers\机型代号\Export`，到这里就完成了。图片可自行用于已有的兼容阅读器或屏保方案。
4. 如需命令行，在助手所在目录打开 PowerShell。可用 `-out` 指定本地目录或实际盘符路径，助手不会自动连接 MTP 设备。

```powershell
.\Kindle-Wallpaper.exe -list
.\Kindle-Wallpaper.exe -model ko3 -crop 'C:\Pictures\风景.jpg'
.\Kindle-Wallpaper.exe -model kc 'C:\Pictures\彩色.png'
.\Kindle-Wallpaper.exe -model kv -ink 'C:\Pictures\线稿.png'
```

macOS / Linux 用户可在本版源码的 `src` 内运行 `go run -mod=vendor ./cmd/wallpaper -model pw4 /path/to/image.png`。独立的 macOS USB 助手仍按 PW6 尺寸处理。已备好合适图片时可跳过制图。

## 首次安装和日常使用

1. 仅在符合上述条件的设备上操作。备份原有管理器、屏保和图库，含隐藏文件。解压[测试包](README.md#下载测试包)，或按[构建说明](构建.md)从本版源码生成程序。旧版程序不会自动更新。用数据线连接 Kindle，在能看到 `documents` 的那一层打开内部存储。Windows 如无盘符，用「此电脑」进入设备内部存储手动复制，参见 [Amazon USB 传输说明](https://digprjsurvey.amazon.co.uk/csad/help/node/TCUBEdEkbIhK07ysFu)。
2. 把包内 `Kindle/` 下的三个文件按相对路径合并到设备根目录，依次是 `documents/Wallpaper Manager.sh`、`extensions/pw6-gallery/gallery` 和 `extensions/pw6-gallery/NOTICES.txt`。保留其他文件。不要替换整个文件夹，不要把 Windows 程序放进 Kindle。
3. 所有设备端试用机型沿用根目录的 `Wallpapers-PW6` 和 `screensavers`，缺少时新建。先把两张非私人 PNG 或 JPG 放到 `Wallpapers-PW6` 第一层，不要覆盖同名原图。原图库无需迁移。设备端单张图片限 24 MiB、1250 万像素，轮换合计不超过 192 MiB。
4. 安全断开 USB，竖屏打开书库的「壁纸管理」（Wallpaper Manager）。点图 →「设为锁屏」→ 退出 → 打开一本书 → 锁屏查看。轮换时点「选择轮换」，依次选至少两张，选择顺序或随机并确认。每次锁屏换图，完全重启后重新确认。首页「系统锁屏」可停用自定义屏保并保留图库。
5. 以后加图只需向图库复制新图，或打开「管理壁纸」→「添加壁纸」。改名只改显示名称。误移除可从回收站恢复。系统键盘被遮挡时切换备用拼音键盘。改变握持方向后若触摸偏移，请竖握并重新打开。

## 实机验收与排错

- 每台设备单独记录型号、固件、插件版本、视口。检查四角、底栏、边缘留白、翻页、系统键盘中文候选、备用键盘和局部重绘。KO3 另测握持方向和唤醒，KC 另测彩色 PNG、透明图和锁屏色彩。
- 依次试单张、顺序、随机、恢复系统锁屏，再检查原图库、导入、移除、恢复与重开。备份后再操作。
- 无法启动时看 `extensions/pw6-gallery/last.log` 的 `window`、`portrait`、`unsupported X11 viewport`、`unsupported firmware` 或 `Custom Screensaver missing or incomplete`。只反馈相关报错，避免发送完整日志、序列号、私人图片或文件名。
- Windows x64 的双击、拖放、多选、中文路径、批处理、带盘符和 MTP 传输都需要在真实系统上复测。
