import { FormEvent, useState } from "react";

type AddResponse = {
  a: number;
  b: number;
  sum: number;
  user: string;
};

type AppProps = {
  /** Gateway mount prefix, e.g. /apps/calc-react (supports multi-instance /apps/<id>) */
  mountPrefix?: string;
};

/** Resolve /apps/<id>/api/add for federated Console mounts; relative for standalone. */
function resolveApiURL(mountPrefix?: string): string {
  if (mountPrefix) {
    return `${mountPrefix.replace(/\/$/, "")}/api/add`;
  }
  // Prefer resolving against the ESM entry URL so a federated load at Console `/`
  // still hits /apps/<id>/api/add even if mountPrefix were omitted.
  try {
    if (typeof import.meta !== "undefined" && import.meta.url) {
      return new URL(/* @vite-ignore */ "../api/add", import.meta.url).pathname;
    }
  } catch {
    /* ignore */
  }
  return "api/add";
}

export function App({ mountPrefix = "" }: AppProps) {
  const [a, setA] = useState("2");
  const [b, setB] = useState("3");
  const [result, setResult] = useState<AddResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const apiURL = resolveApiURL(mountPrefix);

  async function onSubmit(ev: FormEvent) {
    ev.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const res = await fetch(apiURL, {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ a: Number(a), b: Number(b) }),
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(
          typeof body.error === "string" ? body.error : `HTTP ${res.status}`,
        );
      }
      setResult(body as AddResponse);
    } catch (e) {
      setResult(null);
      setError(e instanceof Error ? e.message : "Request failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="calc-react-root">
      <main className="card">
        <h1>React Calculator</h1>
        <p className="lede">
          Federated Docked App — calls <code>api/add</code> through the Gateway
          and records an audit note.
        </p>
        <form onSubmit={onSubmit}>
          <label>
            A
            <input
              type="number"
              step="any"
              value={a}
              onChange={(e) => setA(e.target.value)}
              required
            />
          </label>
          <label>
            B
            <input
              type="number"
              step="any"
              value={b}
              onChange={(e) => setB(e.target.value)}
              required
            />
          </label>
          <button type="submit" disabled={busy}>
            {busy ? "Adding…" : "Add"}
          </button>
        </form>
        {error ? (
          <p className="error" role="alert">
            {error}
          </p>
        ) : null}
        {result ? (
          <div className="result" aria-live="polite">
            <p className="sum">
              {result.a} + {result.b} = <strong>{result.sum}</strong>
            </p>
            <p className="meta">
              Signed in as <strong>{result.user || "(unknown)"}</strong>
            </p>
          </div>
        ) : null}
      </main>
    </div>
  );
}
