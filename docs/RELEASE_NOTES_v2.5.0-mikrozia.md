# Mikrozia v2.5.0-mikrozia

Image: `echodev7/mikrozia:v2.5.0-mikrozia` · Platforms: `linux/amd64`, `linux/arm64/v8`, `linux/arm/v7`

This is the largest Mikrozia release so far. It is a curated import of the security hardening, reliability fixes, and
features of upstream 3x-ui `v3.12.0`, adapted commit by commit to the RouterOS Container contract (immutable image,
operator-owned firewall/NAT, persistent `/etc/x-ui` and `/root/cert`). Nothing was merged wholesale: every imported
change was reviewed, adapted where needed, and covered by the Mikrozia test suites.

Every Mikrozia-specific feature (Overview Dashboard, in-panel ACME, Managed RouterOS NAT, Zero-SSH updates,
`MIKROZIA_ADMIN_*` account ownership, userspace-only AmneziaWG) is unchanged.

## ⚠️ Before you upgrade

1. **Back up `/etc/x-ui` first** (as for any release). Schema changes are additive: three new tables
   (`xray_traffic_receipts`, `client_traffic_windows`, `client_change_logs`). No existing table is dropped or rewritten.
2. **You will be signed out once.** The stored panel session secret is replaced once on first start
   (`SessionSecretRotation`). Log in again with your `MIKROZIA_ADMIN_USERNAME` / `MIKROZIA_ADMIN_PASSWORD`.
3. **Xray-core `v26.11.9` refuses some outbounds at startup.** An unencrypted VLESS or Trojan outbound (no TLS, REALITY, or
   VLESS encryption) whose server is in `100.64.0.0/10`, `198.18.0.0/15`, or another non-RFC 1918 "private" range stops
   the core from starting. Before upgrading, add encryption to such outbounds or point them at an RFC 1918, loopback, or
   link-local address.
4. **Rollback:** keep the previous image tag and your two mounts; replace the container image to roll back, as before.

## Highlights

- **Core engine:** Xray-core `v26.11.9` (XDRIVE S3 storage, new TUN leak-block values, freedom final-rule delay/logLevel),
  MTProto `mtg` `v1.17.0`, `amneziawg-go` `v3.1.20261116`, `quic-go` `v0.66.0` — all pinned and checksum-verified.
- **Security hardening:** fresh session at login, per-address login throttling, WebSocket origin match on scheme and port,
  untrusted-input handling for nodes, subscription providers and imported links, bounded TUIC / AmneziaWG / MTProto
  listeners, SS2022 lock without clients, 2FA secret handling, Discord/Telegram hardening, bounded panel connections.
- **Built-in MCP server** at `/panel/api/mcp` (off by default) — AI agents manage the panel with an API token's own
  scopes. Tools that would install or replace Xray at runtime are intentionally removed to preserve the immutable-image
  contract.
- **REALITY auto-failover:** a dead REALITY target is replaced by a tested spare automatically.
- **Client usage & change history** in the client editor: lifetime traffic, per-node usage, past cycles, and a change log
  (bounded per client; history follows a rename).
- **HWID device bans** per subscription, optional replacement of configs rejected by HWID limits.
- **XHTTP separate download endpoint**, preserved in subscriptions and share links.
- **Subscription extras:** opt-in per-client rate limit, QR format switch on the subscription page, TUIC links restored,
  Sub Balancer diagnostics (`problems[]` with stable codes, shown as a warning tag in Settings → Sub Balancers).
- **AmneziaWG:** import `vpn://` links and subscriptions as outbounds; TCP RACK stall fix; bounded handshake, relay,
  port-forward and DNS resources; private-range egress guard on per-peer IPv6 outbounds.
- **Panel UX:** follow-system theme (Light / Dark / Ultra Dark / System), Clients table column chooser and row tinting,
  mobile-safe client form footer.
- **Accurate accounting:** traffic is counted from the first sample, unacknowledged samples are retried exactly once,
  and accounting no longer stops at the SQL bind-variable limit.
- **Safer applies:** a config the core cannot bind never replaces a working one; the running handler is kept when its
  replacement cannot be added; runtime snapshot stays true after live inbound changes.
- **Memory:** the Go soft memory limit is derived from the container's own cgroup (`memory-max`).

## Commit-level changelog

Hashes are Mikrozia commits. Upstream commit/PR references are in the commit subjects.

### Core engine and dependencies

- `dc7fcf77` Upgrade Xray-core to `v26.11.9`, `amneziawg-go`, `quic-go` (and `utls`, `reality`).
- `49b641a4` Upgrade `MTG_VERSION` to `v1.17.0`; leave clients mtg cannot parse out of the generated config.
- `045f245d` Keep legacy-private unencrypted outbounds working on cores before `26.10.29`.
- `dc584489` / `77485dd8` Keep the running core when a new inbound's port is held by another process; refuse a config
  whose new socket cannot be bound.
- `f70fc841` Keep the running handler when its replacement cannot be added.
- `f1d20364` Keep the Xray config snapshot true after runtime inbound changes; validate XHTTP `downloadSettings`;
  keep a TUIC UDP association when the peer stops one response stream; mobile-safe client form footer.
