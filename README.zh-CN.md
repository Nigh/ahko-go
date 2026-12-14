# ahko-go

使用 Go + MyGo Native UI 重构的 [Nigh/ahko](https://github.com/Nigh/ahko)。支持 Windows 10/11 amd64。程序为单个便携 EXE，不需要 AutoHotkey 运行时。打开已有 `.ahk` 文件仍需 Windows 文件关联。

[English](README.md)

## Ubuntu GNOME（Wayland，amd64）

以普通用户运行 `bash scripts/install-linux.sh`。脚本会安装主程序 `~/.local/libexec/ahko`、启动脚本 `~/.local/bin/ahko`、桌面入口和图标。启动脚本先建立 systemd 用户作用域，确保 Portal 在 GTK 连接时能识别 ahko。退出旧实例后，从**应用程序菜单**启动 ahko，方便 GNOME 识别应用。首次启动时选择可信的监视目录。配置保存在 `$XDG_CONFIG_HOME/ahko-go/setting.ini`，默认路径为 `~/.config/ahko-go/setting.ini`。

录制首选快捷键（默认 Alt+Q），保存后在 GNOME 弹窗中确认。桌面实际分配的按键可能不同，可在 More → Setup 查看。快捷键用于显示或隐藏正在运行的启动器。如果拒绝授权，可以再次保存以重试，也可以重新运行 ahko 唤起窗口。按卡片上的键进入目录或启动项目，反引号返回，Esc 隐藏。窗口位置由 GNOME 决定。

可执行文件直接运行。可信的 `.desktop` 文件需赋予执行权限，启动器会用 `gio launch` 打开。其余文件和目录由 `gio open` 处理。Linux 版暂不支持管理员快捷项、Windows 启动任务、全屏检测和更新。

## 下载与运行

带版本号的 Release 会发布 `ahko-windows-amd64.zip`，压缩包根目录包含 `ahko.exe`。不需要安装器。首个 Go 版本发布前，可从源码构建：

```powershell
./scripts/build.ps1
```

也可从 Linux/macOS 交叉编译：

```sh
bash scripts/build.sh
```

产物位于 `dist/ahko.exe`。完整命令见[构建说明](docs/build.md)。

## Watch Folder

选择一个包含启动项和可选分类文件夹的目录：

```text
Watch Folder/
├── [q] Browser.lnk
├── Editor.exe
├── Browser.png
├── _icon.png
└── Tools/
    ├── [1] Terminal.lnk
    ├── Calculator.lnk
    └── _icon.png
```

程序只扫描两层。根目录中的子文件夹会成为分类。分类图标使用文件夹内的 `_icon.png`；启动项图标使用同目录下、名称去掉扩展名后的 `<启动项名>.png`，且大小写不敏感。没有自定义 PNG 时使用 Windows Shell 图标。PNG 只作为图标，不作为启动项。空分类会隐藏。

每页最多显示 16 个启动项。默认按 `1 2 3 q w e a s d 4 r f z x c v` 分配按键。可用 `[q]` 前缀指定按键；显式按键优先，重复按键会按稳定顺序自动分配。启动项按名称排序，忽略大小写。

在文件名前缀的方括号内加 `+` 或 `-` 可指定启动权限。`[q+]工具.lnk` 通过 Windows UAC 请求管理员权限；若 ahko 已提权，则直接启动。`[-q]工具.lnk` 始终从普通用户进程启动，即使 ahko 已提权。若 Windows 无法提供普通用户令牌，ahko 会报错，不会改用管理员权限启动。无符号时沿用 ahko 的权限。`[+]` 和 `[-]` 自动分配按键；两个符号同时出现时以 `-` 为准。快捷方式参数、工作目录和目标程序自身另行发起的提权请求仍由 Windows 处理。

## 操作

- 默认全局快捷键为 `Alt+Q`。设置支持 Ctrl、Alt、Shift、Windows 修饰键，以及 A–Z、0–9、F1–F12。
- 按启动项按键或点击卡片打开。
- 按 `Esc` 隐藏。按反引号从分类返回，或在根页隐藏。
- 其他非修饰键或点击窗口外部会隐藏启动器。
- 根页点击标题隐藏启动器；分类页点击标题返回上级。
- 默认主题为 Simple。用调色盘分别选择背景色和边框色，也可输入 `#RRGGBB`。切换到樱花、霓虹、赛博朋克、冰雪、星空、蓝图、魔法少女或塔罗时，保留 Simple 配色，切回即可恢复。
- 使用系统托盘或 **More** 菜单进入设置、Reload 或 Exit。

显示器选项：0 为主显示器，1–9 为显示器序号，10 跟随鼠标，11 跟随前台窗口。默认禁止全屏时唤出。启动器会按目标工作区缩放。

## 配置与更新

程序读取旧版 `setting.ini` 并保留未知字段。程序目录可写时优先使用该目录；否则将原配置复制到用户配置目录。回退配置存在后，后续启动继续使用该文件。

正式配置 Go 专用更新源前，自动更新保持禁用，避免旧 AutoHotkey Release 覆盖 Go 版本。启用后，更新请求使用环境代理或 Windows 系统代理。更新器要求 HTTPS、语义化版本递增、SHA-256 匹配、压缩包根目录仅含 `ahko.exe`、用户确认，并在启动失败时回滚。SHA-256 验证文件完整性，不提供独立于 GitHub HTTPS 的发布者身份认证。

见[迁移说明](docs/migration.md)、[功能对应表](docs/feature-parity.md)和[测试说明](docs/testing.md)。
