# CLAUDE.md

本文件为 Claude Code（claude.ai/code）在此仓库中工作时提供指导。

## 项目概述

基于 Cobra + Viper 的 Go CLI 模板仓库（gtpl）。根命令无参数时打印 banner、欢迎语和帮助；版本号在构建时注入，文案通过 `go:embed` 打包，不依赖外部配置文件。

Go module 路径与 CLI 命令名均为短名 `sod`（static oss deploy）；仓库名保持 `static-oss-deploy`。模板原始占位符为 `static-oss-deploy`（Go module 路径）、`static-oss-deploy`（CLI 命令名）、`GitHub Pages style static hosting for private docs on Aliyun OSS buckets.`（项目描述），由 gtpl 在生成项目时替换。不要覆盖为字面值。

## 技术栈

- Go：以 `go.mod` 为准（当前 `go 1.27.0`）
- Cobra：命令结构；Viper：读取内嵌文案
- just：任务运行器（见 `justfile`，用 `just --list` 查看全部任务）
- Node 仅用于 husky / release-it 和文档脚本；**不要往仓库加本地 npm 依赖**

## 开发命令

```shell
# 运行（等价于 go run main.go ...）
just start
just start --version

# 构建
just macos-build                 # dist/sod
just linux-build                 # dist/sod-linux-amd64
just windows-build               # dist/sod-windows-amd64.exe
just build-unix-like             # macOS + Linux（别名 b）
just build-all                   # 三平台

# 本机安装（先构建再软链到 /usr/local/bin）
just macos-build && just macos-link
just macos-unlink                # 移除软链

# 上传到微云 / 服务器
just macos-upload-to-weiyun
just linux-upload-to-weiyun
just windows-upload-to-weiyun
just linux-upload-server         # scp 到 aly1，可指定 server

# 其他
just tidy                        # go mod tidy
just init-tag                    # 打 v1.0.0 tag 并推送

# 测试
go test ./...
go test -v ./...
go test ./internal/config

# 文档站（需要全局 @rspress/core）
pnpm docs
pnpm docs:build
pnpm docs:preview
```

## 架构

```
main.go                         入口，调用 cmd.Execute()
cmd/root.go                     根命令定义与 Execute()
internal/config/config.go       InitConfig()，用 go:embed 读取 strings.yml
internal/config/assets/strings.yml   banner / welcome / description 文案
justfile                         构建、运行、上传任务
__sites__/index.md               单页文档站（Rspress）
```

**版本**：源码默认值 `1.0.0` 只是 fallback；构建时由 `-ldflags "-X cmd.version=$(vst show)"` 注入，版本来源见 `vstamp.yaml`（读 `package.json`）。不要在命令里写死版本。

**配置**：`//go:embed assets/strings.yml` 把文案编译进二进制，`InitConfig()` 用 `viper.ReadConfig(f)` 从 embed.FS 读取。当前没有外部配置文件；用户级配置若需要，约定位置为 `~/.config/<cli_name>/config.yml`。

**文档站**：Rspress 全局命令，文档只有 `__sites__/index.md` 一个文件。`--base /static-oss-deploy/` 已写进 package.json 脚本。发布工作流默认放在 `.github/disabled/docs.yml`，需要时自行移到 `.github/workflows/` 并把 Pages source 设为 GitHub Actions。

## 新增命令

1. 用 `cobra-cli add <command-name>` 在 `cmd/` 新建命令文件，会自动注册到根命令。
2. 每个命令都要有别名：`Aliases: []string{"xx"}`。
3. 所有 flag 必须用带短名的 `StringP` / `BoolP` / `IntP` 等 `P` 系列方法，不要使用无短名的 `String` / `Bool` / `Int`。
4. 文案集中在 `internal/config/assets/strings.yml`，由 Viper 读取，不硬编码在命令里。
5. 有初始化 `init` 命令时，模板文件放在 `internal/config/assets/`，用 `//go:embed` 打进二进制。
6. 更新后同步 `README.md`、`llms.txt` 和 `__sites__/index.md`。
7. `docs/requirements/` 下按 `NNN-标题.md` 三位数字编号命名（如 `001-prompt.md`），新文档沿用下一个可用编号；`docs/superpowers/` 沿用其自身规则。

## 测试策略

个人工具，从简：只写表达式生成的表驱动测试（最容易出错的纯逻辑），其余模块靠手动 dry-run 验证，不追求覆盖率。
