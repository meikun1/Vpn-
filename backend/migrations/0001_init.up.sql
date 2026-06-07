-- Aurora VPN initial schema.
-- All identity/billing/device state lives here (control plane).
-- VPN nodes never store any of this; they only receive ephemeral peers.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ---------------------------------------------------------------------------
-- Plans catalog
-- ---------------------------------------------------------------------------
CREATE TABLE plans (
    code           TEXT PRIMARY KEY,             -- e.g. 'free', 'monthly', 'yearly'
    name           TEXT NOT NULL,
    price_cents    INTEGER NOT NULL DEFAULT 0,
    currency       TEXT NOT NULL DEFAULT 'usd',
    interval       TEXT NOT NULL DEFAULT 'month', -- 'month' | 'year' | 'none'
    device_limit   INTEGER NOT NULL DEFAULT 1,
    is_active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------------
-- Users
-- ---------------------------------------------------------------------------
CREATE TABLE users (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email          TEXT NOT NULL UNIQUE,
    password_hash  TEXT,                          -- null for OAuth-only accounts
    oauth_provider TEXT,                          -- 'google' | 'apple' | null
    oauth_subject  TEXT,                          -- provider's stable user id
    totp_secret    TEXT,                          -- base32; null until enrolled
    totp_enabled   BOOLEAN NOT NULL DEFAULT FALSE,
    role           TEXT NOT NULL DEFAULT 'user',  -- 'user' | 'admin'
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (oauth_provider, oauth_subject)
);

-- ---------------------------------------------------------------------------
-- Refresh tokens (stored as SHA-256 hashes, never plaintext)
-- ---------------------------------------------------------------------------
CREATE TABLE refresh_tokens (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash  TEXT NOT NULL UNIQUE,
    expires_at  TIMESTAMPTZ NOT NULL,
    revoked     BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id);

-- ---------------------------------------------------------------------------
-- Subscriptions (one active per user enforced in app logic)
-- ---------------------------------------------------------------------------
CREATE TABLE subscriptions (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan_code          TEXT NOT NULL REFERENCES plans(code),
    status             TEXT NOT NULL DEFAULT 'incomplete', -- active|trialing|past_due|canceled|incomplete
    provider           TEXT NOT NULL DEFAULT 'stripe',     -- stripe|apple|google
    provider_sub_id    TEXT,
    current_period_end TIMESTAMPTZ,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_subscriptions_user ON subscriptions(user_id);
CREATE UNIQUE INDEX idx_subscriptions_provider ON subscriptions(provider, provider_sub_id)
    WHERE provider_sub_id IS NOT NULL;

-- ---------------------------------------------------------------------------
-- VPN server registry (data-plane nodes)
-- ---------------------------------------------------------------------------
CREATE TABLE vpn_servers (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name         TEXT NOT NULL,
    region       TEXT NOT NULL,                  -- 'eu-central', 'us-east', ...
    country      TEXT NOT NULL,                  -- ISO code, 'DE', 'US'
    hostname     TEXT NOT NULL,                  -- public endpoint host
    endpoint     TEXT NOT NULL,                  -- host:port for WireGuard
    public_key   TEXT NOT NULL,                  -- node WireGuard public key
    subnet_cidr  TEXT NOT NULL,                  -- e.g. '10.7.0.0/24'
    dns          TEXT NOT NULL DEFAULT '1.1.1.1',
    max_peers    INTEGER NOT NULL DEFAULT 250,
    load_pct     INTEGER NOT NULL DEFAULT 0,     -- reported by node-agent
    status       TEXT NOT NULL DEFAULT 'up',     -- up|draining|down
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_vpn_servers_region ON vpn_servers(region);

-- ---------------------------------------------------------------------------
-- Devices (each holds a client-generated WireGuard PUBLIC key only)
-- ---------------------------------------------------------------------------
CREATE TABLE devices (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name         TEXT NOT NULL,
    platform     TEXT NOT NULL DEFAULT 'unknown',
    public_key   TEXT NOT NULL,                  -- WireGuard public key (client)
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at TIMESTAMPTZ,
    UNIQUE (user_id, public_key)
);
CREATE INDEX idx_devices_user ON devices(user_id);

-- ---------------------------------------------------------------------------
-- WireGuard peers: a (device, server) binding with an allocated tunnel IP
-- ---------------------------------------------------------------------------
CREATE TABLE wireguard_peers (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id     UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    server_id     UUID NOT NULL REFERENCES vpn_servers(id) ON DELETE CASCADE,
    allocated_ip  INET NOT NULL,
    public_key    TEXT NOT NULL,                 -- copy of device pubkey for node sync
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (server_id, allocated_ip),
    UNIQUE (device_id, server_id)
);
CREATE INDEX idx_peers_server ON wireguard_peers(server_id);

-- ---------------------------------------------------------------------------
-- Billing webhook events (idempotent processing)
-- ---------------------------------------------------------------------------
CREATE TABLE webhook_events (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider     TEXT NOT NULL,                  -- stripe|apple|google
    event_id     TEXT NOT NULL,                  -- provider event id
    type         TEXT NOT NULL,
    processed    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (provider, event_id)
);
