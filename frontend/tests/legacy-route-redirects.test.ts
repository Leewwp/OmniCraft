import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

/**
 * #1070: 旧工作台路由的 redirect 桩页面删除后，301 迁移对照由 next.config.ts
 * 统一承接（docs/reference/business-rules.md、docs/specs/studio.md §13.5）。
 * 同时确保已登记的死资产不再回归。
 */

const frontendRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");

const legacyRedirects: Array<{ source: string; destination: string }> = [
  { source: "/publish", destination: "/studio/publish/original" },
  { source: "/studio", destination: "/studio/publish/original" },
  { source: "/dashboard", destination: "/studio/overview" },
  { source: "/dashboard/contents", destination: "/studio/contents" },
  { source: "/dashboard/pr-requests", destination: "/studio/pr-requests" },
  { source: "/dashboard/contributors", destination: "/studio/contributors" },
  { source: "/dashboard/tag-suggestions", destination: "/studio/tag-suggestions" },
];

function redirectBlock(nextConfig: string, source: string): string {
  const pattern = new RegExp(
    `\\{[^{}]*source:\\s*["']${source.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}["'][^{}]*\\}`,
    "s",
  );
  const match = nextConfig.match(pattern);
  assert.ok(match, `next.config.ts is missing a redirect for ${source}`);
  return match[0];
}

test("legacy studio and dashboard routes are served by next.config 301 redirects", () => {
  const nextConfig = readFileSync(path.join(frontendRoot, "next.config.ts"), "utf8");
  for (const { source, destination } of legacyRedirects) {
    const block = redirectBlock(nextConfig, source);
    assert.match(block, new RegExp(`destination:\\s*["']${destination.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}["']`), source);
    assert.match(block, /statusCode:\s*301/, `${source} must use statusCode: 301`);
  }
});

test("removed redirect stub pages and dead assets stay deleted", () => {
  const removed = [
    "app/(protected)/(headered)/dashboard/page.tsx",
    "app/(protected)/(headered)/dashboard/contents/page.tsx",
    "app/(protected)/(headered)/dashboard/contributors/page.tsx",
    "app/(protected)/(headered)/dashboard/pr-requests/page.tsx",
    "app/(protected)/(headered)/dashboard/tag-suggestions/page.tsx",
    "app/(protected)/(headered)/publish/page.tsx",
    "app/(protected)/(headered)/studio/page.tsx",
    "lib/cache.ts",
    "lib/agent-context.ts",
    "public/design-concept.html",
    "public/design-concept-original.html",
    "public/design-concept-original-detail.html",
    "public/design-concept-fanwork.html",
    "public/design-concept-fanwork-detail.html",
  ];
  for (const relativePath of removed) {
    assert.equal(existsSync(path.join(frontendRoot, relativePath)), false, `${relativePath} should stay removed`);
  }
});
