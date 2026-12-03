export type DiffLine = { kind: "same" | "add" | "del"; text: string };

/**
 * Line diff using a longest-common-subsequence table. Inputs above maxLines
 * fall back to a simple aligned comparison to keep the browser responsive.
 */
export function diffLines(a: string, b: string, maxLines = 3000): DiffLine[] {
  const x = a.split("\n");
  const y = b.split("\n");
  if (x.length > maxLines || y.length > maxLines) {
    const out: DiffLine[] = [];
    for (let i = 0; i < Math.max(x.length, y.length); i++) {
      if (x[i] === y[i]) out.push({ kind: "same", text: x[i] });
      else {
        if (x[i] !== undefined) out.push({ kind: "del", text: x[i] });
        if (y[i] !== undefined) out.push({ kind: "add", text: y[i] });
      }
    }
    return out;
  }
  const n = x.length;
  const m = y.length;
  const lcs: Uint32Array[] = Array.from({ length: n + 1 }, () => new Uint32Array(m + 1));
  for (let i = n - 1; i >= 0; i--)
    for (let j = m - 1; j >= 0; j--) lcs[i][j] = x[i] === y[j] ? lcs[i + 1][j + 1] + 1 : Math.max(lcs[i + 1][j], lcs[i][j + 1]);
  const out: DiffLine[] = [];
  let i = 0;
  let j = 0;
  while (i < n && j < m) {
    if (x[i] === y[j]) {
      out.push({ kind: "same", text: x[i] });
      i++;
      j++;
    } else if (lcs[i + 1][j] >= lcs[i][j + 1]) out.push({ kind: "del", text: x[i++] });
    else out.push({ kind: "add", text: y[j++] });
  }
  while (i < n) out.push({ kind: "del", text: x[i++] });
  while (j < m) out.push({ kind: "add", text: y[j++] });
  return out;
}

/** Pretty JSON with sorted keys so key order does not show up as a change. */
export function canonicalJson(text: string | null): string | null {
  if (text === null) return null;
  try {
    return JSON.stringify(sortKeys(JSON.parse(text)), null, 2);
  } catch {
    return null;
  }
}

function sortKeys(v: unknown): unknown {
  if (Array.isArray(v)) return v.map(sortKeys);
  if (v && typeof v === "object")
    return Object.fromEntries(
      Object.keys(v as object)
        .sort()
        .map((k) => [k, sortKeys((v as Record<string, unknown>)[k])]),
    );
  return v;
}
