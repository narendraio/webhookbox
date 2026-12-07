"use client";

import { Button, Input, Label, NumberField, Spinner, Switch, TextArea, TextField, toast } from "@heroui/react";
import { ArrowDown, ArrowUp, GitBranch, Plus, Trash2, X } from "lucide-react";
import { useEffect, useState } from "react";
import { EmptyState } from "@/components/ui";
import { MiniSelect } from "@/components/ui-select";
import { api, errorMessage } from "@/lib/api";
import type { Endpoint, ListResponse, ResponseRule, RuleCondition, RuleField, RuleOp } from "@/lib/types";

const FIELDS = [
  ["method", "Method"],
  ["path", "Path"],
  ["header", "Header"],
  ["query", "Query param"],
  ["json", "JSON field"],
  ["body", "Raw body"],
] as const satisfies readonly (readonly [RuleField, string])[];

const OPS = [
  ["equals", "equals"],
  ["not_equals", "does not equal"],
  ["contains", "contains"],
  ["not_contains", "does not contain"],
  ["starts_with", "starts with"],
  ["regex", "matches regex"],
  ["exists", "exists"],
  ["not_exists", "does not exist"],
] as const satisfies readonly (readonly [RuleOp, string])[];

const KEY_PLACEHOLDER: Partial<Record<RuleField, string>> = {
  header: "X-GitHub-Event",
  query: "mode",
  json: "data.object.status",
};

const newRule = (n: number): ResponseRule => ({
  name: `Rule ${n}`,
  enabled: true,
  match_mode: "all",
  conditions: [{ field: "json", key: "type", op: "equals", value: "" }],
  every_nth: null,
  probability: null,
  response_status: 500,
  response_headers: {},
  response_body: "",
  response_delay_ms: 0,
});

const headersToText = (h: Record<string, string>) =>
  Object.entries(h)
    .map(([k, v]) => `${k}: ${v}`)
    .join("\n");

const textToHeaders = (t: string) =>
  Object.fromEntries(
    t
      .split("\n")
      .map((l) => l.trim())
      .filter((l) => l.includes(":"))
      .map((l) => [l.slice(0, l.indexOf(":")).trim(), l.slice(l.indexOf(":") + 1).trim()]),
  );

