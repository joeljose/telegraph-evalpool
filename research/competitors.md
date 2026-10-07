# Competitors and community

Who built what for Telegraph Season I, who is still pushing code, and who we would face on the Evaluator track in Season II.

Sources: GitHub searches and `gh api repos/<name>` calls run on 2026-10-07 (last-push dates below come from `pushed_at` on that day). Season I placings come from `research/season1.md` (official winners page, `raw/site/winners.md`) and `research/season1-external.md` (official winners article on X, 2026-09-28). Everything a repo says about its own registrations is a claim by that repo.

## Season I results that matter for us

Track 2 (Evaluation WASMs) paid $1,000 over three places. The winners page gives handles only. `research/season1-external.md` ties them to repos:

| Place | Handle | GitHub | What they built |
|---|---|---|---|
| 1 | @zkasuran | zkasuran | The salience scorer. One engine, a build per intent, held all 45 canonical intents on 2026-08-21 and 43 of 45 on 2026-09-25 (`raw/github/zkasuran__telegraph-scorer-lab/README.md:96-170`). |
| 2 | @hyadav42774 | Harshyadav442277 | FactScore typed-fact evaluators, plus the most careful public reverse-engineering of the gate (`raw/github/Harshyadav442277__miner/track2/recon/`). Their best own entry was rejected on rank agreement; their live entries were recalibrated copies of zkasuran modules (`track2/SUBMISSION.md:26-74`). |
| 3 | @BangDropID | PugarHuda | amanat scorer. 23 registrations, 5 later superseded, so promoted at least briefly (`raw/github/PugarHuda__amanat/README.md:649-660`). |

What the placings say: the judges rewarded the author who actually held slots on the node, then the best measurement work, then a module that got promoted. Code that only looked good offline (touchstone, vernier, verdictlock) did not place.

Track 1 winners: TXlens by @sireadell (GitHub Sireadell), Chainsight Oracle by @shadrakbsh, Oathcast Weather by @fexx_off (GitHub fexx301). Track 3 winners: Scam Shield (Iam-Shoaib), Truvian Shield (mrnetwork0001), ProofPact (Femtech-web). Details in `research/season1.md`.

One conflict to note: `raw/github/mrnetwork0001__Truvian/README.md:7` claims "3rd place, Miner track - $600". The official article lists Truvian Shield as 2nd in Track 3 for $600. We trust the article (`research/season1-external.md:76`).

## Evaluator-track people

Sorted by how much of a threat each is in Season II.

