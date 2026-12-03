"use client";

import { AlertDialog, Button, Spinner, Tabs, toast } from "@heroui/react";
import { Terminal, Trash2 } from "lucide-react";
import { useEffect, useState } from "react";
import { MethodBadge, StatusBadge } from "@/components/badges";
import { BodyViewer, KeyValueTable } from "@/components/events/body-viewer";
import { CompareButton } from "@/components/events/compare-dialog";
import { ShareButton } from "@/components/events/share-button";
import { CopyButton } from "@/components/ui";
import { api, errorMessage } from "@/lib/api";
import { formatBytes, formatDuration, toCurl } from "@/lib/format";
import type { EventDetail } from "@/lib/types";
import { useCan } from "@/stores/session";

export interface InspectorTab {
  id: string;
  label: React.ReactNode;
  render: (event: EventDetail) => React.ReactNode;
}

export function EventInspector({
  projectId,
  eventId,
  endpointUrl,
  onDeleted,
  extraTabs = [],
  extraActions,
}: {
  projectId: string;
  eventId: string;
  endpointUrl?: string;
  onDeleted?: (id: string) => void;
  extraTabs?: InspectorTab[];
  extraActions?: (event: EventDetail) => React.ReactNode;
}) {
  const canEdit = useCan("editor");
  const [event, setEvent] = useState<EventDetail | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api<EventDetail>(`/projects/${projectId}/events/${eventId}`)
      .then((e) => !cancelled && (setEvent(e), setError(null)))
      .catch((err) => !cancelled && setError(errorMessage(err)));
    return () => {
      cancelled = true;
    };
  }, [projectId, eventId]);

  if (error) return <p className="p-6 text-sm text-danger">{error}</p>;
  if (!event || event.id !== eventId)
    return (
      <div className="grid place-items-center p-12">
        <Spinner size="sm" aria-label="Loading event" />
      </div>
    );

  const url = (endpointUrl ?? "$WEBHOOK_URL") + (event.path === "/" ? "" : event.path) + queryString(event.query);
  const curl = toCurl(url, event.method, event.headers, event.body_text);

  const del = async () => {
    try {
      await api<void>(`/projects/${projectId}/events/${event.id}`, { method: "DELETE" });
      toast.success("Event deleted");
      onDeleted?.(event.id);
    } catch (err) {
      toast.danger(errorMessage(err));
    }
  };

  const headerRows = Object.entries(event.headers)
    .sort(([a], [b]) => a.localeCompare(b))
    .flatMap(([k, vs]) => vs.map((v) => [k, v] as [string, string]));
  const queryRows = Object.entries(event.query).flatMap(([k, vs]) => vs.map((v) => [k, v] as [string, string]));

  return (
    <div className="flex min-w-0 flex-col">
      <div className="flex flex-wrap items-start justify-between gap-3 border-b border-border px-5 py-4">
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <MethodBadge method={event.method} className="w-auto" />
            <code className="truncate text-sm">{event.path}</code>
            <StatusBadge status={event.response_status} />
            {event.schema_valid === false && (
              <span className="rounded bg-danger/12 px-1.5 py-0.5 font-mono text-[10px] text-danger">schema ✗</span>
            )}
            {event.schema_valid === true && (
              <span className="rounded bg-success/12 px-1.5 py-0.5 font-mono text-[10px] text-success">schema ✓</span>
            )}
          </div>
          <p className="mt-1.5 font-mono text-[11px] text-muted">
            {new Date(event.received_at).toLocaleString()} · {formatBytes(event.body_size)} ·{" "}
            {formatDuration(event.duration_us)} · {event.source_ip || "unknown ip"}
          </p>
        </div>
        <div className="flex items-center gap-1">
          {extraActions?.(event)}
          <CompareButton projectId={projectId} event={event} />
          {canEdit && <ShareButton projectId={projectId} event={event} />}
          <span className="inline-flex items-center rounded-md border border-border pl-2 text-xs text-muted">
            <Terminal className="mr-1 size-3.5" /> cURL
            <CopyButton value={curl} label="Copy as cURL" />
          </span>
          {canEdit && <AlertDialog>
            <Button isIconOnly size="sm" variant="ghost" aria-label="Delete event">
              <Trash2 className="size-4" />
            </Button>
            <AlertDialog.Backdrop>
              <AlertDialog.Container>
                <AlertDialog.Dialog className="sm:max-w-[400px]">
                  <AlertDialog.Header>
                    <AlertDialog.Icon status="danger" />
                    <AlertDialog.Heading>Delete this event?</AlertDialog.Heading>
                  </AlertDialog.Header>
                  <AlertDialog.Body>The captured request will be removed permanently.</AlertDialog.Body>
                  <AlertDialog.Footer>
                    <Button slot="close" variant="tertiary">
                      Cancel
                    </Button>
                    <Button slot="close" variant="danger" onPress={del}>
                      Delete
                    </Button>
                  </AlertDialog.Footer>
                </AlertDialog.Dialog>
              </AlertDialog.Container>
            </AlertDialog.Backdrop>
          </AlertDialog>}
        </div>
      </div>

      <Tabs variant="secondary" className="px-5 pt-2">
        <Tabs.ListContainer>
          <Tabs.List aria-label="Request details">
            <Tabs.Tab id="body">
              Body
              <Tabs.Indicator />
            </Tabs.Tab>
            <Tabs.Tab id="headers">
              Headers <span className="ml-1 text-muted">{headerRows.length}</span>
              <Tabs.Indicator />
            </Tabs.Tab>
            <Tabs.Tab id="query">
              Query <span className="ml-1 text-muted">{queryRows.length}</span>
              <Tabs.Indicator />
            </Tabs.Tab>
            <Tabs.Tab id="response">
              Response
              <Tabs.Indicator />
            </Tabs.Tab>
            {event.schema_valid !== null && (
              <Tabs.Tab id="validation">
                Validation{" "}
                {event.schema_valid === false && (
                  <span className="ml-1 text-danger">{event.schema_errors?.length ?? 0}</span>
                )}
                <Tabs.Indicator />
              </Tabs.Tab>
            )}
            {extraTabs.map((t) => (
              <Tabs.Tab key={t.id} id={t.id}>
                {t.label}
                <Tabs.Indicator />
              </Tabs.Tab>
            ))}
          </Tabs.List>
        </Tabs.ListContainer>
        <Tabs.Panel id="body" className="py-4">
          <BodyViewer
            contentType={event.content_type}
            text={event.body_text}
            base64={event.body_base64}
            size={event.body_size}
            filename={`event-${event.id}`}
          />
        </Tabs.Panel>
        <Tabs.Panel id="headers" className="py-4">
          <KeyValueTable rows={headerRows} empty="No headers" />
        </Tabs.Panel>
        <Tabs.Panel id="query" className="py-4">
          <KeyValueTable rows={queryRows} empty="No query parameters" />
        </Tabs.Panel>
        <Tabs.Panel id="response" className="py-4">
          <KeyValueTable
            rows={[
              ["Status returned", String(event.response_status)],
              ["Response from", event.matched_rule_name ? `Rule: ${event.matched_rule_name}` : "Default response"],
              ["Processing time", formatDuration(event.duration_us)],
              ["Received at", new Date(event.received_at).toISOString()],
              ["Content type", event.content_type || "—"],
              ["Body size", formatBytes(event.body_size)],
              ["Source IP", event.source_ip || "—"],
              ["Endpoint", event.endpoint_name],
              ["Event ID", event.id],
            ]}
          />
        </Tabs.Panel>
        {event.schema_valid !== null && (
          <Tabs.Panel id="validation" className="py-4">
            {event.schema_valid ? (
              <p className="text-sm text-success">The body matches the endpoint&apos;s JSON Schema.</p>
            ) : (
              <ul className="divide-y divide-border overflow-hidden rounded-md border border-border">
                {(event.schema_errors ?? []).map((issue, i) => (
                  <li key={i} className="px-3 py-2 text-[13px]">
                    <code className="text-xs text-danger">{issue.path || "/"}</code>
                    <span className="ml-2">{issue.message}</span>
                    {issue.keyword && <span className="ml-2 font-mono text-[11px] text-muted">{issue.keyword}</span>}
                  </li>
                ))}
              </ul>
            )}
          </Tabs.Panel>
        )}
        {extraTabs.map((t) => (
          <Tabs.Panel key={t.id} id={t.id} className="py-4">
            {t.render(event)}
          </Tabs.Panel>
        ))}
      </Tabs>
    </div>
  );
}

function queryString(q: Record<string, string[]>): string {
  const p = new URLSearchParams();
  for (const [k, vs] of Object.entries(q)) for (const v of vs) p.append(k, v);
  const s = p.toString();
  return s ? `?${s}` : "";
}
