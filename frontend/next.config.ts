import type { NextConfig } from 'next';
import createNextIntlPlugin from 'next-intl/plugin';

const withNextIntl = createNextIntlPlugin('./i18n/request.ts');

const nextConfig: NextConfig = {
  output: 'standalone',
  // Mocked Playwright runs alongside the developer server during the full
  // verification gate. Keep its build lock separate so the two servers can
  // coexist without changing the production `.next` output.
  distDir: process.env.NEXT_DIST_DIR || '.next',
  allowedDevOrigins: ['127.0.0.1'],
  // 旧 IP 子路由 301 收敛到单页 query 形态（#290）：类目页 → ?tab=share&type=，
  // 讨论区列表 → ?tab=discussions、帖详情 → ?tab=discussions&d=<id>。
  // 注意：具体路由必须排在泛型 :category 之前（Next 按数组顺序取首条命中），
  // 且 :discussionId 用数字约束，避免吞掉 /discussions/new 发帖页路由
  // （next.config redirects 先于文件系统路由执行）。
  async redirects() {
    return [
      {
        source: '/ip/:ipId/discussions',
        destination: '/ip/:ipId?tab=discussions',
        permanent: true,
      },
      {
        source: '/ip/:ipId/discussions/:discussionId(\\d+)',
        destination: '/ip/:ipId?tab=discussions&d=:discussionId',
        permanent: true,
      },
      {
        source: '/ip/:ipId/:category',
        destination: '/ip/:ipId?tab=share&type=:category',
        permanent: true,
      },
      // 用户收藏集旧路由收敛为个人主页页内 tab（#508，SP-18 修复轮）。
      // statusCode 301（permanent:true 是 308，票面要求 301）。
      {
        source: '/user/:userId/collections',
        destination: '/user/:userId?tab=collections',
        statusCode: 301,
      },
      // 旧工作台 / 仪表盘路由迁移对照（docs/reference/business-rules.md、
      // docs/specs/studio.md §13.5）：redirect 桩页面删除后由配置统一承接。
      { source: '/publish', destination: '/studio/publish/original', statusCode: 301 },
      { source: '/studio', destination: '/studio/publish/original', statusCode: 301 },
      { source: '/dashboard', destination: '/studio/overview', statusCode: 301 },
      { source: '/dashboard/contents', destination: '/studio/contents', statusCode: 301 },
      { source: '/dashboard/pr-requests', destination: '/studio/pr-requests', statusCode: 301 },
      { source: '/dashboard/contributors', destination: '/studio/contributors', statusCode: 301 },
      { source: '/dashboard/tag-suggestions', destination: '/studio/tag-suggestions', statusCode: 301 },
    ];
  },
  // ExcelJS 的 xlsx 读取依赖 unzipper 0.12.5（zip-slip 修复版）。其
  // Open.s3_v3 中静态 require('@aws-sdk/client-s3')，属于未使用的可选 S3
  // 入口；项目不依赖 aws-sdk，显式忽略以免 webpack / Turbopack 解析失败
  // （生产构建走 --webpack，next dev 默认走 Turbopack，两套解析器都需声明）。
  webpack: (config) => {
    config.resolve.alias = {
      ...(config.resolve.alias ?? {}),
      '@aws-sdk/client-s3': false,
    };
    return config;
  },
  turbopack: {
    resolveAlias: {
      '@aws-sdk/client-s3': false,
    },
  },
  images: {
    remotePatterns: [
      {
        protocol: 'https',
        hostname: '*.aliyuncs.com',
      },
      {
        protocol: 'https',
        hostname: '*.oss-cn-*.aliyuncs.com',
      },
    ],
    // #430 信息流卡片快变体（overlay-motion.ts CARD_COVER_VARIANT_WIDTH）：
    // 优化器只接受白名单宽度，420 不在默认 deviceSizes → 400，须显式登记。
    deviceSizes: [420, 640, 750, 828, 1080, 1200, 1920, 2048, 3840],
  },
};

export default withNextIntl(nextConfig);
