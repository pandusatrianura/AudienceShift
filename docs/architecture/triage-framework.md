# 🛡️ 3-Tier Pre-Implementation Triage & Developer Tooling Integrity Framework

> **Doctrine:** *"15 minutes of structured triage before writing code eliminates 2–3 hours of trial-and-error, prevents architectural rework, and guarantees local developer tooling integrity."*

---

## 1. Context & Motivation

AudienceShift is engineered to be a **sovereign, rugged webhook platform and reverse tunnel** (< 25 MB single binary, pure Go, zero external databases, zero runtime dependencies). Achieving high reliability on local developer laptops while maintaining resilience against public internet attacks requires a disciplined engineering doctrine.

When building reverse tunnels and webhook developer tools, jumping directly into implementation without mapping potential failure modes leads to two disastrous extremes:

1. **Cowboy Coding (Reckless Speed):** Developers or AI agents rush into implementation. Everything seems fast for the first hour, but subsequent days are spent debugging desynchronized Yamux streams, goroutine leaks on dropped WebSockets, payload poison pills that crash local terminal UIs, and edge-case race conditions during replay loops.
2. **Analysis Paralysis (Over-Engineering):** Engineers over-analyze theoretical hyperscale SaaS requirements (e.g., distributed Paxos consensus, multi-datacenter cross-region anycast routing, enterprise SAML/OAuth2 federations), ballooning binary size and complexity for a tool whose primary domain is sovereign self-hosting and local developer productivity.

The **3-Tier Pre-Implementation Triage Framework** establishes a middle ground: a timeboxed, rigorous pre-flight gate that categorizes every potential issue *before a single line of production code is written*.

---

## 2. Hukum Rework Multiplier (Biaya Perbaikan)

Modifying system contracts, network framing, or concurrency boundaries *after* writing code and unit tests costs **5x to 10x more time and effort** than identifying them during planning.

### Real-World Case Study: Stripe Webhook 5-Minute Replay Tolerance

- **The Issue:** Stripe includes a Unix timestamp in the `Stripe-Signature` header (`t=1715000000,v1=...`). When developers replay a captured webhook hours or days later, standard Stripe SDK validation middleware immediately rejects the request because the timestamp exceeds the 5-minute tolerance window.
- **The Rework Multiplier:** If replay was built naively as a raw byte-for-byte HTTP resend, replaying Stripe webhooks would constantly fail locally. Developers would have to disable verification middleware in their application code, creating security anti-patterns. Fixing this post-implementation would require redesigning the replay pipeline to inspect headers, decode timestamps, recalculate HMACs, and update bodies.
- **The Pre-Flight Fix:** By identifying this edge case in pre-implementation triage, AudienceShift built smart signature auto-detection and HMAC recalculation into `inspector.ResignWebhook` from day one—requiring zero rework and delivering a seamless 1-key replay experience.

---

## 3. The 3-Tier Categorization Model

Before implementing any milestone, feature, or refactoring pass, all potential issues, edge cases, and gaps must be categorized into exactly three tiers:

```
┌────────────────────────────────────────────────────────────────────────┐
│                   PRE-IMPLEMENTATION TRIAGE FILTER                     │
├──────────────────────────┬─────────────────────────────┬───────────────┤
│  🔴 MUST HANDLE NOW      │   🟡 DEFENSIVE DEFAULT      │ 🟢 EXPLICITLY │
│       (Blockers)         │        (Edge Cases)         │    IGNORED    │
├──────────────────────────┼─────────────────────────────┼───────────────┤
│ • Subdomain hijacking    │ • Token bucket rate limit   │ • Multi-node  │
│ • Stream deadlock/OOM    │ • 10MB body buffer clamping │   clustering  │
│ • ANSI terminal inject   │ • Client reconnect backoff  │ • DNS-01 ACME │
│ • HMAC replay tolerance  │ • Circular storage eviction │ • External DB │
│ • Graceful shutdown      │ • Response memory guard     │ • Node.js/NPM │
└──────────────────────────┴─────────────────────────────┴───────────────┘
```

### 🔴 Must Handle Now (Blockers)

*Non-negotiable issues that, if ignored, corrupt system integrity, cause protocol desynchronization, allow security compromises, or crash developer terminals.*

