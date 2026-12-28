import { useEffect, useState } from "react";
import { api } from "../api";
import type { CatalogApp, OpenAPICatalog, OpenAPIOperation } from "../types";
import { PageHeader } from "../shared/PageHeader";
import { Button } from "../shared/Button";
import { Badge } from "../shared/Badge";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Field, TextArea, TextInput } from "../shared/Field";
import { Panel } from "../shared/Panel";
import {
  fieldValue,
  findSpecOp,
  isPrimitiveSchema,
  jsonBodySchema,
  opParameters,
  primitiveObjectProps,
  schemaType,
  type OpenAPISpec,
  type Schema,
} from "./openapi";

type FieldState = Record<string, { value: string; checked: boolean }>;

function TryItForm({
  op,
  spec,
}: {
  op: OpenAPIOperation;
  spec: OpenAPISpec | null;
}) {
  const found = findSpecOp(spec, op.path, op.method);
  const params = opParameters(found.pathItem, found.op).filter(
    (p) => p && (p.in === "query" || p.in === "path") && isPrimitiveSchema(p.schema || { type: "string" }),
  );
  const bodySchema = jsonBodySchema(found.op);
  const bodyKeys = primitiveObjectProps(bodySchema);
  const method = (op.method || "GET").toUpperCase();
  const needsRawBody =
    !bodyKeys &&
    Boolean(
      bodySchema || (method !== "GET" && method !== "HEAD" && method !== "DELETE"),
    );

  const [fields, setFields] = useState<FieldState>(() => {
    const init: FieldState = {};
    for (const p of params) {
      const schema = p.schema || { type: "string" };
      init[p.name] = {
        value: schema.default != null ? String(schema.default) : "",
        checked: Boolean(schema.default),
      };
    }
    if (bodyKeys && bodySchema?.properties) {
      for (const k of bodyKeys) {
        const schema = bodySchema.properties[k];
        init[k] = {
          value: schema?.default != null ? String(schema.default) : "",
          checked: Boolean(schema?.default),
        };
      }
    }
    return init;
  });
  const [rawBody, setRawBody] = useState(
    bodySchema && schemaType(bodySchema) === "object" ? "{}" : "",
  );
  const [output, setOutput] = useState<string | null>(null);

  function setField(name: string, patch: Partial<{ value: string; checked: boolean }>) {
    setFields((cur) => ({
      ...cur,
      [name]: { value: cur[name]?.value ?? "", checked: cur[name]?.checked ?? false, ...patch },
    }));
  }

  async function send() {
    setOutput("…");
    try {
      let url = op.gateway_path || op.path;
      const q = new URLSearchParams();
      for (const p of params) {
        const state = fields[p.name];
        if (!state) continue;
        const val = fieldValue(state.value, state.checked, p.schema || { type: "string" });
        if (val === undefined) continue;
        if (p.in === "path") {
          url = url.replace(`{${p.name}}`, encodeURIComponent(String(val)));
        } else {
          q.set(p.name, String(val));
        }
      }
      const qs = q.toString();
      if (qs) url += (url.includes("?") ? "&" : "?") + qs;

      const init: RequestInit = {
        method,
        credentials: "same-origin",
        headers: { Accept: "application/json" },
      };
      if (bodyKeys && bodySchema?.properties) {
        const obj: Record<string, unknown> = {};
        for (const k of bodyKeys) {
          const state = fields[k];
          const val = fieldValue(
            state?.value ?? "",
            state?.checked ?? false,
            bodySchema.properties[k],
          );
          if (val !== undefined) obj[k] = val;
        }
        (init.headers as Record<string, string>)["Content-Type"] = "application/json";
        init.body = JSON.stringify(obj);
      } else if (needsRawBody) {
        (init.headers as Record<string, string>)["Content-Type"] = "application/json";
        init.body = rawBody || "{}";
      }
      const res = await fetch(url, init);
      const text = await res.text();
      setOutput(`${res.status} ${res.statusText}\n${text}`);
    } catch (err) {
      setOutput(String(err));
    }
  }

  return (
    <div className="gd-try-form">
      {params.map((p) => (
        <SchemaField
          key={`p-${p.name}`}
          name={p.name}
          schema={p.schema || { type: "string" }}
          required={Boolean(p.required)}
          state={fields[p.name]}
          onChange={setField}
        />
      ))}
      {bodyKeys && bodySchema?.properties
        ? bodyKeys.map((k) => (
            <SchemaField
              key={`b-${k}`}
              name={k}
              schema={bodySchema.properties![k]}
              required={(bodySchema.required || []).includes(k)}
              state={fields[k]}
              onChange={setField}
            />
          ))
        : null}
      {needsRawBody ? (
        <Field label="JSON body">
          <TextArea value={rawBody} onChange={(e) => setRawBody(e.target.value)} />
        </Field>
      ) : null}
      <div className="gd-try-actions">
        <Button variant="primary" onClick={() => void send()}>
          Send
        </Button>
      </div>
      {output != null ? <pre className="gd-try-out">{output}</pre> : null}
    </div>
  );
}

