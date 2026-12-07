"use client";

import { Button, Form, Input, Label, Modal, SearchField, TextField, toast } from "@heroui/react";
import { Plus, Webhook } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useMemo, useState } from "react";
import { CopyButton, EmptyState, PageHeader } from "@/components/ui";
import { api, errorMessage } from "@/lib/api";
import { timeAgo } from "@/lib/format";
import type { Endpoint, EndpointWithStats, ListResponse } from "@/lib/types";
import { useLive } from "@/stores/live";
import { useCan, useCurrentProject } from "@/stores/session";

export default function EndpointsPage() {
  const project = useCurrentProject();
  const canEdit = useCan("editor");
  const [endpoints, setEndpoints] = useState<EndpointWithStats[] | null>(null);
  const [createOpen, setCreateOpen] = useState(false);
  const [query, setQuery] = useState("");
  const subscribe = useLive((s) => s.subscribe);

  const load = useCallback(() => {
    if (!project) return;
    api<ListResponse<EndpointWithStats>>(`/projects/${project.id}/endpoints`)
      .then((r) => setEndpoints(r.data))
      .catch((err) => toast.danger(errorMessage(err)));
  }, [project]);

  useEffect(load, [load]);
  // Keep counters fresh as webhooks arrive.
  useEffect(
    () =>
      subscribe((m) => {
        if (m.type !== "event.created") return;
        const ev = m.data as { endpoint_id: string; received_at: string };
        setEndpoints((list) =>
          list?.map((e) =>
            e.id === ev.endpoint_id ? { ...e, event_count: e.event_count + 1, last_event_at: ev.received_at } : e,
          ) ?? null,
        );
      }),
    [subscribe],
  );

  const visible = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!endpoints || !q) return endpoints;
    return endpoints.filter((e) => e.name.toLowerCase().includes(q) || e.url.toLowerCase().includes(q));
  }, [endpoints, query]);

  if (!project) return null;

  return (
    <>
      <PageHeader
        eyebrow="Capture"
        title="Endpoints"
        description="Each endpoint has a unique URL that records every request sent to it."
        actions={
          canEdit && (
            <Button onPress={() => setCreateOpen(true)}>
              <Plus className="size-4" /> New endpoint
            </Button>
          )
        }
      />

      {endpoints?.length === 0 && (
        <EmptyState
          icon={<Webhook className="size-5" strokeWidth={1.75} />}
          title="No endpoints yet"
          description="Create an endpoint to get a URL you can point any webhook provider at."
          action={
            canEdit && (
              <Button onPress={() => setCreateOpen(true)}>
                <Plus className="size-4" /> Create endpoint
              </Button>
            )
          }
        />
      )}

      {endpoints && endpoints.length > 0 && (
        <div className="mb-4 flex items-center justify-between gap-3">
          <SearchField aria-label="Filter endpoints" className="w-full max-w-xs" value={query} onChange={setQuery}>
            <SearchField.Group>
              <SearchField.SearchIcon />
              <SearchField.Input placeholder="Filter by name or URL…" />
              {query && <SearchField.ClearButton />}
            </SearchField.Group>
          </SearchField>
          <span className="shrink-0 font-mono text-[11px] text-muted">
            {visible!.length === endpoints.length ? endpoints.length : `${visible!.length} of ${endpoints.length}`} endpoints
          </span>
        </div>
      )}

      {visible && endpoints && endpoints.length > 0 && visible.length === 0 && (
        <p className="rounded-lg border border-dashed border-border px-5 py-10 text-center text-sm text-muted">
          No endpoints match &ldquo;{query.trim()}&rdquo;
        </p>
      )}

      {visible && visible.length > 0 && (
        <div className="overflow-hidden rounded-lg border border-border bg-surface">
          <div className="hidden grid-cols-[1.2fr_2fr_90px_110px] gap-4 border-b border-border bg-surface-secondary/50 px-5 py-2 font-mono text-[10px] uppercase tracking-wider text-muted md:grid">
            <span>Name</span>
            <span>URL</span>
            <span className="text-right">Requests</span>
            <span className="text-right">Last request</span>
          </div>
          <ul className="divide-y divide-border">
            {visible.map((e) => (
              <li key={e.id} className="group relative">
                <div className="grid gap-2 px-5 py-3.5 transition-colors group-hover:bg-surface-secondary/40 md:grid-cols-[1.2fr_2fr_90px_110px] md:items-center md:gap-4">
                  <Link href={`/endpoints/${e.id}`} className="flex min-w-0 items-center gap-2.5 after:absolute after:inset-0">
                    <span className={`size-2 shrink-0 rounded-full ${e.enabled ? "bg-success" : "bg-surface-tertiary"}`} />
                    <span className="truncate text-sm font-medium">{e.name}</span>
                    {!e.enabled && <span className="font-mono text-[10px] uppercase text-muted">disabled</span>}
                  </Link>
                  <span className="relative z-10 flex min-w-0 items-center gap-1">
                    <code className="truncate text-xs text-muted">{e.url}</code>
                    <CopyButton value={e.url} label="Copy URL" />
                  </span>
                  <span className="font-mono text-xs md:text-right">{e.event_count.toLocaleString()}</span>
                  <span className="text-xs text-muted md:text-right">{e.last_event_at ? timeAgo(e.last_event_at) : "—"}</span>
                </div>
              </li>
            ))}
          </ul>
        </div>
      )}

      <CreateEndpointModal projectId={project.id} isOpen={createOpen} onOpenChange={setCreateOpen} />
    </>
  );
}

function CreateEndpointModal({
  projectId,
  isOpen,
  onOpenChange,
}: {
  projectId: string;
  isOpen: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const router = useRouter();
  const [name, setName] = useState("");
  const [pending, setPending] = useState(false);

  return (
    <Modal.Backdrop isOpen={isOpen} onOpenChange={onOpenChange}>
      <Modal.Container>
        <Modal.Dialog className="sm:max-w-[440px]">
          <Modal.CloseTrigger />
          <Form
            onSubmit={async (e) => {
              e.preventDefault();
              setPending(true);
              try {
                const ep = await api<Endpoint>(`/projects/${projectId}/endpoints`, { method: "POST", body: { name } });
                onOpenChange(false);
                setName("");
                router.push(`/endpoints/${ep.id}`);
              } catch (err) {
                toast.danger(errorMessage(err));
              } finally {
                setPending(false);
              }
            }}
          >
            <Modal.Header>
              <Modal.Heading>New endpoint</Modal.Heading>
            </Modal.Header>
            <Modal.Body className="pt-2">
              <p className="mb-4 text-sm text-muted">You get a unique URL immediately. Responses default to 200 OK.</p>
              <TextField value={name} onChange={setName} isRequired maxLength={100} autoFocus>
                <Label>Name</Label>
                <Input placeholder="Stripe payments" />
              </TextField>
            </Modal.Body>
            <Modal.Footer>
              <Button slot="close" variant="tertiary">
                Cancel
              </Button>
              <Button type="submit" isPending={pending} isDisabled={!name.trim()}>
                Create endpoint
              </Button>
            </Modal.Footer>
          </Form>
        </Modal.Dialog>
      </Modal.Container>
    </Modal.Backdrop>
  );
}
