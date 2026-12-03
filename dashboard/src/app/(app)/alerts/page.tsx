"use client";

import { AlertDialog, Button, Chip, Spinner, Switch, toast } from "@heroui/react";
import { BellRing, ChevronDown, Pencil, Plus, Send, Trash2 } from "lucide-react";
import { useCallback, useEffect, useState } from "react";
import { AlertForm } from "@/components/alerts/alert-form";
import { EmptyState, PageHeader } from "@/components/ui";
import { api, errorMessage } from "@/lib/api";
import { formatTime, timeAgo } from "@/lib/format";
import type { AlertDelivery, AlertRule, EndpointWithStats, ListResponse } from "@/lib/types";
import { useCan, useCurrentProject } from "@/stores/session";

const CHANNEL_LABEL = { slack: "Slack", discord: "Discord", webhook: "Webhook", email: "Email" } as const;

function describeTrigger(a: AlertRule): string {
  switch (a.trigger) {
    case "event":
      return "Any request arrives";
    case "status_class":
      return `A ${a.status_class}xx response is returned`;
    case "silence":
      return `No request for ${a.silence_minutes} min`;
  }
}

export default function AlertsPage() {
  const project = useCurrentProject();
  const canEdit = useCan("editor");
  const [alerts, setAlerts] = useState<AlertRule[] | null>(null);
  const [emailAvailable, setEmailAvailable] = useState(false);
  const [endpoints, setEndpoints] = useState<EndpointWithStats[]>([]);
  const [editing, setEditing] = useState<AlertRule | "new" | null>(null);

  const load = useCallback(() => {
    if (!project) return;
    api<ListResponse<AlertRule> & { email_available: boolean }>(`/projects/${project.id}/alerts`)
      .then((r) => {
        setAlerts(r.data);
        setEmailAvailable(r.email_available);
      })
      .catch((err) => toast.danger(errorMessage(err)));
  }, [project]);

  useEffect(load, [load]);
  useEffect(() => {
    if (!project) return;
    api<ListResponse<EndpointWithStats>>(`/projects/${project.id}/endpoints`).then((r) => setEndpoints(r.data), () => undefined);
  }, [project]);

  if (!project) return null;
  const base = `/projects/${project.id}/alerts`;
  const endpointName = (id: string | null) => (id ? (endpoints.find((e) => e.id === id)?.name ?? "Deleted endpoint") : "All endpoints");

  const toggle = async (a: AlertRule, enabled: boolean) => {
    try {
      await api(`${base}/${a.id}`, { method: "PUT", body: { ...a, enabled, endpoint_id: a.endpoint_id ?? "" } });
      load();
    } catch (err) {
      toast.danger(errorMessage(err));
    }
  };

  return (
    <>
      <PageHeader
        eyebrow="Monitor"
        title="Alerts"
        description="Get notified in Slack, Discord, email or any webhook when requests arrive, fail, or stop arriving."
        actions={
          canEdit && (
            <Button onPress={() => setEditing("new")}>
              <Plus className="size-4" /> New alert
            </Button>
          )
        }
      />

      {alerts === null && (
        <div className="grid place-items-center py-16">
          <Spinner aria-label="Loading alerts" />
        </div>
      )}
      {alerts?.length === 0 && (
        <EmptyState
          icon={<BellRing className="size-5" strokeWidth={1.75} />}
          title="No alerts yet"
          description="A silence alert is a good start: it tells you when a provider stops sending webhooks."
          action={
            <Button onPress={() => setEditing("new")}>
              <Plus className="size-4" /> Create alert
            </Button>
          }
        />
      )}

      <div className="flex flex-col gap-3">
        {alerts?.map((a) => (
          <AlertCard
            key={a.id}
            alert={a}
            base={base}
            scope={endpointName(a.endpoint_id)}
            onToggle={(v) => toggle(a, v)}
            onEdit={() => setEditing(a)}
            onDeleted={load}
          />
        ))}
      </div>

      <AlertForm
        projectId={project.id}
        endpoints={endpoints}
        emailAvailable={emailAvailable}
        initial={editing === "new" ? null : editing}
        isOpen={editing !== null}
        onClose={() => setEditing(null)}
        onSaved={() => {
          setEditing(null);
          load();
        }}
      />
    </>
  );
}

