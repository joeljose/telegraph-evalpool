# Contributing guidelines: PRs, bug reports, security

Checked 2026-11-01. Copies of the source files are in `raw/github-guidelines-2026-11-01/`.

## Where things go

- **Bounty work** (miners, evaluators, apps) lives in your own repo. Proof goes in a `/submit` comment on the Issue, not a PR.
- **PRs to `telegraphprotocol/bounties`** are only for that repo itself: catalogue fixes, `tb` and workflow fixes, docs, seed gaps, or a bounty that asks for a change there (`Closes #123`). Run `python scripts/prepush.py` first. The PR template wants: what changed, why, proof, and a checklist (smallest useful change, tests pass, public material only).
- **Never in a public PR or Issue:** evaluation material, hidden cases, private diagnostics, credentials, exploit details, reward-term edits, bulk generated changes nobody asked for.
- **Tooling and doc bugs** that are not sensitive: an Issue with the "Protocol / tooling gap" form (area, impact, reproduction, acceptance criteria, security tick box). It starts in `status:triage`.
- **Exploitable vulnerabilities:** email info@telegraphprotocol.com with subject `[SECURITY] Telegraph vulnerability report`, or use the GitHub Security tab. There is no standing bug bounty; a reward needs explicit terms from Telegraph for that report.
- **Evaluation weaknesses** (per-intent gaps, thresholds, source concentration, hidden material) count as internal. Share them privately, never in a public Issue.

## telegraph-wasm-baseline (the adapter kit)

- No CONTRIBUTING file, no PR or Issue template, MIT licence.
- All merged PRs so far (#2, #3, #6, #7) are by Telegraph staff and merged within minutes. Outside PRs are still open: fexx301 #1 (2026-08-20) and #5 (2026-10-30), plus staff #4.
- Our Issue #8 (2026-11-01) has no reply yet.

## What this means for us

- Our kit Issue #8 was the right channel: it is a non-sensitive tooling bug and names no hidden material.
- A fix PR to the kit would probably sit unmerged like #5. No bounty pays for it: the board has no `work:tooling` Issues today, and the hackathon scores the Evaluator entry, not kit fixes. Worth it only if a maintainer asks on #8.
- Bounty and hackathon results are judged on reproducible evidence; the docs say AI help is fine for drafting, but the proof must be real and checked by the person.
