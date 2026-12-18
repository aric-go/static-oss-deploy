---
title: 'static-oss-deploy'
description: 'GitHub Pages style static hosting for private docs on Aliyun OSS buckets.'
---

# Go CLI 模板

基于 Cobra + Viper 的 Go CLI 模板。根命令会打印 banner、欢迎语和帮助；版本号在构建时注入，文案通过 `go:embed` 打包，不依赖外部配置文件。

## 安装

```sh
just macos-build && just macos-link
# 或只构建当前平台
just macos-build
./dist/static-oss-deploy --help
```

## 命令示例

### 根命令

```sh
static-oss-deploy
```

无参数运行时，依次输出 banner、欢迎语，然后打印帮助。

### 帮助

```sh
static-oss-deploy --help
static-oss-deploy -h
```

查看可用命令和 flag。新增子命令后会自动出现在这里。

### 版本

```sh
static-oss-deploy --version
static-oss-deploy -v
```

输出 `static-oss-deploy version <ver>`。版本号由构建时的 `-ldflags "-X cmd.version=<ver>"` 注入，源码里的默认值是 `1.0.0`。

### 通过 just 运行

```sh
just start
just start --version
```

`just start` 等价于 `go run main.go ...`，改代码后无需先构建。

### 构建多平台

```sh
just macos-build                 # dist/static-oss-deploy
just linux-build                 # dist/static-oss-deploy-linux-amd64
just windows-build               # dist/static-oss-deploy-windows-amd64.exe
just build-all                   # 三者一起构建
just macos-link                  # 软链到 /usr/local/bin（需先 macos-build）
just macos-unlink                # 移除软链
```

## 配置

文案放在 `internal/config/assets/strings.yml`，通过 `go:embed` 编译进二进制：

```yaml
app:
  banner: |
    +-+-+-+
    |G|O|C|
    +-+-+-+
  welcome: "Welcome to Cli App"
  description: "GitHub Pages style static hosting for private docs on Aliyun OSS buckets."
```

修改后重新构建即可生效。新增命令时，帮助文本统一放在这里，由 Viper 读取。

## 约定

- 根命令无参数时打印欢迎信息和帮助
- 所有 flag 使用 `StringP` / `BoolP` / `IntP` 等带短名的 `P` 系列方法
- 每个命令都要有别名（`Aliases`）
- 文案集中在 `strings.yml`，不硬编码在命令里
- 版本号通过 ldflags 注入，不写死在运行时逻辑里

## 开发

```sh
go test ./...
just tidy
pnpm docs          # 需要全局 @rspress/core
pnpm docs:build
```

发布 Pages：把 `.github/disabled/docs.yml` 移到 `.github/workflows/`，并在仓库设置中将 Pages source 设为 GitHub Actions。

## 模板变量

| 占位符 | 说明 |
| --- | --- |
| `static-oss-deploy` | Go module 路径 |
| `static-oss-deploy` | CLI 命令名 |
| `GitHub Pages style static hosting for private docs on Aliyun OSS buckets.` | 项目描述 |
