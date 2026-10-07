# Season I: what ran, who won, and what that tells us

Sources, all fetched 2026-10-07: https://hackathon.telegraphprotocol.com/winners (`raw/site/winners.md`, HTML in `raw/site/html/winners.html`), https://hackathon.telegraphprotocol.com/season-1 (`raw/site/season-1.md`) and https://hackathon.telegraphprotocol.com/season-1/rules (`raw/site/season-1-rules.md`). The Season I rules page hides its Track 2 and Track 3 judging tabs from the server HTML; I took them from the page's JS bundle and they are appended to `raw/site/season-1-rules.md`.

## The shape of Season I

Season I was billed as a series of three hackathons (`raw/site/season-1.md`):

| Round | Pool | When (as the archive states it) |
|---|---|---|
| Hackathon 1 | $5K USD | Aug 17 to Sep 7, 2026, 21 days |
| Hackathon 2 | $10K USD | "Mid October 2026" |
| Hackathon 3 | Mainnet, rewards TBD | "December 2026 onwards" |

The archive's hero says "Prize pool $15,000 USD", which is the sum of the first two rounds. Season II runs 2026-11-01 to 12-01 with a $10,000 pool on most of its pages, so it looks like Season II is the "Hackathon 2" round, moved from mid October to November. The site never says this outright.

The rules page (`raw/site/season-1-rules.md`) describes Hackathon 1 in detail:

