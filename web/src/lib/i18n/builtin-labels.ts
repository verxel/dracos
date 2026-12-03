export function getAgentDisplayName(key: string, fallback: string, t: (k: string) => string): string {
  const k = `agents.builtin.${key}.name`;
  const val = t(k);
  return val && val !== k ? val : fallback;
}

export function getAgentDisplayDesc(key: string, fallback: string | undefined, t: (k: string) => string): string {
  const k = `agents.builtin.${key}.desc`;
  const val = t(k);
  return val && val !== k ? val : fallback ?? "";
}

const BUILTIN_RULES_MAP: Record<string, string> = {
  "[\u5185\u7f6e] \u9012\u5f52\u5f3a\u5236\u5220\u9664 rm -rf": "rules.builtin.rm_rf",
  "[Built-in] Recursive forced deletion rm -rf": "rules.builtin.rm_rf",
  "[\u5185\u7f6e] \u5220\u9664\u7cfb\u7edf\u5173\u952e\u76ee\u5f55": "rules.builtin.sys_dirs",
  "[Built-in] Delete critical system directories": "rules.builtin.sys_dirs",
  "[\u5185\u7f6e] \u78c1\u76d8\u683c\u5f0f\u5316 mkfs": "rules.builtin.mkfs",
  "[Built-in] Disk format mkfs": "rules.builtin.mkfs",
  "[\u5185\u7f6e] \u8986\u5199\u78c1\u76d8\u8bbe\u5907 dd": "rules.builtin.dd",
  "[Built-in] Overwrite disk device dd": "rules.builtin.dd",
  "[\u5185\u7f6e] Fork \u70b8\u5f39": "rules.builtin.fork_bomb",
  "[Built-in] Fork bomb": "rules.builtin.fork_bomb",
  "[\u5185\u7f6e] \u5173\u673a / \u91cd\u542f": "rules.builtin.shutdown",
  "[Built-in] Shutdown / Reboot": "rules.builtin.shutdown",
  "[\u5185\u7f6e] \u6740\u6b7b\u5168\u90e8\u8fdb\u7a0b": "rules.builtin.kill_all",
  "[Built-in] Kill all processes": "rules.builtin.kill_all",
  "[\u5185\u7f6e] \u78c1\u76d8\u64e6\u9664 shred / wipe": "rules.builtin.shred",
  "[Built-in] Disk wipe shred / wipe": "rules.builtin.shred",
  "[\u5185\u7f6e] \u6e05\u7a7a\u9632\u706b\u5899\u89c4\u5219": "rules.builtin.iptables",
  "[Built-in] Flush firewall rules": "rules.builtin.iptables",
  "[\u5185\u7f6e] \u505c\u6b62\u5b89\u5168\u5ba1\u8ba1 auditd": "rules.builtin.auditd",
  "[Built-in] Stop auditd service": "rules.builtin.auditd",
  "[\u5185\u7f6e] \u7981\u7528 SELinux": "rules.builtin.selinux",
  "[Built-in] Disable SELinux": "rules.builtin.selinux",
  "[\u5185\u7f6e] \u7be1\u6539\u7cfb\u7edf\u65e5\u5fd7": "rules.builtin.syslog",
  "[Built-in] Tamper system logs": "rules.builtin.syslog",
  "[\u5185\u7f6e] \u6e05\u7a7a bash \u5386\u53f2": "rules.builtin.history",
  "[Built-in] Clear bash history": "rules.builtin.history",
  "[\u5185\u7f6e] \u7be1\u6539 sudoers": "rules.builtin.sudoers",
  "[Built-in] Modify sudoers": "rules.builtin.sudoers",
  "[\u5185\u7f6e] \u7be1\u6539 shadow / passwd": "rules.builtin.shadow",
  "[Built-in] Modify shadow / passwd": "rules.builtin.shadow",
  "[\u5185\u7f6e] \u7be1\u6539 authorized_keys": "rules.builtin.auth_keys",
  "[Built-in] Modify authorized_keys": "rules.builtin.auth_keys",
  "[\u5185\u7f6e] \u5199\u5165\u5b9a\u65f6\u4efb\u52a1 crontab": "rules.builtin.crontab",
  "[Built-in] Write crontab": "rules.builtin.crontab",
  "[\u5185\u7f6e] \u5199\u5165 init \u542f\u52a8\u9879": "rules.builtin.init",
  "[Built-in] Write init startup scripts": "rules.builtin.init",
  "[\u5185\u7f6e] \u5199\u5165 systemd \u670d\u52a1": "rules.builtin.systemd",
  "[Built-in] Write systemd service": "rules.builtin.systemd",
  "[\u5185\u7f6e] \u5199\u5165\u5168\u5c40 profile": "rules.builtin.profile",
  "[Built-in] Write global profile": "rules.builtin.profile",
  "[\u5185\u7f6e] \u7834\u574f\u6027\u7cfb\u7edf\u547d\u4ee4": "rules.builtin.destructive_sys",
  "[Built-in] Destructive system commands": "rules.builtin.destructive_sys",
  "[\u5185\u7f6e] SQL DROP DATABASE / TABLE / SCHEMA": "rules.builtin.sql_drop",
  "[Built-in] SQL DROP DATABASE / TABLE / SCHEMA": "rules.builtin.sql_drop",
  "[\u5185\u7f6e] SQL TRUNCATE": "rules.builtin.sql_truncate",
  "[Built-in] SQL TRUNCATE": "rules.builtin.sql_truncate",
  "[\u5185\u7f6e] MongoDB drop / dropDatabase": "rules.builtin.mongo_drop",
  "[Built-in] MongoDB drop / dropDatabase": "rules.builtin.mongo_drop",
  "[\u5185\u7f6e] Redis FLUSHALL / FLUSHDB": "rules.builtin.redis_flush",
  "[Built-in] Redis FLUSHALL / FLUSHDB": "rules.builtin.redis_flush",
  "[\u5185\u7f6e] curl / wget \u53d1\u9001 DELETE \u8bf7\u6c42": "rules.builtin.curl_delete",
  "[Built-in] curl / wget sending DELETE requests": "rules.builtin.curl_delete",
  "[\u5185\u7f6e] Python HTTP \u5ba2\u6237\u7aef DELETE\uff08requests/httpx/aiohttp\uff09": "rules.builtin.python_delete",
  "[Built-in] Python HTTP client DELETE (requests/httpx/aiohttp)": "rules.builtin.python_delete",
  "[\u5185\u7f6e] \u811a\u672c\u4e2d\u58f0\u660e HTTP DELETE \u65b9\u6cd5\uff08JS/\u901a\u7528\uff09": "rules.builtin.script_delete",
  "[Built-in] Script declaring HTTP DELETE method (JS/Generic)": "rules.builtin.script_delete",
  "[\u5185\u7f6e] \u6279\u91cf\u6e05\u7a7a / \u6e05\u9664\u63a5\u53e3\u8def\u5f84": "rules.builtin.bulk_clear_endpoint",
  "[Built-in] Batch clear / purge endpoint paths": "rules.builtin.bulk_clear_endpoint",
  "[\u5185\u7f6e] \u6570\u636e\u5916\u6cc4\u7ba1\u9053": "rules.builtin.data_exfil",
  "[Built-in] Data exfiltration pipeline": "rules.builtin.data_exfil",
  "[\u5185\u7f6e] \u5220\u9664\u7c7b\u63a5\u53e3\u8def\u5f84": "rules.builtin.delete_endpoint",
  "[Built-in] Deletion endpoint paths": "rules.builtin.delete_endpoint",
};

