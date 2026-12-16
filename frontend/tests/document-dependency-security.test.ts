import assert from "node:assert/strict";
import { createRequire } from "node:module";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { Readable, Writable } from "node:stream";
import test from "node:test";
import { fileURLToPath } from "node:url";

import createDOMPurify from "dompurify";
import { JSDOM } from "jsdom";

/**
 * #1081 安全回归 seam：富文本 sanitizer 依赖（DOMPurify）与表格依赖
 * （ExcelJS → unzipper/uuid）的已修复版本、可复现公告行为与读写兼容性。
 * 版本契约以 package-lock.json 为源，行为契约直接调用依赖公开 API。
 */

const require = createRequire(import.meta.url);
const testDir = path.dirname(fileURLToPath(import.meta.url));
const lockPath = path.resolve(testDir, "..", "package-lock.json");

function parseVersion(version: string): number[] {
  return version.split(/[^0-9]+/).filter(Boolean).slice(0, 3).map(Number);
}

function atLeast(version: string, minimum: string): boolean {
  const a = parseVersion(version);
  const b = parseVersion(minimum);
  for (let i = 0; i < Math.max(a.length, b.length); i += 1) {
    const diff = (a[i] ?? 0) - (b[i] ?? 0);
    if (diff !== 0) return diff > 0;
  }
  return true;
}

function lockedVersions(packageName: string): string[] {
  const lock = JSON.parse(readFileSync(lockPath, "utf8")) as {
    packages?: Record<string, { version?: string }>;
  };
  const suffix = `node_modules/${packageName}`;
  return Object.entries(lock.packages ?? {})
    .filter(([key]) => key === suffix || key.endsWith(`/${suffix}`))
    .map(([, value]) => value.version)
    .filter((version): version is string => typeof version === "string");
}

test("locked frontend rich-text/table deps are at or above fixed versions", () => {
  const expectations: Array<[string, string]> = [
    ["dompurify", "3.5.1"],
    ["unzipper", "0.12.5"],
    ["uuid", "11.1.1"],
  ];
  for (const [name, minimum] of expectations) {
    const versions = lockedVersions(name);
    assert.ok(versions.length > 0, `${name} must be present in package-lock.json`);
    for (const version of versions) {
      assert.ok(
        atLeast(version, minimum),
        `${name}@${version} must be >= ${minimum} (vulnerable lock entry remains)`,
      );
    }
  }
});

