export const mentionKinds = [
  { kind: "finding", label: "Finding", alias: "finding" },
  { kind: "asset", label: "Asset", alias: "asset" },
  { kind: "company", label: "Company", alias: "company" },
  { kind: "endpoint", label: "Endpoint", alias: "api" },
  { kind: "ip", label: "IP", alias: "ip" },
  { kind: "app", label: "Application", alias: "app" },
  { kind: "root_domain", label: "Domain", alias: "domain" },
  { kind: "subdomain", label: "Subdomain", alias: "subdomain" },
  { kind: "service", label: "Service", alias: "service" },
] as const;

export type MentionKind = (typeof mentionKinds)[number]["kind"];
export interface ChatMention {
  kind: MentionKind;
  id: number;
  label: string;
  description: string;
}

// Keep parsing legacy mention tokens already stored in conversations.
const LEGACY_LABEL_KIND: Record<string, MentionKind> = {
  "\u6f0f\u6d1e": "finding",
  "\u8d44\u4ea7": "asset",
  "\u4f01\u4e1a": "company",
  "\u63a5\u53e3": "endpoint",
  "\u5e94\u7528": "app",
  "\u57df\u540d": "root_domain",
  "\u5b50\u57df\u540d": "subdomain",
  "\u670d\u52a1": "service",
};

export function activeMention(value: string, caret: number) {
  const before = value.slice(0, caret);
  const start = before.lastIndexOf("@");
  if (start < 0 || (start > 0 && /[\w.+/-]/.test(before[start - 1]))) return null;
  const query = before.slice(start + 1);
  if (/[[\]\r\n@]/.test(query) || query.length > 220) return null;
  return { start, end: caret, query };
}

export function mentionSearch(query: string) {
  const text = query.trimStart().toLowerCase();
  for (const item of mentionKinds) {
    for (const alias of [item.label.toLowerCase(), item.alias]) {
      if (text === alias || text.startsWith(`${alias} `) || (/[^a-z]/.test(alias) && text.startsWith(alias))) {
        return { kind: item.kind, query: query.trimStart().slice(alias.length).trim(), categories: [] };
      }
    }
  }
  const categories = mentionKinds.filter(
    (item) => item.label.toLowerCase().startsWith(text) || item.alias.startsWith(text),
  );
  return { kind: "" as const, query: query.trim(), categories };
}

export function getMentionKindLabel(kind: string, t?: (k: string) => string): string {
  if (t) {
    const key = `chat.mention.kind.${kind}`;
    const val = t(key);
    if (val && val !== key) return val;
  }
  return mentionKinds.find((entry) => entry.kind === kind)?.label ?? kind;
}

export function mentionToken(item: ChatMention) {
  const kind = mentionKinds.find((entry) => entry.kind === item.kind)?.label ?? "Asset";
  const label = item.label
    .replace(/[[\]]/g, (char) => (char === "[" ? "(" : ")"))
    .replace(/\s+/g, " ")
    .slice(0, 100);
  return `@[${kind}#${item.id} ${label}]`;
}

const labelsPattern = [...mentionKinds.map((entry) => entry.label), ...Object.keys(LEGACY_LABEL_KIND)]
  .map((label) => label.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"))
  .join("|");
const mentionTokenPattern = new RegExp(`@\\[(${labelsPattern})#([0-9]+)(?: ([^\\]\\r\\n]*))?\\]`, "g");

export function selectedMentions(value: string, t?: (k: string) => string) {
  return [...value.matchAll(mentionTokenPattern)].map((match) => {
    const rawKind = match[1];
    const kind = mentionKinds.find((entry) => entry.label === rawKind)?.kind ?? LEGACY_LABEL_KIND[rawKind];
    const localizedKind = kind ? getMentionKindLabel(kind, t) : rawKind;
    return {
      token: match[0],
      label: `${localizedKind} #${match[2]}${match[3] ? ` · ${match[3]}` : ""}`,
      start: match.index,
    };
  });
}
