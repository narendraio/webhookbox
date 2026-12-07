// Infers a JSON Schema (draft 2020-12) from a sample value. The result is a
// starting point: every observed property becomes required.
type Schema = Record<string, unknown>;

export function inferSchema(value: unknown): Schema {
  return { $schema: "https://json-schema.org/draft/2020-12/schema", ...infer(value) };
}

function infer(v: unknown): Schema {
  if (v === null) return { type: "null" };
  if (Array.isArray(v)) {
    if (v.length === 0) return { type: "array" };
    return { type: "array", items: merge(v.map(infer)) };
  }
  switch (typeof v) {
    case "string":
      return { type: "string" };
    case "number":
      return { type: Number.isInteger(v) ? "integer" : "number" };
    case "boolean":
      return { type: "boolean" };
    case "object": {
      const obj = v as Record<string, unknown>;
      const properties = Object.fromEntries(Object.entries(obj).map(([k, x]) => [k, infer(x)]));
      return { type: "object", properties, required: Object.keys(obj) };
    }
  }
  return {};
}

// Array items of different shapes: keep the first object's shape, or union simple types.
function merge(schemas: Schema[]): Schema {
  const types = Array.from(new Set(schemas.map((s) => s.type as string)));
  if (types.length === 1) return schemas[0];
  if (types.length === 2 && types.includes("integer") && types.includes("number")) return { type: "number" };
  return { type: types };
}