| Who | Repos | What they have | Last push (2026-10-07) | Read |
|---|---|---|---|---|
| zkasuran | `telegraph-salience-scorer`, `telegraph-scorer-lab`, about 15 `telegraph-*wire-miner` repos, `telegraph-empanel` | The incumbent on most intents. Automated build, register and reclaim drivers in Python (`scorer-drivers/`). Reclaimed lost slots the same day in Season I. Changed the licence to no-derivatives on 2026-08-30 and withdrew forks of unlicensed rivals (`WITHDRAWN.json`). | salience 2026-10-02, lab 2026-09-24, langwire-miner 2026-10-01 | Still active. Expect them to defend every slot within hours. Their binaries are the champions we must beat on margin and agree with on Spearman. |
| Harshyadav442277 (hyadav42774) | `miner`, `telegraph-factscore`, `telegraph-morse`, `Telegraph`, `livecert` | Typed-fact scorer, Node.js harness, a 1,532-entry registry snapshot from 2026-08-29. Entered all three tracks. | miner 2026-10-01, morse 2026-10-01 | Active. Strong on analysis. Their own scorer keeps failing Spearman. |
| PugarHuda (BangDropID) | `amanat` | Weather and finance scorer with a local rank-agreement check, plus a miner and an ERC-8183 app. | 2026-10-07 | Active today. |
| mrnetwork0001 (encrypt_wizard) | `Truvian` | ONCHAIN_TX_LOOKUP scorer that held champion twice (regs 544 and 617). Wrote a Season II strategy doc on 2026-09-30 (`docs/SEASON-II.md`). | 2026-09-30 | Will be back. Says ONCHAIN_TX_LOOKUP is the most demanded intent (15,843 requests counting all miners, `SEASON-II.md`). |
| Sireadell | `onchain-tx`, `asklens`, `telegraph-sentinel-dist` (FRAUD_DETECTION binaries, 67 MB) | Track 1 winner. Has ONCHAIN_TX_LOOKUP and FRAUD_DETECTION scorers, none promoted per `SCORER_HANDOFF.md`. | onchain-tx 2026-09-27, asklens 2026-09-26 | Active, mostly on the miner and app side. |
| drained69 | `DegenLens` | Wrapped MIT-era salience champions with `score^2` for ONCHAIN_TX_LOOKUP, FRAUD_DETECTION, WALLET_BALANCE_CHECK. Held WALLET and FRAUD per the salience lab. | 2026-09-08 | Quiet since September. |
| RaYYeR220 | `touchstone` | Best gate emulator and attack suite. 0 promotions out of 39. | 2026-08-30 | Quiet. Their tool is more useful to us than their scorer. |
| Bsh54 | `telegraph-scorers` | 29 baseline-derived builds, rank 2 on 20 intents, no champion. | 2026-09-25 | Low threat. |
| IamHarrie-Labs | `telegraph-typed-scorer`, `nimbi-weather-cover` | Baseline fork with numeric path, rejected on GAS_PRICE. Track 3 app. | 2026-09-23 | Low threat on Track 2. |
| ssoni4751 | `telegraph-wasm-scoring` | MiniLM fork; held CHAT_COMPLETION at some point per the salience lab. | 2026-09-01 | Quiet. |
| shreshth006 | `telegraph-factscore`, `Preflight` | Got 1832 TEXT_AUTHENTICITY_CHECK promoted by patching one constant in the champion binary. | 2026-08-31 | Quiet. |
| vishal10menon, sneg55, Ruddxxy, neromtoobad, jadonamite, egbujor-emmanuel, xyzbutworse, fore-site, pawansatoshi, vip-ultr, Datwebguy, GreatSage-dev | see `research/scoring-examples.md` | One-intent scorers or tools. None promoted on their own algorithm as far as their repos say. | all before 2026-09-08 | Inactive since Season I. |

Named in the salience lab but with no repo we could open: `seekdaseek/telegraph-scorer` (held CURRENCY, SPORTS, STOCK, TVL with a 5 KB C scorer; `gh repo view` could not resolve it on 2026-10-07), "ScoreWire" (wallet `0xd4c7...8ef9`, 15 slots), `farnsworth.wasm` (SPORTS_SCORE), patchsignal (CVE_LOOKUP), wallet `0xdad201ef` (wrapped salience binaries). Source: `raw/github/zkasuran__telegraph-scorer-lab/README.md:902-911`, `raw/github/zkasuran__telegraph-scorer-lab/research/rival-lineage.json`.

## Patterns in how Season I evaluators played

1. **Wrap the champion.** Several teams took the live champion binary (MIT-era salience builds or others) and applied a monotone function (`score^2`, smoothstep, a two-band rail). This keeps wins and Spearman identical and raises margin. zkasuran's licence change and the `WITHDRAWN.json` list are a response to this. Evidence: `drained69__DegenLens/miner/scorer/README.md`, `Harshyadav442277__miner/track2/SUBMISSION.md:26-74`, `shreshth006__telegraph-factscore/TARGETING.md:262-276`.
2. **Better algorithm, rejected on agreement.** Fact-based scorers beat champions on fixtures and failed the 0.60 Spearman check (touchstone 1678, 1711, 1712; FactScore 1725 at -0.11; amanat 2754 at 0.35).
3. **Saturation.** By 2026-08-28 six intents had champions at margin exactly 1.000, which no challenger can beat while ties lose (`RaYYeR220__touchstone/docs/the-gate.md:147-157`).
4. **Size kills.** 24 MB MiniLM modules timed out or failed to download (Truvian v8 reg 947, touchstone 1714, Harshyadav 2961, DegenLens notes).

## Miners (Track 1), community repos found

From `gh search repos "telegraph miner"` and `"telegraph protocol"` on 2026-10-07. Only listing ones with a description that names an intent.

