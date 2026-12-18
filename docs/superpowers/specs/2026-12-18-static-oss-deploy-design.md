# static-oss-deploy（CLI: `sod`）设计：把构建好的静态文档发到私有 OSS

| 项 | 值 |
|---|---|
| 日期 | 2026-12-18 |
| 状态 | 待确认 |
| 仓库 | `aric-go/static-oss-deploy`（private） |
| 二进制 | `sod`（static oss deploy），子命令 `sod deploy`（别名 `dp`） |
| 依赖 | `github.com/aliyun/aliyun-oss-go-sdk/oss`、Cobra、Viper（模板已带） |
| 参照 | 同机已装的 `ossdep`（`aliyun-oss-deploy` 仓库）与 `elp/company-site/.ossdep.yaml` |

## 1. 核心定位

**发布器，不是构建器，也不是网关。**

输入一个已经构建好的静态目录（VitePress / Rspress / MkDocs / 手写 HTML 的 `dist`），输出"这套文档现在可以从一个固定 URL 打开"。

与 `ossdep` 的分工：

| | ossdep | sod |
|---|---|---|
| 对象 | 前端应用 `dist` | 文档站构建产物 |
| 版本 | `versions/<v>/` + `latest/` 副本切换 | 无版本目录，URL 恒定指向同一位置 |
| 版本号来源 | `package.json` | 不关心 |
| 回滚 | `ossdep rollback`（服务端 copy） | `git checkout` 旧 commit 重跑 deploy |
| 构建 | 内置 `build:` / hooks | 交给 justfile 或 CI |
| 增量 | 不跳过，整站重传 | ETag/MD5 比对，未变即跳过 |
| 上线单位 | 版本 | 文件 |

`ossdep` 每次部署要把 `versions/<v>/` 整体 `sync --delete` 到 `latest/`，再对 `latest/` 下每个对象发一次 `set-meta`。文档站动辄几百上千个文件，这套动作是"每次发布都全站复制 + 全站改元数据"，而文档站根本不需要版本目录：**git 就是版本库，URL 永远是同一个**。

## 2. 目标 / 非目标

**目标**

- `sod deploy` 一条命令把 `dist` 发到 `oss://<bucket>/<prefix>/`，文件类型与编码正确（MIME + charset），不会白屏、不会乱码。
- 二次部署只上传变化的文件，几百页文档站从分钟级降到秒级。
- `--prune` 能清理远端残留，但**永远不可能删到站点前缀之外**。
- 凭据只有一条来源：本机 `aliyun` CLI 的 profile，AK/SK 不进配置文件、不进命令行参数。
- 配置 3 行，命令 1 个。

**非目标**

- 不构建、不压缩图片、不跑 hooks、不做 git 集成。
- 不做版本目录、快照、manifest、rollback、releases 列表。
- 不做 preview 环境、TTL 清理。
- 不做 CDN 刷新、不做鉴权（Basic Auth / 签名 URL / 边缘函数）。
- 不配置 OSS 静态网站托管（index/error 文档），那是首次上线时在控制台做一次的事，见 §12。
- 不提供 `verify`、`releases`、`profiles` 独立命令；`init` 只负责生成配置模板，不做任何远端操作。

## 3. 线上布局（flat）

```
oss://mt-elp-beta/apps/gh_pages/my-docs/     ← 站点根，URL 恒定
├── index.html
├── assets/app-8f2c1a.js
├── guide/
│   ├── index.html
│   └── intro.html
└── 404.html
```

本地 `dist` 的目录结构原样映射到 prefix 下，不追加任何层级、不加 `latest/`。prefix 由用户在配置里写死。

## 4. 配置

默认读仓库根的 `.sod.yaml`，`-c/--config` 可指定其他路径。

```yaml
oss: oss://mt-elp-beta/apps/gh_pages/my-docs/   # 必填：bucket + prefix
profile: mt-elp-beta                            # 可选：aliyun CLI profile，空 = current
dist: ./dist                                    # 可选：默认 ./dist
build: ""                                       # 可选：发布前执行的 shell 命令，空 = 不构建
exclude:                                        # 可选：默认值如下，写了就整表覆盖
  - "**/*.map"
  - "**/.DS_Store"
```

