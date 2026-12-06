"use client";

import { AlertDialog, Button, ListBox, SearchField, Select, Spinner, toast } from "@heroui/react";
import { ChevronLeft, ChevronRight, History } from "lucide-react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useEffect, useMemo, useState } from "react";
import { EventInspector } from "@/components/events/event-inspector";
import { EventList, KeyboardHint } from "@/components/events/event-list";
import { EmptyState, PageHeader } from "@/components/ui";
import { api, errorMessage } from "@/lib/api";
import type { EndpointWithStats, EventSummary, ListResponse, Paginated } from "@/lib/types";
import { useLive } from "@/stores/live";
import { useCan, useCurrentProject } from "@/stores/session";

const PER_PAGE = 50;
const METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE"];
const STATUSES = ["2xx", "3xx", "4xx", "5xx"];
const RANGES: Record<string, { label: string; ms: number }> = {
  "1h": { label: "Last hour", ms: 3600e3 },
  "24h": { label: "Last 24 hours", ms: 86400e3 },
  "7d": { label: "Last 7 days", ms: 7 * 86400e3 },
  "30d": { label: "Last 30 days", ms: 30 * 86400e3 },
};

export function EventsView() {
  const project = useCurrentProject();
  const canEdit = useCan("editor");
  const router = useRouter();
  const pathname = usePathname();
  const params = useSearchParams();
  const [endpoints, setEndpoints] = useState<EndpointWithStats[]>([]);
  const [result, setResult] = useState<Paginated<EventSummary> | null>(null);
  const [selected, setSelected] = useState<string | null>(null);
  const [search, setSearch] = useState(params.get("q") ?? "");
  const [newCount, setNewCount] = useState(0);
  const subscribe = useLive((s) => s.subscribe);

  const filters = useMemo(
    () => ({
      q: params.get("q") ?? "",
      endpoint: params.get("endpoint") ?? "",
      method: params.get("method") ?? "",
      status: params.get("status") ?? "",
      range: params.get("range") ?? "",
      schema: params.get("schema") ?? "",
      page: Math.max(1, Number(params.get("page") ?? 1) || 1),
    }),
    [params],
  );

  const setFilter = (key: string, value: string) => {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value);
    else next.delete(key);
    if (key !== "page") next.delete("page");
    router.replace(`${pathname}?${next}`);
  };

  useEffect(() => {
    if (!project) return;
    api<ListResponse<EndpointWithStats>>(`/projects/${project.id}/endpoints`).then((r) => setEndpoints(r.data), () => undefined);
  }, [project]);

  const [reloadTick, setReloadTick] = useState(0);
  const requestKey = project ? `${project.id}|${params.toString()}|${reloadTick}` : "";
  const [loadedKey, setLoadedKey] = useState("");
  const loading = requestKey !== loadedKey;
  const load = useCallback(() => setReloadTick((t) => t + 1), []);

  useEffect(() => {
    if (!project) return;
    const q = new URLSearchParams({ page: String(filters.page), per_page: String(PER_PAGE) });
    if (filters.q) q.set("q", filters.q);
    if (filters.endpoint) q.set("endpoint_id", filters.endpoint);
    if (filters.method) q.set("method", filters.method);
    if (filters.status) q.set("status", filters.status);
    if (filters.schema) q.set("schema", filters.schema);
    if (filters.range && RANGES[filters.range]) q.set("from", new Date(Date.now() - RANGES[filters.range].ms).toISOString());
    let cancelled = false;
    api<Paginated<EventSummary>>(`/projects/${project.id}/events?${q}`)
      .then((r) => {
        if (cancelled) return;
        setResult(r);
        setNewCount(0);
        setSelected((s) => (s && r.data.some((e) => e.id === s) ? s : (r.data[0]?.id ?? null)));
      })
      .catch((err) => !cancelled && toast.danger(errorMessage(err)))
      .finally(() => !cancelled && setLoadedKey(requestKey));
    return () => {
      cancelled = true;
    };
  }, [project, filters, requestKey]);

  // Don't reshuffle a filtered, paginated list under the user: count arrivals instead.
  useEffect(() => subscribe((m) => m.type === "event.created" && setNewCount((n) => n + 1)), [subscribe]);

  if (!project) return null;

  const pages = result ? Math.max(1, Math.ceil(result.total / PER_PAGE)) : 1;
  const endpointUrl = (id: string) => endpoints.find((e) => e.id === id)?.url;
  const selectedSummary = result?.data.find((e) => e.id === selected);
  const hasFilters = Boolean(
    filters.q || filters.endpoint || filters.method || filters.status || filters.range || filters.schema,
  );

  const clearHistory = async () => {
    try {
      const r = await api<{ deleted: number }>(
        `/projects/${project.id}/events${filters.endpoint ? `?endpoint_id=${filters.endpoint}` : ""}`,
        { method: "DELETE" },
      );
      toast.success(`Deleted ${r.deleted} events`);
      load();
    } catch (err) {
      toast.danger(errorMessage(err));
    }
  };

  return (
    <>
      <PageHeader
        eyebrow="Inspect"
        title="Event History"
        description="Search, filter and inspect every captured request."
        actions={
          canEdit && <AlertDialog>
            <Button variant="ghost" className="text-danger" isDisabled={!result?.total}>
              Clear history
            </Button>
            <AlertDialog.Backdrop>
              <AlertDialog.Container>
                <AlertDialog.Dialog className="sm:max-w-[420px]">
                  <AlertDialog.Header>
                    <AlertDialog.Icon status="danger" />
                    <AlertDialog.Heading>
                      {filters.endpoint ? "Clear this endpoint's history?" : "Clear all event history?"}
                    </AlertDialog.Heading>
                  </AlertDialog.Header>
                  <AlertDialog.Body>
                    {filters.endpoint
                      ? "All captured requests for the selected endpoint will be deleted."
                      : "All captured requests in this project will be deleted."}
                  </AlertDialog.Body>
                  <AlertDialog.Footer>
                    <Button slot="close" variant="tertiary">
                      Cancel
                    </Button>
                    <Button slot="close" variant="danger" onPress={clearHistory}>
                      Delete events
                    </Button>
                  </AlertDialog.Footer>
                </AlertDialog.Dialog>
              </AlertDialog.Container>
            </AlertDialog.Backdrop>
          </AlertDialog>
        }
      />

      <div className="mb-4 flex flex-wrap items-center gap-2">
        <SearchField
          aria-label="Search events"
          className="w-full sm:w-72"
          value={search}
          onChange={setSearch}
          onSubmit={(v) => setFilter("q", v.trim())}
          onClear={() => setFilter("q", "")}
        >
          <SearchField.Group>
            <SearchField.SearchIcon />
            <SearchField.Input placeholder="Path, header or body text…" />
            <SearchField.ClearButton />
          </SearchField.Group>
        </SearchField>
        <FilterSelect
          label="Endpoint"
          value={filters.endpoint}
          onChange={(v) => setFilter("endpoint", v)}
          options={endpoints.map((e) => [e.id, e.name])}
          width="w-48"
        />
        <FilterSelect label="Method" value={filters.method} onChange={(v) => setFilter("method", v)} options={METHODS.map((m) => [m, m])} />
        <FilterSelect label="Status" value={filters.status} onChange={(v) => setFilter("status", v)} options={STATUSES.map((s) => [s, s])} />
        <FilterSelect
          label="Time"
          value={filters.range}
          onChange={(v) => setFilter("range", v)}
          options={Object.entries(RANGES).map(([k, r]) => [k, r.label])}
          width="w-40"
        />
        <FilterSelect
          label="Schema"
          value={filters.schema}
          onChange={(v) => setFilter("schema", v)}
          options={[["invalid", "Invalid payloads"]]}
          width="w-40"
        />
        {hasFilters && (
          <Button size="sm" variant="ghost" onPress={() => (setSearch(""), router.replace(pathname))}>
            Reset
          </Button>
        )}
        {newCount > 0 && (
          <Button size="sm" variant="secondary" className="ml-auto" onPress={load}>
            {newCount} new · refresh
          </Button>
        )}
      </div>

      {result && result.total === 0 ? (
        <EmptyState
          icon={<History className="size-5" strokeWidth={1.75} />}
          title={hasFilters ? "No events match these filters" : "No events yet"}
          description={hasFilters ? "Try widening the time range or clearing filters." : "Requests sent to your endpoints show up here."}
        />
      ) : (
        <div className="grid overflow-hidden rounded-lg border border-border bg-surface lg:h-[calc(100vh-300px)] lg:min-h-[520px] lg:grid-cols-[380px_1fr]">
          <div className="flex min-h-0 flex-col border-b border-border lg:border-b-0 lg:border-r">
            <div className="flex items-center justify-between border-b border-border px-4 py-2">
              <span className="font-mono text-[11px] text-muted">
                {result ? `${result.total.toLocaleString()} events` : "Loading…"}
              </span>
              <KeyboardHint />
              {loading && <Spinner size="sm" aria-label="Loading" />}
            </div>
            <div className="max-h-[360px] min-h-0 flex-1 overflow-y-auto lg:max-h-none">
              {result && <EventList events={result.data} selectedId={selected} onSelect={setSelected} showEndpoint />}
            </div>
            <div className="flex items-center justify-between border-t border-border px-3 py-2">
              <Button
                isIconOnly
                size="sm"
                variant="ghost"
                aria-label="Previous page"
                isDisabled={filters.page <= 1}
                onPress={() => setFilter("page", String(filters.page - 1))}
              >
                <ChevronLeft className="size-4" />
              </Button>
              <span className="font-mono text-[11px] text-muted">
                Page {filters.page} of {pages}
              </span>
              <Button
                isIconOnly
                size="sm"
                variant="ghost"
                aria-label="Next page"
                isDisabled={filters.page >= pages}
                onPress={() => setFilter("page", String(filters.page + 1))}
              >
                <ChevronRight className="size-4" />
              </Button>
            </div>
          </div>
          <div className="min-h-0 min-w-0 overflow-y-auto">
            {selected && selectedSummary ? (
              <EventInspector
                key={selected}
                projectId={project.id}
                eventId={selected}
                endpointUrl={endpointUrl(selectedSummary.endpoint_id)}
                onDeleted={() => {
                  setSelected(null);
                  load();
                }}
              />
            ) : (
              <p className="p-10 text-center text-sm text-muted">Select an event to inspect it.</p>
            )}
          </div>
        </div>
      )}
    </>
  );
}

function FilterSelect({
  label,
  value,
  onChange,
  options,
  width = "w-32",
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  options: [string, string][];
  width?: string;
}) {
  return (
    <Select
      aria-label={label}
      className={width}
      value={value || "__all"}
      onChange={(k) => onChange(k === "__all" || k == null ? "" : String(k))}
    >
      <Select.Trigger>
        <Select.Value />
        <Select.Indicator />
      </Select.Trigger>
      <Select.Popover>
        <ListBox>
          <ListBox.Item id="__all" textValue={`All ${label.toLowerCase()}s`}>
            {`Any ${label.toLowerCase()}`}
            <ListBox.ItemIndicator />
          </ListBox.Item>
          {options.map(([id, text]) => (
            <ListBox.Item key={id} id={id} textValue={text}>
              {text}
              <ListBox.ItemIndicator />
            </ListBox.Item>
          ))}
        </ListBox>
      </Select.Popover>
    </Select>
  );
}
