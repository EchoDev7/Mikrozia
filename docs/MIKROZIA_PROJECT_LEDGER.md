# Mikrozia Project Ledger

Status: living project-control record
Owner: Mikrozia maintainer
Task authority: delegated to the Mikrozia project manager unless the owner pauses or overrides a task
Last reconciled: 2026-12-02

This is the operational record for work performed under the Mikrozia charter.
It lets any agent (Codex, Claude, Gemini/Antigravity) identify the exact current
state, accepted decisions, and task history without truncation. It does **not**
replace `AGENTS.md` or `docs/MIKROZIA_PROJECT_CHARTER.md`; those documents win
on any conflict.

Historical Phase 0 and early Phase 1 evidence reports (`PG-2C3E` through
`v1.0.6-mikrozia`) are preserved verbatim in
[`docs/archive/MIKROZIA_PROJECT_LEDGER_ARCHIVE.md`](archive/MIKROZIA_PROJECT_LEDGER_ARCHIVE.md).

## Current State

- **Current version:** `v2.5.0-mikrozia` (canonical source: `MIKROZIA_VERSION`)
- **Active phase:** `Phase 3 — Independent Maintenance`
- **Latest published tag:** `v2.5.0-mikrozia` (`5e40adbf`, published on GitHub Releases and Docker Hub `echodev7/mikrozia:v2.5.0-mikrozia` + `latest` for `linux/amd64`, `linux/arm64/v8`, `linux/arm/v7`)
- **Xray version:** `v26.11.9` (canonical source: `XRAY_VERSION`)
- **MTG version:** `v1.17.0` (canonical source: `MTG_VERSION`)
- **Last reconciled date:** `2026-12-02`

## Status and approval rules

Every agent reads this file after the required files in `AGENTS.md` and before
planning or editing.

- `[ ]` — not started; this ledger entry alone does not authorize work.
- `[~]` — active or awaiting correction; do not start another task.
- `[?]` — reported and awaiting project-manager / owner review.
- `[x]` — accepted after evidence review.

1. A model report, a green selected test, or a passing build never changes a
   task to `[x]` by itself. Evidence must be verified against the charter and
   actual diff first.
2. The project manager may activate, sequence, and accept bounded internal tasks
   without a separate owner confirmation. The owner may pause, override, or
   reprioritize work at any time.
3. Before every task, record the actual dirty-worktree baseline and preserve all
   pre-existing modifications, deletions, renames, and untracked files.
4. A task is not complete if any required test is skipped, killed, still
   running, blocked, or failed.
5. Each task is one bounded vertical slice with explicit tests, exclusions, and
   acceptance conditions.
6. Every architectural change, phase transition, feature addition/removal, or
   version bump (`MIKROZIA_VERSION` / `XRAY_VERSION` / `MTG_VERSION`) must
   update `## Current State` and `## Task register` in this file before
   reporting completion.

External and difficult-to-reverse actions remain owner-authorized: commits,
pushes, tags, releases, Docker Hub publishing, changes to real RouterOS
devices, credential rotation, and destructive data operations.

## Product invariants

- RouterOS Container and CHR are primary production targets.
- RouterOS policy is operator-owned by default. In explicitly enabled Managed
  RouterOS Integration, Mikrozia may reconcile only its own marked inbound
  exposure objects through the configured RouterOS API; it never adopts or
  mutates unmarked user-owned objects.
- Images are immutable; updates replace the versioned image while preserving
  persistent data mounts (`/etc/x-ui` and `/root/cert`).
- User data, settings, traffic, database state, and certificates survive image
  replacement and rollback and are never silently reset or weakened.
- SQLite is the default database. PostgreSQL is optional and external; Mikrozia
  never installs a local PostgreSQL server inside RouterOS Container.
- No commit, push, tag, release, Docker Hub publication, or external-system
  change occurs without current-task owner authorization.

## Accepted product decisions

These charter decisions are accepted and must not be reversed accidentally.

- [x] RouterOS firewall and NAT policy remain user-managed by default. Explicit
      Managed RouterOS Integration may automatically reconcile only marked
      Mikrozia-owned inbound exposure objects through the configured RouterOS API.
- [x] User IP-limit data is not silently cleared when host enforcement is unavailable.
- [x] Legacy in-place panel self-update is unsupported; releases are versioned images.
- [x] Xray and sidecars are image build-time components.
- [x] AmneziaWG uses the embedded userspace engine only; kernel mode is removed.
- [x] Host-kernel BBR controls are removed; userspace protocol BBR remains.
- [x] Version display is read-only unless using the explicit RouterOS-aware
      in-panel image updater (`Settings -> RouterOS -> Updates`).
- [x] RouterOS logging is user-managed; the panel does not depend on systemd or `journalctl`.
- [x] The administrator account is owned by the RouterOS Container Environment
      (`MIKROZIA_ADMIN_USERNAME` / `MIKROZIA_ADMIN_PASSWORD`): no default `admin/admin`,
      no random first-login credential in logs, a supplied pair is reconciled on every
      start, a half-supplied pair fails closed, an existing account without the
      variables is preserved, a first install without them refuses to start, and the
      panel-UI and legacy shell/CLI password mutation paths are retired in RouterOS
      mode. Plaintext credentials never reach logs, API responses, diagnostics, docs,
      image layers, or tests.
