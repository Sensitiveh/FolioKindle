# 折页 · FolioKindle

把一本或一批 EPUB 转成 AZW3、MOBI，或同时生成两种格式。在本机完成转换，保留原书。支持简体中文、繁体中文和中英文混排。

[中文使用手册](docs/guide.md) · [下载最新版](https://github.com/Sensitiveh/FolioKindle/releases/latest) · [查看双平台构建](https://github.com/Sensitiveh/FolioKindle/actions/workflows/build.yml)

![折页中文界面](docs/preview.png)

## 开始使用

点击下表下载 v1.0.1 对应的压缩包。发布页的 **Source code** 和绿色 **Code** 菜单中的 ZIP 仅提供源码。

| 平台 | 直接下载 | 打开方式 |
| --- | --- | --- |
| Apple 芯片 Mac，目标为 macOS 13 及以上 | [macos-arm64.zip](https://github.com/Sensitiveh/FolioKindle/releases/download/v1.0.1/FolioKindle-1.0.1-macos-arm64.zip) | 解压并打开 `FolioKindle.app`（折页） |
| Windows 10 / 11 x64 | [windows-x64.zip](https://github.com/Sensitiveh/FolioKindle/releases/download/v1.0.1/FolioKindle-1.0.1-windows-x64.zip) | 完整解压文件夹，运行 `FolioKindle.exe`，将同目录的引擎保留在原位 |

两个包都内置转换引擎，无需安装 Calibre、Go 或 Python。Windows 界面使用 [Microsoft Edge WebView2 运行时](https://developer.microsoft.com/microsoft-edge/webview2/)。Mac 包只有本地临时签名，未经 Apple 公证。Windows 包没有发行商签名。系统可能提示无法验证发布者。[手册](docs/guide.md)提供 SHA-256 校验命令、系统提示处理方法及常见问题解答。

1. 把 EPUB 拖进窗口，或点击「选择书籍」。快捷键为 Mac 上的 ⌘O 和 Windows 上的 Ctrl+O。
2. 勾选输出格式。默认使用 AZW3，可同时勾选 MOBI。默认在每本原书旁边保存，也可以指定同一文件夹。
3. 点击「开始转换」。每次处理一个文件，失败时会继续处理队列中的其他任务。完成后，点击书名下的格式即可定位文件。

同名文件会自动编号，例如 `岛上来信 (2).azw3`。停止后已完成的文件仍保留，再次开始只处理当前保存位置尚未成功的任务。更换保存位置会重新计算所有任务。清空队列不会删除磁盘上的文件。

## 格式与限制

- 适合无 DRM 的 EPUB 2 和 EPUB 3。中文测试使用 UTF-8，覆盖书名、目录文字、简繁混排、中文标点、长章节和带空格的中文路径。图片中的文字不会被识别成可搜索的正文。
- AZW3 使用 KF8。MOBI 使用简短的 KF7 兼容段和完整的 KF8 正文，适用于 Kindle Touch 及更新机型。仅支持旧版 MOBI 的设备可能显示空白。详见 [Epub3-Kindle 的格式说明](https://github.com/cbz-tools/Epub3-Kindle/tree/v0.5.5#why)。
- 复杂 CSS、嵌入字体和固定版式的显示效果取决于原书、引擎及阅读器。请在目标设备上检查排版和章节跳转。
- 单本 EPUB 声明的解压总大小上限为 2 GiB，每次单格式转换超时为 10 分钟。大图较多的书籍需要额外的内存和临时磁盘空间。
- 程序不会上传书籍，也不会保存队列历史。若在云盘同步目录中读写，系统同步设置仍然生效。

## 从源码构建

需要 Go 1.26.5 或更高版本、Python 3.9+ 和 curl。Mac 还需 Xcode Command Line Tools。请在仓库根目录执行。

```sh
# Apple 芯片 Mac
python3 scripts/build.py

# Windows x64
python scripts/build.py
```

脚本下载并校验固定版本的引擎，运行单元测试与双格式集成测试，生成 `dist/*.zip`。从 Mac 运行 `python3 scripts/build.py --windows` 可交叉编译 Windows 包，此模式跳过 Windows 运行测试。GitHub Actions 分别在两个系统上原生执行构建与测试。

`go test ./...` 默认只运行无需引擎的检查。完整构建时，测试会生成原创样书，从两种输出中独立解压 PalmDOC 记录，核对繁体段落出现次数、正文末句、图片和目录文字，同时检查原书未变化。这些检查不覆盖实体阅读器的渲染效果。

## 实现与致谢

界面使用 [Wails](https://github.com/wailsapp/wails) 和系统 WebView。格式转换由 [Epub3-Kindle v0.5.5](https://github.com/cbz-tools/Epub3-Kindle/releases/tag/v0.5.5) 提供。依赖许可随包附在 Mac 应用的 `Contents/Resources` 或 Windows 的 `licenses` 目录中。
