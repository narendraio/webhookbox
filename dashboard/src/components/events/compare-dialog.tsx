"use client";

import { Button, Modal, Spinner } from "@heroui/react";
import { GitCompare } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { MethodBadge, StatusBadge } from "@/components/badges";
import { api, errorMessage } from "@/lib/api";
import { canonicalJson, diffLines, type DiffLine } from "@/lib/diff";
import { formatTime } from "@/lib/format";
import type { EventDetail, EventSummary, Paginated } from "@/lib/types";

/** "Compare" action: pick another request from the same endpoint and diff them. */
export function CompareButton({ projectId, event }: { projectId: string; event: EventDetail }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button size="sm" variant="ghost" onPress={() => setOpen(true)}>
        <GitCompare className="size-3.5" /> Compare
      </Button>
      <Modal.Backdrop isOpen={open} onOpenChange={setOpen}>
        <Modal.Container size="cover">
          <Modal.Dialog className="max-h-[90vh] sm:max-w-[1100px]">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>Compare requests</Modal.Heading>
            </Modal.Header>
            <Modal.Body className="overflow-y-auto">{open && <CompareBody projectId={projectId} base={event} />}</Modal.Body>
          </Modal.Dialog>
        </Modal.Container>
      </Modal.Backdrop>
    </>
  );
}

function CompareBody({ projectId, base }: { projectId: string; base: EventDetail }) {
  const [candidates, setCandidates] = useState<EventSummary[] | null>(null);
  const [otherId, setOtherId] = useState<string | null>(null);
  const [other, setOther] = useState<EventDetail | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    api<Paginated<EventSummary>>(`/projects/${projectId}/events?endpoint_id=${base.endpoint_id}&per_page=30`)
      .then((r) => {
        const list = r.data.filter((e) => e.id !== base.id);
        setCandidates(list);
        setOtherId(list[0]?.id ?? null);
      })
      .catch((err) => setError(errorMessage(err)));
  }, [projectId, base.endpoint_id, base.id]);

  useEffect(() => {
    if (!otherId) return;
    let cancelled = false;
    api<EventDetail>(`/projects/${projectId}/events/${otherId}`)
      .then((e) => !cancelled && setOther(e))
      .catch((err) => !cancelled && setError(errorMessage(err)));
    return () => {
      cancelled = true;
    };
  }, [projectId, otherId]);

  if (error) return <p className="text-sm text-danger">{error}</p>;
  if (!candidates) return <Spinner aria-label="Loading" />;
  if (candidates.length === 0) return <p className="py-8 text-center text-sm text-muted">This endpoint has no other request to compare with.</p>;

  // Older request on the left, newer on the right.
  const [left, right] = other && new Date(other.received_at) > new Date(base.received_at) ? [base, other] : [other, base];

  return (
    <div className="grid gap-5 lg:grid-cols-[260px_1fr]">
      <div className="max-h-[70vh] overflow-y-auto rounded-md border border-border">
        <p className="border-b border-border px-3 py-2 font-mono text-[10px] uppercase tracking-wider text-muted">Compare with</p>
        <ul className="divide-y divide-border">
          {candidates.map((c) => (
            <li key={c.id}>
              <button
                type="button"
                onClick={() => (setOther(null), setOtherId(c.id))}
                className={`flex w-full items-center gap-2 px-3 py-2 text-left text-xs ${c.id === otherId ? "bg-surface-secondary" : "hover:bg-surface-secondary/50"}`}
              >
                <MethodBadge method={c.method} className="w-12" />
                <span className="min-w-0 flex-1 truncate font-mono">{c.path}</span>
                <span className="text-muted">{formatTime(c.received_at)}</span>
              </button>
            </li>
          ))}
        </ul>
      </div>
      {!other || !left || !right ? (
        <Spinner aria-label="Loading request" />
      ) : (
        <DiffView left={left} right={right} />
      )}
    </div>
  );
}

function DiffView({ left, right }: { left: EventDetail; right: EventDetail }) {
  const headerRows = useMemo(() => {
    const keys = Array.from(new Set([...Object.keys(left.headers), ...Object.keys(right.headers)])).sort();
    return keys.map((k) => {
      const a = left.headers[k]?.join(", ");
      const b = right.headers[k]?.join(", ");
      return { k, a, b, changed: a !== b };
    });
  }, [left, right]);

  const body = useMemo(() => {
    const a = canonicalJson(left.body_text) ?? left.body_text ?? `<binary, ${left.body_size} bytes>`;
    const b = canonicalJson(right.body_text) ?? right.body_text ?? `<binary, ${right.body_size} bytes>`;
    return diffLines(a, b);
  }, [left, right]);

  const changes = body.filter((l) => l.kind !== "same").length;
  const headerChanges = headerRows.filter((r) => r.changed).length;

  return (
    <div className="flex min-w-0 flex-col gap-5">
      <div className="grid grid-cols-2 gap-3 text-xs">
        {[left, right].map((e, i) => (
          <div key={e.id} className="flex items-center gap-2 rounded-md border border-border px-3 py-2">
            <span className="font-mono text-[10px] uppercase text-muted">{i === 0 ? "older" : "newer"}</span>
            <MethodBadge method={e.method} className="w-auto" />
            <code className="min-w-0 flex-1 truncate">{e.path}</code>
            <StatusBadge status={e.response_status} />
            <span className="text-muted">{formatTime(e.received_at)}</span>
          </div>
        ))}
      </div>

      <section>
        <h3 className="mb-2 text-sm font-semibold">
          Body <span className="font-normal text-muted">· {changes === 0 ? "identical" : `${changes} changed lines`}</span>
        </h3>
        <pre className="max-h-[50vh] overflow-auto rounded-md border border-border bg-background py-2 font-mono text-xs leading-5">
          {body.map((l, i) => (
            <Line key={i} line={l} />
          ))}
        </pre>
      </section>

      <section>
        <h3 className="mb-2 text-sm font-semibold">
          Headers <span className="font-normal text-muted">· {headerChanges === 0 ? "identical" : `${headerChanges} differ`}</span>
        </h3>
        <div className="overflow-hidden rounded-md border border-border">
          <table className="w-full table-fixed text-xs">
            <tbody className="divide-y divide-border">
              {headerRows.map((r) => (
                <tr key={r.k} className={r.changed ? "bg-warning/5" : ""}>
                  <td className="w-1/4 break-all px-3 py-1.5 font-mono text-muted">{r.k}</td>
                  <td className={`break-all px-3 py-1.5 font-mono ${r.changed ? "text-danger" : ""}`}>{r.a ?? "—"}</td>
                  <td className={`break-all px-3 py-1.5 font-mono ${r.changed ? "text-success" : ""}`}>{r.b ?? "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
}

function Line({ line }: { line: DiffLine }) {
  const style =
    line.kind === "add" ? "bg-success/10 text-success" : line.kind === "del" ? "bg-danger/10 text-danger" : "text-muted";
  const sign = line.kind === "add" ? "+" : line.kind === "del" ? "−" : " ";
  return (
    <div className={`px-3 ${style}`}>
      <span className="mr-3 select-none opacity-60">{sign}</span>
      {line.text}
    </div>
  );
}
