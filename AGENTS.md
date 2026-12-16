# Mikrozia Repository Instructions

These instructions apply to the entire repository, except vendored code under
`vendor/`. They are the entry point for Codex and other coding agents.

## Required reading

Before planning or changing code, read:

1. `docs/MIKROZIA_PROJECT_CHARTER.md` — authoritative product direction,
   architecture invariants, roadmap, and definition of done.
2. `docs/MIKROZIA_PROJECT_LEDGER.md` — `Current State`, task register, accepted
   decisions, verification gates, and owner-approval history.
3. `MIKROZIA_VERSION` (plus `XRAY_VERSION`, `MTG_VERSION`) and
   `git log -n 5 --oneline` — live repository version and recent commits.
4. `CLAUDE.md` — implementation map and engineering conventions.
5. `frontend/CLAUDE.md` when changing the frontend.
6. `docs/architecture.md` when changing request flow, jobs, database, nodes, or
   runtime boundaries.

If inherited documentation conflicts with the Mikrozia charter on product
direction or RouterOS behavior, the Mikrozia charter wins. Existing language,
testing, generation, and layering rules still apply unless the charter replaces
them explicitly.

## Mission

Mikrozia began as a fork of the 3x-ui project to avoid rebuilding a mature panel from zero.
It is now an independent RouterOS-container product (`github.com/echodev7/mikrozia/v3`,
published at `echodev7/mikrozia`) in **Phase 3 — Independent Maintenance**
(Phase 2 identity and module-path migration completed in `v1.0.7-mikrozia`).
Mikrozia owns its identity, releases, documentation, roadmap, and selectively
maintained code while preserving GPL-3.0 obligations and honest attribution.

## Non-negotiable product rules

- RouterOS Container and CHR are the primary production targets.
- Mikrozia never creates or changes RouterOS firewall, NAT, port-forward,
  masquerade, routing-policy, or access-control rules.
- Panel, Xray, and sidecar software are immutable image contents. Replace the
  container image to update software; do not self-modify the runtime RootFS.
- User data, settings, database state, and certificates live on persistent
  mounts and must survive image replacement and rollback.
- Never silently reset, delete, reinterpret, or weaken user data. Compatibility
  migrations must be explicit, idempotent, tested, and lossless.
- Keep every useful feature that RouterOS can support safely. Remove a feature
  only after proving it is impossible, unsafe, or outside the product contract.
- When removing a feature, remove its complete vertical slice: UI, API, service
  logic, permissions, jobs, dependencies, translations, docs, and dead tests.
- Prefer one supported installation/update path over parallel legacy paths.
- Builds and releases must be deterministic, pinned, checksum-verified, and
  multi-architecture only where RouterOS support is real and tested.
- The beginner installation and troubleshooting path is a product feature, not
  an afterthought.

## Panel UX & MikroTik Audit Contract

Whenever auditing, designing, or modifying any panel page, tab, or setting:

1. **MikroTik RouterOS synchronization first:** Always wire settings and status
   to live RouterOS Container / RouterOS API behavior where safe and supported
   (e.g., `/container/envs`, `mikrozia:managed:*` NAT rules, `/system/clock`,
   live host CPU/RAM metrics, `Panel Traffic Outbound`), and show live sync
   status or clear manual fallback guidance.
2. **Propose removal of non-RouterOS items:** If a field, toggle, or feature
   does not apply to or can break a RouterOS Container (e.g., host-level IP
   binding like `webListen`/`subListen`, kernel-mode options, in-place
   self-update), proactively propose removing its full vertical slice.
3. **Beginner-friendly documentation:** Keep the matching Persian (`fa/`) and
   globalized English (`en/`) guides complete, practical, and easy for a
   beginner to follow (without Iran-specific examples in `en/`).
4. **Clear, beginner-friendly field labels & descriptions:** Write concise,
   plain-language labels, descriptions, placeholders, unit suffixes, and
   in-panel tips in both `en-US` and `fa-IR` (proper RTL/bidi isolation with
   `dir="ltr"` on technical inputs and `\u2066...\u2069` around `@`/`/`/`-`
   tokens in Persian prose; never leave legacy Vue-i18n `{'@'}` tokens).
5. **Proactive expert UX suggestions:** Proactively propose missing high-value
   helpers, presets, live previews, test buttons, and safety guards (e.g.,
   `Use Current Host`, random port/path generators, live URL preview + Copy,
   save-before-test hints, destructive confirmation modals, collapsible
   sections when disabled) before implementing.
6. **Honor all repository contracts & verification standards:** Inspect the UI
   visually (and cross-check against MikroTik when relevant), maintain
   `en-US`/`fa-IR`-only locales, use `/settings#...` for in-app navigation
   (React Router `basename` already includes `/panel`), preserve `M .gitignore`,
   update `docs/MIKROZIA_PROJECT_LEDGER.md`, and run complete relevant tests
   before reporting done.

## Documentation localization contract

- The documentation site (`docs/content/docs/`) maintains **English (`en`)**
  and **Persian (`fa`)** only.
- English (`en`) documentation must mirror the structure, headings, tables,
  screenshots/diagrams, and feature coverage of the Persian (`fa`) guides in
  natural technical English, **excluding Iran-specific recommendations**
  (no `geosite:ir` / `geoip:ir` split-tunneling, Iranian banking notes, or
  Iran-to-abroad tunnel narratives — replace those with general international
  examples such as regional/LAN direct bypass, `WARP`, and generic two-hop
  relays).
