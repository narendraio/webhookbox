"use client";

import { AlertDialog, Button, Spinner, Switch, Tabs, toast } from "@heroui/react";
import { ArrowLeft, Inbox, Send, Trash2 } from "lucide-react";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { LiveDot } from "@/components/badges";
import { IntegrateTab } from "@/components/endpoints/integrate-tab";
import { ResponseSettings } from "@/components/endpoints/response-settings";
import { RulesEditor } from "@/components/endpoints/rules-editor";
import { SchemaEditor } from "@/components/endpoints/schema-editor";
import { EventInspector } from "@/components/events/event-inspector";
import { EventList, KeyboardHint } from "@/components/events/event-list";
import { CopyButton, EmptyState } from "@/components/ui";
import { api, ApiError, errorMessage } from "@/lib/api";
import type { Endpoint, EventSummary, Paginated } from "@/lib/types";
import { useLive } from "@/stores/live";
import { useCan, useCurrentProject } from "@/stores/session";

const PAGE_SIZE = 50;

export default function EndpointDetailPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const project = useCurrentProject();
  const canEdit = useCan("editor");
  const [endpoint, setEndpoint] = useState<Endpoint | null>(null);
  const [missing, setMissing] = useState(false);

  useEffect(() => {
    if (!project) return;
    api<Endpoint>(`/projects/${project.id}/endpoints/${id}`)
      .then(setEndpoint)
      .catch((err) => (err instanceof ApiError && err.status === 404 ? setMissing(true) : toast.danger(errorMessage(err))));
  }, [project, id]);

  if (missing)
    return (
      <EmptyState
        title="Endpoint not found"
        description="It may have been deleted, or it belongs to another project."
        action={
          <Link href="/endpoints" className="text-sm text-accent hover:underline">
            Back to endpoints
          </Link>
        }
      />
    );
  if (!project || !endpoint)
    return (
      <div className="grid place-items-center py-24">
        <Spinner aria-label="Loading endpoint" />
      </div>
    );

  const update = async (body: Partial<Endpoint>) => {
    try {
      setEndpoint(await api<Endpoint>(`/projects/${project.id}/endpoints/${endpoint.id}`, { method: "PATCH", body }));
      return true;
    } catch (err) {
      toast.danger(errorMessage(err));
      return false;
    }
  };

  const remove = async () => {
    try {
      await api<void>(`/projects/${project.id}/endpoints/${endpoint.id}`, { method: "DELETE" });
      toast.success(`Deleted ${endpoint.name}`);
      router.push("/endpoints");
    } catch (err) {
      toast.danger(errorMessage(err));
    }
  };

  return (
    <>
      <Link href="/endpoints" className="mb-4 inline-flex items-center gap-1 text-xs text-muted hover:text-foreground">
        <ArrowLeft className="size-3.5" /> Endpoints
      </Link>

      <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
        <div className="flex min-w-0 items-center gap-3">
          <h1 className="truncate text-[26px] font-semibold tracking-tight">{endpoint.name}</h1>
          <LiveDotForProject />
        </div>
        {!canEdit && (
          <span className="rounded-md border border-border px-2 py-1 font-mono text-[11px] text-muted">read-only</span>
        )}
        {canEdit && <div className="flex items-center gap-3">
          <Switch isSelected={endpoint.enabled} onChange={(v) => update({ enabled: v })} size="sm">
            <Switch.Content>
              <Switch.Control>
                <Switch.Thumb />
              </Switch.Control>
              <span className="text-sm">{endpoint.enabled ? "Enabled" : "Disabled"}</span>
            </Switch.Content>
          </Switch>
          <AlertDialog>
            <Button isIconOnly size="sm" variant="ghost" aria-label="Delete endpoint">
              <Trash2 className="size-4" />
            </Button>
            <AlertDialog.Backdrop>
              <AlertDialog.Container>
                <AlertDialog.Dialog className="sm:max-w-[420px]">
                  <AlertDialog.Header>
                    <AlertDialog.Icon status="danger" />
                    <AlertDialog.Heading>Delete “{endpoint.name}”?</AlertDialog.Heading>
                  </AlertDialog.Header>
                  <AlertDialog.Body>
                    The URL stops working immediately and all captured requests are deleted.
                  </AlertDialog.Body>
                  <AlertDialog.Footer>
                    <Button slot="close" variant="tertiary">
                      Cancel
                    </Button>
                    <Button slot="close" variant="danger" onPress={remove}>
                      Delete endpoint
                    </Button>
                  </AlertDialog.Footer>
                </AlertDialog.Dialog>
              </AlertDialog.Container>
            </AlertDialog.Backdrop>
          </AlertDialog>
        </div>}
      </div>

      <UrlBar endpoint={endpoint} />

      <Tabs variant="secondary" className="mt-6">
        <Tabs.ListContainer>
          <Tabs.List aria-label="Endpoint sections">
            <Tabs.Tab id="requests">
              Requests
              <Tabs.Indicator />
            </Tabs.Tab>
            <Tabs.Tab id="response">
              Response
              <Tabs.Indicator />
            </Tabs.Tab>
            <Tabs.Tab id="rules">
              Rules
              <Tabs.Indicator />
            </Tabs.Tab>
            <Tabs.Tab id="schema">
              Schema
              <Tabs.Indicator />
            </Tabs.Tab>
            <Tabs.Tab id="integrate">
              Integrate
              <Tabs.Indicator />
            </Tabs.Tab>
          </Tabs.List>
        </Tabs.ListContainer>
        <Tabs.Panel id="requests" className="pt-5">
          <RequestsPanel projectId={project.id} endpoint={endpoint} />
        </Tabs.Panel>
        <Tabs.Panel id="response" className="pt-5">
          <ResponseSettings endpoint={endpoint} onSave={update} />
        </Tabs.Panel>
        <Tabs.Panel id="rules" className="pt-5">
          <RulesEditor projectId={project.id} endpoint={endpoint} />
        </Tabs.Panel>
        <Tabs.Panel id="schema" className="pt-5">
          <SchemaEditor projectId={project.id} endpoint={endpoint} onChange={setEndpoint} />
        </Tabs.Panel>
        <Tabs.Panel id="integrate" className="pt-5">
          <IntegrateTab endpoint={endpoint} />
        </Tabs.Panel>
      </Tabs>
    </>
  );
}

