# static-oss-deploy

> GitHub Pages style static hosting for private docs on Aliyun OSS buckets.

CLI 短名 **`sod`**（static oss deploy）：二进制、命令名、Go module 都是 `sod`，仓库名保持 `static-oss-deploy`。

它把**已经构建好的静态目录**发到 OSS 的一个固定前缀；不构建、不做版本目录、不做 CDN 与鉴权。回滚就是 `git checkout` 旧提交再发布一次。

## 安装

```sh
just macos-build && just macos-link   # 软链到 /usr/local/bin/sod
```

## 初始化

```sh
sod init                                    # 写一份待填的 .sod.yaml 骨架（别名 i / in）
sod init oss://mt-elp-beta/apps/gh_pages/my-docs/ -P mt-elp-beta
```

生成带注释的 `.sod.yaml`；已存在时拒绝覆盖，`-f` 才重写。

## 配置 `.sod.yaml`（放在项目根）

```yaml
oss: oss://mt-elp-beta/apps/gh_pages/my-docs/
profile: mt-elp-beta        # ~/.aliyun/config.json 里的 profile，空 = current
dist: ./dist                # 默认 ./dist
build: ""                   # 可选：发布前跑的命令，如 "pnpm build"
# exclude:                  # 默认 ["**/*.map", "**/.DS_Store"]，写 [] 关闭
#   - "**/*.map"
```

- `oss` 必填，`bucket + prefix` 一体；**prefix 至少 3 段**（如 `apps/gh_pages/my-docs`），这是 `--prune` 的安全底座。
- 未知字段直接报错，拼错的配置不会被静默忽略。
- 凭据只来自 `~/.aliyun/config.json`（`aliyun configure`），AK/SK 不进配置文件、不进命令行。

## 发布

```sh
sod deploy              # 上传（别名 d / dp）
sod d -n                # dry-run：只打印计划与将删除的对象
sod deploy -p           # 顺带删除远端残留（默认不删）
sod deploy -f -p        # 跳过 prune 的数量守卫
sod deploy -P env-luca  # 覆盖配置里的 profile
```

一次输出的样子：

```
sod deploy → oss://mt-elp-beta/apps/gh_pages/my-docs/
  profile mt-elp-beta · 412 files · 38.2 MB local
  added 12 · changed 3 · unchanged 397 · remote-only 2
  uploading 15 files (1.2 MB) …
✓ done: 15 uploaded, 0 deleted, 397 skipped, 1.2 MB in 2.1s
```

## 行为

| 项 | 做法 | 为什么 |
|---|---|---|
| Content-Type | 按扩展名映射，文本类带 `charset=utf-8` | OSS 不猜；`.js` 落成 octet-stream 会被浏览器拒绝执行，`.html` 缺 charset 会乱码 |
| Cache-Control | 全站 `public, no-cache` | 回源验证拿 304，带宽几乎为零；换"发完立刻看到新内容" |
| 增量 | ETag（单段上传时等于 MD5）比对，未变跳过 | 几百页文档站二次发布从分钟级到秒级 |
| 上传顺序 | 非 HTML 先，HTML 后，根 `index.html` 最后 | 把"新 HTML + 旧资源"的半成品窗口压到几个对象 |
| 删除 | `--prune` 才删，只删"远端有、本地没有"的对象 | 没有手写路径删除的入口 |
| 删除守卫 | prefix <3 段拒绝；候选数 > 本地文件数拒绝（`-f` 跳过） | prefix 或 dist 配错时，第一时间停下来 |
| base 检查 | 根 `index.html` 有 `src="/…"` 时警告 | 深前缀下构建 base 不匹配就是白屏 |

## 首次上线（工具之外）

1. 控制台打开 bucket 的静态网站托管，索引文档 `index.html`、错误文档 `404.html`。
2. 站点构建的 `base` 必须等于前缀，例如 `/apps/gh_pages/my-docs/`。
3. 如果 bucket 是公共读，这里的"私有"只等于"URL 猜不到"；要真访问控制得走私有 bucket + CDN 签名，不在本工具范围内。

## 退出码

| 码 | 含义 |
|---|---|
| 0 | 成功 |
| 1 | OSS 调用失败 |
| 2 | 配置 / 本地校验失败（含 profile 缺失、NoSuchBucket） |
| 3 | 认证或权限 |
| 4 | 网络 / 超时 |
| 5 | `build` 命令失败 |

## 文档

- [在线文档](https://aric-go.github.io/static-oss-deploy/) — Rspress 文档站
- [快速开始](https://aric-go.github.io/static-oss-deploy/quick-start) — 五分钟发一份 dist 上去
- [命令参考](https://aric-go.github.io/static-oss-deploy/commands/) — `init` 与 `deploy` 的全部参数
- [配置](https://aric-go.github.io/static-oss-deploy/configuration) — `.sod.yaml` 字段与凭据
- [发布时发生了什么](https://aric-go.github.io/static-oss-deploy/how-it-works) — 九步流程与取舍
- [常见问题](https://aric-go.github.io/static-oss-deploy/faq) — 白屏、乱码、403、增量失效

## 文档站

文档源在 `__sites__/`，站点配置是根目录的 `rspress.config.ts`（`root` 指向 `__sites__`，`base` 默认 `/static-oss-deploy/`，可用 `DOC_BASE` 覆盖）。

```sh
pnpm install       # 一次性：装 devDependencies（@rspress/core 2.1.6，lockfile 锁定）
pnpm docs          # 本地预览
pnpm docs:build    # 产物 doc_build/
pnpm docs:preview  # 预览构建结果
```

push 到 `main` 时 `.github/workflows/docs.yml` 用 `pnpm install --frozen-lockfile` 装依赖、`pnpm docs:build` 构建，再发到 GitHub Pages：<https://aric-go.github.io/static-oss-deploy/>。`configure-pages` 带 `enablement: true`，Pages 未开启会自动打开。

新增页面要同时改两处：在 `__sites__/` 放 `.mdx`，再到 `rspress.config.ts` 的 `sidebar` 里登记——显式配置 nav 之后 Rspress 不再从 `_meta.json` 生成侧边栏。升级 Rspress 时改 `package.json` 版本、重跑 `pnpm install` 并提交新的 `pnpm-lock.yaml`。

`pnpm/action-setup` 处不要写 `with: version`：版本以 `packageManager` 为唯一来源，两处都写会以 `Multiple versions of pnpm specified` 直接失败。

## 开发

```sh
just start -- deploy -c path/.sod.yaml -n
go test ./...
```

设计见 `docs/superpowers/specs/2026-12-18-static-oss-deploy-design.md`，实现计划见 `docs/superpowers/plans/2026-12-18-sod-implementation.md`。
