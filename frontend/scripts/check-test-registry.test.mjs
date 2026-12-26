import assert from "node:assert/strict";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { buildTestRegistry, formatRegistryReport } from "./check-test-registry.mjs";

const realFrontendRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");

async function withRegistryFixture(files, run) {
  const root = await mkdtemp(path.join(os.tmpdir(), "omnicraft-test-registry-"));
  try {
    for (const [relativePath, content] of Object.entries(files)) {
      const filePath = path.join(root, relativePath);
      await mkdir(path.dirname(filePath), { recursive: true });
      await writeFile(filePath, content, "utf8");
    }
    await run(root);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
}

test("registry matches nested and top-level specs against testMatch globs", async () => {
  await withRegistryFixture(
    {
      "playwright.mocked.config.ts": `export default { testMatch: ["**/contract-smoke.spec.ts", "**/*.mock.spec.ts"] };`,
      "playwright.cross-stack.config.ts": `export default { testMatch: ["**/*.integration.spec.ts"] };`,
      "playwright.config.ts": `export { default } from "./playwright.cross-stack.config";`,
      "e2e/a.mock.spec.ts": "",
      "e2e/nested/b.mock.spec.ts": "",
      "e2e/c.integration.spec.ts": "",
      "e2e/legacy.spec.ts": "",
    },
    async (root) => {
      const registry = await buildTestRegistry(root);
      assert.equal(registry.total, 4);
      assert.equal(registry.matched, 3);
      assert.deepEqual(registry.unmatched, ["legacy.spec.ts"]);
      const report = formatRegistryReport(registry);
      assert.match(report, /spec total = 4, matched = 3/);
      assert.match(report, /spec legacy\.spec\.ts: UNMATCHED/);
    },
  );
});

test("registry report is deterministic and config delegation has no testMatch", async () => {
  await withRegistryFixture(
    {
      "playwright.mocked.config.ts": `export default { testMatch: ["**/*.mock.spec.ts"] };`,
      "playwright.config.ts": `export { default } from "./playwright.mocked.config";`,
      "e2e/a.mock.spec.ts": "",
    },
    async (root) => {
      const first = formatRegistryReport(await buildTestRegistry(root));
      const second = formatRegistryReport(await buildTestRegistry(root));
      assert.equal(first, second);
      assert.match(first, /spec a\.mock\.spec\.ts: playwright\.mocked\.config\.ts/);
    },
  );
});

test("every e2e spec in the repository is matched by a Playwright configuration", async () => {
  const registry = await buildTestRegistry(realFrontendRoot);
  assert.deepEqual(registry.unmatched, [], formatRegistryReport(registry));
  assert.ok(registry.total > 0);
  assert.equal(registry.total, registry.matched);
});
