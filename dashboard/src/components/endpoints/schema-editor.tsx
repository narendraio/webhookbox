"use client";

import { Button, TextArea, TextField, toast } from "@heroui/react";
import { Wand2 } from "lucide-react";
import { useState } from "react";
import { Section } from "@/components/ui";
import { api, errorMessage } from "@/lib/api";
import { inferSchema } from "@/lib/infer-schema";
import type { Endpoint, EventDetail, EventSummary, Paginated } from "@/lib/types";

export function SchemaEditor({
  projectId,
  endpoint,
  onChange,
}: {
  projectId: string;
  endpoint: Endpoint;
  onChange: (e: Endpoint) => void;
}) {
  const [text, setText] = useState(endpoint.json_schema ? JSON.stringify(endpoint.json_schema, null, 2) : "");
  const [saving, setSaving] = useState(false);
  const [inferring, setInferring] = useState(false);
  const base = `/projects/${projectId}/endpoints/${endpoint.id}/schema`;

  let parseError: string | null = null;
  if (text.trim()) {
    try {
      JSON.parse(text);
    } catch (e) {
      parseError = (e as Error).message;
    }
  }

  const save = async (schema: unknown) => {
    setSaving(true);
    try {
      const ep = await api<Endpoint>(base, { method: "PUT", body: { schema } });
      onChange(ep);
      toast.success(schema === null ? "Schema removed" : "Schema saved");
      if (schema === null) setText("");
    } catch (err) {
      toast.danger(errorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  const inferFromLatest = async () => {
    setInferring(true);
    try {
      const list = await api<Paginated<EventSummary>>(`/projects/${projectId}/events?endpoint_id=${endpoint.id}&per_page=20`);
      for (const s of list.data) {
        const ev = await api<EventDetail>(`/projects/${projectId}/events/${s.id}`);
        try {
          const body = JSON.parse(ev.body_text ?? "");
          setText(JSON.stringify(inferSchema(body), null, 2));
          toast.success(`Generated from the ${s.method} ${s.path} request`);
          return;
        } catch {
          // not JSON, try the next one
        }
      }
      toast.danger("No recent request with a JSON body to learn from");
    } catch (err) {
      toast.danger(errorMessage(err));
    } finally {
      setInferring(false);
    }
  };

  return (
    <Section
      title="Payload schema"
      description={
        <>
          Every request body is checked against this{" "}
          <a className="text-accent hover:underline" href="https://json-schema.org/learn/getting-started-step-by-step" target="_blank" rel="noreferrer">
            JSON Schema
          </a>
          . Invalid requests are still captured and flagged, so you can spot provider changes and malformed payloads.
        </>
      }
      hint={parseError ? <span className="text-danger">Invalid JSON: {parseError}</span> : "Draft 2020-12 by default. External $refs are not loaded."}
      action={
        <div className="flex items-center gap-2">
          {endpoint.json_schema !== null && (
            <Button size="sm" variant="ghost" className="text-danger" isDisabled={saving} onPress={() => save(null)}>
              Remove schema
            </Button>
          )}
          <Button size="sm" isPending={saving} isDisabled={!text.trim() || parseError !== null} onPress={() => save(JSON.parse(text))}>
            Save schema
          </Button>
        </div>
      }
    >
      <div className="mb-3 flex items-center gap-2">
        <Button size="sm" variant="secondary" isPending={inferring} onPress={inferFromLatest}>
          {!inferring && <Wand2 className="size-4" />} Generate from latest request
        </Button>
        <span className="text-xs text-muted">Review the result: every observed field is marked required.</span>
      </div>
      <TextField aria-label="JSON Schema" value={text} onChange={setText}>
        <TextArea
          rows={16}
          className="font-mono text-xs"
          placeholder={'{\n  "type": "object",\n  "required": ["type", "data"]\n}'}
        />
      </TextField>
    </Section>
  );
}