function LiveDotForProject() {
  const status = useLive((s) => s.status);
  return <LiveDot status={status} />;
}

function UrlBar({ endpoint }: { endpoint: Endpoint }) {
  const [sending, setSending] = useState(false);

  // Fire a sample request straight from the browser. The ingest service sends no
  // CORS headers, so use no-cors: the request is captured, the response is opaque.
  const sendTest = async () => {
    setSending(true);
    try {
      await fetch(`${endpoint.url}/test`, {
        method: "POST",
        mode: "no-cors",
        headers: { "Content-Type": "text/plain" },
        body: JSON.stringify({ event: "test.ping", sent_at: new Date().toISOString() }),
      });
      toast.success("Test request sent");
    } catch {
      toast.danger("Could not reach the ingest service");
    } finally {
      setSending(false);
    }
  };

  return (
    <div className="flex flex-col gap-2 rounded-lg border border-border bg-surface p-2 sm:flex-row sm:items-center">
      <div className="flex min-w-0 flex-1 items-center gap-2 rounded-md bg-background px-3 py-2">
        <span className="font-mono text-[11px] font-semibold text-accent">ANY</span>
        <code className="min-w-0 flex-1 truncate text-[13px]">{endpoint.url}</code>
        <CopyButton value={endpoint.url} label="Copy URL" />
      </div>
      <Button variant="secondary" isPending={sending} isDisabled={!endpoint.enabled} onPress={sendTest}>
        {!sending && <Send className="size-4" />} Send test request
      </Button>
    </div>
  );
}

