"use client";

import * as React from "react";

import { PlusIcon, Trash2Icon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { useI18n } from "@/lib/i18n";
import type { AssetInterceptKind, AssetInterceptRuleInput } from "@/lib/types";

// Use NativeSelect instead of the shadcn Select because this editor appears
// inside a Sheet. The shadcn menu is portaled to body and can trigger the
// drawer's outside-click handler; the native select does not.
const ASSET_INTERCEPT_KIND_OPTIONS: {
  value: AssetInterceptKind;
  labelKey: string;
  placeholder: string;
}[] = [
  { value: "exact_domain", labelKey: "assetIntercept.kind.exactDomain", placeholder: "example.gov.cn" },
  { value: "exact_ip", labelKey: "assetIntercept.kind.exactIp", placeholder: "203.0.113.10" },
  { value: "exact_url", labelKey: "assetIntercept.kind.exactUrl", placeholder: "https://example.com/login" },
  { value: "fuzzy_domain", labelKey: "assetIntercept.kind.fuzzyDomain", placeholder: ".gov.cn" },
  { value: "fuzzy_ip", labelKey: "assetIntercept.kind.fuzzyIp", placeholder: "203.0.113." },
  { value: "fuzzy_url", labelKey: "assetIntercept.kind.fuzzyUrl", placeholder: "/admin" },
  { value: "cidr", labelKey: "assetIntercept.kind.cidr", placeholder: "192.168.0.0/16" },
];

// Controlled multi-row editor for asset block/allow rules (action, kind,
// match pattern, and note). It does not persist changes; the parent decides
// when to submit.
export function AssetInterceptRulesEditor({
  value,
  onChange,
}: {
  value: AssetInterceptRuleInput[];
  onChange: (v: AssetInterceptRuleInput[]) => void;
}) {
  const { t } = useI18n();

  function update(i: number, patch: Partial<AssetInterceptRuleInput>) {
    onChange(value.map((r, idx) => (idx === i ? { ...r, ...patch } : r)));
  }
  function remove(i: number) {
    onChange(value.filter((_, idx) => idx !== i));
  }
  function add() {
    onChange([...value, { action: "block", kind: "fuzzy_domain", pattern: "", note: "", enabled: true }]);
  }
  return (
    <div className="grid gap-2">
      {value.map((r, i) => {
        const ph = ASSET_INTERCEPT_KIND_OPTIONS.find((o) => o.value === r.kind)?.placeholder ?? "";
        return (
          // biome-ignore lint/suspicious/noArrayIndexKey: Rows have no stable ID, so using the index is appropriate.
          <div key={i} className="flex items-center gap-2">
            <NativeSelect
              size="sm"
              className="w-[84px] shrink-0"
              value={r.action}
              onChange={(e) => update(i, { action: e.target.value as "block" | "allow" })}
            >
              <NativeSelectOption value="block">{t("assetIntercept.action.block")}</NativeSelectOption>
              <NativeSelectOption value="allow">{t("assetIntercept.action.allow")}</NativeSelectOption>
            </NativeSelect>
            <NativeSelect
              size="sm"
              className="w-[120px] shrink-0"
              value={r.kind}
              onChange={(e) => update(i, { kind: e.target.value as AssetInterceptKind })}
            >
              {ASSET_INTERCEPT_KIND_OPTIONS.map((o) => (
                <NativeSelectOption key={o.value} value={o.value}>
                  {t(o.labelKey)}
                </NativeSelectOption>
              ))}
            </NativeSelect>
            <Input
              className="flex-1"
              placeholder={ph}
              value={r.pattern}
              onChange={(e) => update(i, { pattern: e.target.value })}
            />
            <Input
              className="w-[120px] shrink-0"
              placeholder={t("assetIntercept.notePlaceholder")}
              value={r.note}
              onChange={(e) => update(i, { note: e.target.value })}
            />
            <Button
              type="button"
              size="icon"
              variant="ghost"
              className="text-destructive hover:text-destructive size-8 shrink-0"
              onClick={() => remove(i)}
            >
              <Trash2Icon className="size-4" />
            </Button>
          </div>
        );
      })}
      <Button type="button" size="sm" variant="outline" className="w-fit" onClick={add}>
        <PlusIcon className="size-4" /> {t("assetIntercept.addRule")}
      </Button>
    </div>
  );
}