- **Action:** Must be designed and enforced with explicit guardrails and unit tests in the initial implementation.
- **Examples in AudienceShift:**
  - **Subdomain Hijacking Prevention:** Verifying session ownership tokens before binding tunnel IDs on the relay server to prevent unauthorized tunnel usurpation (`409 Conflict`).
  - **ANSI Sanitization:** Stripping ANSI escape codes (`\x1b[...]`) and non-printable control characters before rendering request/response payloads in Bubbletea TUI, eliminating terminal escape injection attacks.
  - **Stream Deadlines & Slowloris Protection:** Enforcing 30-second read/write deadlines on multiplexed Yamux streams to prevent idle connections from exhausting server file descriptors.
  - **Graceful OS Signal Shutdown:** Intercepting `SIGINT` / `SIGTERM` to cleanly terminate multiplexed sessions and close embedded BoltDB transactions without database corruption.

### 🟡 Defensive Default (Edge Cases)

*Unlikely or abusive edge cases that can be safely neutralized with simple, bounded fallbacks without inventing complex architectures.*

- **Action:** Apply conservative limits, clamp values, set timeouts, or return safe defaults (KISS). Do not create complex subsystems.
- **Examples in AudienceShift:**
  - **Double Memory Guard (Anti-Poison Pill):** Enforce `http.MaxBytesReader(10MB)` on ingress and `io.LimitReader(10MB)` on egress to prevent rogue payloads or runaway local server responses from causing Out-Of-Memory (OOM) crashes.
  - **Per-Tunnel Rate Limiter:** Apply token bucket rate limiting (default 60 req/s, 120 burst) per subdomain to return HTTP `429 Too Many Requests` during flood attacks.
  - **Exponential Reconnection Backoff:** Client reconnection loop starts at 1 second and doubles up to 15 seconds max, preventing hammering the relay server during network dropouts.
  - **Circular Capacity Eviction:** BoltDB and MemoryStore automatically evict oldest events when reaching capacity limits (e.g. 1,000 events), maintaining bounded disk and memory usage.

### 🟢 Explicitly Ignored (Out of Scope)

*Features and complexities deliberately rejected to keep the binary `< 25 MB`, zero-runtime-dependency, and developer-ergonomic.*

- **Action:** Explicitly document the exclusion. Refuse requests to implement them unless the core mission of AudienceShift changes.
- **Exclusions in AudienceShift:**
  - **No External Database Servers:** Zero Postgres, MySQL, or Redis requirements. Storage is strictly embedded via pure-Go BoltDB.
  - **No NPM / Webpack / Vite Toolchains:** Web Studio is embedded directly into the Go binary using `embed.FS` with zero Node.js dependencies.
  - **No Complex Distributed Consensus (Raft/Paxos):** Relay servers operate as independent sovereign units. Single-node architecture satisfies 99.9% of team gateway use cases.

---

## 4. Developer Tooling Integrity Principles

Developer tools operate under a higher bar of local environment etiquette:

1. **Never Brick the Host:** A developer tool must never leak goroutines, consume unbounded RAM, or exhaust file descriptors.
2. **Fail Fast with Guidance:** If port `4040` is occupied, don't throw an unhandled crash—scan `:4041`..`:4060` automatically and inform the user.
3. **Clean Termination:** When a developer presses `Ctrl+C` or `q`, all WebSocket connections, Yamux streams, and database locks must be cleanly released.
4. **Offline Autonomy:** When disconnected from the internet, developers must still be able to capture, inspect, mutate, and replay webhooks locally using `mock` mode.

---

## 5. Pre-Implementation Quality Gate Checklist

Every developer or AI agent contributing to AudienceShift must complete this checklist before generating code:

- [ ] **Step 1: Failure Mode Brainstorm** — List all potential protocol violations, OS resource boundaries, and vendor HMAC idiosyncrasies.
- [ ] **Step 2: 3-Tier Categorization** — Assign each item to 🔴 Must Handle Now, 🟡 Defensive Default, or 🟢 Explicitly Ignored.
- [ ] **Step 3: Sanity Check Against Budget** — Does any proposed solution introduce CGo, external network dependencies, or exceed memory/binary budgets?
- [ ] **Step 4: Formal Plan Review** — Document the plan in `docs/plan/` with explicit TDD verification commands.
- [ ] **Step 5: User Alignment** — Obtain explicit approval before modifying source code.