function AlertCard({
  alert: a,
  base,
  scope,
  onToggle,
  onEdit,
  onDeleted,
}: {
  alert: AlertRule;
  base: string;
  scope: string;
  onToggle: (v: boolean) => void;
  onEdit: () => void;
  onDeleted: () => void;
}) {
  const [open, setOpen] = useState(false);
  const [deliveries, setDeliveries] = useState<AlertDelivery[] | null>(null);
  const [testing, setTesting] = useState(false);

  const loadDeliveries = useCallback(
    () => api<ListResponse<AlertDelivery>>(`${base}/${a.id}/deliveries`).then((r) => setDeliveries(r.data), () => undefined),
    [base, a.id],
  );

  const test = async () => {
    setTesting(true);
    try {
      const r = await api<{ success: boolean; error?: string }>(`${base}/${a.id}/test`, { method: "POST" });
      if (r.success) toast.success("Test notification delivered");
      else toast.danger(`Delivery failed: ${r.error}`);
      if (open) loadDeliveries();
    } catch (err) {
      toast.danger(errorMessage(err));
    } finally {
      setTesting(false);
    }
  };

  const remove = async () => {
    try {
      await api(`${base}/${a.id}`, { method: "DELETE" });
      onDeleted();
    } catch (err) {
      toast.danger(errorMessage(err));
    }
  };

  return (
    <section className={`rounded-lg border bg-surface ${a.enabled ? "border-border" : "border-dashed border-border opacity-75"}`}>
      <div className="flex flex-wrap items-center gap-4 px-5 py-4">
        <Switch size="sm" isSelected={a.enabled} onChange={onToggle} aria-label={`Enable ${a.name}`}>
          <Switch.Control>
            <Switch.Thumb />
          </Switch.Control>
        </Switch>
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            <h2 className="truncate text-sm font-semibold">{a.name}</h2>
            <Chip size="sm" variant="soft">
              {CHANNEL_LABEL[a.channel]}
            </Chip>
            {a.last_error && (
              <Chip size="sm" variant="soft" color="danger">
                failing
              </Chip>
            )}
            {a.trigger === "silence" && a.silence_notified && (
              <Chip size="sm" variant="soft" color="warning">
                silent
              </Chip>
            )}
          </div>
          <p className="mt-0.5 truncate text-[13px] text-muted">
            {describeTrigger(a)} · {scope} · {a.target}
          </p>
        </div>
        <span className="text-xs text-muted">{a.last_triggered_at ? `Fired ${timeAgo(a.last_triggered_at)}` : "Never fired"}</span>
        <div className="flex items-center gap-1">
          <Button size="sm" variant="ghost" isPending={testing} onPress={test}>
            {!testing && <Send className="size-3.5" />} Test
          </Button>
          <Button isIconOnly size="sm" variant="ghost" aria-label="Edit alert" onPress={onEdit}>
            <Pencil className="size-4" />
          </Button>
          <AlertDialog>
            <Button isIconOnly size="sm" variant="ghost" aria-label="Delete alert">
              <Trash2 className="size-4" />
            </Button>
            <AlertDialog.Backdrop>
              <AlertDialog.Container>
                <AlertDialog.Dialog className="sm:max-w-[400px]">
                  <AlertDialog.Header>
                    <AlertDialog.Icon status="danger" />
                    <AlertDialog.Heading>Delete “{a.name}”?</AlertDialog.Heading>
                  </AlertDialog.Header>
                  <AlertDialog.Body>Its delivery history is deleted too.</AlertDialog.Body>
                  <AlertDialog.Footer>
                    <Button slot="close" variant="tertiary">
                      Cancel
                    </Button>
                    <Button slot="close" variant="danger" onPress={remove}>
                      Delete
                    </Button>
                  </AlertDialog.Footer>
                </AlertDialog.Dialog>
              </AlertDialog.Container>
            </AlertDialog.Backdrop>
          </AlertDialog>
          <Button
            isIconOnly
            size="sm"
            variant="ghost"
            aria-label="Show deliveries"
            aria-expanded={open}
            onPress={() => {
              if (!open) loadDeliveries();
              setOpen(!open);
            }}
          >
            <ChevronDown className={`size-4 transition-transform ${open ? "rotate-180" : ""}`} />
          </Button>
        </div>
      </div>
      {a.last_error && <p className="border-t border-border px-5 py-2 font-mono text-xs text-danger">{a.last_error}</p>}
      {open && (
        <div className="border-t border-border px-5 py-3">
          <p className="mb-2 font-mono text-[10px] uppercase tracking-wider text-muted">Recent deliveries</p>
          {deliveries === null ? (
            <Spinner size="sm" aria-label="Loading deliveries" />
          ) : deliveries.length === 0 ? (
            <p className="text-sm text-muted">Nothing delivered yet.</p>
          ) : (
            <ul className="divide-y divide-border text-[13px]">
              {deliveries.map((d) => (
                <li key={d.id} className="flex items-start gap-3 py-2">
                  <span className={`mt-1.5 size-2 shrink-0 rounded-full ${d.success ? "bg-success" : "bg-danger"}`} />
                  <span className="min-w-0 flex-1">
                    <span className="block truncate">{d.message}</span>
                    {d.error && <span className="block truncate font-mono text-xs text-danger">{d.error}</span>}
                  </span>
                  {d.is_test && <span className="font-mono text-[10px] uppercase text-muted">test</span>}
                  <span className="font-mono text-xs text-muted">{formatTime(d.created_at)}</span>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </section>
  );
}
