# Gemini / Antigravity Instructions

Before analyzing or editing this repository, read these authoritative sources
in order (do not rely on cached summaries or duplicated copies):

1. `AGENTS.md` — operational rules, change workflow, and reporting standard.
2. `docs/MIKROZIA_PROJECT_CHARTER.md` — authoritative product direction,
   RouterOS invariants, phase roadmap, and definition of done.
3. `docs/MIKROZIA_PROJECT_LEDGER.md` — `Current State`, accepted decisions,
   and reconciled task history.
4. `MIKROZIA_VERSION` (along with `XRAY_VERSION` and `MTG_VERSION`) and
   `git log -n 5 --oneline` — verify the live release state of the repository.

Use `CLAUDE.md`, `frontend/CLAUDE.md`, and `docs/architecture.md` for
implementation details. Where inherited guidance conflicts with the Mikrozia
RouterOS contract, `docs/MIKROZIA_PROJECT_CHARTER.md` wins.

Do not report completion from progress logs or skip governance updates. Verify
the actual diff, run the required complete tests, disclose every failure or
environment blocker, keep `docs/MIKROZIA_PROJECT_LEDGER.md` synchronized when
architecture/features/versions change, and never commit, push, tag, release, or
publish unless the user explicitly authorizes that action for the current task.