- [x] Certificate issuance and renewal are supported with two official methods:
      HTTP-01 (with optional temporary Mikrozia-tagged Port 80 NAT rule cleaned up
      unconditionally) and Cloudflare DNS-01 automatic renewal (least-privilege API
      token). Mikrozia never exports a RouterOS private key into the container.
- [x] ACME artifacts are persistent under `/root/cert` (account state in
      `/root/cert/.acme.sh/`, certificate at `/root/cert/<domain>/fullchain.pem` and
      `/root/cert/<domain>/privkey.pem`); validated issuance updates the panel and
      subscription TLS paths automatically, reloads only what changed, and preserves
      the previous certificate and settings on failure.
- [x] Any bundled ACME tool is a pinned, checksum-verified image build input; no
      dynamic `curl | sh` installer, runtime package installation, unpinned download,
      or unmanaged cron daemon is reintroduced. Full contract:
      `docs/MIKROZIA_AUTH_ACME_SPEC.md`.
- [x] RouterOS observability and Managed RouterOS Integration use direct internal
      native RouterOS `api` on TCP/8728, restricted to the container-router
      network. The technical reference is
      `docs/MIKROZIA_ROUTEROS_API_INTEGRATION.md`.

## Task register

| ID                  | Status | Bounded task                                                                                                        | Evidence / current result                                                                                                                                                                                                                                                                                                                                                          | Owner approval condition                         |
| ------------------- | ------ | ------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------ |
| GOV-01              | [x]    | Establish Mikrozia charter and repository governance                                                                | `AGENTS.md` and `docs/MIKROZIA_PROJECT_CHARTER.md` define the RouterOS contract and decision hierarchy.                                                                                                                                                                                                                                                                            | Charter accepted by owner.                       |
| P0-01..CLOSURE-05   | [x]    | Phase 0 compatibility, safety baseline, PostgreSQL 18 closure, Fail2ban/Geo/Runtime/Docs/Backup/Install retirement  | Closed 2026-11-16. Full per-task audit and verification records preserved verbatim in `docs/archive/MIKROZIA_PROJECT_LEDGER_ARCHIVE.md`.                                                                                                                                                                                                                                           | Phase 0 closed by evidence review.               |
| P1-CHR-01           | [~]    | Clean-CHR beginner installation, validation, update, rollback, backup, restore, and troubleshooting acceptance test | Baseline accepted on CHR x86_64 RouterOS 7.25.1 (`v1-mikrozia`, `v1.0.1-mikrozia`, `v1.0.2-mikrozia`, `v1.0.6-mikrozia`). **Remaining optional owner-deferred gates:** live disposable SQLite backup/restore and cross-tag rollback drill on CHR.                                                                                                                                  | Owner authorizes live CHR drills when scheduled. |
| P1-AUTH-ACME-01     | [x]    | Environment-authoritative administrator bootstrap and RouterOS-native persistent ACME                               | Accepted 2026-11-18 (`6b7e0177`, `v1.0.1-mikrozia`) and verified on CHR. Detailed report in archive.                                                                                                                                                                                                                                                                               | Accepted by owner.                               |
| P1-REL-AUTO-01      | [x]    | Restore GitHub Actions multi-arch Docker Hub publishing for immutable releases                                      | Automated multi-arch (`amd64`, `arm64/v8`, `arm/v7`) smoke + publish workflow active on `echodev7/mikrozia`, verified through `v2.5.0-mikrozia` (Run `#26`).                                                                                                                                                                                                                       | Accepted by owner.                               |
| P1-RC-01..09        | [x]    | Release readiness, test-race/lint closure, and multi-arch verification (`v1.0.2-mikrozia`..`v1.0.6-mikrozia`)       | Released and deployed on CHR (`aefbd4cb`..`74781ae1`, 2026-11-20..2026-11-22). Full evidence preserved in archive.                                                                                                                                                                                                                                                                 | Accepted by owner.                               |
| P2-IDENTITY-01      | [x]    | Mikrozia identity, branding, Go module migration (`github.com/echodev7/mikrozia/v3`), and `echodev7/mikrozia` Hub   | Completed 2026-11-23 in `v1.0.7-mikrozia` (`5561aaca`). Phase 2 closed.                                                                                                                                                                                                                                                                                                            | Accepted by owner.                               |
| P3-NAT-UI-01        | [x]    | Constructivist UI theme, Managed RouterOS NAT manager, SSL expiry card, and live 2s telemetry                       | Completed 2026-11-24..2026-11-25 in `v1.0.8-mikrozia` (`f95b31d4`) and `v1.0.9-mikrozia` (`00bf7e95`).                                                                                                                                                                                                                                                                             | Accepted by owner.                               |
| P3-ROS-UNIFIED-01   | [x]    | Unified Panel Settings RouterOS API account, ROS 7.25 container flags, and Overview redesign with live veth speed   | Completed 2026-11-26..2026-11-28 in `v2.0.0-mikrozia`..`v2.0.4-mikrozia` (`83ef82c9`..`d8234269`).                                                                                                                                                                                                                                                                                 | Accepted by owner.                               |
| P3-ACME-01          | [x]    | In-panel ACME SSL issuance (HTTP-01 with optional temporary Port 80 NAT & Cloudflare DNS-01, Panel/Sub targets)     | Completed 2026-11-28 in `v2.1.0-mikrozia` (`e5d4037a`), published on GitHub Releases and Docker Hub.                                                                                                                                                                                                                                                                               | Accepted by owner.                               |
| P3-UPSTREAM-312     | [x]    | Curated upstream `3x-ui v3.12.0` security & feature sync (`Xray v26.11.9`, `mtg v1.17.0`, MCP, REALITY, history)    | Completed 2026-12-01 in `v2.5.0-mikrozia` (`6824bf2d` + `5e40adbf` Geo pin refresh). Published on GitHub Releases, Docker Hub (`amd64`/`arm64`/`armv7`), and `@mikrozia`. Release notes: `docs/RELEASE_NOTES_v2.5.0-mikrozia.md`.                                                                                                                                                  | Accepted and published by owner.                 |
| GOV-SYNC-01         | [x]    | Reconcile governance & status docs (`Ledger`, `Charter`, `GEMINI.md`, `AGENTS.md`, `CLAUDE.md`) + contract tests    | Accepted 2026-12-02: added `## Current State`, archived Phase 0/1 history, updated Phase 3 markers, deduplicated `GEMINI.md`, added mandatory sync rules and `test_16_governance_docs_stay_synchronized` in `tests/test_docs_contract.py`.                                                                                                                                         | Accepted by owner.                               |
| DOCS-PANEL-GUIDE-01 | [x]    | Complete Persian panel & Iran DPI optimization guide (`docs/content/docs/fa/panel-guide/`)                          | Completed 2026-12-02: added 8-page beginner-friendly Persian reference covering Overview, Inbounds/Protocols, Transports/Security/DPI, Clients/HWID/History, Xray/Routing, Settings/ACME/MCP, and RouterOS/Sub/Hosts/Bots; wired into `fa/meta.json` & `fa/index.mdx`; verified `docs` format/lint/typecheck/test (105/105)/build (305 pages) and `test_docs_contract.py` (24/24). | Accepted and authorized for push by owner.       |

