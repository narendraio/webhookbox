"use client";

import { Button, Input, Label, NumberField, TextArea, TextField, toast } from "@heroui/react";
import { Plus, X } from "lucide-react";
import { useState } from "react";
import { Section } from "@/components/ui";
import type { Endpoint } from "@/lib/types";

const PRESETS = [
  { label: "200 OK", status: 200 },
  { label: "201 Created", status: 201 },
  { label: "400 Bad Request", status: 400 },
  { label: "401 Unauthorized", status: 401 },
  { label: "500 Server Error", status: 500 },
  { label: "503 Unavailable", status: 503 },
];

type Row = { key: string; value: string };

export function ResponseSettings({
  endpoint,
  onSave,
}: {
  endpoint: Endpoint;
  onSave: (body: Partial<Endpoint>) => Promise<boolean>;
}) {
  const [status, setStatus] = useState(endpoint.response_status);
  const [delay, setDelay] = useState(endpoint.response_delay_ms);
  const [body, setBody] = useState(endpoint.response_body);
  const [rows, setRows] = useState<Row[]>(
    Object.entries(endpoint.response_headers).map(([key, value]) => ({ key, value })),
  );
  const [pending, setPending] = useState(false);

  const setRow = (i: number, patch: Partial<Row>) => setRows((r) => r.map((row, j) => (j === i ? { ...row, ...patch } : row)));

  return (
    <Section
      title="Simulated response"
      description="What WebhookBox returns to the sender. Use error codes and delays to test retries and timeouts."
      onSubmit={async (e) => {
        e.preventDefault();
        const headers = Object.fromEntries(rows.filter((r) => r.key.trim()).map((r) => [r.key.trim(), r.value]));
        setPending(true);
        const ok = await onSave({ response_status: status, response_delay_ms: delay, response_body: body, response_headers: headers });
        setPending(false);
        if (ok) toast.success("Response updated");
      }}
      hint="Changes reach the ingest service within 5 seconds."
      action={
        <Button type="submit" size="sm" isPending={pending}>
          Save response
        </Button>
      }
    >
      <div className="flex flex-col gap-6">
        <div>
          <p className="mb-2 text-sm font-medium">Status</p>
          <div className="flex flex-wrap items-center gap-2">
            {PRESETS.map((p) => (
              <button
                key={p.status}
                type="button"
                onClick={() => setStatus(p.status)}
                className={`rounded-md border px-2.5 py-1 font-mono text-xs transition-colors ${
                  status === p.status
                    ? "border-accent bg-accent/10 text-foreground"
                    : "border-border text-muted hover:text-foreground"
                }`}
              >
                {p.label}
              </button>
            ))}
            <NumberField aria-label="Custom status" className="w-28" minValue={100} maxValue={599} value={status} onChange={setStatus}>
              <NumberField.Group>
                <NumberField.Input />
              </NumberField.Group>
            </NumberField>
          </div>
        </div>

        <NumberField className="w-56" minValue={0} maxValue={30000} step={100} value={delay} onChange={setDelay}>
          <Label>Delay (ms)</Label>
          <NumberField.Group>
            <NumberField.DecrementButton />
            <NumberField.Input />
            <NumberField.IncrementButton />
          </NumberField.Group>
        </NumberField>

        <div>
          <p className="mb-2 text-sm font-medium">Headers</p>
          <div className="flex flex-col gap-2">
            {rows.map((row, i) => (
              <div key={i} className="flex items-center gap-2">
                <TextField aria-label="Header name" className="w-56" value={row.key} onChange={(v) => setRow(i, { key: v })}>
                  <Input placeholder="X-Header" className="font-mono text-xs" />
                </TextField>
                <TextField aria-label="Header value" className="flex-1" value={row.value} onChange={(v) => setRow(i, { value: v })}>
                  <Input placeholder="value" className="font-mono text-xs" />
                </TextField>
                <Button isIconOnly size="sm" variant="ghost" aria-label="Remove header" onPress={() => setRows((r) => r.filter((_, j) => j !== i))}>
                  <X className="size-4" />
                </Button>
              </div>
            ))}
            <Button size="sm" variant="ghost" className="w-fit" onPress={() => setRows((r) => [...r, { key: "", value: "" }])}>
              <Plus className="size-4" /> Add header
            </Button>
          </div>
        </div>

        <TextField value={body} onChange={setBody}>
          <Label>Body</Label>
          <TextArea rows={6} className="font-mono text-xs" placeholder='{"received": true}' />
        </TextField>
      </div>
    </Section>
  );
}
