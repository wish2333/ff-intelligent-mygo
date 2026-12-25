# Postmortem 003：macOS 打包脚本中 `PIL` 缺失与 `iconutil` 沙盒失败

## 现象
执行 `scripts/build-macos-app.sh` 构建 `FF Intelligent.app` 时，图标生成阶段连续报错：
1. 系统 `/usr/bin/python3` 缺少第三方库 `PIL`（Pillow），无法绘制图标。
2. 改用多尺寸 PNG + `iconutil -c icns` 时，在受限临时目录下 `iconutil` 返回 `Invalid Iconset` 失败。

## 根因
- 依赖宿主机 Python 第三方库（`PIL`）破坏了纯 Go 工具链的自包含性。
- macOS 的 `iconutil` 对 `.iconset` 目录结构、命名规范与文件权限/沙盒路径非常敏感，在自动化/CI 或受限工作目录中容易非确定性失败。

## 修复方案
- 在 `scripts/build-macos-app.sh` 中完全移除 Python 依赖：用一小段零外部依赖的纯 Go 标准库程序（`image` + `image/png`）直接渲染 1024×1024 应用图标 PNG。
- 使用系统自带 `sips -s format png` 生成各档位尺寸后优先尝试 `iconutil`；一旦 `iconutil` 失败，自动回退到纯 Go 写入标准 Apple ICNS 容器格式（`icns` header + `ic07`/`ic08`/`ic09`/`ic10` chunks）。
- 额外踩坑：编辑 `.sh` 文件后部分编辑工具会重置可执行位（`100755 -> 100644`），提交前必须确认 `chmod +x scripts/build-macos-app.sh`。

## 长期防线
- 打包脚本只允许依赖 Go 工具链与 macOS 系统必带命令（`sips`、`codesign`），不引入第三方 Python/Node 依赖。
- 每次修改 `scripts/build-macos-app.sh` 后，必须实测完整产出 `dist/FF Intelligent.app` 并执行 `codesign --verify --deep --strict`。
