---
title: 'static-oss-deploy'
description: 'GitHub Pages style static hosting for private docs on Aliyun OSS buckets.'
---

# sod

`sod`（static oss deploy）把**已经构建好的静态目录**发布到阿里云 OSS 的一个固定前缀，做出 GitHub Pages 风格的私有文档站。

它只做发布这件事：不构建、不做版本目录、不做 CDN 与鉴权。构建交给你的框架（VitePress / Rspress / MkDocs…），版本交给 git，回滚就是 `git checkout` 旧提交再发一次。

## 安装

```sh
just macos-build && just macos-link   # 软链到 /usr/local/bin/sod
sod --version
```

三平台交叉编译用 `just build-all`，产物在 `dist/`。

## 5 分钟上手

**1. 构建站点**（示例，任何静态站都一样）

```sh
pnpm build          # 产出 ./dist
```

**2. 写配置**，放在项目根 `.sod.yaml`

```sh
sod init oss://mt-elp-beta/apps/gh_pages/my-docs/ -P mt-elp-beta
```

等价于手写：

```yaml
oss: oss://mt-elp-beta/apps/gh_pages/my-docs/
profile: mt-elp-beta
dist: ./dist
```

**3. 先看计划，再发**

```sh
sod deploy -n       # dry-run：只列举、只打印，不写
sod deploy
```

```
sod deploy → oss://mt-elp-beta/apps/gh_pages/my-docs/
  profile mt-elp-beta · 412 files · 38.2 MB local
  added 12 · changed 3 · unchanged 397 · remote-only 2
  uploading 15 files (1.2 MB) …
✓ done: 15 uploaded, 0 deleted, 397 skipped, 1.2 MB in 2.1s
```

## 配置参考

| 字段 | 必填 | 默认 | 说明 |
|---|---|---|---|
| `oss` | 是 | — | `oss://<bucket>/<prefix>/`，bucket 与 prefix 写在一起 |
| `profile` | 否 | `current` | `~/.aliyun/config.json` 里的 profile 名 |
| `dist` | 否 | `./dist` | 构建产物目录，相对配置文件所在目录 |
| `build` | 否 | 空 | 发布前要跑的 shell 命令，如 `pnpm build`；在配置文件所在目录执行，非 0 退出则中止发布 |
| `exclude` | 否 | `["**/*.map", "**/.DS_Store"]` | glob，`**` 跨目录；写 `[]` 表示不排除 |

两条硬校验：

- **prefix 至少 3 段**（如 `apps/gh_pages/my-docs`）。太浅的前缀会让 `--prune` 有机会碰到别人的对象，所以直接拒绝启动。
- **未知字段报错**。写错字段名不会被静默忽略，避免"改了配置却没生效"。

凭据只有一条来源：本机 `aliyun configure` 写进 `~/.aliyun/config.json` 的 profile，支持 `AK` 与 `StsToken` 两种模式。AK/SK 不进配置文件，也不进命令行参数。

## 命令

```sh
sod init                # 生成 .sod.yaml 骨架，oss 留注释待填（别名 i / in）
sod init <oss-uri> -P <profile> -d ./dist
sod deploy              # 发布（别名 d / dp）
sod deploy -n           # dry-run，打印计划与将删除的对象
sod deploy -p           # 顺带删除远端残留
sod deploy -f -p        # 跳过 prune 的数量守卫
sod deploy -c other.yaml
sod deploy -P env-luca  # 覆盖配置里的 profile
```

| flag | 作用 |
|---|---|
| `-n, --dry-run` | 只读：列举远端、算计划、打印，不调用任何写接口 |
| `-p, --prune` | 删除远端多余对象，默认不做 |
| `-f, --force` | 只跳过 prune 的数量守卫，其他校验照样生效 |
| `-c, --config` | 配置文件路径，默认 `.sod.yaml` |
| `-P, --profile` | 覆盖配置里的 profile |
| `--no-build` | 跳过配置里的 `build`（用现成的 `dist`） |

`init` 的 flag：`-o/--oss`、`-P/--profile`、`-d/--dist`、`-c/--config`、`-f/--force`。不带任何参数时**不交互提问**，直接写出一份 `oss` 被注释掉的骨架文件，改完再 `sod deploy`；带 `oss`（位置参数或 `-o`）时先校验再落盘，`-P`/`-d` 一并写进去。

