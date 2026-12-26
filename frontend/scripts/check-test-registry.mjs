import { readdir, readFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const configFiles = [
  "playwright.mocked.config.ts",
  "playwright.cross-stack.config.ts",
  "playwright.t81.config.ts",
  "playwright.config.ts",
];

const testMatchPattern = /testMatch\s*:\s*\[([^\]]*)\]/s;
const quotedPattern = /["']([^"']+)["']/g;

function normalizePath(filePath) {
  return filePath.replaceAll("\\", "/");
}

function globToRegExp(pattern) {
  let regex = "";
  for (let i = 0; i < pattern.length; i += 1) {
    const char = pattern[i];
    if (char === "*") {
      if (pattern[i + 1] === "*") {
        if (pattern[i + 2] === "/") {
          regex += "(?:.*/)?";
          i += 2;
        } else {
          regex += ".*";
          i += 1;
        }
      } else {
        regex += "[^/]*";
      }
    } else if (char === "?") {
      regex += "[^/]";
    } else {
      regex += char.replace(/[.+^${}()|[\]\\]/g, "\\$&");
    }
  }
  return new RegExp(`^${regex}$`);
}

export async function readConfigTestMatches(root) {
  const configs = [];
  for (const file of configFiles) {
    let content;
    try {
      content = await readFile(path.join(root, file), "utf8");
    } catch {
      continue;
    }
    const match = content.match(testMatchPattern);
    if (!match) {
      continue;
    }
    const patterns = [...match[1].matchAll(quotedPattern)].map((entry) => entry[1]);
    configs.push({ file, patterns });
  }
  return configs;
}

export async function discoverSpecFiles(root) {
  const e2eDir = path.join(root, "e2e");
  const specs = [];
  async function visit(directory) {
    const entries = await readdir(directory, { withFileTypes: true });
    for (const entry of entries) {
      const entryPath = path.join(directory, entry.name);
      if (entry.isDirectory()) {
        await visit(entryPath);
      } else if (entry.isFile() && entry.name.endsWith(".spec.ts")) {
        specs.push(normalizePath(path.relative(e2eDir, entryPath)));
      }
    }
  }
  await visit(e2eDir);
  return specs.sort();
}

export async function buildTestRegistry(root) {
  const configs = await readConfigTestMatches(root);
  const specs = await discoverSpecFiles(root);
  const compiled = configs.map((config) => ({
    ...config,
    matchers: config.patterns.map(globToRegExp),
  }));
  const entries = specs.map((spec) => ({
    spec,
    matchedBy: compiled
      .filter((config) => config.matchers.some((matcher) => matcher.test(spec)))
      .map((config) => config.file),
  }));
  return {
    configs,
    entries,
    total: entries.length,
    matched: entries.filter((entry) => entry.matchedBy.length > 0).length,
    unmatched: entries.filter((entry) => entry.matchedBy.length === 0).map((entry) => entry.spec),
  };
}

export function formatRegistryReport(registry) {
  const lines = [];
  for (const config of registry.configs) {
    lines.push(`config ${config.file}: ${config.patterns.join(", ")}`);
  }
  for (const entry of registry.entries) {
    lines.push(`spec ${entry.spec}: ${entry.matchedBy.length > 0 ? entry.matchedBy.join(", ") : "UNMATCHED"}`);
  }
  lines.push(`spec total = ${registry.total}, matched = ${registry.matched}`);
  return lines.join("\n");
}

async function main() {
  const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
  const registry = await buildTestRegistry(root);
  console.log(formatRegistryReport(registry));
  if (registry.unmatched.length > 0) {
    console.error(`unmatched Playwright specs: ${registry.unmatched.join(", ")}`);
    process.exitCode = 1;
  }
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  await main();
}
