export function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / 1024 / 1024).toFixed(1)} MB`;
}

export function formatDuration(us: number): string {
  if (us < 1000) return `${us} µs`;
  if (us < 1_000_000) return `${(us / 1000).toFixed(1)} ms`;
  return `${(us / 1_000_000).toFixed(2)} s`;
}

export function timeAgo(iso: string, now = Date.now()): string {
  const s = Math.max(0, Math.round((now - new Date(iso).getTime()) / 1000));
  if (s < 5) return "just now";
  if (s < 60) return `${s}s ago`;
  const m = Math.round(s / 60);
  if (m < 60) return `${m}m ago`;
  const h = Math.round(m / 60);
  if (h < 24) return `${h}h ago`;
  return `${Math.round(h / 24)}d ago`;
}

export function formatTime(iso: string): string {
  return new Date(iso).toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit", second: "2-digit" });
}

export function statusTone(status: number): "success" | "warning" | "danger" | "default" {
  if (status >= 200 && status < 300) return "success";
  if (status >= 400 && status < 500) return "warning";
  if (status >= 500) return "danger";
  return "default";
}

export function decodeBase64(b64: string): Uint8Array {
  const bin = atob(b64);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

/** Build a cURL command that reproduces a captured request against url. */
export function toCurl(url: string, method: string, headers: Record<string, string[]>, body: string | null): string {
  const q = (s: string) => `'${s.replace(/'/g, `'\\''`)}'`;
  const skip = new Set(["host", "content-length", "connection", "accept-encoding"]);
  const parts = [`curl -X ${method} ${q(url)}`];
  for (const [k, vs] of Object.entries(headers)) {
    if (skip.has(k.toLowerCase())) continue;
    for (const v of vs) parts.push(`-H ${q(`${k}: ${v}`)}`);
  }
  if (body) parts.push(`--data-raw ${q(body)}`);
  return parts.join(" \\\n  ");
}
