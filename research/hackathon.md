# Telegraph Hackathon Season II: the brief

Everything here comes from hackathon.telegraphprotocol.com and telegraphprotocol.com, fetched with curl on 2026-10-07. Page text is saved under `raw/site/`. Some content (the intent catalogue, the full mission data, Season I tabbed judging) is not in the server HTML and was pulled out of the site's JavaScript bundles; those files say so at the top. Unless a line says "measured", it is something the site claims.

## What it is, in one paragraph

Telegraph is a network where many providers ("Miners") answer the same kind of question, called an Intent. Evaluators score the answers, validators check the scoring, and the network ranks providers per Intent. An app does not pick a provider. It sends a paid request for an Intent, Telegraph routes it to a top-ranked Miner, and the answer comes back with a receipt and a settled payment. Season II asks people to build the supply side (Miners), the measurement side (Evaluators) or the demand side (Apps & Agents). The demand side is pointed at fifteen "commercial missions", each a real industry. Source: `raw/site/index.md`, `raw/site/how-it-works.md`.

## Dates

| When | What | Source |
|---|---|---|
| Before 2026-11-01 | Register once (covers all three tracks), read missions and the Intent catalogue | `raw/site/timeline.md` |
| 2026-11-01 to 11-07 | Form teams, pick a track. Miners and Evaluators pick Intents; app builders pick one mission | `raw/site/timeline.md`, `raw/site/build.md` |
| 2026-11-08 to 11-14 | Build to the checkpoint | `raw/site/timeline.md` |
| End of week two (the site does not give an exact hour; 2026-11-14 by the timeline) | **Apps & Agents teams must have one settled transaction "on the board" or they lose prize eligibility** | `raw/site/rules.md`, `raw/site/timeline.md` |
| 2026-11-15 to 11-21 | Build and integrate. Office hours with the core engineering team. "Miners tune against real requests coming off real builds" | `raw/site/timeline.md` |
| 2026-11-22 to 12-01 | Submissions close and demo day. Judging runs against the published criteria | `raw/site/timeline.md` |

The site never says the exact closing time or time zone for submissions, or when winners are announced. Season I used 23:59 UTC for its close (`raw/site/season-1.md`), which is a hint, not a rule.

Network: testnet (landing page stat "Network: Testnet"). Transactions are Sepolia; the rules ask for "Sepolia transaction hash and network label" on screen (`raw/site/rules.md`). The main site claims mainnet in "Jan 2027" (`https://telegraphprotocol.com/`, fetched 2026-10-07).

## Prize money: the site disagrees with itself

- The landing page hero badge says **$15,000 USD** (`raw/site/index.md`, also in `raw/site/html/index.html`).
- The landing page meta description, `/why`, `/timeline` and `/judging` all say **$10,000 total prize pool** (`raw/site/why.md`, `raw/site/timeline.md`, `raw/site/judging.md`).
- The split between the Miner, Evaluator and Apps & Agents tracks "will be announced". There are no per-place amounts for Season II anywhere on the site.

I trust $10,000. It appears four times, in body copy, and it matches the Season I archive's plan: a three-hackathon series of $5K (Hackathon 1, ran Aug to Sep 2026), then $10K (Hackathon 2, "Mid October 2026"), then mainnet with rewards TBD (`raw/site/season-1.md`). $15,000 is also the number on the Season I archive hero, which is exactly $5K + $10K. My guess is the Season II hero badge is copied from there. That is inference, not something the site says.

How prizes are paid (USD, stablecoin, token) is not stated for Season II. Season I said "All prizes paid in USD after final results are announced" (`raw/site/season-1-rules.md`).

Non-cash rewards for strong app builds (`raw/site/judging.md`):
- the build runs on the same contracts at mainnet launch, so it is "already live" on day one;
- the half-page commercial summary "goes to a company that has this problem today";
- winning builds anchor "six weeks of daily posts", each with its transaction hashes, cost and use case.

## The three tracks

Source: `raw/site/tracks.md`, `raw/site/build.md`.

1. **Miners.** Build or integrate intelligence and serve one or more shared Intents. You compete by Intent, not by industry, and globally on measured performance.
2. **Evaluators.** Build or improve how an Intent's answers are measured. Evaluators compete per Intent, "so stronger measurement can replace weaker measurement".
3. **Apps & Agents.** Build a working app or agent for one of the 15 missions, using intelligence bought through Telegraph.

An Intent is global. "There is no Legal sanctions Miner and Exchange sanctions Miner." The same Miners and Evaluators serve every mission that buys that Intent. Example from the site: SANCTIONS_SCREENING_MATCH is bought by example builds in 5 missions (Exchange, Stablecoin, Institutional Markets, Legal, Commodities) (`raw/site/tracks.md`).