- `e9824861` Derive the Go soft limit from the panel's own cgroup (#7102).

### Security hardening

- `69d78710` Replace the stored session secret once on upgrade.
- `5b71729e` / `b7257030` / `328abd0e` Fresh session at login; count login attempts per address; refuse oversized usernames.
- `340fddc0` Match the WebSocket origin on scheme and port.
- `ae7d3d3d` / `7b9bf094` Stop per-request clients parking connections; one time budget for guarded dials.
- `e68796af` / `ed332d31` / `ee32ea69` / `98f15d61` Treat imported outbound links, subscription refreshes and
  in-process config loading as untrusted input.
- `b06acfb1` / `a82b9855` / `457adcd2` / `cd7243d7` Treat external subscription providers as untrusted; keep Clash scalars
  on their own line; bound remote routing profile rendering; constant-time Jalali conversion.
- `36b5dcd3` `c499935f` `bef2a37a` `f92a5017` `d84f7a33` Bound AmneziaWG handshake/MTU and TUIC timeouts,
  connections, UDP relays and unauthenticated cost.
- `67cfe75e` `573a1772` `6a7ede92` `ec959e05` `b393ff90` Bound AmneziaWG port-forward and egress relays; drop a removed
  client's flows before its address is reused.
- `c5bbb029` Stop relaying strangers to the MTProto fronting CDN.
- `583c0e68` `8312b076` `9aa202ec` `24494d55` `11cf8c0e` `1c8cad14` Lock empty SS2022 inbounds; blank `subId` resolves to no
  subscription; bound open connections and share asset gzip; Discord Markdown escaping; Telegram anonymous-chat
  handling; 2FA secret display forms.
- `b203357a` Publish the translation bundle only once complete (concurrent-map crash).

### Traffic accounting and client lifecycle

- `be3fbe8d` `b3a7b625` `aa63662d` `f5967e13` `c2c92b8e` `0d41aa87` `6dfaba7b` Independent client accounting,
  SQLite variable-limit safety, no SQL-side capped counters, exact-key purge, skip unchanged lifecycle writes,
  count the first managed sample.
- `8362543f` Bound the auto-renew interval at a century.
- `f611be83` `2ebfb567` One UPDATE per inbound save instead of per client; refuse a null settings payload.
- `25136acc` Retry unacknowledged Xray samples with a receipt (#7230); chunk `IN` queries past the SQL bind limit;
  sync `client_traffics` for clients with no inbounds (#7173).
- `994bfbdf` Reject `.` and `..` client emails; pass the client by pointer.
- `fc90106f` Client usage and change history in the editor (#7031).

### Features

- `03b04748` REALITY auto-failover (#6967).
- `097acdc2` Built-in MCP server (#6956), RouterOS-safe tool set.
- `e6bfa2a0` WireGuard peers re-added with their keys instead of restarting Xray (#7088).
- `0aaea088` `aaab3439` Clients table row tinting (#7084) and column chooser (#7080).
- `9345bda5` `8f6b7a22` Subscription QR format switch (#7157); opt-in per-client rate limit (#6966).
- `ea6a1f37` `079a91a0` `483dee6c` HWID: replace rejected configs (#7106), per-subscription bans (#7133), limit
  edge cases; drop the deprecated Freedom `noises` key from the JSON subscription.
- `1640518b` XHTTP separate download endpoint (#7187).
- `dde2b2df` AmneziaWG `vpn://` outbound import (#7097).
- `2558abb1` Follow-system theme (#7026).
- `3280856c` Sub Balancer diagnostics (#7209).
- `74e377fe` Regenerated OpenAPI and TypeScript schemas.

### AmneziaWG (userspace only)

- `c23bb0f0` TCP RACK stall fix (#7180); case-insensitive panel/sub domain validation (#7181).
- `8a6d56bd` Private-range egress guard on per-peer IPv6 outbounds, bounded tunnel DNS lookups, TUN handoff fix,
  relay buffer reuse (#7043).

### Subscriptions, panel restarts, logs

- `0ea71d08` Restore TUIC links in subscriptions (#6963).
- `c33349a7` `67a3c078` `574ba142` Panel restarts no longer hang on the CPU job and Telegram; wait for the panel before
  reloading; no 90 s wait for a restart target on another origin.
- `76d996e8` `84d8bc2f` Keep only the requested tail of the access log; survive lines over 64 KiB.

## Intentionally not imported

Items that depend on host capabilities or upstream topology Mikrozia does not provide were left out on purpose:
AmneziaWG kernel mode, Fail2ban/iptables enforcement, in-place Xray/panel self-update, multi-node refactors
(including multi-device WireGuard `#7143` and group host rules `#7064`), and upstream CI/workflow files.
These can be revisited individually in later releases.

## Verification

`go build`, `go vet ./...`, `go test ./...`; frontend `typecheck`, `lint`, `build`; docs `typecheck` and tests;
109 Python RouterOS contract tests; translation key parity across all 14 locales (2,932 keys).