export function RulesEditor({ projectId, endpoint }: { projectId: string; endpoint: Endpoint }) {
  const [rules, setRules] = useState<ResponseRule[] | null>(null);
  const [headerText, setHeaderText] = useState<string[]>([]);
  const [dirty, setDirty] = useState(false);
  const [saving, setSaving] = useState(false);
  const base = `/projects/${projectId}/endpoints/${endpoint.id}/rules`;

  useEffect(() => {
    api<ListResponse<ResponseRule>>(base)
      .then((r) => {
        setRules(r.data);
        setHeaderText(r.data.map((x) => headersToText(x.response_headers)));
      })
      .catch((err) => toast.danger(errorMessage(err)));
  }, [base]);

  if (!rules)
    return (
      <div className="grid place-items-center py-16">
        <Spinner aria-label="Loading rules" />
      </div>
    );

  const change = (next: ResponseRule[], nextHeaders = headerText) => {
    setRules(next);
    setHeaderText(nextHeaders);
    setDirty(true);
  };
  const patch = (i: number, p: Partial<ResponseRule>) => change(rules.map((r, j) => (j === i ? { ...r, ...p } : r)));
  const patchCond = (i: number, c: number, p: Partial<RuleCondition>) =>
    patch(i, { conditions: rules[i].conditions.map((x, k) => (k === c ? { ...x, ...p } : x)) });
  const move = (i: number, d: -1 | 1) => {
    const j = i + d;
    if (j < 0 || j >= rules.length) return;
    const r = [...rules];
    const h = [...headerText];
    [r[i], r[j]] = [r[j], r[i]];
    [h[i], h[j]] = [h[j], h[i]];
    change(r, h);
  };

  const save = async () => {
    setSaving(true);
    try {
      const body = rules.map((r, i) => ({ ...r, response_headers: textToHeaders(headerText[i] ?? "") }));
      const res = await api<ListResponse<ResponseRule>>(base, { method: "PUT", body: { rules: body } });
      setRules(res.data);
      setHeaderText(res.data.map((x) => headersToText(x.response_headers)));
      setDirty(false);
      toast.success("Rules saved");
    } catch (err) {
      toast.danger(errorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="max-w-2xl text-sm text-muted">
          Rules run top to bottom; the first match decides the response. Requests that match no rule get the{" "}
          <span className="text-foreground">default response</span> ({endpoint.response_status}). Saved changes take
          effect within 5 seconds.
        </p>
        <div className="flex items-center gap-2">
          <Button variant="secondary" onPress={() => change([...rules, newRule(rules.length + 1)], [...headerText, ""])}>
            <Plus className="size-4" /> Add rule
          </Button>
          <Button onPress={save} isPending={saving} isDisabled={!dirty}>
            Save rules
          </Button>
        </div>
      </div>

      {rules.length === 0 && (
        <EmptyState
          icon={<GitBranch className="size-5" strokeWidth={1.75} />}
          title="No rules"
          description="Return different responses based on the request, fail every Nth request, or fail a percentage of requests."
        />
      )}

      {rules.map((rule, i) => (
        <section key={i} className={`rounded-lg border bg-surface ${rule.enabled ? "border-border" : "border-dashed border-border opacity-70"}`}>
          <header className="flex flex-wrap items-center gap-3 border-b border-border px-4 py-3">
            <span className="grid size-6 place-items-center rounded border border-border font-mono text-[11px] text-muted">{i + 1}</span>
            <TextField aria-label="Rule name" className="w-64" value={rule.name} onChange={(v) => patch(i, { name: v })} maxLength={100}>
              <Input className="h-8 font-medium" />
            </TextField>
            <div className="ml-auto flex items-center gap-1">
              <Switch size="sm" isSelected={rule.enabled} onChange={(v) => patch(i, { enabled: v })} aria-label="Rule enabled">
                <Switch.Control>
                  <Switch.Thumb />
                </Switch.Control>
              </Switch>
              <Button isIconOnly size="sm" variant="ghost" aria-label="Move up" isDisabled={i === 0} onPress={() => move(i, -1)}>
                <ArrowUp className="size-4" />
              </Button>
              <Button isIconOnly size="sm" variant="ghost" aria-label="Move down" isDisabled={i === rules.length - 1} onPress={() => move(i, 1)}>
                <ArrowDown className="size-4" />
              </Button>
              <Button
                isIconOnly
                size="sm"
                variant="ghost"
                aria-label="Delete rule"
                onPress={() => change(rules.filter((_, j) => j !== i), headerText.filter((_, j) => j !== i))}
              >
                <Trash2 className="size-4" />
              </Button>
            </div>
          </header>

          <div className="grid gap-6 p-4 lg:grid-cols-[1.4fr_1fr]">
            <div>
              <div className="mb-2 flex items-center gap-2 text-sm">
                <span className="font-medium">When</span>
                <MiniSelect
                  label="Match mode"
                  className="w-28"
                  value={rule.match_mode}
                  onChange={(v) => patch(i, { match_mode: v })}
                  options={[
                    ["all", "all"],
                    ["any", "any"],
                  ]}
                />
                <span className="text-muted">of these match</span>
              </div>
              <div className="flex flex-col gap-2">
                {rule.conditions.map((c, k) => {
                  const needsKey = c.field === "header" || c.field === "query" || c.field === "json";
                  const needsValue = c.op !== "exists" && c.op !== "not_exists";
                  return (
                    <div key={k} className="flex flex-wrap items-center gap-2">
                      <MiniSelect label="Field" className="w-32" value={c.field} options={FIELDS} onChange={(v) => patchCond(i, k, { field: v })} />
                      {needsKey && (
                        <TextField aria-label="Name or path" className="w-44" value={c.key ?? ""} onChange={(v) => patchCond(i, k, { key: v })}>
                          <Input className="font-mono text-xs" placeholder={KEY_PLACEHOLDER[c.field]} />
                        </TextField>
                      )}
                      <MiniSelect label="Operator" className="w-40" value={c.op} options={OPS} onChange={(v) => patchCond(i, k, { op: v })} />
                      {needsValue && (
                        <TextField aria-label="Value" className="min-w-36 flex-1" value={c.value ?? ""} onChange={(v) => patchCond(i, k, { value: v })}>
                          <Input className="font-mono text-xs" placeholder="value" />
                        </TextField>
                      )}
                      <Button
                        isIconOnly
                        size="sm"
                        variant="ghost"
                        aria-label="Remove condition"
                        onPress={() => patch(i, { conditions: rule.conditions.filter((_, x) => x !== k) })}
                      >
                        <X className="size-4" />
                      </Button>
                    </div>
                  );
                })}
                <Button
                  size="sm"
                  variant="ghost"
                  className="w-fit"
                  onPress={() => patch(i, { conditions: [...rule.conditions, { field: "header", key: "", op: "equals", value: "" }] })}
                >
                  <Plus className="size-4" /> Condition
                </Button>
              </div>

              <div className="mt-4 flex flex-wrap gap-4 border-t border-border pt-4">
                <Trigger
                  label="Only every Nth request"
                  value={rule.every_nth}
                  min={2}
                  max={1000}
                  onChange={(v) => patch(i, { every_nth: v })}
                  suffix="th"
                  defaultValue={3}
                />
                <Trigger
                  label="Only a % of requests"
                  value={rule.probability}
                  min={1}
                  max={99}
                  onChange={(v) => patch(i, { probability: v })}
                  suffix="%"
                  defaultValue={25}
                />
              </div>
            </div>

            <div className="flex flex-col gap-3 rounded-md border border-border bg-background/50 p-3">
              <p className="text-sm font-medium">Then respond with</p>
              <div className="flex gap-3">
                <NumberField className="w-28" minValue={100} maxValue={599} value={rule.response_status} onChange={(v) => patch(i, { response_status: v })}>
                  <Label>Status</Label>
                  <NumberField.Group>
                    <NumberField.Input />
                  </NumberField.Group>
                </NumberField>
                <NumberField className="w-36" minValue={0} maxValue={30000} step={100} value={rule.response_delay_ms} onChange={(v) => patch(i, { response_delay_ms: v })}>
                  <Label>Delay (ms)</Label>
                  <NumberField.Group>
                    <NumberField.Input />
                  </NumberField.Group>
                </NumberField>
              </div>
              <TextField
                value={headerText[i] ?? ""}
                onChange={(v) => change(rules, headerText.map((h, j) => (j === i ? v : h)))}
              >
                <Label>Headers (one per line)</Label>
                <TextArea rows={2} className="font-mono text-xs" placeholder="Retry-After: 30" />
              </TextField>
              <TextField value={rule.response_body} onChange={(v) => patch(i, { response_body: v })}>
                <Label>Body</Label>
                <TextArea rows={3} className="font-mono text-xs" placeholder='{"error":"simulated failure"}' />
              </TextField>
            </div>
          </div>
        </section>
      ))}
    </div>
  );
}

function Trigger({
  label,
  value,
  onChange,
  min,
  max,
  suffix,
  defaultValue,
}: {
  label: string;
  value: number | null;
  onChange: (v: number | null) => void;
  min: number;
  max: number;
  suffix: string;
  defaultValue: number;
}) {
  return (
    <div className="flex items-center gap-2">
      <Switch size="sm" isSelected={value !== null} onChange={(on) => onChange(on ? defaultValue : null)}>
        <Switch.Content>
          <Switch.Control>
            <Switch.Thumb />
          </Switch.Control>
          <span className="text-[13px]">{label}</span>
        </Switch.Content>
      </Switch>
      {value !== null && (
        <NumberField aria-label={label} className="w-24" minValue={min} maxValue={max} value={value} onChange={(v) => onChange(v)}>
          <NumberField.Group>
            <NumberField.Input />
            <span className="pr-2 text-xs text-muted">{suffix}</span>
          </NumberField.Group>
        </NumberField>
      )}
    </div>
  );
}
