# Bounties and Discord, checked 2026-11-01

Sources: the pinned post in Discord #h2-start-here (Ahmed Ali, 2026-10-21, edited 2026-11-01), #announcements (to 2026-10-30), and the GitHub issues of https://github.com/telegraphprotocol/bounties saved as `raw/api/bounties_issues_2026-11-01.json`.

## What Telegraph says

- The pinned H2 post names three ways in: Anjoman (https://anjoman.ai, the new docs and dashboard, with an Evaluate page for pool material and adapters), the bounties repo, and the hackathon site. It says "Evaluators - We especially need you!" and that several people can work on one Intent.
- Bounties and H2 prizes are separate. Every bounty is labelled `reward:unfunded`: no money or tokens. The announcement still says "29 prize places in H2", and the Discord category is named "HACKATHON $15K+". The rules page says $10,000. Unresolved.

## The bounties repo

152 issues, all opened 2026-10-29. 93 are evaluator work (one per Intent family: "evaluation material and an evaluator adapter"). Process, from each issue body:

1. Comment `/claim` to join. Several people can claim one issue.
2. Post `/progress <what you did>` at least every 72 hours or the claim lapses.
3. When done, comment `/submit` with the contributor address (or the adapter registration id) and a line on what was added. A maintainer checks each submission.
4. "Your own part counts once your rows are `eligible`."

A maintainer-verified `/submit` is a public, dated record that Telegraph accepted the work, which is the kind of network evidence the H2 rules ask for.

## Our intents

| Issue | Family | Missions | Status | Others on it |
|---|---|---|---|---|
| #79 | CORPORATE_REGISTRY_LOOKUP | asset-management, commodities, institutional-markets, legal | review | zkasuran (239 GLEIF pairs, re-uploaded after a self-review), jayhemnani9910 (GLEIF, SEC EDGAR, FAA) |
| #76 | WEATHER_FORECAST_VERIFY | autonomous-systems, commodities, conflict-intelligence, consumer-platform, mining-power, resources-agriculture | review | fexx301 (300 pairs, ECMWF forecasts checked against NOAA GHCN-Daily and Open-Meteo, 10 error kinds, passes the kit gate) |
| #148 | CRYPTO_TRANSFER_VERIFY | web3-defi | open, nobody claimed | none |

TASK_EXECUTION_QUALITY and CONTRACT_OBLIGATION_AUDIT have no bounty issue.

## What it means for us

- Competition on corporate and weather is real and well built. Our 60 and 86 rows are smaller sets. Crypto is uncontested.
- The pool-share cap holds part of large uploads in quarantine (`rate_limited`), so volume alone does not win.
- zkasuran's correction lists defects worth checking in our corporate rows too: no as-of date in the prompt, names that match several LEIs, GLEIF EntityCreationDate called incorporation date.

## What the existing submissions show (read 2026-11-01)

Active evaluator contributors: zkasuran (0xDB6c...7777, also the Season I winner and miner 0x8b22...), fexx301 (0xe9d1...c70a), jayhemnani9910 (0xc4c1...5B90), Iniwura (SECURITY_REVIEW, building an adapter, repo github.com/Iniwura/falsum). No maintainer has ticked a "Done when" box yet.

Patterns in the strong submissions:

- **`source_kind: "api"` with a per-row `source_url`**, so every row is `attested`. They fetch real records (GLEIF, NOAA GHCN-Daily, OFAC, World Bank WDI, Federal Reserve H.15, mempool.space, eth_getBalance from two RPCs) and say so. Our `out/` rows were also built from real API records (GLEIF, Open-Meteo, chain reads) but went up as `synthetic` with no URL, so they are `unverified`. The first upload of a prompt keeps its row, so this cannot be redone for those prompts.
- **One error per worse answer, same wording otherwise**, with the error kinds listed (wrong entity, flipped status, swapped digits, unit or scale errors, wrong block or week).
- **Numbers they quote:** pair count, node readback (eligible / quarantine / rejected), kit gate passes, maximum prompt similarity (74%), and a conflict disclosure when they also run a miner on the intent.
- **The pool-share cap is about 199 eligible rows per contributor per intent**; the rest wait in quarantine as `rate_limited`. More rows than that add nothing now.
- **Truth sources for deterministic intents** (FX_NOW, CRYPTO_PRICE, STOCK_PRICE, CURRENCY_EXCHANGE): a single keyless public API registered as a truth source, probed against the intent's question keys. Small effort per intent; zkasuran did several. One was refused `source_url_rejected`, one `duplicate_case`.
- **Self-correction in public** (zkasuran on #79): an independent review found defects, a corrected set was uploaded, and the maintainers were asked to revoke the first rows. That suggests revocation is possible on request.
- Low-quality noise exists too: one account posted generic "please assign me" plans on many issues, signed as machine-written. None did any work.

Lessons for us:

1. Next material we build goes up as `source_kind: "api"` with a per-row source URL when the facts come from an API.
2. Our `/submit` lines should carry the same evidence: counts, node readback, kit gate, similarity, error kinds.
3. Mission coverage, not row count, decides the delivery awards. Truth sources and small, clean sets on uncontested multi-mission intents raise coverage cheaply.
