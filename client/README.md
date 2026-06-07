# Aurora VPN — Client (Flutter)

> Scaffold placeholder for the **next phase**. The v0.1 deliverable is the Go
> control-plane (`../backend`). This document specifies how the Flutter client
> will integrate so the API contract stays stable.

## Why Flutter

One UI codebase across iOS, Android, Windows, macOS, and Linux, with
platform-specific **tunnel plugins** for the parts that must be native.

## Architecture

```
Flutter UI (Dart)
   │  REST/JSON over HTTPS  (see ../backend/openapi.yaml)
   ▼
API client (auth, servers, devices, config)
   │
   ▼
Platform tunnel channel  ──►  iOS/macOS : NetworkExtension (NEPacketTunnelProvider)
                              Android   : VpnService
                              Desktop   : wireguard-go / wireguard-tools
```

### Key rule: private keys stay on device

The client **generates the WireGuard keypair locally** (e.g. via the platform
WireGuard library), registers only the **public** key via `POST /v1/devices`,
then calls `POST /v1/devices/{id}/config` to get a `wg-quick` config and fills
in the local private key before bringing the tunnel up. The server never sees a
private key.

## Planned screens

- Onboarding / login / register (+ TOTP entry when 2FA is on).
- Server list / map with ping-based sorting (uses `GET /v1/servers`).
- Connection screen: status, throughput, kill switch toggle, split tunneling.
- Subscription / paywall (Stripe + Apple IAP + Google Play Billing).
- Settings: DNS-leak & IPv6-leak protection toggles, auto-reconnect.

## Bootstrapping (later)

```bash
flutter create --org com.aurora.vpn --project-name aurora_vpn .
flutter pub add dio          # HTTP client
flutter pub add wireguard_flutter  # or platform-specific tunnel plugins
```

See [`../docs/app-store-checklist.md`](../docs/app-store-checklist.md) for the
store requirements that shape the client (VpnService declaration,
NetworkExtension entitlement, data-safety forms).