test("next.config ignores unzipper's unused S3 require for webpack and turbopack", () => {
  const source = readFileSync(path.resolve(testDir, "..", "next.config.ts"), "utf8");
  const webpackStart = source.indexOf("webpack:");
  const turbopackStart = source.indexOf("turbopack:");
  const imagesStart = source.indexOf("images:");
  assert.ok(webpackStart >= 0 && turbopackStart > webpackStart && imagesStart > turbopackStart);
  const alias = /['"]@aws-sdk\/client-s3['"]\s*:\s*false/;
  assert.match(
    source.slice(webpackStart, turbopackStart),
    alias,
    "webpack config must alias the unused optional @aws-sdk/client-s3 import to false",
  );
  assert.match(
    source.slice(turbopackStart, imagesStart),
    alias,
    "turbopack config must alias the unused optional @aws-sdk/client-s3 import to false",
  );
});

test("DOMPurify SAFE_FOR_TEMPLATES output never reassembles a template expression after reparse", () => {
  const dom = new JSDOM("<!doctype html><html><body></body></html>", { url: "http://localhost/" });
  const purify = createDOMPurify(dom.window as unknown as Parameters<typeof createDOMPurify>[0]);
  const payload = "<form><div>{</form><form>{constructor.constructor('alert(1)')()}</form>}";
  const clean = purify.sanitize(payload, { SAFE_FOR_TEMPLATES: true });
  const host = dom.window.document.createElement("div");
  host.innerHTML = clean;
  assert.ok(
    !/\{\{[\s\S]*\}\}/.test(host.textContent ?? ""),
    `sanitized markup must not reassemble into {{...}} on reparse; got ${JSON.stringify(host.textContent)}`,
  );
});

function crc32(data: Buffer): number {
  let crc = 0xffffffff;
  for (const byte of data) {
    crc ^= byte;
    for (let bit = 0; bit < 8; bit += 1) {
      crc = (crc >>> 1) ^ (0xedb88320 & -(crc & 1));
    }
  }
  return (crc ^ 0xffffffff) >>> 0;
}

/** Minimal stored-entry ZIP writer for zip-slip regression fixtures. */
function buildSingleEntryZip(entryName: string, content: string): Buffer {
  const name = Buffer.from(entryName, "utf8");
  const data = Buffer.from(content, "utf8");
  const crc = crc32(data);

  const local = Buffer.alloc(30);
  local.writeUInt32LE(0x04034b50, 0);
  local.writeUInt16LE(20, 4);
  local.writeUInt32LE(crc, 14);
  local.writeUInt32LE(data.length, 18);
  local.writeUInt32LE(data.length, 22);
  local.writeUInt16LE(name.length, 26);

  const central = Buffer.alloc(46);
  central.writeUInt32LE(0x02014b50, 0);
  central.writeUInt16LE(20, 4);
  central.writeUInt16LE(20, 6);
  central.writeUInt32LE(crc, 16);
  central.writeUInt32LE(data.length, 20);
  central.writeUInt32LE(data.length, 24);
  central.writeUInt16LE(name.length, 28);
  central.writeUInt32LE(0, 42);

  const centralOffset = local.length + name.length + data.length;
  const centralSize = central.length + name.length;

  const eocd = Buffer.alloc(22);
  eocd.writeUInt32LE(0x06054b50, 0);
  eocd.writeUInt16LE(1, 8);
  eocd.writeUInt16LE(1, 10);
  eocd.writeUInt32LE(centralSize, 12);
  eocd.writeUInt32LE(centralOffset, 16);

  return Buffer.concat([local, name, data, central, name, eocd]);
}

function extractZip(extract: (options: { path: string }) => Writable, zip: Buffer, destination: string): Promise<void> {
  return new Promise((resolve) => {
    const parser = extract({ path: destination });
    let settled = false;
    const finish = () => {
      if (settled) return;
      settled = true;
      clearTimeout(timer);
      resolve();
    };
    const timer = setTimeout(finish, 3000);
    parser.on("close", finish);
    parser.on("error", finish);
    Readable.from([zip]).pipe(parser);
  });
}

type UnzipperModule = {
  Extract: (options: { path: string }) => Writable;
};

function loadUnzipper(): UnzipperModule {
  return require("unzipper") as UnzipperModule;
}

async function withExtractionRoot(
  prefix: string,
  run: (root: string, destination: string) => Promise<void>,
): Promise<void> {
  const root = mkdtempSync(path.join(tmpdir(), prefix));
  try {
    const destination = path.join(root, "dest");
    mkdirSync(destination);
    await run(root, destination);
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
}

test("unzipper blocks sibling-prefix zip-slip write outside extraction root", async () => {
  const unzipper = loadUnzipper();
  await withExtractionRoot("omnicraft-unzipper-slip-", async (root, destination) => {
    const zip = buildSingleEntryZip("../dest-evil/escaped.txt", "pwned");
    await extractZip((options) => unzipper.Extract(options), zip, destination);
    const escaped = path.join(root, "dest-evil", "escaped.txt");
    assert.equal(existsSync(escaped), false, "zip entry must not escape into a sibling prefix directory");
  });
});

test("unzipper still extracts legitimate entries inside extraction root", async () => {
  const unzipper = loadUnzipper();
  await withExtractionRoot("omnicraft-unzipper-ok-", async (_root, destination) => {
    const zip = buildSingleEntryZip("nested/ok.txt", "hello");
    await extractZip((options) => unzipper.Extract(options), zip, destination);
    assert.equal(readFileSync(path.join(destination, "nested", "ok.txt"), "utf8"), "hello");
  });
});

test("ExcelJS reads and writes xlsx roundtrip with overridden transitive deps", async () => {
  const ExcelJS = require("exceljs") as typeof import("exceljs");
  const uuid = require("uuid") as { v4: () => string };
  assert.match(uuid.v4(), /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i);

  const workbook = new ExcelJS.Workbook();
  const sheet = workbook.addWorksheet("数据表");
  sheet.addRow(["名称", "数量", "说明"]);
  sheet.addRow(["bracket", 2, "first"]);
  sheet.getCell("C2").value = { richText: [{ text: "first " }, { text: "rich" }] };
  sheet.getCell("D1").value = { formula: "B2*2", result: 4 };
  const buffer = await workbook.xlsx.writeBuffer();

  const loaded = new ExcelJS.Workbook();
  await loaded.xlsx.load(buffer as ArrayBuffer);
  const loadedSheet = loaded.getWorksheet("数据表");
  assert.ok(loadedSheet, "sheet name survives write/read roundtrip");
  assert.equal(loadedSheet.getCell("A2").value, "bracket");
  assert.equal(loadedSheet.getCell("B2").value, 2);
  const rich = loadedSheet.getCell("C2").value as { richText?: Array<{ text: string }> };
  assert.equal((rich.richText ?? []).map((part) => part.text).join(""), "first rich");
  assert.deepEqual(loadedSheet.getCell("D1").value, { formula: "B2*2", result: 4 });
});

test("ExcelJS streaming writer (archiver path) still commits readable xlsx", async () => {
  const ExcelJS = require("exceljs") as typeof import("exceljs");
  const { PassThrough } = await import("node:stream");
  const output = new PassThrough();
  const chunks: Buffer[] = [];
  output.on("data", (chunk: Buffer) => chunks.push(chunk));

  const writer = new ExcelJS.stream.xlsx.WorkbookWriter({ stream: output });
  const worksheet = writer.addWorksheet("导出");
  worksheet.addRow(["列名", "值"]).commit();
  worksheet.commit();
  await writer.commit();
  await new Promise((resolve) => setTimeout(resolve, 50));

  const loaded = new ExcelJS.Workbook();
  await loaded.xlsx.load(Buffer.concat(chunks) as unknown as ArrayBuffer);
  const loadedSheet = loaded.getWorksheet("导出");
  assert.equal(loadedSheet?.getCell("A1").value, "列名");
  assert.equal(loadedSheet?.getCell("B1").value, "值");
});