**Rules and judging for Miners and Evaluators are not published.** Both `/rules` and `/judging` say "Rules and judging for Miner and Evaluator submissions will be published separately." As of 2026-10-07 they have not been. Everything below about rules, judging and submission is for Apps & Agents only.

## Intent catalogue

The `/intents` page renders in the browser, so its text is not in the HTML. I pulled the data from the bundle (`raw/site/intents.md`, `raw/site/intents.json`).

Measured from that data on 2026-10-07:
- 134 Intents. 63 tagged "Season II priority", 71 "Core".
- By class: 63 Deterministic, 51 Hybrid, 20 Non-deterministic.
- Each Intent has a scoring wiring: "comparator only" (deterministic), "comparator + adapter" (hybrid), "adapter only" (non-deterministic). Most also carry a target latency, a suggested data source, example providers and a note on how multiple miners differ.
- 76 of the 134 Intents are bought by at least one mission example. The most shared, by number of missions whose examples use them: WEB_SEARCH (7), QUESTION_ANSWERING (6), CORPORATE_REGISTRY_LOOKUP (6), then SANCTIONS_SCREENING_MATCH, CRYPTO_TRANSFER_VERIFY, TASK_EXECUTION_QUALITY, REGULATORY_FILING_MONITOR, MACRO_ECONOMIC_INDICATOR, FACT_CHECK and WEATHER_FORECAST_VERIFY (5 each).

Whether every catalogue Intent has live Miners on testnet today is not something the site says. The catalogue is a list of what can be ranked, not proof of supply.

## Apps & Agents rules

Source: `raw/site/rules.md`. A build that misses any of these three "does not score".

1. **The agent buys.** No direct API calls. The app sends a paid request through Telegraph and uses the verified, ranked answer.
2. **The money is visible.** On screen: request, miner, amount, Sepolia transaction hash, network label. "If a judge cannot click through to the transaction, the submission does not score."
3. **Machines transact.** At least one leg is an autonomous system buying from or selling to another autonomous system, with no human in the loop on that leg.

The testnet standard. Routing, the leaderboard of competing miners, the verification proof and settlement are real on testnet. Only the money's denomination stands in. Every example build is tagged:
- **Full**: everything is real on testnet except the denomination. Show it as is.
- **Mechanism**: routing, ranking, verification and settlement are real, but the economic claim only comes true at mainnet. Put one line on screen naming the part that is waiting.

Hard lines:
- A demo that cannot flip to mainnet by changing config has failed. Chain ID, token address and price source must be configuration, not code.
- Every demo states the testnet boundary on screen, unprompted.
- A Mechanism build is not penalised against a Full one. **Presenting a Mechanism build as a finished result disqualifies it.**
- The week-two checkpoint (above).

## Apps & Agents judging

Source: `raw/site/judging.md`. "Optimise for mainnet readiness. A build that does not convert to mainnet will not qualify, and after that, what matters most is whether someone would buy it."

| Weight | Criterion | What the site says it means |
|---|---|---|
| 35% | Mainnet readiness | Same contracts, settlement path and proof format as mainnet. Chain ID, token address, price source in config. Works when opened cold. |
| 30% | Commercial viability | A specific use case, a problem someone has today, a plain answer to what this replaces and what that costs now. |
| 20% | Verifiable transaction volume | Settled requests on chain, not a screenshot. "Volume a judge can count." |
| 10% | Network usage | Buys through Telegraph and uses the ranked answer, no shortcut to a direct API. |
| 5% | Novelty | Something not shown before, not "a familiar app with a payment bolted on". |

Who judges, and whether any of this is automated, is not stated.

## What an app submission contains

Source: `raw/site/judging.md`. Five things:

1. A live demo URL that works when a judge opens it cold.
2. A set of Sepolia transaction hashes, clickable through to the explorer.
3. The spend panel with its boundary line, on screen, naming what is real and what is standing in.
4. A video, 60 seconds maximum: what it does, the problem, why Telegraph gave it an edge. Clear English audio or subtitles. **The video may be used in Telegraph's paid ads on X.**
5. A half-page commercial summary: who buys this, what it replaces, what that costs today.

Where and how to submit (form, repo, Discord) is not on the site. The registration form asks for an optional GitHub repo link, which "doesn't need to be public or final yet".

## Registration, eligibility, wallet, KYC

Registration is a modal on the site (code in `/_next/static/chunks/720-5a3c0d474092ef27.js`, read 2026-10-07). The flow:
1. Email, then a 6-digit code sent to it (endpoints `/api/auth/send-otp`, `/api/auth/verify-otp`).
2. Form, posted to `/api/register`. Required: full name, "Participating as" (Individual or Organization / Team), team name if a team, Discord handle. Optional: EVM wallet address, X handle, team size (2 to 5, 6 to 10, 11 to 20, 20+), project name, project description (minimum 20 characters if given), tech stack, GitHub repo.
3. "One registration covers all three tracks... You choose what you're submitting later."