规则：

- 未知字段直接报错退出（防止拼错字段被静默忽略，`ossdeps` 的既有做法）。
- `oss` 必须是 `oss://`；bucket 段 3–63 位小写字母/数字/短横线；prefix 末尾自动补 `/`。
- **prefix 路径段数 ≥ 3**（如 `apps/gh_pages/my-docs`），否则拒绝启动。这条规则同时是 `--prune` 的安全边界：允许的最浅位置是 `a/b/c`，不可能配成 `apps/` 把整个共享桶当成一个站点。
- `dist` 相对路径按配置文件所在目录解析；目录不存在或扫描结果为空 → 退出码 2。
- `build` 非空时在 deploy 开始、扫描之前用 `sh -c` 执行，工作目录 = 配置文件所在目录，stdout/stderr 直接透传；非 0 退出即中止，退出码 5。`--no-build` 跳过它，用于"dist 已经是新的"场景。只做单条 build，不提供 `hooks.pre-deploy`/`post-deploy`——需要前后置逻辑时写进 build 命令本身。
- `exclude` 使用 glob，`**` 跨目录，匹配相对 `dist` 的路径；默认不排除点文件（`.nojekyll` 之类可能需要），只排除列出的模式。

不复用 `.ossdep.yaml` 这个文件名：两个二进制都在 PATH 上，同一个文件被两套语义读，早晚出事。

## 5. 凭证

只读 `~/.aliyun/config.json`：

```json
{"current": "web-assets",
 "profiles": [{"name": "mt-elp-beta", "mode": "AK",
               "access_key_id": "...", "access_key_secret": "...",
               "region_id": "cn-hangzhou"}]}
```

- `profile` 为空时取 `current`。
- `mode: AK` → 只用 AK/SK；`mode: StsToken` → 额外带 `security_token`。
- endpoint 由 `region_id` 拼出 `https://oss-<region>.aliyuncs.com`；不提供自定义 endpoint 配置。
- profile 不存在或 AK 为空 → 退出码 2，报错信息里只出现 profile 名，不打印任何密钥。

**不走 shell 调 `aliyun oss cp`**（`ossdep` 的路线）。理由：每文件一个进程、串行执行，拿不到 8 路并发和 HEAD 级别的 ETag 比对，"二次部署秒级"这个目标直接不成立；而且错误只剩文本匹配。用官方 Go SDK 直连后，认证/重试/签名都在 SDK 里，我们只需要解析一个 JSON。

## 6. deploy 流程

```
1  解析配置 + 严格校验（§4）
2  读 profile（§5），构造 OSS client
3  扫描 dist → []File{relPath, size, md5, contentType, isHTML}
     - symlink 跳过并警告；空目录忽略
4  列举远端：ListObjects(prefix, 分页 1000) → map[relPath]{size, etag}
5  生成计划：added / changed / unchanged / extra（§8）
6  base 检查：根 index.html 里的根绝对引用 → 警告（§10）
7  上传（并发 8）：先非 HTML，再 HTML，根 index.html 最后（§9）
8  --prune：删除 extra（§9 的安全规则）
9  摘要：added / changed / skipped / deleted / 上传字节 / 耗时；--dry-run 只打印计划
```

flag：

| flag | 说明 |
|---|---|
| `-n, --dry-run` | 只打印计划和将删除的清单，不调用任何写接口 |
| `--prune` | 删除远端多余对象（默认不做） |
| `--force` | 仅用于跳过 §9 的"候选数量异常"守卫 |
| `-c, --config` | 配置文件路径 |
| `-P, --profile` | 覆盖配置里的 profile |

退出码：`0` 成功；`1` OSS 调用失败；`2` 配置/本地校验失败（含 profile 缺失、`NoSuchBucket`）；`3` 认证或权限（`AccessDenied`/`InvalidAccessKeyId`/`SignatureDoesNotMatch`）；`4` 网络/超时；`5` `build` 命令失败。

## 7. MIME 与缓存

**Content-Type**：内置扩展名映射，文本类统一追加 `charset=utf-8`。

