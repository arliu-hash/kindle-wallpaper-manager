# Kindle 壁纸管理 · 多机型测试版

[机型范围、验证状态与 Windows 传图](机型与Windows.md) · [构建方法](构建.md)

本版提供 12 个制图选项。KPW4 / 5 / 6、青春版 2022 / 2024 / 2026（普通 16 GB 款）、KO3 和 7 英寸 KC / KC2 已适配四种界面尺寸，满足插件条件时可试用。KPW1 / 2 / 3 和 KV 仅支持电脑制图，请勿复制本版 Kindle 程序。KC 导出保留彩色，管理器预览为灰度。界面已通过模拟测试，尚待 Kindle 和 Windows 实机验收。

在 Kindle 上管理本地壁纸，选择单张锁屏，或将多张图片设为顺序和随机轮换。支持触屏浏览、重命名与回收站。

## 下载测试包

| 想做什么 | 选择哪个包 |
| --- | --- |
| 在 Kindle 上管理壁纸，或同时使用 Windows 制图 | [Kindle 管理器 + Windows x64 制图助手（约 7 MB）](https://github.com/arliu-hash/kindle-wallpaper-manager/raw/refs/heads/test-builds/downloads/multi-model-beta-1/Kindle-Wallpaper-Quickstart.zip) |
| 只在 Windows 上制作壁纸，包括 KPW1 / 2 / 3 和 KV | [Windows x64 制图助手（约 1.9 MB）](https://github.com/arliu-hash/kindle-wallpaper-manager/raw/refs/heads/test-builds/downloads/multi-model-beta-1/Kindle-Wallpaper-Windows-x64.zip) |

解压后打开「先读我.txt」。两个包都含同一个 Windows 助手，选一份即可。下载有问题时可在[测试包目录](https://github.com/arliu-hash/kindle-wallpaper-manager/tree/test-builds/downloads/multi-model-beta-1)逐项下载，并核对 [SHA-256 校验值](https://github.com/arliu-hash/kindle-wallpaper-manager/blob/test-builds/downloads/multi-model-beta-1/SHA256SUMS.txt)。GitHub 的「Code → Download ZIP」提供源码，想自行编译可查看[构建方法](构建.md)。

**先看机型限制。** 只需在电脑上制图的用户可以直接运行 Windows 助手，不需要改动 Kindle。设备端请先核实[插件运行条件](https://github.com/chengandre/kindle-custom-screensaver#requirements)。本测试版通过了 23 项自动化测试，尚待 Kindle 和 Windows 真机验收。

## 在 Kindle 上使用

- 设备须已越狱，兼容 kindlehf，固件为 5.16.3 或更高版本，且 Scriptlet 与 Custom Screensaver 0.6.1 已可用。包内不含屏保插件。请先备份旧程序、图库和屏保，包含隐藏文件。
- 将完整测试包或构建目录 `Kindle/` 下的 `documents` 和 `extensions` 合并到设备根目录。保留其他文件，切勿替换整个文件夹。
- 确认根目录下有 `Wallpapers-PW6` 和 `screensavers` 两个目录。将自己的图片放入 `Wallpapers-PW6`。如需使用「恢复原图」，请在图库中准备一张名为 `default.png` 的 PNG 图片。
- 断开 USB 后，在书库里打开「壁纸管理」（Wallpaper Manager）。首页每页六张，点底部箭头翻页。初次生成缩略图可能要等几秒。

## 只轮换喜欢的几张

1. 点首页「选择轮换」。已选图片左上角带编号，右上角显示总数。升级后会先识别旧的轮换图片。
2. 想重新排顺序就点「清空」，再按喜欢的顺序点选，翻页后选择会保留。再点一次可取消。清空只撤掉本次勾选，不会删图。
3. 选好至少两张后，点「顺序循环」或「随机播放」，再点「确认」。顺序循环从编号 1 开始，播到末尾回到第一张。随机播放只从勾选的图片中挑选，避免连续重复。每次锁屏换一张，睡眠中不会定时刷新。

管理器记住最近确认的一组名单。下次打开「选择轮换」可以继续增减。想要改顺序，取消后重新勾选即可把它排到最后。点「返回」放弃未确认的选择。

## 添加、重命名和移除

| 想做什么 | 在哪操作 |
|---|---|
| 从 Kindle 已有图片添加 | 「管理壁纸」→「添加壁纸」→ 点选图片 →「添加到图库」。复制原图，源文件保留。 |
| 改名 | 点一张图 →「重命名」→ 输入新名称 →「保存名称」。只改管理器中的显示名称，原始文件名不变。 |
| 移除 | 点一张图 →「移除」→ 再次确认。图片移到回收站，同时退出轮换。只剩一张就固定显示。如果正在单独使用，要先换锁屏。 |
| 找回 | 「管理壁纸」→「回收站」→ 点图 →「恢复到图库」。恢复后可自行重新加入轮换。 |

### 用 Kindle 系统键盘改名

打开图片，点「重命名」。管理器会尝试调出 Kindle 系统键盘，沿用当前系统输入语言。原名称高亮时，输入新文字会替换它。想只改其中一个字，可以点名称移动光标，再用「退格」。点「保存名称」才会修改图库，点「取消」放弃更改。

如果键盘收起，点右上角「重开键盘」。系统键盘无法打开时，会自动切换到备用键盘。如果键盘出现但选中的汉字没有出现在名称框里，点「备用键盘」继续改名。已输入到名称框的文字会保留。备用页右上角「系统键盘」可以重新尝试。

**备用拼音键盘**支持逐字选取常用简体汉字，也支持英文字母、数字与部分符号，最多 12 个字。比如输入 mao 后点「猫」，再输入 tou 选「头」，输入 ying 选「鹰」。候选字右侧箭头可以翻页。用 v 代替 ü。新输入会替换高亮的旧名，先按退格可以在旧名上修改。

「添加壁纸」只看 Kindle 根目录和 Wallpapers、Pictures、Download、Downloads、documents、screensavers 目录第一层里的 PNG、JPG、JPEG，跳过已有相同副本。请按机型选择对应尺寸的竖图，透明壁纸用 PNG。单个文件上限 24 MiB、1250 万像素，轮换图片合计不超过 192 MiB。回收站里的文件仍占用设备空间。

## 单张锁屏与预览

点图片看大图，用左右箭头换图。右上角的「书页效果」可以预览透明图叠在文字上的效果，示例文字不会写入图片。「设为锁屏」会固定使用当前图片。退出管理器后，打开一本书再锁屏查看效果。

首页的「恢复原图」会选回图库中的 `default.png`。若该文件已移除，请先从回收站恢复。「系统锁屏」停用自定义屏保并保留图库。完全重启 Kindle 后，请重新选图或确认轮换。日常无需再点 Custom Screensaver，它会另外切换模式。

## 文件和备份

- 原图在 Kindle 根目录的 `Wallpapers-PW6`，其中 `.pw6-library.json` 记录名称和轮换名单，`.pw6-trash` 是回收站。备份图库时请包含隐藏文件。
- 锁屏副本在 `screensavers`。轮换副本按编号排列。切换时先暂存并核对新文件，原锁屏里没有相同图库副本的文件会留在 `screensavers/.gallery-*/previous`。
- 等操作完成再接 USB 或锁屏。约两分钟无操作会退出。排查时保留 `extensions/pw6-gallery/last.log`。
- 移除管理器前，可先切回系统锁屏，然后只移除 `documents/Wallpaper Manager.sh` 和 `extensions/pw6-gallery`。
