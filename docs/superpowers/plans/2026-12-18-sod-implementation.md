# sod 实现计划（static-oss-deploy）

> **For agentic workers:** 按 Task 顺序执行，每个 Task 完成后 `go test ./...` 通过并立即 commit（message 英文）。完成后勾选 checkbox。

**Goal:** 实现 `sod deploy`：把构建好的静态文档发布到阿里云 OSS 的固定前缀，MIME/charset 正确、增量跳过未变文件、`--prune` 有硬边界。

**Architecture:** `cmd/deploy.go` 只做 flag 与编排；`internal/config` 解析 `.sod.yaml` 并校验 OSS URI；`internal/profile` 读 `~/.aliyun/config.json`；`internal/scan` 扫描 dist（exclude、MIME、MD5、base 检查）；`internal/publish` 负责远端 diff、并发上传、prune 守卫。SDK 只在 `internal/publish` 使用。

**Tech Stack:** Go 1.27、Cobra、Viper、`gopkg.in/yaml.v3`、`github.com/aliyun/aliyun-oss-go-sdk/oss`。

**Spec:** `docs/superpowers/specs/2026-12-18-static-oss-deploy-design.md`

**通用约定:** flag 一律 `P` 系列；包内纯逻辑写表驱动测试；错误信息里不出现 AK/SK；提交信息英文。

---

## 文件结构

```
cmd/root.go                根命令（已有，不改）
cmd/deploy.go              deploy 子命令：flag、编排、摘要、退出码
internal/config/config.go  .sod.yaml 严格解析 + OSS URI 校验 + 默认值
internal/config/config_test.go
internal/profile/profile.go  ~/.aliyun/config.json 读取（支持 AK / StsToken）
internal/profile/profile_test.go
internal/scan/scan.go      扫描、exclude glob、MIME、MD5
internal/scan/scan_test.go
internal/scan/base.go      根 index.html 根绝对引用检查
internal/scan/base_test.go
internal/publish/plan.go   远端 diff 计划 + ETag 比较
internal/publish/plan_test.go
internal/publish/upload.go 并发上传（8）+ 上传顺序
internal/publish/upload_test.go
internal/publish/oss.go    oss.Client 接口 + SDK 实现
internal/publish/prune.go  prune 候选 + 守卫
internal/publish/prune_test.go
```

---

### Task 1: internal/config — `.sod.yaml` 解析与 OSS URI 校验

- [x] `Config{OSS, Profile, Dist, Exclude}`，`Load(path)` 用 `yaml.Decoder.KnownFields(true)` 严格解析
- [x] `ParseOSS(uri)` → `Location{Bucket, Prefix}`：只认 `oss://`；bucket 3–63 位 `[a-z0-9-]`；prefix 归一化（去首尾多余 `/`，末尾补 `/`）
- [x] prefix 路径段数 < 3 → 报错（这是 `--prune` 的安全底座）
- [x] 默认值：`dist=./dist`、`exclude=["**/*.map","**/.DS_Store"]`；`dist` 相对配置文件目录解析
- [x] 测试：合法/非法 URI、未知字段、段数校验、默认值

### Task 2: internal/profile — 读 aliyun CLI profile

- [x] 读 `~/.aliyun/config.json`（`current` + `profiles[]`），`Load(name)`：`name` 为空用 `current`
- [x] 返回 AK / SK / STS token / region；`mode=StsToken` 时必须有 token；AK 为空或 profile 不存在 → 错误（只带 profile 名）
- [x] `Endpoint()` = `https://oss-<region>.aliyuncs.com`
- [x] 测试：临时目录造 JSON，覆盖 current、指定名、缺失、STS

### Task 3: internal/scan — 扫描、MIME、base 检查