| 扩展名 | Content-Type |
|---|---|
| html, htm | `text/html; charset=utf-8` |
| css | `text/css; charset=utf-8` |
| js, mjs | `text/javascript; charset=utf-8` |
| json, map | `application/json; charset=utf-8` |
| svg | `image/svg+xml; charset=utf-8` |
| xml | `application/xml; charset=utf-8` |
| txt, md | `text/plain; charset=utf-8` |
| png / jpg / jpeg / gif / webp / avif / ico | `image/*` |
| woff / woff2 / ttf / otf / eot | `font/*` |
| pdf / wasm / mp4 / webm / mp3 / zip | 对应标准类型 |
| 其他 | `application/octet-stream`，并在摘要里列出这些文件 |

OSS 不猜类型：`.js` 落成 `octet-stream` 会被浏览器拒绝执行，`.html` 缺 `charset` 会中文乱码，两种现象都是白屏级别的难排查问题。

**Cache-Control**：v1 全站 `public, no-cache`。

`no-cache` 不是"不缓存"，是"用前必须回源验证"。OSS 对带 `If-None-Match` 的请求返回 304，带宽几乎为零，代价只是每个资源多一次 RTT。换来的是**发布完刷新就能看到新内容**，不会出现"HTML 是新的、资源还是旧的"这种最难解释的故障。等真需要提速时，再按文件名内的内容哈希对静态资源开 `immutable`（v1.1，不在本版）。

**发布顺序**：OSS 没有 rename/原子切换，逐文件覆盖必然存在"新 HTML + 旧资源"的窗口。做法是把窗口压到最小：先传所有非 HTML 文件，再传 HTML，根 `index.html` 放在最后。正常情况下危险窗口只有最后几个对象的百毫秒级；对文档站而言，这个折中足够，也不引入版本目录。

## 8. 增量判定

- 本地算 MD5（`md5` 包，边读边算）。
- 远端 ETag 去掉引号后：
  - 32 位十六进制 → 与本地 MD5 直接比较，相等即 `unchanged`；
  - 含 `-`（分片上传或服务端加密）或格式不符 → 只能比 `size`，不一致判为 `changed`，一致判为 `unchanged` 但**不做跳过承诺**（保持简单：按 size 相等跳过）。
- `unchanged` 不发请求；`changed` 用同 key 覆盖（OSS PUT 天然幂等）。
- 摘要里分别给出三类数量，便于判断"这次到底动了什么"。

## 9. `--prune` 安全规则

候选集合 = 远端 prefix 下 LIST 结果 − 本地 `relPath` 集合。删除前必须全部满足：

1. 只在显式 `--prune` 时执行；默认不删任何东西。
2. prefix 路径段数 ≥ 3（§4 已在启动时强制）。
3. **候选数量 ≤ 本地文件数**。超过说明 prefix 或 `dist` 很可能配错（指到了别人站点），直接拒绝并打印候选数/本地数；`--force` 才继续。
4. 候选清单先打印（最多 20 条 + 总数），再执行。
5. 只删对象，不删"目录标记"（以 `/` 结尾的 key 一律跳过）。

没有任何"手写路径删除"的入口，删除集合永远是"远端 − 本地"的差集。

## 10. base 路径检查

站点挂在前缀 URL 下（`/apps/gh_pages/my-docs/`），构建时的 `base` 必须与之一致，否则 `/assets/*.js` 全部 404、页面白屏。

工具不改用户的构建配置，但会在上传前读根 `index.html`（最多 512KB），用 `(?:src|href)\s*=\s*["']/(?!/)` 检测根绝对引用：

- 命中 ≥1 处 → 打印一行警告：`dist/index.html 有 N 处根绝对路径引用；本站挂在 /apps/gh_pages/my-docs/ 下，请把构建 base 设为该前缀，否则资源 404`。
- 不阻断部署（可能只是无关的外链），只警告一次。

## 11. 架构