On eligibility, the site has no statement about age, country, sanctions, employees, or team size limits. Season I was billed as "Open to Any Developer" and "Open Eligibility" (`raw/site/season-1.md`). There is no mention of KYC anywhere on the hackathon site. The EVM wallet is optional at registration. Nothing says a wallet is needed to receive a prize, though to run an app you will need a funded Sepolia wallet anyway, since rule 2 needs real settled transactions.

## Claimed network stats

All claimed, none measured by us.

Hackathon landing page (`raw/site/index.md`): 1,500 miners supplying intelligence; 45 use cases live; 2,000 developers registered for Season I; 130,000+ transactions on testnet; "$13B institution running a node, 8 others secured, 56 of 64 remaining"; 1,000+ models being implemented by mainnet.

Main site, `https://telegraphprotocol.com/` fetched 2026-10-07: 136,569 transactions (testnet), 1,509 miners, 45 apps, 8 / 64 nodes secured, mainnet Jan 2027.

The node counts disagree. The hackathon page reads as 9 nodes secured (one $13B institution plus 8 others, and 64 minus 56 is 8, so even this line is internally off by one). The main site says 8 of 64. The Season I archive still shows "300+ builders have already registered", which looks like a stale counter next to the "2,000 developers" claim.

## Small inconsistencies worth knowing

- `/how-it-works` says the listing desk "buys four" Intents, then lists five (SMART_CONTRACT_AUDIT, ONCHAIN_METRIC_VERIFY, SANCTIONS_SCREENING_MATCH, SOCIAL_BOT_DETECTION, CODE_REVIEW).
- Miner IDs, ranks and receipt hashes in all the flow diagrams are placeholders, and the site says so.
- Timeline says missing the checkpoint cuts you from "reward eligibility"; rules say "prize eligibility". Same thing, probably.
- The mission pages name companies (Kraken, Circle, Bridgewater and so on) as example buyers. The footer says Telegraph is not affiliated with them and they have not reviewed or asked for these builds.

## Contacts and links on the site

- Email: info@telegraphprotocol.com (Cloudflare-obfuscated on every page, including the "Questions?" line on `/build`; decoded from the `/cdn-cgi/l/email-protection` links on 2026-10-07).
- Docs: https://docs.telegraphprotocol.com/ . Whitepaper: https://telegraphprotocol.com/whitepaper . Alexandria: https://alexandria.telegraphprotocol.com/ . Explorer (from winner links): https://explorer.telegraphprotocol.com/ .
- GitHub, linked from the Season I archive nav: https://github.com/telegraphprotocol/telegraph-usecases
- Main site links Discord at https://discord.gg/telegraphprotocol and X at https://x.com/Telegraphprotoc .

## Site map (measured 2026-10-07)

Routes found from page links and the JS bundles: `/`, `/why`, `/how-it-works`, `/tracks`, `/missions`, `/missions/[slug]` (15 slugs), `/intents` (also `?intent=NAME`), `/rules`, `/timeline`, `/judging`, `/build`, `/winners`, `/season-1`, `/season-1/rules`. There is no FAQ, terms or privacy page on the hackathon site (`/faq`, `/terms`, `/privacy`, `/register`, `/prizes` all 404), and no robots.txt or sitemap.xml. telegraphprotocol.com has no hackathon page (`/hackathon`, `/season-2`, `/hackathons` 404; the home, `/earn` and `/media` pages do not mention the hackathon).

## Open questions the site does not answer

1. Prize split between the three tracks, and per-place amounts. Also, $10,000 or $15,000.
2. Rules, judging criteria and submission format for Miners and Evaluators. Promised "separately"; not out as of 2026-10-07.
3. Where and how to submit. No form, no repo template, no deadline hour or time zone.
4. What "one settled transaction on the board" means: which board (the explorer, a hackathon leaderboard?), and the exact cutoff time.
5. Who judges, and whether the 20% "verifiable transaction volume" is counted automatically or by hand. Is there a cap or a sybil filter? Season I banned "artificial inflation of metrics"; Season II says nothing.
6. Eligibility: countries, KYC, age, employees, team size limit, can one person be on several teams, can one team enter more than one track or more than one mission.
7. How prizes are paid and whether a wallet or KYC is needed to receive them.
8. How testnet requests are paid for: which token on Sepolia, where to get it, request prices.
9. Whether every Intent in the 134-entry catalogue has live Miners today. An app's rule 1 depends on it.
10. Can a team reuse a Season I project, and does pre-existing code count?
11. Whether the Season I conditions (X posting, required Discord, no commits after deadline) still apply. The Season II pages do not repeat them.
12. Video rights: the site says the video "may be used" in paid X ads, but there are no terms to read.
