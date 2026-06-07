# Aurora VPN — Architecture

## 1. Goals & non-goals

**Goals**
- Production-ready, subscription-based consumer VPN.
- Strong privacy (no-logs), good performance (WireGuard-first), simple UX.
- Multi-platform clients sharing one backend.
- App Store / Google Play compliant.

**Non-goals (for v0.x)**
- We do not ship our own kernel module; we rely on WireGuard (kernel or
  `wireguard-go`) and OpenVPN as proven, audited dataplanes.
- We do not build a custom payment processor; we integrate Stripe + the two
  mobile billing systems.

## 2. High-level topology

```
                         ┌─────────────────────────────────────────┐
                         │                Clients                   │
                         │  iOS / Android / Windows / macOS / Linux │
                         │  (Flutter UI + platform tunnel plugins)  │
                         └───────────────┬──────────────────────────┘
                                         │ HTTPS (REST/JSON, JWT)
                                         ▼
   ┌───────────────────────── CONTROL PLANE (this repo: backend/) ─────────────┐
   │                                                                            │
   │   ┌──────────┐   ┌──────────────┐   ┌───────────────┐   ┌──────────────┐   │
   │   │  API     │   │ Auth / 2FA   │   │ Subscriptions │   │  Billing      │  │
   │   │  (chi)   │──▶│ JWT, TOTP    │   │  & plans      │   │  webhooks     │  │
   │   └────┬─────┘   └──────────────┘   └───────────────┘   └──────────────┘   │
   │        │                                                                   │
   │        ▼                                                                   │
   │   ┌──────────────┐   ┌──────────────┐        ┌──────────────┐              │
   │   │ VPN service  │   │ Server       │        │  PostgreSQL  │   ┌────────┐ │
   │   │ peer/IP alloc│──▶│ registry     │        │  (state)     │   │ Redis  │ │
   │   │ wg config    │   └──────┬───────┘        └──────────────┘   │ cache/ │ │
   │   └──────────────┘          │                                   │ rate   │ │
   │                             │ provisioning / peer sync          └────────┘ │
   └─────────────────────────────┼──────────────────────────────────────────── ┘
                                  │ gRPC/HTTPS (mTLS) to node-agent
                                  ▼
   ┌────────────────────────── DATA PLANE (VPN nodes, many regions) ───────────┐
   │  node-agent  ──programs──▶  WireGuard (wg)  +  OpenVPN  +  obfuscation     │
   │  health/load reporting      DNS resolver (no-logs)                         │
   └────────────────────────────────────────────────────────────────────────── ┘
```

### Why split control-plane and data-plane?

- **Blast radius / privacy.** VPN nodes terminate user traffic and must hold
  *no* user identity. The node only knows ephemeral WireGuard public keys and
  allocated IPs. All account, billing, and device data lives in the control
  plane DB, never on a node. A seized node leaks no account info.
- **Scaling.** Nodes are cattle: provisioned by Terraform/Ansible, registered
  in the `vpn_servers` table, drained and replaced freely. The control plane
  scales independently (stateless API behind a load balancer + Postgres/Redis).

## 3. Stack & rationale

| Concern            | Choice                         | Why |
|--------------------|--------------------------------|-----|
| API language       | **Go 1.24**                    | Native networking, `wgctrl` for WireGuard, single static binaries, great concurrency for many nodes/health checks. |
| HTTP router        | **chi**                        | Idiomatic `net/http`, middleware-friendly, no heavy framework lock-in. |
| Database           | **PostgreSQL** (pgx)           | Relational state (users, subs, devices, peers), strong consistency for IP allocation. |
| Cache / rate limit | **Redis**                      | Token denylist, login rate-limiting, ephemeral counters. |
| Auth               | **JWT** (access+refresh) + **TOTP** | Stateless access tokens; refresh tokens are hashed + revocable. OAuth (Google/Apple) pluggable. |
| Crypto             | `golang.org/x/crypto`          | bcrypt, curve25519 for WG keypairs. |
| Payments           | **Stripe** + Apple IAP + Google Play Billing | Web + both mobile stores; webhooks reconcile entitlement. |
| Client             | **Flutter**                    | One UI codebase; platform tunnel plugins for NetworkExtension / VpnService / wireguard-go. |
| Infra              | **Docker / Compose** (dev), **Terraform + Ansible** (nodes), optional **k8s** (control plane) | |
| Observability      | **Prometheus + Grafana**, structured logs (slog) | No PII in logs. |

## 4. Data model (see `backend/migrations`)

- **users** — identity, password hash, TOTP secret/enabled, role.
- **refresh_tokens** — hashed refresh tokens, expiry, revocation.
- **subscriptions** — plan, status, provider, period end. One active per user.
- **plans** — catalog (code, price, interval, device limit).
- **vpn_servers** — node registry: region, endpoint, public key, subnet, load.
- **devices** — a user's device + its WireGuard public key, platform, last seen.
- **wireguard_peers** — binding of (device, server) → allocated tunnel IP.
- **webhook_events** — idempotent billing event log.

### IP allocation invariant

Each `vpn_server` owns a CIDR (e.g. `10.7.0.0/24`). A peer row holds a unique
`(server_id, allocated_ip)`. Allocation runs in a transaction selecting the
lowest free host address, guaranteeing no collisions under concurrency. Server
addresses (`.1`) and broadcast/network are reserved.

## 5. Request lifecycle: "give me a config for Frankfurt"

1. Client `POST /v1/devices` with its **public** WG key → device row.
2. Client `POST /v1/devices/{id}/config` `{ "server_id": ... }`.
3. API verifies: subscription active, device count within plan limit.
4. VPN service allocates a free IP on that server (txn), upserts a peer row.
5. node-agent on that server is told to add the peer (`wgctrl`), or the node
   pulls peer sets periodically. (v0.1 returns config; agent sync is stubbed.)
6. API returns a `wg-quick` config; the **private key never leaves the client**
   — the client fills it in locally. We return the address, DNS, server pubkey,
   endpoint, and `AllowedIPs`.

## 6. No-logs & leak protection

- Nodes do not log connection timestamps or traffic. Only aggregate load.
- Client enforces **kill switch**, **DNS-leak** and **IPv6-leak** protection,
  **split tunneling**, auto-reconnect, and lowest-ping server selection.
- DNS is resolved by the node's own resolver pushed via `DNS=` in the config.

## 7. Failure & scaling notes

- API is stateless → horizontal scale behind an LB; sticky sessions not needed.
- Redis used for rate limiting + refresh-token denylist; losing it degrades
  gracefully (fail-closed on rate limit, fail-open optional).
- Node health: node-agent reports load/health; unhealthy nodes are marked
  `draining`/`down` and excluded from allocation.

## 8. Roadmap

- **v0.1 (this):** control-plane API skeleton, WG config issuance, billing
  webhook plumbing, docker-compose dev stack, migrations, OpenAPI.
- **v0.2:** node-agent ↔ control-plane peer sync over mTLS; OpenVPN + obfs.
- **v0.3:** Flutter client with platform tunnels; OAuth; observability stack.
- **v0.4:** Terraform/Ansible node fleet, autoscaling, store submissions.