function RequestsPanel({ projectId, endpoint }: { projectId: string; endpoint: Endpoint }) {
  const [events, setEvents] = useState<EventSummary[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [selected, setSelected] = useState<string | null>(null);
  const [fresh, setFresh] = useState<Set<string>>(new Set());
  const subscribe = useLive((s) => s.subscribe);

  const fetchPage = useCallback(
    (p: number) =>
      api<Paginated<EventSummary>>(
        `/projects/${projectId}/events?endpoint_id=${endpoint.id}&page=${p}&per_page=${PAGE_SIZE}`,
      ),
    [projectId, endpoint.id],
  );

  useEffect(() => {
    let cancelled = false;
    fetchPage(1)
      .then((r) => {
        if (cancelled) return;
        setEvents(r.data);
        setTotal(r.total);
        setPage(1);
        setSelected((s) => s ?? r.data[0]?.id ?? null);
      })
      .catch((err) => !cancelled && toast.danger(errorMessage(err)))
      .finally(() => !cancelled && setLoading(false));
    return () => {
      cancelled = true;
    };
  }, [fetchPage]);

  const loadMore = async () => {
    setLoading(true);
    try {
      const r = await fetchPage(page + 1);
      setEvents((prev) => [...prev, ...r.data.filter((e) => !prev.some((x) => x.id === e.id))]);
      setTotal(r.total);
      setPage(page + 1);
    } catch (err) {
      toast.danger(errorMessage(err));
    } finally {
      setLoading(false);
    }
  };

  useEffect(
    () =>
      subscribe((m) => {
        if (m.type !== "event.created") return;
        const ev = m.data as EventSummary;
        if (ev.endpoint_id !== endpoint.id) return;
        setEvents((prev) => (prev.some((e) => e.id === ev.id) ? prev : [ev, ...prev]));
        setTotal((t) => t + 1);
        setFresh((f) => new Set(f).add(ev.id));
        setSelected((s) => s ?? ev.id);
      }),
    [subscribe, endpoint.id],
  );

  const clearAll = async () => {
    try {
      await api(`/projects/${projectId}/events?endpoint_id=${endpoint.id}`, { method: "DELETE" });
      setEvents([]);
      setTotal(0);
      setSelected(null);
    } catch (err) {
      toast.danger(errorMessage(err));
    }
  };

  if (!loading && events.length === 0)
    return (
      <EmptyState
        icon={<Inbox className="size-5" strokeWidth={1.75} />}
        title="Waiting for the first request…"
        description="Send a request to the URL above. It appears here instantly."
      />
    );

  return (
    <div className="grid overflow-hidden rounded-lg border border-border bg-surface lg:h-[calc(100vh-320px)] lg:min-h-[520px] lg:grid-cols-[340px_1fr]">
      <div className="flex min-h-0 flex-col border-b border-border lg:border-b-0 lg:border-r">
        <div className="flex items-center justify-between border-b border-border px-4 py-2">
          <span className="flex items-center gap-3">
            <span className="font-mono text-[11px] text-muted">{total.toLocaleString()} requests</span>
            <KeyboardHint />
          </span>
          <AlertDialog>
            <Button size="sm" variant="ghost" className="h-7 text-xs">
              Clear
            </Button>
            <AlertDialog.Backdrop>
              <AlertDialog.Container>
                <AlertDialog.Dialog className="sm:max-w-[400px]">
                  <AlertDialog.Header>
                    <AlertDialog.Icon status="danger" />
                    <AlertDialog.Heading>Clear all requests?</AlertDialog.Heading>
                  </AlertDialog.Header>
                  <AlertDialog.Body>Every captured request for this endpoint will be deleted.</AlertDialog.Body>
                  <AlertDialog.Footer>
                    <Button slot="close" variant="tertiary">
                      Cancel
                    </Button>
                    <Button slot="close" variant="danger" onPress={clearAll}>
                      Clear history
                    </Button>
                  </AlertDialog.Footer>
                </AlertDialog.Dialog>
              </AlertDialog.Container>
            </AlertDialog.Backdrop>
          </AlertDialog>
        </div>
        <div className="max-h-[360px] min-h-0 flex-1 overflow-y-auto lg:max-h-none">
          <EventList events={events} selectedId={selected} onSelect={setSelected} freshIds={fresh} />
          {events.length < total && (
            <div className="p-3 text-center">
              <Button size="sm" variant="ghost" isPending={loading} onPress={loadMore}>
                Load more
              </Button>
            </div>
          )}
        </div>
      </div>
      <div className="min-h-0 min-w-0 overflow-y-auto">
        {selected ? (
          <EventInspector
            key={selected}
            projectId={projectId}
            eventId={selected}
            endpointUrl={endpoint.url}
            onDeleted={(id) => {
              setEvents((prev) => prev.filter((e) => e.id !== id));
              setTotal((t) => t - 1);
              setSelected(null);
            }}
          />
        ) : (
          <p className="p-10 text-center text-sm text-muted">Select a request to inspect it.</p>
        )}
      </div>
    </div>
  );
}
