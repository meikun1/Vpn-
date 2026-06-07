# Deployment & node provisioning

This directory will hold the infrastructure-as-code for the **data plane**
(VPN nodes) and the **control plane**. v0.1 documents the intended layout;
modules are filled in during the infra phase (v0.4).

## Control plane

- Container image built from [`../backend/Dockerfile`](../backend/Dockerfile).
- Stateless API → run multiple replicas behind a load balancer.
- Managed PostgreSQL + Redis (or self-hosted with backups).
- Secrets (`JWT_SECRET`, `STRIPE_*`) from a secrets manager, never in images.
- Optional Kubernetes manifests / Helm chart under `deploy/k8s/`.

## Data plane (VPN nodes)

```
deploy/
├── terraform/        # one module per cloud/region; outputs node IPs + metadata
│   └── modules/node/ # creates a VM, firewall (UDP 51820), floating IP
└── ansible/          # configures the node image
    └── roles/
        ├── wireguard/    # install wg, generate node keypair, wg0 interface
        ├── node-agent/   # deploy ../backend node-agent binary + systemd unit
        ├── hardening/    # CIS-style hardening, no shell history, no swap to disk
        └── obfuscation/  # optional shadowsocks/cloak for DPI regions
```

### Node lifecycle

1. Terraform provisions a VM per region from the target list.
2. Ansible installs WireGuard, generates the **node** keypair (private key
   stays on the node), and registers the node's **public** key + endpoint with
   the control plane (`vpn_servers` row).
3. `node-agent` runs as a systemd service: it reconciles the peer set from the
   control plane and reports load/health (drives `status` = up/draining/down).
4. To retire a node: mark `draining` (stops new allocations), wait for peers to
   roll off, then destroy via Terraform.

### No-logs hardening notes

- Disable connection/traffic logging on the node; only aggregate load is
  reported. Run resolvers locally. Prefer RAM-only / diskless where possible.
