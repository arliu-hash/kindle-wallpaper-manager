---
name: fetch-kindle-wallpaper
description: 用户希望从 GitHub 获取 Kindle 壁纸管理器时，自动下载 arliu-hash/kindle-wallpaper-manager 的公开源码，核对版本、文件和适用机型，兼容 Windows、macOS 和 Linux。
---

# 获取 Kindle 壁纸管理器

默认只下载并核验。使用当前工作区或用户指定位置，自行完成以下步骤，不把命令交给用户代执行。无需账号或令牌。

1. 在可写目录下选择尚不存在的子目录。若 `kindle-wallpaper-manager` 已存在，给新目录追加编号，并替换下方命令的最后一个参数。不要覆盖、清空或重置已有目录。

```sh
git -c credential.helper= -c core.autocrlf=false clone --depth 1 --single-branch --branch main https://github.com/arliu-hash/kindle-wallpaper-manager.git kindle-wallpaper-manager
```

2. 有 Git 时，在新目录执行 `git remote get-url origin`、`git rev-parse HEAD`、`git fsck --no-dangling`，确认来源、提交和对象完整性。不要初始化子模块。若缺少 Git 或克隆失败，换一个空目录，匿名下载 [main 分支源码 ZIP](https://github.com/arliu-hash/kindle-wallpaper-manager/archive/refs/heads/main.zip)。验证为有效 ZIP，拒绝绝对路径、越界路径和符号链接，解压后进入 `kindle-wallpaper-manager-main/`。ZIP 没有 Git 历史，不能确认提交号时报告分支、下载时间和压缩包 SHA-256。若遇到登录页、权限或网络错误，说明失败原因，不索取凭据或改用第三方镜像。
3. 读取根目录的 `README.md`、`构建.md`。检查 `launcher.sh`、`src/go.mod`（模块 `local/pw6gallery`）、`src/main.go`、`src/layout.go`、`src/cover_test.go`、`src/labels.dat`、`src/han.dat`、`src/pinyin.txt`、`src/vendor/modules.txt` 和 `Kindle/extensions/pw6-gallery/NOTICES.txt` 均存在且非空。若有缺失，核对版本变动并报告差异，不宣称构建成功。
4. 阅读下载版的 `机型与Windows.md`、`src/internal/panel/panel.go`、`src/runtime.go` 和 `src/cmd/wallpaper/`。按实际版本区分支持电脑制图、可在满足条件的 Kindle 上试用、已经实机验证三种情况。若下载版缺少这些文件，回查该版本的说明和代码。不要把模拟测试当实机结果。
5. 返回下载来源、绝对路径、版本、核验结果和适用机型。说明这是源码。仅当用户另行要求构建时，才审阅并按该版本的 `构建.md` 在副本中构建。Go 模块位于 `src/`。设备端启动脚本 `Kindle/documents/Wallpaper Manager.sh` 和 ARM 程序 `Kindle/extensions/pw6-gallery/gallery` 需要生成。不要假设有已发布的安装包，不自动安装软件、连接设备或修改图库。