function SchemaField({
  name,
  schema,
  required,
  state,
  onChange,
}: {
  name: string;
  schema: Schema;
  required: boolean;
  state?: { value: string; checked: boolean };
  onChange: (name: string, patch: Partial<{ value: string; checked: boolean }>) => void;
}) {
  const t = schemaType(schema);
  const label = `${name}${required ? " *" : ""} (${t})`;
  if (t === "boolean") {
    return (
      <Field label={label}>
        <input
          type="checkbox"
          checked={state?.checked ?? false}
          onChange={(e) => onChange(name, { checked: e.target.checked })}
        />
      </Field>
    );
  }
  return (
    <Field label={label}>
      <TextInput
        type={t === "number" || t === "integer" ? "number" : "text"}
        step={t === "integer" ? "1" : "any"}
        value={state?.value ?? ""}
        onChange={(e) => onChange(name, { value: e.target.value })}
      />
    </Field>
  );
}

function AppBlock({ app }: { app: CatalogApp }) {
  const [spec, setSpec] = useState<OpenAPISpec | null>(null);
  const [openKey, setOpenKey] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api<OpenAPISpec>(app.spec_url)
      .then((doc) => {
        if (!cancelled) setSpec(doc);
      })
      .catch(() => {
        if (!cancelled) setSpec(null);
      });
    return () => {
      cancelled = true;
    };
  }, [app.spec_url]);

  return (
    <div style={{ marginBottom: "1.5rem" }}>
      <h2 style={{ fontSize: "1.05rem", margin: "0 0 0.35rem" }}>{app.name || app.id}</h2>
      <div className="gd-toolbar">
        <Badge>{app.id}</Badge>
        {app.version ? <span className="gd-muted">v{app.version}</span> : null}
        <a href={app.spec_url} target="_blank" rel="noopener">
          Raw OpenAPI
        </a>
      </div>
      {(app.operations || []).map((op) => {
        const key = `${op.method}:${op.path}`;
        return (
          <div className="gd-op-row" key={key}>
            <span className={`gd-method ${(op.method || "").toLowerCase()}`}>
              {op.method || "?"}
            </span>
            <span className="gd-op-path">{op.gateway_path || op.path}</span>
            {op.summary ? <span className="gd-muted">{op.summary}</span> : null}
            <Button onClick={() => setOpenKey((cur) => (cur === key ? null : key))}>
              Try it
            </Button>
            {openKey === key ? <TryItForm op={op} spec={spec} /> : null}
          </div>
        );
      })}
    </div>
  );
}

/** API Docs: Routes-filtered OpenAPI catalog with a same-origin Try it form. */
export function ApiDocsApp() {
  const [catalog, setCatalog] = useState<OpenAPICatalog | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    api<OpenAPICatalog>("/api/openapi")
      .then((doc) => {
        if (!cancelled) setCatalog(doc);
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load catalog");
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const apps = catalog?.apps ?? [];

  return (
    <div className="gd-app">
      <PageHeader
        title="API Docs"
        description="Docked App APIs you can call through the Gateway. Specs are filtered to routes your Routes grants allow. Mint a PAT under Users & Permissions → API Tokens to call them from scripts."
      />
      <Panel>
        {error ? <ErrorState message={`Failed to load catalog: ${error}`} /> : null}
        {!error && catalog && apps.length === 0 ? (
          <EmptyState>
            No OpenAPI docs available for your permissions. Docked Apps advertise
            the openapi key via App Discovery.
          </EmptyState>
        ) : null}
        {apps.map((app) => (
          <AppBlock key={app.id} app={app} />
        ))}
      </Panel>
    </div>
  );
}
