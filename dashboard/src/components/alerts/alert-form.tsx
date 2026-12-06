"use client";

import { Button, Form, Input, Label, Modal, NumberField, TextField, toast } from "@heroui/react";
import { useState } from "react";
import { MiniSelect } from "@/components/ui-select";
import { api, errorMessage } from "@/lib/api";
import type { AlertChannel, AlertRule, AlertTrigger, EndpointWithStats } from "@/lib/types";

const TARGET_HINT: Record<AlertChannel, { label: string; placeholder: string }> = {
  slack: { label: "Slack incoming webhook URL", placeholder: "https://hooks.slack.com/services/…" },
  discord: { label: "Discord webhook URL", placeholder: "https://discord.com/api/webhooks/…" },
  webhook: { label: "URL to POST a JSON payload to", placeholder: "https://example.com/alerts" },
  email: { label: "Email address", placeholder: "oncall@example.com" },
};

interface Draft {
  name: string;
  endpoint_id: string;
  trigger: AlertTrigger;
  status_class: 4 | 5;
  silence_minutes: number;
  channel: AlertChannel;
  target: string;
  cooldown_minutes: number;
}

const toDraft = (a: AlertRule | null): Draft => ({
  name: a?.name ?? "",
  endpoint_id: a?.endpoint_id ?? "",
  trigger: a?.trigger ?? "silence",
  status_class: a?.status_class ?? 5,
  silence_minutes: a?.silence_minutes ?? 60,
  channel: a?.channel ?? "slack",
  target: a?.target ?? "",
  cooldown_minutes: a?.cooldown_minutes ?? 5,
});

export function AlertForm(props: {
  projectId: string;
  endpoints: EndpointWithStats[];
  emailAvailable: boolean;
  initial: AlertRule | null;
  isOpen: boolean;
  onClose: () => void;
  onSaved: () => void;
}) {
  return (
    <Modal.Backdrop isOpen={props.isOpen} onOpenChange={(o) => !o && props.onClose()}>
      <Modal.Container>
        <Modal.Dialog className="sm:max-w-[520px]">
          <Modal.CloseTrigger />
          {/* Remount per alert so the draft starts from the right values. */}
          {props.isOpen && <AlertFormBody key={props.initial?.id ?? "new"} {...props} />}
        </Modal.Dialog>
      </Modal.Container>
    </Modal.Backdrop>
  );
}