- Track 1 Miners and Track 2 Script Authors: 2026-08-17 to 08-31 (15 days).
- Track 3 Applications: 2026-08-31 to 09-07 (7 days). It opened only after Tracks 1 and 2 closed.
- Submissions closed 2026-09-07 23:59 UTC. Tracks 1 and 2 opened 2026-08-17 12:00 UTC (both from strings in the archive's JS bundle).
- Winner selection 09-08 to 09-18, announcement and prizes 09-19 to 09-25.
- "Open to Any Developer", "Open Eligibility". The archive still shows "300+ builders have already registered". The Season II landing page claims 2,000 developers registered for Season I. These two numbers come from different moments and the site does not reconcile them.

## Season I prizes ($5,000 total, all in USD)

From `raw/site/season-1-rules.md`:

| Track | Total | 1st | 2nd | 3rd |
|---|---|---|---|---|
| Miners | $2,000 | $1,000 | $600 | $400 |
| Script Authors (Evaluation WASMs) | $1,000 | $500 | $300 | $200 |
| Applications | $2,000 | $1,000 | $600 | $400 |

The winners page does not repeat the amounts, so I cannot confirm what was actually paid. The table is what the rules promised.

## Season I judging

Miners, scored out of 100:
- 75: normalized performance. Your average Canonical Score divided by the best average in your Intent, so the top Miner in each Intent gets full marks.
- 25: engagement and updates on X, tagging @Telegraphprotoc.
- Guardrail: an Intent needed at least 3 active Miners and at least 100 real requests from Track 3 apps for its Miners to be eligible for cash.
- Top 3 by normalized score across all Intents won.

Script Authors (evaluation scripts, run as WASM):
- 50% improvement over the baseline Canonical Script (each Intent had one official script).
- 30% robustness and code quality, including staying within WASM sandbox limits.
- 10% X engagement. 10% community engagement and adoption by others.
- Winners chosen "through a focused manual review by the core team".

Applications:
- 45% real usage and adoption (real users plus volume of Telegraph calls).
- 25% usefulness, creativity and depth of integration (off-chain and on-chain).
- 25% X engagement.
- 5% technical execution and integration quality.

Season I rules that Season II has not repeated (so we do not know if they still apply): apps must use real Miners, no mocked data; Miners and Script Authors stay live through Track 3; no commits to the Track 3 repo after the deadline, on pain of disqualification; judging updates must be public on X and tagged; metric inflation disqualifies; joining the official Discord is required.

## Winners

All from `raw/site/winners.md`. Scores are what the page shows; the page does not explain the app score scale beyond "/ 1".

### Track 1: Miners

| Place | Score | Miner | Builder | What it does | Link |
|---|---|---|---|---|---|
| 1st | 97.9 | TXlens | @sireadell | Takes a transaction reference and returns structured data: status (confirmed, reverted, pending, not found), sender, recipient, value in wei and ETH, block number and hash, receipt status, and the decoded contract method when calldata allows. | https://explorer.telegraphprotocol.com/miners/txlens |
| 2nd | 86.9 | Chainsight Oracle | @shadrakbsh | Broad on-chain and market data: crypto prices, market cap and volume, DeFi TVL, fiat FX rates, gas prices, wallet balances, Ethereum and Base transaction lookups. | https://explorer.telegraphprotocol.com/miners/chainsight-oracle |
| 3rd | 85.4 | Oathcast Weather | @fexx_off | Serves the WEATHER_FORECAST Intent with location-based forecasts. | https://explorer.telegraphprotocol.com/miners/oathcast-weather |

X profiles: https://x.com/sireadell , https://x.com/shadrakbsh , https://x.com/fexx_off

### Track 2: Evaluation WASMs

| Place | Builder | Link |
|---|---|---|
| 1st | @zkasuran | https://x.com/zkasuran |
| 2nd | @hyadav42774 | https://x.com/hyadav42774 |
| 3rd | @BangDropID | https://x.com/BangDropID |

The page gives no project names, scores, Intents or descriptions for the evaluation winners. It only explains why the track matters: an open market only works if the way it measures providers can itself get better.

### Track 3: Apps / Use Cases

| Place | Score | App | Builder | Link |
|---|---|---|---|---|
| 1st | 0.69 / 1 | Scam Shield | @mshoaibfiaz47 | https://scam-shield-rouge.vercel.app/ |
| 2nd | 0.59 / 1 | Truvian Shield | @encrypt_wizard | https://truvian.xyz/ |
| 3rd | 0.45 / 1 | ProofPact | @DefiPreacherr | https://proofpact.vercel.app/app |

- **Scam Shield** detects scams in messages and email. It shipped a browser extension that scans an open Gmail message with one click, and a mobile app that scans incoming SMS, with Telegraph intelligence underneath. The site's stated reason it stood out: it went "beyond a standalone demo into multiple real user surfaces".
- **Truvian Shield** is a safety checkpoint for on-chain agents. Before an agent signs, it buys four pieces of intelligence from live Miners (current gas, whether the counterparty's referenced transaction succeeded, dollar value at risk, protocol liquidity) and returns SAFE, CAUTION or BLOCK with the evidence attached. The site's reason: a machine buying several ranked inputs before an irreversible decision, instead of trusting one hardcoded provider.
- **ProofPact** is a settlement layer between work and payment. It freezes acceptance criteria before funding, collects signed delivery evidence, buys independent intelligence through Telegraph, and applies a deterministic policy to decide whether to pay. The site's reason: Telegraph inside a larger autonomous workflow, not an isolated query.

No winner repos are linked from the site. X profiles: https://x.com/mshoaibfiaz47 , https://x.com/encrypt_wizard , https://x.com/DefiPreacherr

## Patterns in what won

These are our reading of the winners page, not statements from the site.

1. **Winning Miners were simple, checkable and crypto-flavoured.** TXlens answers one narrow question about one transaction, and every field it returns can be checked against a chain. That is the kind of answer a deterministic comparator scores well, and normalized performance was 75% of the Miner score. Chainsight went broad instead and came second.
2. **Winning apps bought more than one thing.** Truvian Shield's flow (buy four inputs, combine, decide) is almost exactly the Season II "anatomy of a build" on `/how-it-works`. The Season II brief reads like it was written with this pattern in mind.
3. **Real surfaces beat demos.** Scam Shield won with a Gmail extension and an SMS app. Season I gave 45% to real usage and 25% to X engagement, so reach mattered a lot.
4. **App scores were low in absolute terms.** The best app got 0.69 out of 1, third got 0.45. Lots of headroom, or a strict rubric. The page does not say which.
5. **The scoring changed a lot for Season II.** X engagement (25% in every Season I track) is gone from the Season II app judging. Real usage (45%) became mainnet readiness (35%) plus commercial viability (30%), with on-chain volume at 20%. A Season I style build (consumer surface, growth on X) would score worse in Season II unless it also has the config-driven mainnet path, visible receipts and a buyer story.
6. **Overlap to watch.** Season II's Web3 mission example "the rug-proof memecoin sniper" and the Stablecoin compliance examples sit close to Truvian Shield and ProofPact. Building something very similar risks the 5% novelty score; it also means a public reference exists for what judges liked.

## Open questions about Season I

- Were the promised amounts paid, and in what form (USD by bank, stablecoin)?
- What did the Evaluation winners actually build, and for which Intents?
- How were the app scores (0.69, 0.59, 0.45) computed from the 45/25/25/5 weights?
- Did the Miner guardrail (3 Miners, 100 requests per Intent) knock any Intents out?
- Hackathon 2 was announced for mid October 2026 at $10K. Is Season II that round, or a separate one? The site implies the first but does not say it.