- [x] `NewMatcher(patterns)`：`**` → `.*`、`*` → `[^/]*`、`?` → `[^/]`，其余转义；匹配相对路径（`/` 分隔）
- [x] `Dir(root, matcher)`：`WalkDir` 跳过 symlink（记录警告）与目录；输出 `File{RelPath, AbsPath, Size, MD5, ContentType, KnownType, IsHTML}`
- [x] `ContentType(rel)`：spec §7 的映射表，文本类带 `charset=utf-8`；未知 → `application/octet-stream`
- [x] `CheckAbsoluteRefs(root)`：读 `index.html` 前 512KB，正则 `(?:src|href)\s*=\s*["']/(?!/)` 计数
- [x] 测试：MIME 表全集、glob（`**/*.map`、深路径、点文件）、base 正命中/负命中

### Task 4: internal/publish — diff 计划、上传、prune

- [x] `Client` 接口：`List(prefix) []Object`、`Put(key, reader, size, contentType)`、`Delete(key)`；`NewOSSClient(loc, profile)` 用 SDK 实现
- [x] `BuildPlan(files, remote)` → Added/Changed/Unchanged/Extra；`SameContent(file, obj)`：ETag 去引号后 32 位 hex 比 MD5，否则比 size
- [x] `UploadOrder(files)`：非 HTML 在前，HTML 按路径深度降序（根 `index.html` 最末）
- [x] `Upload(client, files, concurrency=8)`：首个错误即取消，其余 goroutine 收尾
- [x] `PruneCandidates(plan, localCount, force)`：`Extra` 数 > 本地文件数 且未 `--force` → 拒绝；跳过 `/` 结尾 key
- [x] 测试：diff 四类分桶、ETag 四种形态、上传顺序、prune 守卫

### Task 5: cmd/deploy — 编排与摘要

- [x] `sod deploy`，别名 `dp`；flag：`-n/--dry-run`、`--prune`、`--force`、`-c/--config`、`-P/--profile`
- [x] 流程：config → profile → client → scan → list → plan → base 检查 → upload → prune → 摘要
- [x] 摘要：added/changed/unchanged/extra/字节/耗时；未知类型文件单独列出；`--dry-run` 只打印
- [x] 退出码：0 成功；1 OSS 失败；2 配置/校验；3 认证权限；4 网络（按 SDK error code 归类）
- [x] `go build ./... && go test ./...` 通过

### Task 6: 端到端验证与文档

- [x] 用真实 profile（`mt-elp-beta`，只读）对 `oss://mt-elp-beta/apps/gh_pages/sod-smoke/` 跑 `sod deploy --dry-run`，确认认证/列举/计划输出
- [x] 同步 `README.md`、`CLAUDE.md`、`__sites__/index.md` 的命令与配置说明
- [x] 确认 `--prune` 候选超过本地数量时拒绝（用一次性测试前缀验证守卫，不实际删除）

### Task 7: init 子命令

- [x] `sod init [oss-uri]`（别名 `i`）：写 `.sod.yaml`，flag `-o/--oss`、`-P/--profile`、`-d/--dist`、`-c/--config`、`-f/--force`
- [x] 无 `--oss` 且 stdin 是终端时提示输入（最多 3 次），非终端直接报错，不阻塞 CI
- [x] 已存在则拒绝覆盖，`-f` 才重写；写入前用 `ParseOSS` 校验，校验失败不落盘
- [x] 骨架 `internal/config/assets/site.yaml` 用 `go:embed` 打包，整份逐字输出（`oss` 行默认注释）
- [x] 测试：写入后可被 `Load` 读回、覆盖守卫、非法 URI 不落盘

### Task 8: build 前置命令

- [x] `.sod.yaml` 新增 `build`（可选，空 = 不构建）
- [x] deploy 在扫描前用 `sh -c` 执行，cwd = 配置文件目录，输出透传，非 0 → 退出码 5
- [x] `sod deploy --no-build` 跳过
- [x] 测试：build 成功落地文件、失败透传 stderr、deploy 在 build 失败时提前中止（不触网）
- [x] 骨架 `assets/site.yaml` 增加 `build: ""` 及注释；README / `__sites__` / spec / 退出码表同步