```
main.go → cmd.Execute()
cmd/root.go         根命令（banner / welcome / help，沿用模板）
cmd/init.go         init 子命令：写 .sod.yaml（无参写骨架，有参直接填好）
cmd/deploy.go       deploy 子命令：flag、调用编排、输出摘要
internal/config/    .sod.yaml 结构体 + 严格解析 + oss URI 校验 + init 骨架（embed assets/site.yaml）
internal/profile/   读 ~/.aliyun/config.json，按名字取 AK/SK/STS/region
internal/scan/      本地扫描：exclude 匹配、MIME 映射、MD5；base 检查
internal/publish/   diff 计划、并发上传（并发 8）、HTML 排序、prune 守卫
```

内部依赖方向：`cmd → internal/{config,profile,scan,publish}`，`publish` 只认 `oss.Client` 接口（便于测试替身）与 `[]scan.File`，四个包之间无环。

不使用 `internal/osscli`（不 shell 调 aliyun CLI）。

## 12. 首次上线要做的两件事（工具之外）

1. 控制台把 bucket 的静态网站托管打开，索引文档 `index.html`、错误文档 `404.html`（工具只上传文件，不写 bucket 配置）。
2. 确认 bucket 读权限。若是公共读，本站的"私有"等同于"URL 猜不到"，建议 prefix 用不易猜的名字，并接受"链接一经转发即全站可见"；如果需要真正的访问控制，那要走私有 bucket + CDN 签名，属于另一个量级的工程，不在本工具范围内。

## 13. 测试策略

沿用项目约定：只写纯逻辑的表驱动测试，其余靠 `--dry-run` 手动验证。

| 用例 | 覆盖点 |
|---|---|
| MIME 表 | 每个扩展名 + 文本类是否带 `charset=utf-8` + 未知扩展回退 |
| exclude | `**/*.map`、`**/.DS_Store`、深路径、点文件不被误排 |
| oss URI | 协议、bucket 命名、prefix 归一化、段数 <3 拒绝 |
| ETag 比较 | 带引号、32 位 MD5、含 `-` 的分片 ETag、格式异常 |
| 计划 diff | added/changed/unchanged/extra 四类分桶 |
| prune 守卫 | 候选 > 本地数时拒绝、`--force` 放行、目录 marker 跳过 |
| base 正则 | 根绝对引用命中 / 相对路径与 `//` 协议相对不命中 |
| 上传顺序 | 非 HTML 在前、HTML 在后、根 `index.html` 最末 |

## 14. 风险与缓解

| 风险 | 缓解 |
|---|---|
| 上传中断留下半成品 | HTML 最后传，窗口压到百毫秒级；重跑一次即自愈（PUT 幂等 + 增量跳过） |
| ETag 与 MD5 不等价 | 仅在 32 位十六进制时用 ETag，其余退回 size 比较；最坏情况是多传，不会漏传 |
| prefix 配错写进别人站点 | 段数 ≥3 强制 + `--prune` 候选数守卫 + 默认不删 |
| 共享桶误删 | 删除集合只能是"远端 − 本地"，无手写路径入口 |
| SDK 大版本变更 | 只在 `internal/publish` 一处使用 SDK；隔离在单包内 |
| 静态网站托管的 404 未配置 | §12 写进 README 首屏步骤 |

## 15. 与 ossdep 对照的决策记录

| 决策 | ossdep | 本工具 | 理由 |
|---|---|---|---|
| 版本目录 | `versions/` + `latest/` | 无 | 文档的版本库是 git；`latest/` 每次全站复制 + 全站 set-meta 是纯开销 |
| 回滚 | `rollback` 服务端 copy | `git checkout` 重跑 | 零实现成本，语义更准（构建产物也能一并回退） |
| 构建 | `build:` + hooks | 不做 | `pnpm build && sod deploy` 一行 shell 足够，塞进工具会引入"构建失败要不要清 dist"的语义 |
| 缓存 | version/latest 两套 | 全站 `no-cache` | flat 布局只有一个位置；正确性优先，提速留到 v1.1 |
| 凭证 | aliyun CLI 编排 | SDK + 读 profile | 并发与 ETag 比对需要进程内调用 |
| 命令面 | 7 个 | 2 个（`init`、`deploy`）+ flag | `verify`/`releases`/`profiles` 的价值低于维护成本；`init` 只写模板，降低首次配置成本 |
