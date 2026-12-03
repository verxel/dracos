"use client";

import { CheckIcon } from "lucide-react";

import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import type { NotificationFilter } from "@/lib/types";
import { useI18n } from "@/lib/i18n";

// asText/inputType are value helpers tightly coupled to rendering, so keep them in this file.
import { type FieldDef, type FieldKind, getSeverityOptions, SEVERITY_OPTIONS } from "./channel-fields";

// asText converts any config value into a string suitable for an input.
// Config comes from JSON and may contain strings, numbers, booleans, arrays, or
// null. This helper only determines what can be shown in a text field;
// buildConfig handles serialization.
function asText(v: unknown): string {
  if (typeof v === "string") return v;
  if (v === null || v === undefined) return "";
  return String(v);
}

// inputType maps a field definition to the input type attribute.
function inputType(kind: FieldKind): "text" | "password" | "number" {
  if (kind === "password") return "password";
  if (kind === "number") return "number";
  return "text";
}

// ConfigField renders the control specified by a field definition.
//
// Masked fields are the special case: never display the mask itself in the input,
// only show a "saved" hint. This keeps one simple rule: text in the field is user
// input, and an empty field is empty. Showing a value such as "__masked__:…abc123"
// could make users mistake it for placeholder text and accidentally clear credentials.
export function ConfigField({
  def,
  value,
  isSecret,
  onChange,
}: {
  def: FieldDef;
  value: unknown;
  isSecret: boolean;
  onChange: (v: unknown) => void;
}) {
  const id = `n-cfg-${def.key}`;
  const raw = asText(value);
  // Masked value returned by the backend, for example "__masked__:…abc123"; the suffix identifies the original value.
  const masked = isSecret && raw.startsWith("__masked__");
  const maskedTail = masked ? (raw.split("…")[1] ?? "") : "";

  if (def.kind === "switch") {
    return (
      <div className="flex items-center gap-2 text-sm">
        <Switch checked={value === true} onCheckedChange={onChange} aria-label={def.label} />
        {def.label}
        {def.help && <span className="text-muted-foreground">（{def.help}）</span>}
      </div>
    );
  }

  if (def.kind === "select") {
    return (
      <div className="grid gap-2">
        <Label>{def.label}</Label>
        <Select value={raw || def.options?.[0]?.value} onValueChange={onChange}>
          <SelectTrigger>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {(def.options ?? []).map((o) => (
              <SelectItem key={o.value} value={o.value}>
                {o.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
    );
  }

  // Dispatch by field type. Use an if-chain rather than nested ternaries to
  // distinguish four controls clearly.
  function control() {
    if (def.kind === "textarea" || def.kind === "kv") {
      return (
        <Textarea
          id={id}
          className="font-mono"
          placeholder={def.placeholder}
          value={masked ? "" : raw}
          onChange={(e) => onChange(e.target.value)}
        />
      );
    }
    if (def.kind === "list") {
      return (
        <Input
          id={id}
          value={Array.isArray(value) ? (value as string[]).join(", ") : raw}
          onChange={(e) => onChange(e.target.value)}
          placeholder={def.placeholder}
        />
      );
    }
    return (
      <Input
        id={id}
        className={def.kind === "text" ? "font-mono" : ""}
        type={inputType(def.kind)}
        placeholder={def.placeholder}
        value={masked ? "" : raw}
        onChange={(e) => onChange(e.target.value)}
      />
    );
  }

  const { t } = useI18n();
  const hint = masked ? (
    <p className="text-muted-foreground flex items-center gap-1 text-xs">
      <CheckIcon className="size-3" />
      {maskedTail
        ? t("notify.form.savedTail", { tail: maskedTail })
        : t("notify.form.savedHint")}
    </p>
  ) : (
    def.help && <p className="text-muted-foreground text-xs">{def.help}</p>
  );

  return (
    <div className="grid gap-2">
      <Label htmlFor={id}>{def.label}</Label>
      {control()}
      {hint}
    </div>
  );
}

// FilterSummary condenses filters into one line so the card shows what a channel sends without expanding.
export function FilterSummary({ filter }: { filter: NotificationFilter }) {
  const { t } = useI18n();
  const severityOptions = getSeverityOptions(t);
  const parts: string[] = [];
  if (filter.min_severity) {
    parts.push(severityOptions.find((o) => o.value === filter.min_severity)?.label ?? filter.min_severity);
  }
  if (filter.vulnclass_include?.length) parts.push(t("notify.summary.include", { count: filter.vulnclass_include.length }));
  if (filter.vulnclass_exclude?.length) parts.push(t("notify.summary.exclude", { count: filter.vulnclass_exclude.length }));
  if (filter.task_ids?.length) parts.push(t("notify.summary.tasks", { count: filter.task_ids.length }));
  if (filter.asset_ids?.length) parts.push(t("notify.summary.assets", { count: filter.asset_ids.length }));
  if (filter.on_status_change) parts.push(t("notify.summary.statusChange"));
  if (parts.length === 0) {
    return <p className="text-muted-foreground text-sm">{t("notify.summary.allVulns")}</p>;
  }
  return <p className="text-muted-foreground text-sm">{parts.join(" · ")}</p>;
}
