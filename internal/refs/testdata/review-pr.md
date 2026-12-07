---
name: review-pr
description: Use when reviewing a pull request for code quality, security, scope alignment, architecture, and documentation. Produces actionable findings with severity levels and a merge recommendation. Pre-review runs automatically if not already completed.
---

### Step 2.5: Derive Review Posture

Read `references/review-posture.md` for the posture derivation logic and output format.
Two agents split this work, because the rows split. Run them **chained**: `conventions-preflight` first, then `conventions-judgment` with preflight's `deferred_judgment_rows` handed to it as an input. The handoff is the point — it is what lets the coverage cross-check below reconcile one list against another instead of comparing two independent classifications of the same file, where divergence is the normal case and an unenforced row hides in it.
`conventions-judgment` (opus) takes the rest — rows satisfied by prose, rows that turn on what the change *means*, rows about duplicating something that already exists. Their violation is usually something **not there**, so a scanner returns CLEAN on them by construction. Launch it once preflight has returned, carrying preflight's deferred rows plus the extra inputs it needs to judge an absence without guessing:
**Always run `related-files-scanner` agent if the PR changes any of: Docker images, dependency versions, env vars, API endpoints, response shape / new response tokens, function names, CSS class names or design tokens, or database schema.** This step catches blast-radius issues in files outside the diff — exactly the surfaces specialist agents (which are diff-focused by design — see `docs/ai/standards/diff-focused-review.md`) cannot see. Do not defer with "I'll catch related files manually in Step 5" — the always-run wording exists because that rationalization has been the failure mode in past reviews.
5. Triage findings one-by-one — invoke /triage-findings to assign each an auditable verdict, reasoning, and recommended action, and to surface findings that share one fix or must land in a given order, before deciding
**Refine (3) vs Triage (5):** *Refine* is a quick manual edit of the finding set (add / remove / adjust) with no recorded rationale — use it for small corrections. *Triage* (`/triage-findings`) walks each finding one-at-a-time and records a named verdict + reasoning in a durable ledger (`tmp/triage-findings-progress.json`) — use it when you want an auditable pass before publishing, or to work through a review you received.

```bash
./bin/monorepo/pr-publish-inline-review.sh tmp/pr-review-[number]/findings/review-findings.json --dry-run \
  > tmp/pr-review-[number]/findings/review-draft.md
