import type { NewAssetType } from "@/lib/types";

const ASSET_TYPE_LABELS: Record<NewAssetType, string> = {
  app: "Application",
  endpoint: "Endpoint",
  ip: "IP",
  root_domain: "Root domain",
  service: "Service",
  subdomain: "Subdomain",
};

const TASK_ASSET_SOURCE_LABELS: Record<string, string> = {
  agent: "Discovered by Agent",
  anchor: "Blackboard anchor",
  api: "Asset API",
  company: "Company association",
  legacy: "Legacy association",
  manual: "Added manually",
  system: "System association",
  task: "Task initialization",
};

export function taskAssetTypeLabel(type: NewAssetType, t?: (k: string) => string): string {
  if (t) {
    const key = `assets.type.${type}`;
    const val = t(key);
    if (val && val !== key) return val;
  }
  return ASSET_TYPE_LABELS[type] ?? type;
}

export function taskAssetSourceLabel(source: string, t?: (k: string) => string): string {
  if (t) {
    const key = `tasks.assetSource.${source}`;
    const val = t(key);
    if (val && val !== key) return val;
  }
  return TASK_ASSET_SOURCE_LABELS[source] ?? source;
}