function AlertFormBody({
  projectId,
  endpoints,
  emailAvailable,
  initial,
  onSaved,
}: {
  projectId: string;
  endpoints: EndpointWithStats[];
  emailAvailable: boolean;
  initial: AlertRule | null;
  onSaved: () => void;
}) {
  const [d, setD] = useState<Draft>(() => toDraft(initial));
  const [pending, setPending] = useState(false);
  const set = (p: Partial<Draft>) => setD((x) => ({ ...x, ...p }));

  const channels: [AlertChannel, string][] = [
    ["slack", "Slack"],
    ["discord", "Discord"],
    ["webhook", "Webhook"],
    ["email", emailAvailable ? "Email" : "Email (SMTP not configured)"],
  ];

  return (
    <Form
      onSubmit={async (e) => {
        e.preventDefault();
        setPending(true);
        const body = {
          name: d.name,
          endpoint_id: d.endpoint_id,
          enabled: initial?.enabled ?? true,
          trigger: d.trigger,
          status_class: d.trigger === "status_class" ? d.status_class : null,
          silence_minutes: d.trigger === "silence" ? d.silence_minutes : null,
          channel: d.channel,
          target: d.target,
          cooldown_minutes: d.cooldown_minutes,
        };
        try {
          await api(`/projects/${projectId}/alerts${initial ? `/${initial.id}` : ""}`, {
            method: initial ? "PUT" : "POST",
            body,
          });
          toast.success(initial ? "Alert updated" : "Alert created");
          onSaved();
        } catch (err) {
          toast.danger(errorMessage(err));
        } finally {
          setPending(false);
        }
      }}
    >
      <Modal.Header>
        <Modal.Heading>{initial ? "Edit alert" : "New alert"}</Modal.Heading>
      </Modal.Header>
      <Modal.Body className="flex flex-col gap-4 pt-2">
        <TextField value={d.name} onChange={(v) => set({ name: v })} isRequired maxLength={100} autoFocus>
          <Label>Name</Label>
          <Input placeholder="Stripe went quiet" />
        </TextField>

        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <p className="mb-1.5 text-sm font-medium">Watch</p>
            <MiniSelect
              label="Scope"
              className="w-full"
              value={d.endpoint_id || "__all"}
              onChange={(v) => set({ endpoint_id: v === "__all" ? "" : v })}
              options={[["__all", "All endpoints"], ...endpoints.map((e) => [e.id, e.name] as const)]}
            />
          </div>
          <div>
            <p className="mb-1.5 text-sm font-medium">When</p>
            <MiniSelect
              label="Trigger"
              className="w-full"
              value={d.trigger}
              onChange={(v) => set({ trigger: v })}
              options={[
                ["silence", "No requests for a while"],
                ["status_class", "Error responses"],
                ["event", "Any request arrives"],
              ]}
            />
          </div>
        </div>

        {d.trigger === "silence" && (
          <NumberField
            className="w-48"
            minValue={1}
            maxValue={10080}
            value={d.silence_minutes}
            onChange={(v) => set({ silence_minutes: v })}
          >
            <Label>Silent for (minutes)</Label>
            <NumberField.Group>
              <NumberField.DecrementButton />
              <NumberField.Input />
              <NumberField.IncrementButton />
            </NumberField.Group>
          </NumberField>
        )}
        {d.trigger === "status_class" && (
          <div>
            <p className="mb-1.5 text-sm font-medium">Responses</p>
            <MiniSelect
              label="Status class"
              className="w-48"
              value={String(d.status_class) as "4" | "5"}
              onChange={(v) => set({ status_class: Number(v) as 4 | 5 })}
              options={[
                ["5", "5xx server errors"],
                ["4", "4xx client errors"],
              ]}
            />
          </div>
        )}

        <div className="grid gap-4 sm:grid-cols-[160px_1fr]">
          <div>
            <p className="mb-1.5 text-sm font-medium">Notify via</p>
            <MiniSelect label="Channel" className="w-full" value={d.channel} onChange={(v) => set({ channel: v })} options={channels} />
          </div>
          <TextField value={d.target} onChange={(v) => set({ target: v })} isRequired maxLength={2048}>
            <Label>{TARGET_HINT[d.channel].label}</Label>
            <Input placeholder={TARGET_HINT[d.channel].placeholder} className="font-mono text-xs" />
          </TextField>
        </div>

        {d.trigger !== "silence" && (
          <NumberField
            className="w-48"
            minValue={0}
            maxValue={1440}
            value={d.cooldown_minutes}
            onChange={(v) => set({ cooldown_minutes: v })}
          >
            <Label>Cooldown (minutes)</Label>
            <NumberField.Group>
              <NumberField.DecrementButton />
              <NumberField.Input />
              <NumberField.IncrementButton />
            </NumberField.Group>
          </NumberField>
        )}
        <p className="text-xs text-muted">
          {d.trigger === "silence"
            ? "You get one alert when the endpoint goes quiet and one when requests resume."
            : "During the cooldown, matching requests are batched into the next notification."}
        </p>
      </Modal.Body>
      <Modal.Footer>
        <Button slot="close" variant="tertiary">
          Cancel
        </Button>
        <Button type="submit" isPending={pending} isDisabled={!d.name.trim() || !d.target.trim()}>
          {initial ? "Save alert" : "Create alert"}
        </Button>
      </Modal.Footer>
    </Form>
  );
}
