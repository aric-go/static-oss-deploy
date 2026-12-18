---
title: 'static-oss-deploy'
description: 'GitHub Pages style static hosting for private docs on Aliyun OSS buckets.'
---

# sod / static-oss-deploy

把已经构建好的静态目录发布到阿里云 OSS 的固定前缀，做出 GitHub Pages 风格的私有文档站。

```sh
just macos-build && just macos-link
sod deploy
```

## 配置

项目根的 `.sod.yaml`：

```yaml
oss: oss://mt-elp-beta/apps/gh_pages/my-docs/
profile: mt-elp-beta
dist: ./dist
```

- `oss`：bucket + prefix 一体，prefix 至少 3 段
- `profile`：`~/.aliyun/config.json` 里的 profile，空则用 `current`
- `dist`：构建产物目录，默认 `./dist`
- `exclude`：默认 `["**/*.map", "**/.DS_Store"]`，写 `[]` 关闭

未知字段会直接报错。

## 命令

```sh
sod deploy              # 发布
sod deploy -n           # dry-run
sod deploy -p           # 删除远端残留
sod deploy -f -p        # 跳过 prune 数量守卫
sod deploy -P env-luca  # 覆盖 profile
```

## 行为

- Content-Type 按扩展名映射，文本类带 `charset=utf-8`
- Cache-Control 全站 `public, no-cache`
- 未变文件按 ETag/MD5 跳过
- 非 HTML 先传，根 `index.html` 最后
- `--prune` 只删"远端有、本地没有"的对象

## 首次上线

1. 打开 bucket 的静态网站托管（`index.html` / `404.html`）
2. 站点构建 `base` 等于前缀，如 `/apps/gh_pages/my-docs/`
3. 公共读 bucket 下，"私有"只等于"URL 猜不到"

## 退出码

| 码 | 含义 |
|---|---|
| 0 | 成功 |
| 1 | OSS 调用失败 |
| 2 | 配置 / 本地校验失败 |
| 3 | 认证或权限 |
| 4 | 网络 / 超时 |
