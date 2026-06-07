# Aurora VPN — Production VPN/Proxy Platform

A commercial, subscription-based VPN service. This monorepo contains the
**control-plane backend** (Go), the **data-plane node agent**, infrastructure
definitions, and the cross-platform client (Flutter, next phase).

> Status: **v0.1 — backend skeleton.** The Go control-plane is functional:
> auth (email/password, JWT, TOTP 2FA), subscription management, WireGuard
> peer/config issuance, device limits, server registry, and Stripe-style
> billing webhooks. Clients and data-plane automation follow in later phases.

## Repository layout

```
.
├── backend/            Go control-plane (REST API) + node-agent
│   ├── cmd/
│   │   ├── api/        HTTP API server (entrypoint)
│   │   └── node-agent/ Data-plane agent that programs WireGuard on a node
│   ├── internal/       Application code (not importable outside module)
│   ├── migrations/     SQL schema migrations
│   └── openapi.yaml    API contract
├── client/             Flutter client (scaffold for next phase)
├── deploy/             Terraform + Ansible for node provisioning
├── docs/               Architecture, checklists, legal drafts
├── docker-compose.yml  Local dev stack (api + postgres + redis)
└── Makefile            Common dev tasks
```

See [`docs/architecture.md`](docs/architecture.md) for the full design and
[`docs/app-store-checklist.md`](docs/app-store-checklist.md) for the store
submission requirements specific to VPN apps.

## Quick start (local)

Requirements: Docker + Docker Compose, or Go 1.24+ and a local Postgres/Redis.

```bash
cp .env.example .env          # adjust secrets
make up                       # start postgres + redis + api via docker-compose
make migrate                  # apply database migrations
make seed                     # insert a demo VPN server + plans (optional)
curl http://localhost:8080/healthz
```

Or run the API directly against local services:

```bash
make deps
make run                      # go run ./backend/cmd/api
```

## Core flows

1. **Register / login** → receive access + refresh JWT.
2. **Enable 2FA** (TOTP) — optional but supported.
3. **Subscribe** — Stripe / Apple IAP / Google Play (webhooks reconcile state).
4. **Register a device** — client sends its WireGuard public key.
5. **Request a config** — server allocates a peer IP and returns a ready
   `wg-quick` config for the chosen region. Device limits enforced by plan.

## Security posture

- Passwords hashed with bcrypt; refresh tokens stored as SHA-256 hashes.
- No traffic logs (no-logs architecture); only minimal operational metadata.
- Private WireGuard keys are generated **client-side**; the server only ever
  stores public keys. See [`docs/architecture.md`](docs/architecture.md).
- GDPR-aligned data model; legal drafts in [`docs/`](docs/).

## License

Proprietary — all rights reserved (placeholder; choose before launch).
