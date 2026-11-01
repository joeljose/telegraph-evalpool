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