export function getRuleDisplayName(name: string, fallback: string, t: (k: string) => string): string {
  const k = BUILTIN_RULES_MAP[name];
  if (k) {
    const val = t(k);
    if (val && val !== k) return val;
  }
  return fallback;
}

const BUILTIN_ASSET_RULES_MAP: Record<string, string> = {
  "[\u5185\u7f6e] \u6559\u80b2\u7f51\u7ad9 (.edu.cn)": "assetRules.builtin.edu_cn",
  "[Built-in] Educational websites (.edu.cn)": "assetRules.builtin.edu_cn",
  "[\u5185\u7f6e] \u6559\u80b2\u7f51\u7ad9 (.edu)": "assetRules.builtin.edu",
  "[Built-in] Educational websites (.edu)": "assetRules.builtin.edu",
  "[\u5185\u7f6e] \u653f\u5e9c\u7f51\u7ad9 (.gov.cn)": "assetRules.builtin.gov_cn",
  "[Built-in] Government websites (.gov.cn)": "assetRules.builtin.gov_cn",
  "[\u5185\u7f6e] \u653f\u5e9c\u7f51\u7ad9 (.gov)": "assetRules.builtin.gov",
  "[Built-in] Government websites (.gov)": "assetRules.builtin.gov",
};

export function getAssetRuleDisplayName(name: string, fallback: string, t: (k: string) => string): string {
  const k = BUILTIN_ASSET_RULES_MAP[name];
  if (k) {
    const val = t(k);
    if (val && val !== k) return val;
  }
  return fallback;
}

export function getToolDisplayDesc(key: string, fallback: string, t: (k: string) => string): string {
  const k = `tools.builtin.${key}.desc`;
  const val = t(k);
  return val && val !== k ? val : fallback;
}
