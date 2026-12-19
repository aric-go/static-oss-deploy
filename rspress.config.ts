import * as path from 'node:path';
import { defineConfig } from '@rspress/core';

// base 只在这里定义一处：默认项目页路径，可用 DOC_BASE 覆盖（本地想看根路径预览时用 /）
const BASE = process.env.DOC_BASE || '/static-oss-deploy/';
// 配置文件在仓库根，文档源（mdx / 静态资源）统一放在 __sites__/
const SITE_ROOT = path.resolve(process.cwd(), '__sites__');

export default defineConfig({
  root: SITE_ROOT,
  title: 'sod',
  description: '把构建好的静态目录发布到阿里云 OSS 前缀 — GitHub Pages 风格的私有文档站。',
  lang: 'zh',
  base: BASE,
  themeConfig: {
    nav: [
      { text: '指南', link: '/' },
      { text: '快速开始', link: '/quick-start' },
      {
        text: '命令',
        items: [
          { text: '命令总览', link: '/commands/' },
          { text: 'init · 初始化', link: '/commands/init' },
          { text: 'deploy · 发布', link: '/commands/deploy' },
        ],
      },
      { text: '原理', link: '/how-it-works' },
      { text: '配置', link: '/configuration' },
    ],
    // 显式定义 sidebar：一旦配置 nav，Rspress 不再从 _meta.json 自动生成侧边栏。
    sidebar: {
      '/': [
        { sectionHeaderText: '开始' },
        { text: '介绍', link: '/' },
        { text: '快速开始', link: '/quick-start' },
        { sectionHeaderText: '命令参考' },
        { text: '总览', link: '/commands/' },
        {
          text: '命令',
          collapsible: true,
          collapsed: false,
          items: [
            { text: 'init · 初始化', link: '/commands/init' },
            { text: 'deploy · 发布', link: '/commands/deploy' },
          ],
        },
        { sectionHeaderText: '指南' },
        { text: '发布时发生了什么', link: '/how-it-works' },
        { text: '工作流', link: '/workflows' },
        { text: '配置', link: '/configuration' },
        { text: '常见问题', link: '/faq' },
        { text: '文档站', link: '/docs-site' },
      ],
    },
    socialLinks: [
      {
        icon: 'github',
        mode: 'link',
        content: 'https://github.com/aric-go/static-oss-deploy',
      },
    ],
  },
});
