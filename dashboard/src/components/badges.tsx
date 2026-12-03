import { statusTone } from "@/lib/format";

const METHOD_COLORS: Record<string, string> = {
  GET: "text-sky-500",
  POST: "text-emerald-500",
  PUT: "text-amber-500",
  PATCH: "text-violet-400",
  DELETE: "text-rose-500",
};

export function MethodBadge({ method, className = "" }: { method: string; className?: string }) {
  return (
    <span className={`inline-block w-14 shrink-0 font-mono text-[11px] font-semibold ${METHOD_COLORS[method] ?? "text-muted"} ${className}`}>
      {method}
    </span>
  );
}

const TONE: Record<string, string> = {
  success: "bg-success/12 text-success",
  warning: "bg-warning/15 text-warning",
  danger: "bg-danger/12 text-danger",
  default: "bg-surface-tertiary text-muted",
};

export function StatusBadge({ status }: { status: number }) {
  return (
    <span className={`inline-flex h-5 items-center rounded px-1.5 font-mono text-[11px] font-medium ${TONE[statusTone(status)]}`}>
      {status}
    </span>
  );
}

export function LiveDot({ status }: { status: "idle" | "connecting" | "open" | "closed" }) {
  const open = status === "open";
  return (
    <span className="inline-flex items-center gap-1.5 font-mono text-[11px] text-muted">
      <span className="relative flex size-2">
        {open && <span className="absolute inline-flex size-full animate-ping rounded-full bg-success opacity-60" />}
        <span className={`relative inline-flex size-2 rounded-full ${open ? "bg-success" : "bg-surface-tertiary"}`} />
      </span>
      {open ? "Live" : status === "connecting" ? "Connecting" : "Offline"}
    </span>
  );
}