## Release summary: `v1.0.7-mikrozia` (2026-11-23, Phase 2 Identity Closure)

Completed the Mikrozia brand identity transition and moved Docker Hub
publication to `echodev7/mikrozia`:

- Migrated `go.mod`, internal imports, `.golangci.yml`, and `Dockerfile`
  `-ldflags` to `github.com/echodev7/mikrozia/v3`.
- Completed Mikrozia rebranding across the React frontend, Fumadocs site,
  READMEs, OpenAPI metadata, and `.github/` metadata while preserving GPL-3.0
  attribution and persistent RouterOS mounts (`/etc/x-ui`, `/root/cert`).

## Release summary: `v2.5.0-mikrozia` (2026-12-01, Upstream `v3.12.0` Curated Sync)

- **Scope:** Curated, commit-by-commit import of upstream 3x-ui `v3.12.0`
  security hardening, reliability fixes, and features onto Mikrozia; Xray-core
  `v26.11.9`, `mtg` `v1.17.0`, refreshed `Chocolate4U/Iran-v2ray-rules` pin
  (`202611301605`). Full commit-level changelog:
  [`docs/RELEASE_NOTES_v2.5.0-mikrozia.md`](RELEASE_NOTES_v2.5.0-mikrozia.md).
- **Invariants preserved:** RouterOS operator-owned firewall/NAT, immutable
  image (MCP `list_xray_versions` / `manage_xray install` removed),
  userspace-only AmneziaWG, `MIKROZIA_ADMIN_*` account ownership, ACME, Managed
  NAT, and persistent mounts. Additive schema changes (3 tables) plus one-time
  `SessionSecretRotation` seeder.
- **Deliberately not imported:** AmneziaWG kernel mode, Fail2ban/iptables,
  in-place self-update, multi-node refactors (`#7143`, `#7064`), upstream CI.
- **Published:** GitHub Release `v2.5.0-mikrozia` (`Latest`), Docker Hub
  `echodev7/mikrozia:v2.5.0-mikrozia` + `latest` (`linux/amd64`,
  `linux/arm64/v8`, `linux/arm/v7`, Actions Run `#26`).

## New-task template

Add an entry when a new bounded task is authorized:

| ID        | Status | Bounded task                     | Evidence / current result                    | Owner approval condition                    |
| --------- | ------ | -------------------------------- | -------------------------------------------- | ------------------------------------------- |
| `AREA-NN` | [~]    | One-sentence vertical-slice goal | Baseline, report summary, and known blockers | Exact test gates and project-manager review |

Every task prompt must state its ledger ID, goal, exclusions, required reading,
dirty-worktree preservation rule, verification gates, ledger-update authority,
and instruction to stop for owner review after its final report.