| Repo | Intents | Last push |
|---|---|---|
| zkasuran/telegraph-*wire-miner (finwire, sportwire, secwire, netwire, newswire, langwire, scholarwire, chainwire, skywire, aiwire, trustwire, riskwire, taskwire, factwire, catalog) | many, "keyless, licensed sources, live reads" | 2026-09-01 to 2026-10-02 |
| Sireadell (TXlens, Track 1 winner) | ONCHAIN_TX_LOOKUP and more | 2026-09-27 |
| UtkuBuba/pricepulse, balancepulse, gaspulse | CRYPTO_PRICE, WALLET_BALANCE_CHECK, GAS_PRICE | 2026-08-20 to 2026-08-21 |
| vip-ultr/optivis-telegraph-miners | CRYPTO_PRICE, TVL_LOOKUP, GAS_PRICE | 2026-08-31 |
| Harshyadav442277/livecert | SSL, STORM_ALERT, WEATHER_FORECAST | 2026-08-27 |
| Datwebguy/onlookout | WEATHER_FORECAST | 2026-08-31 |
| devIykee/addressguard, Saber1Y/Tele | FRAUD_DETECTION | 2026-09-04, 2026-09-06 |
| Sammy949/anchor | Aave liquidation risk | 2026-08-28 |
| faisalnugroho/hermes-intel | TELEGRAPH_KNOWLEDGE, SENTIMENT_ANALYSIS, AI_TEXT_DETECTION, TEXT_AUTHENTICITY_CHECK | 2026-09-07 |
| naveenscs/telegraph-miner-node, Weerakorn-Leartsirisorn/telegraph-miner-node, 0xConsole/telegraph-miner-agent, yeziR4/tempest-telegraph-miner, binasalama12/telegraph-miner, Bilal0080/bilalai-telegraph-miner, uyscuttyy/telegraph-trust-risk-miner, Hedau0404/Vahini | various | 2026-08-12 to 2026-09-09 |

`mrnetwork0001__Truvian/docs/SEASON-II.md` (measured by its author on 2026-09-30, not by us) says 1,670 miners are registered, only 230 have ever served a request, and every one of 134 intents already has 7 to 29 miners. If true, Track 1 is crowded and the scarce thing is demand.

## Apps (Track 3), community repos found

| Repo | What | Last push |
|---|---|---|
| Iam-Shoaib/scam-shield | Track 3 winner, scam detection in Gmail and SMS | 2026-10-01 |
| mrnetwork0001/Truvian | Truvian Shield, pre-signing safety check buying four intents | 2026-09-30 |
| Femtech-web/proofpact | Track 3 3rd, settlement that pays ranked miners via x402 | 2026-09-07 |
| fexx301/oathcast | Track 1 3rd; "calibration court for short-horizon machine forecasts" | 2026-10-07 |
| Harshyadav442277/telegraph-morse | Verified answers in Telegram, web and agents | 2026-10-01 |
| emperorjslabs/tripwire | Payments that fire when miners agree | 2026-08-29 |
| zkasuran/telegraph-empanel, naveenscs/signal-jury, IamHarrie-Labs/nimbi-weather-cover | Multi-miner juries over one intent. None placed; an organizer called this pattern spam (`research/season1-external.md:112-115`) | 2026-09-01 to 2026-09-23 |
| PugarHuda/amanat | Parametric weather cover via ERC-8183 | 2026-10-07 |
| UtkuBuba/pulseguard, preethamresearch/telegraph-guard, iamshivam017/ProofPay, xElvolution/kintsugi, COSMICnoob80/rxtruth, Carlys17/vulnsentinel, naveenscs/certsentinel-agent, faiqali-max/Veritexagent, SKAHLO1/zengawd, infinityprocode/InfinityTelegraph, IamTalha-Sajid/telegraph-hackathon, Agilgeorge/telegraph-hackathon | Season I apps of various kinds | 2026-07-26 to 2026-09-28 |

## Who is active right now

Pushed on or after 2026-09-28 (after the Season I winners article): zkasuran, Harshyadav442277, PugarHuda, mrnetwork0001, Iam-Shoaib, fexx301, udirobert (`elcaro`, 2026-10-05), IamTalha-Sajid. On the official side, `tg-website-frontend` (2026-10-06), `tg-miner-integration` and `telegraph-guide` (2026-10-02) are moving.

For the Evaluator track that means three people who already know the gate well are still working: zkasuran, Harshyadav442277 and PugarHuda, plus mrnetwork0001 for ONCHAIN_TX_LOOKUP. Everyone else on Track 2 has been quiet since early September.
