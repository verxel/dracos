/**
 * Script: check-i18n-keys.ts
 *
 * Key-parity guard for the locale catalogs (src/lib/i18n/catalogs/*.ts).
 * en-us is the English source locale. The legacy zh-cn and vi-vn exports are
 * aliases to it and must retain the same key set for compatibility.
 * Run: npm run check:i18n
 */

import { diffKeys, flattenKeys, isInSync } from "./i18n-keys";
import { en } from "../lib/i18n/catalogs/en-us";
import { vi } from "../lib/i18n/catalogs/vi-vn";
import { zhCN } from "../lib/i18n/catalogs/zh-cn";

const LOCALES: Record<string, Record<string, string>> = {
  "zh-cn": zhCN,
  "vi-vn": vi,
};
const BASELINE = "en-us";

function preview(keys: string[]): string {
  const shown = keys.slice(0, 20).join(", ");
  return keys.length > 20 ? `${shown} …` : shown;
}

const baseline = flattenKeys(en);
let failed = false;

console.log("─".repeat(64));
console.log(`i18n key-parity check (baseline: ${BASELINE}, ${baseline.size} keys)`);
console.log("─".repeat(64));

for (const [locale, catalog] of Object.entries(LOCALES)) {
  const diff = diffKeys(baseline, flattenKeys(catalog));
  if (isInSync(diff)) {
    console.log(`[OK] ${locale} — in sync`);
    continue;
  }
  failed = true;
  console.log(`[FAIL] ${locale} — drift`);
  if (diff.missing.length) console.log(`   missing ${diff.missing.length}: ${preview(diff.missing)}`);
  if (diff.extra.length) console.log(`   extra ${diff.extra.length}: ${preview(diff.extra)}`);
}

console.log("─".repeat(64));
if (failed) {
  console.error("i18n keys drifted: align the missing/extra keys and re-run.");
  process.exit(1);
}