## 发布时发生了什么

1. 解析 `.sod.yaml`，校验 OSS URI 与 profile
2. 有 `build` 就先执行（`sh -c`，工作目录 = 配置文件所在目录），失败即退出码 5
3. 扫描 `dist`：跳过符号链接、按 `exclude` 过滤、算 MD5、定 Content-Type
4. 列举远端 prefix（分页 1000）
5. 生成计划：`added` / `changed` / `unchanged` / `remote-only`
6. 检查根 `index.html` 有没有根绝对引用（见"base 路径"一节）
7. 上传（8 路并发）：先非 HTML，再 HTML，根 `index.html` 最后
8. `--prune`：删掉"远端有、本地没有"的对象
9. 打印摘要

## 为什么是这三件事

### Content-Type 必须自己判

OSS 不会猜类型。`.js` 存成 `application/octet-stream`，浏览器直接拒绝执行；`.html` 缺 `charset=utf-8`，中文乱码。两种现象都是白屏级别、极难定位的问题。

内置映射覆盖 html/css/js/json/svg/xml/txt/md/图片/字体/pdf/wasm/音视频/zip，文本类统一追加 `charset=utf-8`。表里没有的扩展名回退 `application/octet-stream`，并在输出里点名——那是需要你补映射的信号。

### Cache-Control 全站 `public, no-cache`

`no-cache` 不是不缓存，是"用前必须回源验证"。OSS 对带 `If-None-Match` 的请求返回 304，带宽几乎为零，代价只是每个资源多一次 RTT。

换来的是**发完刷新就能看到新内容**。反过来（HTML 长缓存）会出现"页面是新的、JS 还是旧的"这种最难解释的故障。等真的需要提速，再按文件名里的内容哈希对静态资源开 `immutable`。

### 未变文件不重传

本地算 MD5，和远端 ETag 比：

- ETag 是 32 位十六进制 → 单段上传的 MD5，直接比
- 含 `-`（分片上传）或格式不符 → 只能比大小，一致就跳过

几百页的文档站，第二次发布从分钟级掉到秒级。

## 上传顺序与"半成品窗口"

OSS 没有 rename 或原子切换，逐文件覆盖必然存在一个"新 HTML + 旧资源"的窗口。把窗口压小的办法是控制顺序：**先传所有非 HTML，再传 HTML，根 `index.html` 放在最后**。

发布中断也不会烂尾：PUT 幂等，重跑一次，已上传的会被跳过。回滚同理——`git checkout` 旧提交，重新构建、重新发布。

## `--prune` 的安全边界

删除集合永远等于 **"远端 prefix 下的对象 − 本地文件集合"**，没有任何手写路径删除的入口。另外还有三道闸：

1. 不写 `--prune` 就绝不删除
2. prefix 少于 3 段直接拒绝启动
3. 候选数量 > 本地文件数时拒绝执行（说明 prefix 或 `dist` 很可能配错），要越过必须显式 `--force`

删除前列清单，`-n` 只打印不执行。

## base 路径：最容易白屏的地方

站点挂在前缀 URL 下（`/apps/gh_pages/my-docs/`），如果构建时 `base` 还是 `/`，`index.html` 里的 `/assets/app.js` 就会 404，页面白屏。

工具不改你的构建配置，但会在上传前读根 `index.html`（前 512KB），发现 `src="/…"` 或 `href="/…"` 就打警告，并给出正确的 base：

```
warning: dist/index.html has 1 root-absolute reference(s);
         set the build base to /apps/gh_pages/my-docs/ or those assets will 404
```

正确做法是在构建配置里设 `base: '/apps/gh_pages/my-docs/'`（Vite/VitePress 的 `base`、MkDocs 的 `site_url` 路径部分、Rspress 的 `--base`）。

## 首次上线检查清单

工具之外还有三件事要做一次：

1. **静态网站托管**：控制台打开 bucket 的静态网站托管，索引文档 `index.html`、错误文档 `404.html`。工具只上传文件，不写 bucket 配置。
2. **构建 base**：等于前缀，见上一节。
3. **读权限**：如果 bucket 是公共读，"私有"只等于"URL 猜不到"——链接一经转发即全站可见。prefix 用不易猜的名字能挡搜索引擎和随手翻找；要真正的访问控制，得私有 bucket + CDN 签名（URL 鉴权），那是另一个量级的工程，不在本工具范围内。

