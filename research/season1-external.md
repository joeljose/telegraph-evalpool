# Season I as reported outside the hackathon site

Researched 2026-10-07. Main source is Telegraph's own winners article on X, 2026-09-28: https://x.com/Telegraphprotoc/status/2104484144684098021 (full text in `raw/social/x-2026-09-28-season1-winners-article.md`). Everything else is participant posts and READMEs, which are claims by people who wanted to look good, so read them that way.

## Dates

| Phase | Dates | Source |
|---|---|---|
| Registration opens | 2026-07-01 | https://x.com/Telegraphprotoc/status/2072419551371817283 |
| Track 1 (Miners) and Track 2 (Evaluation WASMs) | 2026-08-17 to 2026-08-31 | https://x.com/Telegraphprotoc/status/2083874141589893598, https://x.com/Telegraphprotoc/status/2094385302718521764 |
| Track 3 (Apps) | 2026-08-31 to 2026-09-07 | same 2026-08-31 post: "Track 3 commences today, and you have 7 days" |
| Judging | roughly 2026-09-08 to 2026-09-18 per one participant's plan | `raw/social/gh-harshyadav-morse-plan.md` |
| Winners announced | 2026-09-28 | winners article |

Track 1/2 cutoff time is fuzzy. One README says the site listed 12:00 UTC on 2026-08-31 (https://github.com/arkade-01/telegraph-onchain-miner). The official post at 11:22 UTC that day said "Just 14 hours left", which points to about 01:00 UTC on 2026-09-01. For Season II, read the site's exact time and do not cut it close.

## Money: advertised $15,000, paid $5,000

Every Season I post from 2026-08-02 to 2026-08-31 says $15,000 USDC (for example https://x.com/Telegraphprotoc/status/2094385302718521764: "compete for $15,000 USDC in rewards"). The 2026-08-17 post is the only one that hedges: "$15,000 in prizes across the series". The winners article then paid $5,000 and called Season I "the first half of Telegraph's $15,000 hackathon program", with the other $10,000 moved to Season II.

Lesson: the headline pool can be split across seasons after the fact. For Season II, plan around the per-place amounts once the final rules publish, not the headline.

Prizes were paid in USDC per the posts. Two winners publicly confirmed getting paid: @Sireadell ("1k bagged", https://x.com/Sireadell/status/2104497842517684351) and @encrypt_wizard ("Another hackathon win: $600!", https://x.com/encrypt_wizard/status/2104488160038207537).

## Scale (claimed)

| Number | Who said it | Source |
|---|---|---|
| 1,000+ signed up | Telegraph, 2026-08-09 | https://x.com/Telegraphprotoc/status/2086519453529821502 |
| 1,300+ registered on day one | Telegraph, 2026-08-17 | https://x.com/Telegraphprotoc/status/2089358987179286752 |
| 2,000 registered, 45 apps, 130K requests via x402 | Slatts (Growth at Telegraph), 2026-09-28 | https://x.com/EvSlatts/status/2104540225838150090 |
| "More than 120,000 intelligence requests" | Ahmed Ali (CTO), 2026-10-07 | https://x.com/1xahmedali/status/2107702654864625759 |

The CTO says outright that the request count came from prize incentives and is not proof of organic demand. We found about 300 GitHub repos created after 2026-06-01 that mention Telegraph (measured 2026-10-07 with GitHub repository search). Registered versus submitted is a big gap: 2,000 registered, 45 apps.

## Winners

From the official article. Scores are as printed there.

**Track 1, Miners, $2,000**

| Place | Project | Builder | Prize | Score |
|---|---|---|---|---|
| 1 | TXlens | @sireadell | $1,000 | 97.9 |
| 2 | Chainsight Oracle | @shadrakbsh | $600 | 86.9 |
| 3 | Oathcast Weather | @fexx_off | $400 | 85.4 |

**Track 2, Evaluation WASMs, $1,000**

| Place | Builder | Prize |
|---|---|---|
| 1 | @zkasuran | $500 |
| 2 | @hyadav42774 | $300 |
| 3 | @BangDropID | $200 |

No scores or project names were given for Track 2.

**Track 3, Applications, $2,000**

| Place | Project | Builder | Prize | Score |
|---|---|---|---|---|
| 1 | Scam Shield | @mshoaibfiaz47 | $1,000 | 0.69 / 1 |
| 2 | Truvian Shield | @encrypt_wizard | $600 | 0.59 / 1 |
| 3 | ProofPact | @DefiPreacherr | $400 | 0.45 / 1 |

Repos we could tie to winners:
- TXlens and AskLens (@Sireadell): https://github.com/Sireadell/asklens, scoring modules at https://github.com/Sireadell/telegraph-sentinel-dist
- Track 2 1st (@zkasuran): https://github.com/zkasuran/telegraph-salience-scorer ("live scoring module for all 45 of Telegraph's canonical intents. Salience-weighted lexical scoring plus a from-scratch no_std MiniLM blend, with a wazero harness that runs the node's own promotion gates")
- Track 2 2nd (@hyadav42774): https://github.com/Harshyadav442277/miner (FactScore WASM evaluators plus the LiveCert miner)
- Track 2 3rd (@BangDropID): http://github.com/PugarHuda/amanat/tree/main/amanat/scorer
- Scam Shield: https://github.com/Iam-Shoaib/scam-shield
- Truvian Shield: https://github.com/mrnetwork0001/Truvian
- ProofPact: https://github.com/Femtech-web/proofpact
- Oathcast: https://github.com/fexx301/oathcast

**Source conflict.** The Truvian README says "Season I result: 3rd place, Miner track - $600". The official article lists Truvian Shield as 2nd in Track 3 for $600, and the builder's own X post says "Took 2nd place in Track 3". We trust the article and the X post. The README is wrong.

## What the winners did, and what the article praised

The article's own words are the closest thing to judge feedback we found. No separate judge comments, judge names or demo-day videos were published.

Track 1:
- TXlens: one transaction reference in, structured status out (confirmed, reverted, pending, not found, sender, recipient, value, block, decoded method). The builder says it grew to 72 intents and served 3,394 requests, "the most of any miner on the network" (https://x.com/Sireadell/status/2104112554939482583), and came 1st on 19 intents in the 2026-09-26 scoring round. That round was after submissions closed, so the miner kept being scored and improved after the deadline.
- Chainsight Oracle: breadth. Prices, market cap, TVL, FX, gas, balances, tx lookups. The article praises it for showing a miner is "not simply an AI model, but any useful machine-callable intelligence service".
- Oathcast Weather: one intent, WEATHER_FORECAST, done well.

Track 3, the article's reasons:
- Scam Shield: "extended beyond a standalone demo into multiple real user surfaces": a Gmail browser extension and a mobile SMS scanner, with Telegraph underneath.
- Truvian Shield: before an agent signs, buys four different pieces of intelligence (gas, counterparty tx status, dollar value at risk, protocol liquidity) and returns SAFE / CAUTION / BLOCK with evidence.
- ProofPact: Telegraph "inside a larger autonomous workflow rather than existing as an isolated query layer".

The pattern: the app winners put Telegraph inside something a person or agent already does (reading email, signing a transaction, releasing payment). None of the top three was a dashboard about Telegraph.

## Judging criteria as participants recorded them

The official site has the authoritative version. These are what participants copied into their repos during Season I. They agree with each other on the shape.

- Miner track: 75% "normalized Canonical Score" against the best miner in each intent (https://github.com/drained69/DegenLens). Normalized means your average divided by the best average in that intent (https://github.com/arkade-01/telegraph-onchain-miner).
- An intent only counted for prizes with **at least 3 active miners and at least 100 requests from Track 3 apps** (DegenLens README). That README turned this into a strategy: pick intents with exactly 3 miners, so you qualify with only two rivals.
- X posts tagging @Telegraphprotoc were 25% of the score, "judged on consistency, so start early" (arkade-01 README).
- Track 3 weights as one participant recorded them: real usage and adoption 45%, usefulness/creativity/depth of integration 25%, engagement and updates on X 25%, technical execution 5% (https://github.com/Harshyadav442277/telegraph-morse/blob/main/PLAN.md). Must use Telegraph miners for real.
- Track 3 checklist from another participant: users acquired and activity, usage and adoption, creativity and usefulness, must use Telegraph miners, engagement on X (https://github.com/naveenscs/certsentinel-agent/blob/main/docs/HACKATHON.md).

If the Season II weights look anything like this, half the app score is adoption and X activity. Code quality was 5%.

## Things organizers said outside the rules page

- 2026-08-17: a miner that does not answer is "scored zero and the miner loses eligibility for the rest of that epoch's routing entirely, punished harder than answering wrong" (https://x.com/Telegraphprotoc/status/2089212150548185354). Uptime matters more than a clever answer.
- 2026-08-18: "Building an agent that only ever consumes your own miner defeats the point ... Judges will notice" (https://x.com/Telegraphprotoc/status/2089706379313586685).
- 2026-08-18: the three tracks are judged independently (https://x.com/Telegraphprotoc/status/2089640022077272192).
- 2026-08-17: the hackathon runs on Base Sepolia USDC, not a separate test token, and every request is tracked on-chain (https://x.com/Telegraphprotoc/status/2089346000947458244).
- 2026-09-04, in Discord, as logged by a participant: an app that checks or re-ranks miners is "building a router for our direct miners, which is already handled by Telegraph"; paying N miners per request to find the best one "does not work economically for an end user, and is spamming". What the organizer liked: extending Telegraph into a place users already are (Telegram, in that case). Focus on adoption, not tooling that duplicates the protocol (`raw/social/gh-harshyadav-morse-plan.md`).
- 2026-09-24: "Miners are also judged on demand: which miners applications actually build with" (https://x.com/Telegraphprotoc/status/2103052358725046292).

Note the line between allowed and discouraged. Truvian Shield bought four *different* intents and placed. Asking several miners the *same* question to second-guess the ranking was called spam. Several Season I apps were exactly that kind of "jury" over one intent (Signal Jury https://github.com/naveenscs/signal-jury, telegraph-empanel https://github.com/zkasuran/telegraph-empanel, Nimbi https://github.com/IamHarrie-Labs/nimbi-weather-cover); none of them placed in Track 3.

## Track 2 (Evaluators): what people learned

This is the track with the most concrete lessons in public.

- The gate: a new scoring module gets compared against the current champion on a fixed set of cases. Several people report "15/15 ordering" plus a "margin" number (@DefiPreacherr, https://x.com/DefiPreacherr/status/2094405097543332254; @attrito_, https://x.com/attrito_/status/2091486588970635345). @BangDropID's first WEATHER_FORECAST attempt "tied 15-15 on wins, but a 0.82 margin vs the champion's 0.99" and was rejected (https://x.com/BangDropID/status/2104502416481857805). So ordering alone is not enough; margin counts.
- Rejections come back with exact numbers. @IamHarrie needed "twelve registrations and eleven rejections" (https://x.com/IamHarrie/status/2094559832632180796). Truvian's scorer was "promoted to champion on its third gauntlet attempt (ordering 15/15, margin 0.565, real-traffic agreement 0.645)" (Truvian README). Expect to iterate many times; each registration cost $0.01 per one repo (https://github.com/prx0r/tg).
- The early champions were weak in a specific way. @IamHarrie: "the top scorers were mostly just measuring how many words overlapped between an answer and the question". Word overlap breaks on numbers: close numeric answers share few tokens, so wrong answers could beat right ones.
- What won: scorers that parse facts instead of comparing text. The 3rd place scorer "doesn't read answers as text. It pulls out the numbers and grades them as real measurements" (unit-aware, 0.3 degrees off is right, 30 is wrong), in 1,411 lines of no_std Rust, about 16 KB of WASM. Truvian's scorer extracts typed facts (hashes, addresses, uint256 values, status words) and handles negation: "did NOT succeed in block N" with all the right numbers scores 0.03. The 1st place scorer blends salience-weighted lexical scoring with a small MiniLM model, built to run under WASM.
- Champion slots are unstable. @BangDropID held GAME_RESULT "for about 40 minutes". Truvian held ONCHAIN_TX_LOOKUP twice "before being dethroned in an open arms race". @DefiPreacherr says OutcomeJudge was champion three times. Track 2 placings presumably reflect more than who held a slot at the deadline, but we did not find the rule.
- WASM limits bite. @DefiPreacherr wrote about "profiling timeouts" to fit "strict WASM runtime limits" (https://x.com/DefiPreacherr/status/2094405097543332254, 2026-08-31).

## Track 1 (Miners): what people learned

- Rank is relative to the best miner in the intent. On 2026-08-29 one participant measured a best average score of 0.031 in six crowded intents, meaning "the bar for leading any of these is currently very low" (arkade-01 README). Read the live numbers before choosing intents.
- Don't claim intents you serve badly. "Answering them badly would drag the Canonical Score down across the board" (DegenLens README).
- Real errors that a jury exposed: on a Base gas query, four miners said 0.006 gwei and one answered for Ethereum, "off by 909%" (https://x.com/zkasuran/status/2096019474977837475). Answer the chain and units actually asked.
- The miner winner kept shipping after the deadline: "i read the round data, fix the weak spot, ship" (https://x.com/Sireadell/status/2103960716537737679).
- The best-ranked miner gets roughly 70% of an intent's traffic, per one participant (DegenLens README). Claimed, not verified.

## What participants said about the experience

- "One of the toughest hackathon out there because you have to keep improving your miner, the scorer and think of distribution too" (@Sireadell, the Track 1 winner, https://x.com/Sireadell/status/2096850144138301890).
- "The team was extremely responsive and helpful" (@fexx_off, https://x.com/fexx_off/status/2104523156161499193).
- Several winners entered more than one track with one codebase (Truvian, ProofPact/SarzOps/OutcomeJudge, Harshyadav's LiveCert/FactScore/Morse). Each track is judged on its own, so spreading out did not cost them, and the miner and the app feed each other's request counts.

## Demo videos and recaps

No official recap video or demo day was found. One participant demo: PayProof, https://youtu.be/BIG3U-2mmNg (linked from https://x.com/IamAlikeX/status/2097005101730730099). The winners article is the only official recap.
