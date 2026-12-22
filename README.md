# GateDock

**GateDock** is a single-binary portal Gateway: SSO + IAM, App Discovery, same-origin `/apps/<id>/` mounting, central audit, and an embedded React Console.

This repository contains the **v0.1 prototype** implementing the locked v0.2 architecture RFCs in [`docs/specs/`](docs/specs/).

## Quickstart (dev binary)

```bash
# Build the React Console (once)
cd web/console && npm install && npm run build
cp -r dist/* ../../cmd/gatedock/console/

# Build GateDock + demo Docked Apps
cd ../..
go build -o gatedock ./cmd/gatedock
go build -o bin/ipam ./examples/ipam
go build -o bin/f5 ./examples/f5

# Terminal 1 — demo apps
./bin/ipam --listen :8091 --discovery-key dev-secret &
./bin/f5 --listen :8092 --discovery-key dev-secret &

# Terminal 2 — GateDock
./gatedock --dev --listen :8080 --db gatedock.db
```

Open [http://localhost:8080](http://localhost:8080) and sign in with **`admin` / `admin`**.

In **App Inventory**, add:

| Instance id | Base URL | Discovery key |
|---|---|---|
| `ipam` | `http://127.0.0.1:8091` | `dev-secret` |
| `f5` | `http://127.0.0.1:8092` | `dev-secret` |

Optional second IPAM instance with `nav_prefix` (e.g. `East`) to prove multi-instance docking.

Or use the helper:

```bash
./scripts/dev-up.sh
```

## Quickstart (Docker Compose)

```bash
docker compose up --build
```

Compose boots GateDock + IPAM + F5 demos and registers them automatically.  
Sign in at [http://localhost:8080](http://localhost:8080) with **`admin` / `admin`**.

## What v0.1 proves

- Opaque DB-backed session cookies + scoped revocable `gd_…` Bearer tokens
- URL-level `Routes` enforcement on `/apps/<id>/` with header strip/inject + Ed25519 `X-GateDock-Assertion` + `/.well-known/jwks.json`
- IAM API for fine-grained `(category, path)` checks
- App Discovery (startup + 5m poll + manual Refresh) with federated `Category → Page` nav
- Core Docked Apps: **IAM Admin**, **App Inventory**, **Audit Log Viewer**
- Demo **server-rendered** IPAM + F5 apps under **Networking**

## Configuration

See [`config.example.yaml`](config.example.yaml). Notable flags:

| Flag | Meaning |
|---|---|
| `--dev` | Seed `admin`/`admin`, enable local auth |
| `--console-dir` | Serve Console from a directory instead of the embed |
| `--db` | SQLite path (pure Go `modernc.org/sqlite`, no CGO) |
| `--config` | YAML config path |

OIDC is config-ready; SAML 2.0 is documented as a `crewjam/saml` integration hook.

## Tests

```bash
go test ./...
```

## Glossary

Use these terms only: **Console**, **Gateway**, **Docked App**, **Core Docked App**, **App Discovery**, **UI Mode** (`federated`, `server-rendered`, `api-only`).

## Specs

- [RFC 01 — Auth & IAM](docs/specs/01-auth-iam.md)
- [RFC 02 — App Discovery](docs/specs/02-app-discovery.md)
- [RFC 03 — Core Stack](docs/specs/03-core-stack.md)

## License

Apache License 2.0 — see [LICENSE](./LICENSE).
