# CLAUDE.md

本文件为 Claude Code（claude.ai/code）在此仓库中工作时提供指导。

## 项目概述

把**已经构建好的静态目录**发布到阿里云 OSS 的一个固定前缀，做出"GitHub Pages 风格"的私有文档站。它只做发布：不构建、不做版本目录、不做 CDN/鉴权。设计见 `docs/superpowers/specs/2026-12-18-static-oss-deploy-design.md`。

Go module 路径与 CLI 命令名均为短名 `sod`（static oss deploy）；仓库名保持 `static-oss-deploy`。脚手架来自 gtpl 模板（Cobra + Viper，根命令打印 banner/欢迎语/帮助，版本构建时注入，文案 `go:embed`）。

## 发布（sod deploy）

```shell
# 仓库根的 .sod.yaml
#   oss: oss://mt-elp-beta/apps/gh_pages/my-docs/
#   profile: mt-elp-beta          # ~/.aliyun/config.json 里的 profile
#   dist: ./dist
#   exclude: ["**/*.map"]         # 可省，有默认值

sod init                  # 生成 .sod.yaml 骨架（oss 留注释，手工填）
sod deploy                # 上传
sod deploy -n             # dry-run，只打印计划
sod deploy -p             # 顺带删除远端残留
sod deploy -P other       # 覆盖 profile
```

行为约定：Content-Type 按扩展名映射（文本类带 `charset=utf-8`）；全站 `Cache-Control: public, no-cache`；未变文件按 ETag/MD5 跳过；先传非 HTML，根 `index.html` 最后；`--prune` 只删"远端有、本地没有"的对象，且 prefix <3 段、候选数 > 本地文件数时拒绝执行（`--force` 跳过）。退出码 0/1/2/3/4。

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

# 文档站（pnpm install 一次，@rspress/core 2.1.6 由 pnpm-lock.yaml 锁定）
pnpm docs
pnpm docs:build                  # 产物 doc_build/（含 index.html 与 404.html）
pnpm docs:preview
```

## 架构

```
main.go                         入口，调用 cmd.Execute()
cmd/root.go                     根命令、Execute()、退出码映射
cmd/deploy.go                   deploy 子命令（别名 d / dp）：flag、编排、摘要
cmd/init.go                     init 子命令（别名 i / in）：生成配置（无参写骨架，有参直接填好）
cmd/build.go                    deploy 前置 build：sh -c 在配置目录执行，失败退出 5
internal/config/config.go       InitConfig()，用 go:embed 读取 strings.yml
internal/config/site.go         .sod.yaml 严格解析 + OSS URI 校验
internal/config/template.go     init 的配置模板（go:embed assets/site.yaml，整份逐字输出）
internal/profile/profile.go     读 ~/.aliyun/config.json（profile → AK/SK/region）
internal/scan/scan.go           dist 扫描：exclude glob、MIME 映射、MD5
internal/scan/base.go           根 index.html 的根绝对引用检查
internal/publish/plan.go        本地 vs 远端 diff（ETag/MD5 判定）
internal/publish/upload.go      并发上传（8）与上传顺序
internal/publish/prune.go       删除候选与安全守卫
internal/publish/oss.go         OSS SDK 封装（List/Put/Delete）与错误退出码
internal/config/assets/strings.yml   banner / welcome / description 文案
justfile                         构建、运行、上传任务
__sites__/                       多页文档站（Rspress，源）＋ commands/ 命令参考
rspress.config.ts                文档站 nav / sidebar / base
```

**版本**：源码默认值 `1.0.0` 只是 fallback；构建时由 `-ldflags "-X cmd.version=$(vst show)"` 注入，版本来源见 `vstamp.yaml`（读 `package.json`）。不要在命令里写死版本。

**配置**：`//go:embed assets/strings.yml` 把文案编译进二进制，`InitConfig()` 用 `viper.ReadConfig(f)` 从 embed.FS 读取。当前没有外部配置文件；用户级配置若需要，约定位置为 `~/.config/<cli_name>/config.yml`。

**文档站**：Rspress 由 devDependencies 提供（`@rspress/core` 固定 `2.1.6`，`pnpm-lock.yaml` 锁定整棵依赖树），文档源在 `__sites__/`，由根目录 `rspress.config.ts` 统一配置 `root` / `base` / nav / sidebar（参考 aric-go/gfl 的写法）。`base` 只在 `rspress.config.ts` 定义一处，默认 `/static-oss-deploy/`（可用 `DOC_BASE` 覆盖），脚本与 CI 都不再传 `--base`。`.github/workflows/docs.yml` 在 push main 时 `pnpm install --frozen-lockfile` → `pnpm docs:build` → 上传 `doc_build` 并部署到 GitHub Pages（`https://aric-go.github.io/static-oss-deploy/`）；`configure-pages` 带 `enablement: true`。新增页面要在 `rspress.config.ts` 的 `sidebar` 里登记——显式 nav 之后 Rspress 不再从 `_meta.json` 生成侧边栏。升级 Rspress 时同步改 package.json 版本并提交新的 lockfile。

## 新增命令

1. 用 `cobra-cli add <command-name>` 在 `cmd/` 新建命令文件，会自动注册到根命令。
2. 每个命令都要有别名：`Aliases: []string{"xx"}`。
3. 所有 flag 必须用带短名的 `StringP` / `BoolP` / `IntP` 等 `P` 系列方法，不要使用无短名的 `String` / `Bool` / `Int`。
4. 文案集中在 `internal/config/assets/strings.yml`，由 Viper 读取，不硬编码在命令里。
5. 有初始化 `init` 命令时，模板文件放在 `internal/config/assets/`，用 `//go:embed` 打进二进制。
6. 更新后同步 `README.md`、`llms.txt` 和 `__sites__/`（命令页放 `__sites__/commands/<name>.mdx`，并在 `rspress.config.ts` 的 `sidebar` 里登记）。
7. `docs/requirements/` 下按 `NNN-标题.md` 三位数字编号命名（如 `001-prompt.md`），新文档沿用下一个可用编号；`docs/superpowers/` 沿用其自身规则。

## 测试策略

个人工具，从简：只写表达式生成的表驱动测试（最容易出错的纯逻辑），其余模块靠手动 dry-run 验证，不追求覆盖率。
