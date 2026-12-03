"use client";

import { Download } from "lucide-react";
import { useMemo } from "react";
import { decodeBase64, formatBytes } from "@/lib/format";

type Kind = "empty" | "json" | "xml" | "form" | "text" | "binary";

function detect(contentType: string, text: string | null, size: number): Kind {
  if (size === 0) return "empty";
  if (text === null) return "binary";
  const ct = contentType.toLowerCase();
  if (ct.includes("json")) return "json";
  if (ct.includes("xml")) return "xml";
  if (ct.includes("x-www-form-urlencoded")) return "form";
  const t = text.trimStart();
  if (t.startsWith("{") || t.startsWith("[")) {
    try {
      JSON.parse(text);
      return "json";
    } catch {
      /* not JSON */
    }
  }
  if (t.startsWith("<")) return "xml";
  return "text";
}

/** Indent XML for display without parsing it into a DOM. */
function prettyXml(xml: string): string {
  let depth = 0;
  return xml
    .replace(/>\s*</g, ">\n<")
    .split("\n")
    .map((line) => {
      if (/^<\/[^>]+>/.test(line)) depth = Math.max(0, depth - 1);
      const out = "  ".repeat(depth) + line;
      if (/^<[^!?/][^>]*[^/]>$/.test(line) && !/<\/[^>]+>$/.test(line)) depth++;
      return out;
    })
    .join("\n");
}

function hexDump(bytes: Uint8Array, limit = 4096): string {
  const lines: string[] = [];
  const n = Math.min(bytes.length, limit);
  for (let off = 0; off < n; off += 16) {
    const chunk = bytes.subarray(off, Math.min(off + 16, n));
    const hex = Array.from(chunk, (b) => b.toString(16).padStart(2, "0")).join(" ");
    const ascii = Array.from(chunk, (b) => (b >= 32 && b < 127 ? String.fromCharCode(b) : ".")).join("");
    lines.push(`${off.toString(16).padStart(8, "0")}  ${hex.padEnd(47)}  ${ascii}`);
  }
  if (bytes.length > limit) lines.push(`… ${formatBytes(bytes.length - limit)} more`);
  return lines.join("\n");
}

export function BodyViewer({
  contentType,
  text,
  base64,
  size,
  filename = "body.bin",
}: {
  contentType: string;
  text: string | null;
  base64: string;
  size: number;
  filename?: string;
}) {
  const kind = detect(contentType, text, size);

  const rendered = useMemo(() => {
    if (kind === "json") {
      try {
        return JSON.stringify(JSON.parse(text!), null, 2);
      } catch {
        return text!;
      }
    }
    if (kind === "xml") return prettyXml(text!);
    if (kind === "binary") return hexDump(decodeBase64(base64));
    return text ?? "";
  }, [kind, text, base64]);

  const download = () => {
    const bytes = decodeBase64(base64);
    const url = URL.createObjectURL(new Blob([bytes.buffer as ArrayBuffer], { type: contentType || "application/octet-stream" }));
    const a = document.createElement("a");
    a.href = url;
    a.download = filename;
    a.click();
    URL.revokeObjectURL(url);
  };

  if (kind === "empty") return <p className="py-6 text-center text-sm text-muted">No body</p>;

  return (
    <div>
      <div className="mb-2 flex items-center justify-between">
        <span className="font-mono text-[11px] uppercase tracking-wider text-muted">
          {kind} · {formatBytes(size)}
        </span>
        <button
          type="button"
          onClick={download}
          className="inline-flex items-center gap-1 text-xs text-muted transition-colors hover:text-foreground"
        >
          <Download className="size-3.5" /> Download
        </button>
      </div>
      {kind === "form" ? (
        <KeyValueTable rows={Array.from(new URLSearchParams(text!).entries()).map(([k, v]) => [k, v])} />
      ) : (
        <pre className="max-h-[60vh] overflow-auto rounded-md border border-border bg-background p-4 font-mono text-xs leading-5">
          {kind === "json" ? <JsonHighlight json={rendered} /> : rendered}
        </pre>
      )}
    </div>
  );
}

function JsonHighlight({ json }: { json: string }) {
  const parts = json.split(/("(?:\\.|[^"\\])*"(?:\s*:)?|\btrue\b|\bfalse\b|\bnull\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?)/g);
  return (
    <>
      {parts.map((p, i) => {
        if (i % 2 === 0) return p;
        let cls = "text-amber-500";
        if (p.startsWith('"')) cls = p.trimEnd().endsWith(":") ? "text-sky-400" : "text-emerald-500";
        else if (p === "true" || p === "false" || p === "null") cls = "text-violet-400";
        return (
          <span key={i} className={cls}>
            {p}
          </span>
        );
      })}
    </>
  );
}

export function KeyValueTable({ rows, empty = "None" }: { rows: [string, string][]; empty?: string }) {
  if (rows.length === 0) return <p className="py-6 text-center text-sm text-muted">{empty}</p>;
  return (
    <div className="overflow-hidden rounded-md border border-border">
      <table className="w-full text-[13px]">
        <tbody className="divide-y divide-border">
          {rows.map(([k, v], i) => (
            <tr key={`${k}-${i}`} className="align-top">
              <td className="w-[38%] break-all bg-surface-secondary/40 px-3 py-2 font-mono text-xs text-muted">{k}</td>
              <td className="break-all px-3 py-2 font-mono text-xs">{v}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