## 退出码

| 码 | 含义 | 常见原因 |
|---|---|---|
| 0 | 成功 | — |
| 1 | OSS 调用失败 | 参数错误、对象被占用等 |
| 2 | 配置 / 本地校验失败 | 配置写错、prefix 段数不足、profile 不存在、`NoSuchBucket`、`dist` 为空 |
| 3 | 认证或权限 | `AccessDenied`、`InvalidAccessKeyId`、`SignatureDoesNotMatch` |
| 4 | 网络 / 超时 | 断网、DNS、超时 |
| 5 | `build` 命令失败 | `pnpm build` 报错、依赖没装 |

错误信息里不会出现任何密钥。

## 常见问题

**发布成功但页面白屏** → 大概率是 base 不匹配。看输出里的 base 警告，检查 `index.html` 里的资源是不是 `/assets/...`。

**中文乱码** → 确认资源是 `.html` 且 Content-Type 带 `charset=utf-8`；非标准扩展名需要在映射表里加。

**改完内容刷新还是旧的** → 本工具给的是 `no-cache`，但如果你前面套了 CDN，CDN 侧要刷新缓存。

**第二次发布没变快** → 看摘要里的 `unchanged`：ETag 只有单段上传才等于 MD5，含 `-` 的分片 ETag 只能退化为比大小，最坏情况是多传。

**`403 AccessDenied`** → profile 的 AK 对该 bucket / prefix 没有 `PutObject`、`ListObjects`、`DeleteObject` 权限。

**能不能只发布一个子目录** → 可以，`dist` 指向那个目录即可；远端结构与本地目录一一对应。

## 和 ossdep 的关系

同机还装着一个 `ossdep`，做的是"前端应用 dist 的版本化发布 + 回滚"：每次把 `versions/<v>/` 整体同步到 `latest/`，再全站改缓存头。

`static-oss-deploy` 不重复这件事：文档站的版本库是 git，URL 恒定，所以不要版本目录、不要快照、不要回滚命令。两个工具各管一类发布，配置文件名也不同（`.sod.yaml` vs `.ossdep.yaml`），不会互相覆盖。

## 这一页自己是怎么发出来的

工具本身发 OSS，这一页却发在 GitHub Pages 上——发布目标不同，套路一样：构建产物丢给平台，版本交给 git。

**本地构建**（Rspress 走 devDependencies，不再依赖全局安装）

```sh
pnpm install        # @rspress/core 2.1.6，由 pnpm-lock.yaml 锁定整棵依赖树
pnpm docs           # 预览
pnpm docs:build     # 产物 doc_build/
```

`package.json` 里三个脚本都带 `--base /static-oss-deploy/`，因为项目页挂在子路径下；base 漏了就是这个工具天天警告的那个白屏问题。

**CI**（`.github/workflows/docs.yml`，push `main` 或手动触发）

1. `actions/checkout@v4`
2. `pnpm/action-setup@v4` —— 不写 `with: version`，版本只由 `package.json` 的 `packageManager: pnpm@10.22.0` 决定
3. `actions/setup-node@v4` —— Node 22，`cache: pnpm`
4. `pnpm install --frozen-lockfile` → `pnpm docs:build`
5. `actions/configure-pages@v5` → `upload-pages-artifact@v3`（`doc_build`）→ `deploy-pages@v4`

**仓库侧配置**（一次性）

- Pages source = **GitHub Actions**：`gh api -X POST repos/aric-go/static-oss-deploy/pages -f build_type=workflow`
- 没有"Pages 未开启就跳过"的 check job。之前那版把未开启吞成成功，结果连续几次 run 全绿、站点却一直 404；现在没开就直接失败，问题暴露在 CI 里
- 地址是 <https://aric-go.github.io/static-oss-deploy/>。项目页只出现在 **仓库 owner** 的域名下，`<别的账号>.github.io/<repo>/` 永远 404

**升级 Rspress**：改 `package.json` 的版本 → `pnpm install` → 提交新的 `pnpm-lock.yaml`。版本只维护一个来源，action 里的 `with: version` 和 `packageManager` 同时存在会让 action-setup 直接以 `Multiple versions of pnpm specified` 退出。
