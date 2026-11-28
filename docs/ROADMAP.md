# 🗺️ AudienceShift Milestone Roadmap

This roadmap outlines the evolution of AudienceShift while adhering strictly to the sovereign developer tool principles: **Pure Go, zero external runtime dependencies, zero CGo, zero NPM, single static binary (< 25 MB)**.

---

## 🎯 Completed Milestones

### Milestone 1: Core Reverse Tunnel & Dual-Studio Architecture ✅
- **Single Static Binary Architecture:** Pure Go (`CGO_ENABLED=0`), zero Node.js/NPM dependencies, embedded assets via `embed.FS`.
- **Bidirectional Multiplexing:** WebSocket transport upgraded to `hashicorp/yamux` for concurrent stream multiplexing over a single TCP/TLS connection.
- **Terminal TUI Studio:** Interactive keyboard-driven split-pane terminal interface built with Charm Bubbletea & Lipgloss (`↑`/`↓`, `Space` pause, `r` replay, `y` copy cURL, `c` clear).
- **Embedded Web Studio (`:4040`):** Zero-NPM visual dashboard with Server-Sent Events (SSE) live stream, automatic port fallback (`:4040` $\rightarrow$ `:4041`..`:4060`), point-and-click mutation & replay, and sensitive data masking.
- **Offline Mock Receiver (`audienceshift mock`):** Standalone local webhook receiver with loopback detection, enabling 100% offline development without internet or VPS.
- **Preset Catalog & Chaos Simulator (`audienceshift trigger`):** Universal webhook catalog covering 9 major platforms (Stripe, Midtrans, GitHub, Slack, Shopify, Xendit, GitLab, Discord, Twilio) with concurrent duplicate firing for idempotency testing.

### Milestone 2: Production Hardening & Security Defensibility ✅
- **Automated TLS & Reverse Proxy Protection:** Automated Let's Encrypt ACME HTTP-01 challenge responder on port 80 with automatic HTTP-to-HTTPS redirect, plus custom certificate flags (`--cert` and `--key`).
- **Subdomain Hijacking Defense:** Cryptographically random session bearer tokens verifying tunnel ownership on the relay server (`409 Conflict` on unauthorized takeover).
- **Per-Tunnel Ingress Rate Limiting:** Thread-safe Token Bucket rate limiter per subdomain mitigating flood attacks (`429 Too Many Requests`) before reaching local developer machines.
- **Double Memory Guard (Anti-Poison Pill):** 10 MB request body clamping on ingress (`http.MaxBytesReader`) and 10 MB response memory guard (`io.LimitReader`) on egress.
- **ANSI Terminal Sanitization:** Automatic stripping of ANSI escape sequences (`\x1b[...]`) and control characters in TUI to prevent terminal injection exploits.
- **Observability Probes:** Standardized `GET /healthz` and `GET /status` endpoints on relay server for Docker healthchecks, Kubernetes probes, and uptime monitors.
- **CI/CD Compliance Runner (`audienceshift verify`):** Automated security verification suite auditing webhook handlers for valid HMAC signatures, forged header rejection, expired timestamps, and idempotency.

### Milestone 3: Sovereign Webhook Platform 2.0 ✅
- **Embedded ACID Persistence (`.audienceshift.db`):** Zero-CGo embedded B-tree storage (`bbolt`) persisting events across restarts with atomic sequence indexing and circular capacity eviction (`--memory-only` opt-out).
- **Dead Letter Queue (DLQ) & Paced Replay:** Automatic indexing of failed deliveries (HTTP 5xx or network drops) into a dedicated DLQ bucket, paired with a rate-paced bulk resend engine protecting downstream backends.
- **1-Click Type & Schema Synthesizer:** Pure-Go JSON schema inference generating idiomatic Go structs (with `json:"..."` tags), TypeScript interfaces (`.d.ts`), and runtime Zod schemas (`z.object({...})`) via hotkey `g` in TUI and Web Studio tab.
- **Collaborative Multi-Client Fanout:** Multi-subscriber relay connections allowing an entire team or staging pipeline to join a single shared tunnel (`--id team-shared`) with non-blocking concurrent event multicast.
- **Dual-Pane TUI Navigation:** Hotkey `Tab` toggles between `[Request]` and `[Response]` inspection panels with vertical scrolling (`PgUp`/`PgDn`) and live filtering (`/`).
- **Session Export:** 1-click export of webhook traces to JSON and Postman Collection v2.1.

---

## 🚀 Active & Upcoming Milestones

### Milestone 4: v2.1 Perfection & Strategic Enhancements (Active)
*Objective: Maximize developer ergonomics, network flexibility, vendor ecosystem reach, and zero-friction installation.*
- **Network Ergonomics:**
  - Local target `--insecure` flag to support self-signed local HTTPS backends (`https://localhost:8443`).
  - Custom forwarding header injection (`--header "Key: Value"`).
  - Server CLI flags for dynamic token bucket rate limiting (`--rate-limit` and `--rate-burst`).
- **Vendor Ecosystem Expansion:**
  - Cryptographic signature generation, verification, and auto-resigning for **LemonSqueezy**, **Paddle**, and **Razorpay**.
  - New catalog presets for all three platforms.
- **Multi-Language Synthesizer & Observability:**
  - Pure-Go AST generators for **Python Pydantic v2** (`BaseModel`) and **Rust Serde** (`#[derive(Serialize, Deserialize)] pub struct`).
  - W3C HTTP Archive (HAR 1.2) export engine for 1-click import into Chrome DevTools and Charles Proxy.
- **CLI Tooling & Distribution:**
  - Subcommand `audienceshift completion [bash|zsh|fish|powershell]` with zero runtime dependencies.
  - Homebrew formula and Scoop package manifests.
  - Multi-arch Docker publish GitHub Actions workflow for `ghcr.io/pandusatrianura/audienceshift`.

### Milestone 5: Distributed Horizons
*Objective: Enterprise-grade horizontal scalability across global regions.*
- Multi-node relay coordination via lightweight message broker (NATS JetStream / Redis PubSub).
- ACME DNS-01 challenge automation for dynamic wildcard TLS (`*.tunnel.domain.com`) without manual certificate uploads.

---

## 🛡️ Boundary Invariants (Always Enforced)
1. **Binary Size Ceiling**: `< 25.0 MB` (stripped Go binary).
2. **Memory Ceiling**: Minimal footprint (< 30 MB idle).
3. **Zero External Runtime Dependencies**: Pure Go, zero CGo, zero Node.js/NPM, zero external database servers required.
4. **Defensibility**: Rugged Software Constitution enforced across all protocol boundaries.
