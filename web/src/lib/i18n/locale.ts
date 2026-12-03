/**
 * DRACOS ships an English-only interface. Legacy locale identifiers remain
 * accepted and normalize to en-US so existing browser preferences keep working.
 */

export const LOCALE_OPTIONS = [
  { value: "en-US", nativeLabel: "English", englishLabel: "English" },
] as const;

export const LOCALE_VALUES = LOCALE_OPTIONS.map((o) => o.value);

export type Locale = (typeof LOCALE_VALUES)[number];

export const DEFAULT_LOCALE: Locale = "en-US";

/**
 * All message keys and values are authored in English.
 */
export const SOURCE_LOCALE: Locale = "en-US";

export function isLocale(value: unknown): value is Locale {
  return typeof value === "string" && (LOCALE_VALUES as readonly string[]).includes(value);
}

export function resolveLocale(value: unknown): Locale {
  if (value === "en-US" || value === "en") return "en-US";
  // Legacy zh-CN / vi-VN / vi values resolve to the sole interface locale.
  return DEFAULT_LOCALE;
}

export function getLocaleOption(locale: Locale) {
  return LOCALE_OPTIONS.find((o) => o.value === locale) ?? LOCALE_OPTIONS[0];
}

/**
 * BCP-47 tag used for `<html lang>` and for `Intl.*` formatting.
 */
export function toBcp47(locale: Locale): string {
  return locale;
}