- Internal links in `en` use `/docs/...` while internal links in `fa` use
  `/fa/docs/...`.
- **Panel-to-Docs sync priority:** Every panel UI, feature, setting, API, or
  CLI change/fix/removal must immediately add, update, or remove its
  corresponding guide in `docs/content/docs/fa/` **and** its globalized mirror
  in `docs/content/docs/en/` (plus `pnpm gen:api` if OpenAPI changed), verified
  with `test_docs_contract.py` and the docs build.
- **Evergreen images:** Never embed version numbers (e.g., `v2.5.0-mikrozia`)
  inside generated diagrams, banners, or social-preview images so they remain
  valid across future releases without regeneration.

## Upstream policy

- Preserve GPL-3.0 obligations, copyright notices, and honest attribution.
- Treat Mikrozia as an upstream reference, not an automatic source of truth.
- Never merge upstream wholesale into a release branch.
- Review upstream changes individually for RouterOS compatibility, data safety,
  resource cost, security, and conflict with Mikrozia decisions.
- Import selected security fixes, protocol improvements, and useful features
  deliberately, with Mikrozia tests and release notes.
- Track the upstream base separately from the independent Mikrozia version.

## Change workflow

1. Inspect the working tree (`git status --short`), `MIKROZIA_VERSION`, and
   `git log -n 5 --oneline`, preserving all unrelated/user-owned changes.
2. Read `## Current State` in `docs/MIKROZIA_PROJECT_LEDGER.md` and the current
   phase and accepted decisions in `docs/MIKROZIA_PROJECT_CHARTER.md`.
3. Audit the full vertical slice before editing; do not patch only the symptom.
4. Make one bounded architectural change at a time.
5. Add migration and regression coverage before claiming data compatibility.
6. Regenerate OpenAPI, generated types, translations, and docs through the
   project tools when their sources change.
7. Synchronize governance and status docs in the same task: any architectural
   change, phase transition, feature addition/removal, or version change
   (`MIKROZIA_VERSION` / `XRAY_VERSION` / `MTG_VERSION`) must update
   `## Current State` and `## Task register` in
   `docs/MIKROZIA_PROJECT_LEDGER.md` (and `docs/MIKROZIA_PROJECT_CHARTER.md`
   plus relevant user docs whenever the contract changes).
8. Run tests proportional to risk, including the complete relevant suites.
9. Distinguish code failures, pre-existing failures, and environment blockers.
10. Compare the final report with the actual diff and static searches.

Do not commit, push, tag, publish an image, create a release, or modify external
systems unless the user explicitly authorizes that action for the current task.

## Release checklist (mandatory whenever the owner authorizes a release)

Every authorized Mikrozia release MUST update and verify all 10 items in order:

1. **Canonical versions:** Update `MIKROZIA_VERSION` (and `XRAY_VERSION` / `MTG_VERSION` if bumped).
2. **Governance ledger:** Update `## Current State` in `docs/MIKROZIA_PROJECT_LEDGER.md`.
3. **Repository READMEs:** Update version badge, image tag, and quick-install commands in both `README.md` and `README.fa_IR.md`.
4. **Bilingual Docs (`en/` & `fa/`):** Update version references and feature guides in `docs/content/docs/en/` and `docs/content/docs/fa/` (plus `docs/public/openapi.json` & `pnpm gen:api` if API changed).
5. **Pre-release verification:** Run `go vet`, `gofmt -l`, `go test -race`, frontend `tsc --noEmit` / `oxlint` / `vitest` / `vite build`, and `python3 tests/test_docs_contract.py`.
6. **Git commit, tag & push:** Stage all release files (NEVER stage `M .gitignore`), commit, create annotated tag `vX.Y.Z-mikrozia`, and push `origin main vX.Y.Z-mikrozia`.
7. **Docker Hub multi-arch build:** Confirm `Publish Mikrozia Container` (`linux/amd64`, `linux/arm64/v8`, `linux/arm/v7` + `latest`) triggers cleanly.
8. **Docker Hub Overview:** Update `https://hub.docker.com/repository/docker/echodev7/mikrozia/general` to the new version tag (badge, production tip, Quick Install `remote-image` & `root-dir`).
9. **GitHub Release (`Latest`):** Verify `Create GitHub Release` in `.github/workflows/docker.yml` publishes `vX.Y.Z-mikrozia` as `Latest` on `https://github.com/EchoDev7/Mikrozia/releases` (or publish it manually with full Release Notes if the workflow job is not yet complete or skipped).
10. **CI & Docs Deploy verification:** Confirm `Docs CI`, `Docs Deploy` (GitHub Pages), and `CI` complete cleanly, and report exact run numbers and status.

## Definition of done

Any architectural change, phase transition, feature addition/removal, or version
change (`MIKROZIA_VERSION` / `XRAY_VERSION` / `MTG_VERSION`) without a
matching update to `## Current State` and `## Task register` in
`docs/MIKROZIA_PROJECT_LEDGER.md` (and `docs/MIKROZIA_PROJECT_CHARTER.md` plus
relevant user docs in both `fa/` and `en/` when panel features or contracts
change) is **incomplete** and must not be reported as done. All additional
completion criteria in `docs/MIKROZIA_PROJECT_CHARTER.md` §13 apply.

## Reporting standard

Never call a stage complete while a required test is still running, was killed,
or was replaced by a smaller selected suite. Reports must include exact commands,
exit codes, failures, environment blockers, static-search exceptions, and
`git status --short`. Claims must match the repository state.
