/** Helpers that turn an OpenAPI operation into Try-it form fields. */

export type Schema = {
  type?: string;
  properties?: Record<string, Schema>;
  required?: string[];
  default?: unknown;
};

export type Parameter = {
  name: string;
  in?: string;
  required?: boolean;
  schema?: Schema;
};

export type PathItem = {
  parameters?: Parameter[];
  [method: string]: unknown;
};

export type OpenAPISpec = {
  paths?: Record<string, PathItem>;
};

export function schemaType(schema: Schema | undefined): string {
  return schema?.type || "string";
}

export function isPrimitiveSchema(schema: Schema | undefined): boolean {
  const t = schemaType(schema);
  return t === "string" || t === "number" || t === "integer" || t === "boolean";
}

export function jsonBodySchema(op: Record<string, unknown> | null): Schema | null {
  const rb = op?.requestBody as
    | { content?: Record<string, { schema?: Schema }> }
    | undefined;
  if (!rb?.content) return null;
  const content = rb.content["application/json"] || rb.content["application/*+json"];
  return content?.schema ?? null;
}

export function primitiveObjectProps(schema: Schema | null): string[] | null {
  if (!schema || schemaType(schema) !== "object" || !schema.properties) return null;
  const keys = Object.keys(schema.properties);
  if (!keys.length) return null;
  for (const k of keys) {
    if (!isPrimitiveSchema(schema.properties[k])) return null;
  }
  return keys;
}

export function opParameters(pathItem: PathItem | null, op: Record<string, unknown> | null): Parameter[] {
  const fromPath = pathItem?.parameters ?? [];
  const fromOp = (op?.parameters as Parameter[] | undefined) ?? [];
  return [...fromPath, ...fromOp];
}

export function findSpecOp(
  spec: OpenAPISpec | null,
  path: string,
  method: string,
): { pathItem: PathItem | null; op: Record<string, unknown> | null } {
  const item = spec?.paths?.[path];
  if (!item) return { pathItem: null, op: null };
  const op = item[String(method || "GET").toLowerCase()];
  return {
    pathItem: item,
    op: op && typeof op === "object" ? (op as Record<string, unknown>) : null,
  };
}

export function fieldValue(
  value: string,
  checked: boolean,
  schema: Schema | undefined,
): unknown {
  if (schemaType(schema) === "boolean") return checked;
  if (value === "" || value == null) return undefined;
  if (schemaType(schema) === "number" || schemaType(schema) === "integer") {
    const n = Number(value);
    return Number.isFinite(n) ? n : value;
  }
  return value;
}
