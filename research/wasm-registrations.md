# WASM scoring module registrations

Source for everything below: `GET https://explorer.telegraphprotocol.com/api/wasm?limit=5000`, run on 2026-10-07, saved as `raw/api/explorer_wasm_all_2026-10-07.json`. It returned 3,205 registrations, ids 5 to 3209 with no gaps. Spot checks against `GET https://devnode.telegraphprotocol.com/engine/validator/v1/wasm/{id}` for ids 5 to 400, walked one by one the same day, agreed on status, intent and rejection text for all 396. Ids 1 to 4 return 404 on devnode.

The full list with every field and the untrimmed rejection text is `raw/api/wasm_registrations_2026-10-07.tsv` (one row per registration). The appendix at the bottom of this file has every registration in short form.

## Totals (2026-10-07)

| Status | Count |
|---|---|
| rejected | 2,817 |
| superseded (was champion, later beaten) | 262 |
| deregistered | 81 |
| active (current champion) | 45 |
| **total** | **3,205** |

- 54 author addresses. `0x8b224783...5287` made 1,427 registrations and holds 43 of the 45 champions. `0xdad201ef...a39e` holds CURRENCY_EXCHANGE and TEXT_AUTHENTICITY_CHECK. `0x5d27fee6...` made 630 and holds nothing.
- 48 intents have ever had a registration. 45 have a champion. FX_NOW, FRAUD_RISK and KEYWORD_EXTRACTION each had one attempt, all rejected on 2026-10-01. The other 86 intents have never had a registration.
- Activity peaked on 2026-08-31 (828 registrations that day). From 2026-09-03 to 2026-10-07 there were 20.
- 44 of 45 champions are hosted on `raw.githubusercontent.com`, one on Pinata.

## How the gate works, as the registry shows it

The docs (`raw/docs/scoring/build-a-scoring-module.md`, fetched 2026-10-07) describe two stages. The registry data fills in what the docs leave vague.

Stage 1 (structural): loads, exports `alloc`, `dealloc`, `rank_answer`; blank answer scores exactly 0; ground truth scored against itself beats an unrelated answer; no trap on a ~54 KB string or on emoji and CJK text.

Stage 2, in this order judging by which reasons appear with which `eval` fields:

1. Fixture gate. A fixed set of (question, ground truth, good answer, bad answer) cases per intent. Up to 2026-08-21 it was one generic set of 32 cases for every intent; from 2026-08-22 most intents use about 15. Your module and the champion both score every case.
   - Self-match: `rank_answer(q, gt, gt)` must be at least 0.75 on every case.
   - Spread: score stddev above 0.05.
   - Absolute margin floor: mean (good minus bad) at least 0.15.
   - Ordering: good above bad on at least as many cases as the champion.
   - Separation: mean margin **strictly greater** than the champion's. A tie loses ("you must beat its separation, not just tie it").
   - The whole fixture gate has a time budget. Rejections show 10m7s to 23m24s elapsed, so the budget is about 10 minutes including module load.
2. Real-traffic agreement. When the intent has scored history, up to the latest N real (question, ground truth, miner answer) rows are replayed. Your ranking must have Spearman at least 0.60 against the incumbent's stored scores. On an intent with no champion, the incumbent is the default MiniLM scorer, so you must agree with it. Any replayed miner answer over 131,072 bytes makes the host error out and the registration is rejected.

Note that a champion's `eval_score` is its margin on the fixtures at the time it was promoted. The champion is re-scored on today's fixtures each time someone challenges it, so the bar a challenger sees (`champion_margin` in their own `eval`) can differ.

## Rejection reasons

Reason codes are ours, assigned by matching the rejection text. Counts are over the 2,817 rejected registrations.

| Code | Count | What the node said (example) |
|---|---|---|
| `lost_separation` | 1,262 | "lost to the current champion on separation: your scorer did not separate good from bad answers more clearly than the champion (your average margin 0.6913 vs champion 0.7012). To replace it, you must beat its separation, not just tie it." (id 1511, ACADEMIC_SEARCH) |
| `lost_ordering` | 735 | "lost to the current champion on ordering: your scorer ranked the good answer above the bad one on fewer fixture cases than the champion (you: 14 of 15, champion: 15 of 15)." (id 1517) |
| `rate_limit` | 248 | "WASM is temporarily rejected due to Rate limit reached". All on 2026-08-30 and 2026-08-31; 222 from `0x5d27fee6` hosting on an `r2.dev` bucket, 26 from `0x8b2247` on GitHub raw. No `eval` recorded. Looks like the node throttled authors who registered in bursts. |
| `real_traffic_disagree` | 206 | "disagreed with the champion on real traffic: on real miner answers for AGENT_TASK your scorer's ranking did not match the current champion's (agreement 0.3068, need at least 0.60)." (id 407). Older wording: "rank agreement below threshold (0.60), got: map[...]" |
| `time_budget` | 134 | "evaluation exceeded its time budget: the fixture gate did not complete in time (10m7s elapsed, including module load). If your module embeds or ranks slowly, reduce per-call work." (id 1490) |
| `weak_margin` | 114 | "weak discrimination: ... (average margin 0.1332, need at least 0.15)." (id 2239) |
| `hash_mismatch` | 39 | "wasm hash mismatch: expected=... got=...". 13 of these were hosted on a Vercel app, which can re-encode or change the file. |
| `answer_over_128KiB` | 23 | "candidate errored scoring row 3 (intent=ACADEMIC_SEARCH miner=openalex): wasm/runtime: miner_answer too large (550184 > 131072 bytes)". Hit on ACADEMIC_SEARCH, RESEARCH_QUERY, TVL_LOOKUP (optivis-tvl answers of 10.3 MB), URL_SCAN, FRAUD_RISK, KEYWORD_EXTRACTION. |
| `self_match_low` | 17 | "self-match too low: ... Scoring a ground-truth answer against itself gave 0.0021 on at least one fixture case, below the required floor 0.75." (id 1566) |
| `self_vs_unrelated` | 11 | "structural validation failed: self-match (0.0000) did not beat unrelated cross-match (0.0000)" |
| `load_failed` | 11 | "module load failed: ... malformed custom section", "module[env] not instantiated" (a WASI or env import), "invalid magic number" (the URL served HTML, not WASM) |
| `trap_unicode` | 6 | "rank_answer(unicode input) errored: ... wasm error: unreachable" |
| `scores_collapsed` | 4 | "scores collapsed: your scorer returned almost the same score for every answer (spread 0.0000, need > 0.0500)" |
| `runtime_error` | 3 | "candidate errored scoring fixture case capital-france: wasm/runtime: memWrite at ptr=... failed" |
| `eval_gave_up` | 3 | "gave up after 3 failed evaluation attempts: structural validation timed out" |
| `other` | 1 | |

## Per intent

Champion columns: registration id, author, margin at promotion (`eval_score`), fixture wins over cases, Spearman against the previous incumbent on real traffic (blank if the check did not run), real rows replayed, and the date it became champion. "Top rejection" is the most common reason code on that intent.

| Intent | Regs | Rejected | Superseded | Deregistered | Champion id | Author | Margin | Wins/cases | Spearman | Hist. rows | Since | Top rejection |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| ACADEMIC_SEARCH | 90 | 86 | 3 | 0 | 688 | 0x8b224783 | 0.680 | 9/13 | - | 1 | 2026-08-24 | lost_ordering |
| AGENT_TASK | 36 | 32 | 3 | 0 | 295 | 0x8b224783 | 0.888 | 32/32 | - | 0 | 2026-08-24 | lost_separation |
| AI_TEXT_DETECTION | 50 | 44 | 5 | 0 | 1286 | 0x8b224783 | 1.000 | 15/15 | 0.73 | 48 | 2026-08-27 | lost_separation |
| CHAT_COMPLETION | 105 | 64 | 8 | 32 | 2810 | 0x8b224783 | 0.867 | 15/15 | 0.68 | 155 | 2026-09-01 | lost_separation |
| CONTENT_EXTRACTION | 160 | 155 | 4 | 0 | 935 | 0x8b224783 | 1.000 | 15/15 | - | 0 | 2026-08-25 | lost_separation |
| CONTENT_MODERATION | 13 | 5 | 7 | 0 | 2055 | 0x8b224783 | 0.800 | 15/15 | - | 49 | 2026-08-30 | lost_separation |
| CONTENT_VERIFICATION | 6 | 1 | 4 | 0 | 2062 | 0x8b224783 | 1.000 | 15/15 | - | 0 | 2026-08-30 | lost_separation |
| CRYPTO_PRICE | 162 | 145 | 13 | 3 | 3170 | 0x8b224783 | 0.800 | 15/15 | 0.77 | 141 | 2026-09-02 | lost_ordering |
| CURRENCY_EXCHANGE | 134 | 128 | 5 | 0 | 2945 | 0xdad201ef | 0.933 | 15/15 | 0.61 | 58 | 2026-08-31 | lost_separation |
| CVE_LOOKUP | 202 | 182 | 18 | 1 | 3030 | 0x8b224783 | 1.000 | 15/15 | 0.76 | 48 | 2026-09-01 | lost_separation |
| DEEPFAKE_DETECTION | 6 | 3 | 2 | 0 | 645 | 0x8b224783 | 1.000 | 6/6 | - | 0 | 2026-08-24 | lost_separation |
| FACT_CHECK | 130 | 116 | 9 | 4 | 1582 | 0x8b224783 | 0.933 | 15/15 | - | 4 | 2026-08-28 | lost_separation |
| FINANCIAL_DATA | 47 | 39 | 7 | 0 | 3029 | 0x8b224783 | 0.867 | 14/15 | 0.99 | 108 | 2026-09-01 | lost_separation |
| FRAUD_DETECTION | 291 | 254 | 10 | 26 | 2793 | 0x8b224783 | 1.000 | 15/15 | 0.93 | 81 | 2026-08-31 | lost_separation |
| FRAUD_RISK | 1 | 1 | 0 | 0 | none | - | - | - | - | - | - | answer_over_128KiB |
| FX_NOW | 1 | 1 | 0 | 0 | none | - | - | - | - | - | - | real_traffic_disagree |
| GAME_RESULT | 36 | 32 | 3 | 0 | 1265 | 0x8b224783 | 0.715 | 15/15 | 0.69 | 27 | 2026-08-27 | rate_limit |
| GAS_PRICE | 142 | 132 | 9 | 0 | 3119 | 0x8b224783 | 0.933 | 15/15 | 0.68 | 127 | 2026-09-01 | lost_separation |
| IMAGE_VERIFICATION | 15 | 7 | 7 | 0 | 2101 | 0x8b224783 | 1.000 | 6/6 | - | 97 | 2026-08-30 | lost_separation |
| IP_GEOLOCATION | 41 | 38 | 2 | 0 | 630 | 0x8b224783 | 0.857 | 15/15 | - | 7 | 2026-08-24 | hash_mismatch |
| KEYWORD_EXTRACTION | 1 | 1 | 0 | 0 | none | - | - | - | - | - | - | answer_over_128KiB |
| LANGUAGE_GENERATION | 142 | 134 | 7 | 0 | 3194 | 0x8b224783 | 0.666 | 13/15 | 1.00 | 172 | 2026-09-10 | lost_separation |
| LANGUAGE_TRANSLATION | 93 | 80 | 12 | 0 | 2296 | 0x8b224783 | 0.933 | 15/15 | 0.94 | 81 | 2026-08-31 | lost_separation |
| MEDIA_AUTHENTICITY_CHECK | 29 | 23 | 5 | 0 | 3164 | 0x8b224783 | 1.000 | 6/6 | - | 32 | 2026-09-02 | rate_limit |
| NEWS_HEADLINES | 7 | 4 | 2 | 0 | 635 | 0x8b224783 | 0.994 | 15/15 | - | 8 | 2026-08-24 | time_budget |
| NEWS_SEARCH | 24 | 17 | 5 | 1 | 3165 | 0x8b224783 | 0.713 | 14/14 | 0.70 | 85 | 2026-09-02 | lost_separation |
| ONCHAIN_TX_LOOKUP | 106 | 97 | 4 | 4 | 642 | 0x8b224783 | 0.792 | 15/15 | 0.66 | 22 | 2026-08-24 | time_budget |
| RESEARCH_QUERY | 13 | 7 | 5 | 0 | 452 | 0x8b224783 | 0.990 | 32/32 | - | 4 | 2026-08-22 | lost_separation |
| RESEARCH_SYNTHESIS | 9 | 6 | 2 | 0 | 627 | 0x8b224783 | 0.992 | 32/32 | - | 0 | 2026-08-24 | time_budget |
| SENTIMENT_ANALYSIS | 8 | 3 | 4 | 0 | 646 | 0x8b224783 | 1.000 | 15/15 | - | 0 | 2026-08-24 | lost_separation |
| SPORTS_SCORE | 53 | 43 | 9 | 0 | 3045 | 0x8b224783 | 0.867 | 15/15 | 0.68 | 56 | 2026-09-01 | lost_separation |
| SSL_VERIFICATION | 14 | 11 | 2 | 0 | 631 | 0x8b224783 | 0.899 | 11/11 | - | 1 | 2026-08-24 | lost_ordering |
| STOCK_PRICE | 125 | 120 | 4 | 0 | 3166 | 0x8b224783 | 0.733 | 15/15 | 0.72 | 118 | 2026-09-02 | lost_ordering |
| STORM_ALERT | 15 | 9 | 5 | 0 | 453 | 0x8b224783 | 0.990 | 32/32 | - | 10 | 2026-08-22 | lost_separation |
| TASK_COMPLETION | 68 | 53 | 14 | 0 | 3046 | 0x8b224783 | 1.000 | 15/15 | 0.92 | 147 | 2026-09-01 | lost_separation |
| TELEGRAPH_KNOWLEDGE | 14 | 6 | 7 | 0 | 2104 | 0x8b224783 | 1.000 | 14/14 | - | 189 | 2026-08-30 | lost_separation |
| TEXT_AUTHENTICITY_CHECK | 246 | 240 | 5 | 0 | 1882 | 0xdad201ef | 0.667 | 14/15 | - | 0 | 2026-08-30 | lost_ordering |
| TEXT_CLASSIFICATION | 8 | 5 | 2 | 0 | 687 | 0x8b224783 | 1.000 | 15/15 | - | 7 | 2026-08-24 | lost_separation |
| TEXT_GENERATION | 23 | 15 | 7 | 0 | 2287 | 0x8b224783 | 1.000 | 15/15 | 0.82 | 131 | 2026-08-31 | lost_separation |
| TOKEN_HOLDER_COUNT | 11 | 6 | 4 | 0 | 2057 | 0x8b224783 | 0.857 | 14/14 | 0.66 | 28 | 2026-08-30 | lost_separation |
| TVL_LOOKUP | 113 | 112 | 0 | 0 | 49 | 0x8b224783 | 0.796 | 32/32 | - | 0 | 2026-08-17 | lost_ordering |
| TWITTER_SEARCH | 8 | 2 | 5 | 0 | 2061 | 0x8b224783 | 1.000 | 32/32 | - | 0 | 2026-08-30 | lost_separation |
| URL_SCAN | 35 | 32 | 2 | 0 | 220 | 0x8b224783 | 0.948 | 32/32 | - | 0 | 2026-08-21 | lost_ordering |
| VIDEO_VERIFICATION | 11 | 6 | 4 | 0 | 3085 | 0x8b224783 | 1.000 | 6/6 | - | 0 | 2026-09-01 | lost_separation |
| WALLET_BALANCE_CHECK | 90 | 82 | 7 | 0 | 3022 | 0x8b224783 | 0.692 | 12/13 | 0.75 | 71 | 2026-09-01 | lost_ordering |
| WEATHER_CHECK | 59 | 51 | 4 | 3 | 510 | 0x8b224783 | 0.983 | 12/12 | 0.61 | 47 | 2026-08-23 | lost_separation |
| WEATHER_FORECAST | 127 | 110 | 9 | 7 | 3173 | 0x8b224783 | 0.857 | 14/14 | 0.80 | 164 | 2026-09-02 | lost_ordering |
| WEB_SEARCH | 85 | 77 | 7 | 0 | 2789 | 0x8b224783 | 0.800 | 15/15 | 0.95 | 128 | 2026-08-31 | lost_separation |

## Why modules fail, and what that means for us

**Most failures are losing a fair fight, not bugs.** 1,997 of 2,817 rejections (71%) are `lost_separation` or `lost_ordering`. These modules worked. They were just not better than the champion on the fixtures.

**Ties lose, and the champion's lead is often a rounding error.** Of the 307 registrations that ever became champion, 81 beat the previous champion's margin by less than 0.001, many by about 0.000001. The same author keeps nudging its own champion up by an epsilon. 153 of the `lost_separation` rejections were within 0.001 of the champion. A module that reaches the same fixture ceiling as the champion cannot win; it has to separate at least one case more cleanly.

**Some intents are closed.** Where the champion's margin is exactly 1 with every case won (AI_TEXT_DETECTION, CONTENT_EXTRACTION, CONTENT_VERIFICATION, CVE_LOOKUP, DEEPFAKE_DETECTION, FRAUD_DETECTION, IMAGE_VERIFICATION, SENTIMENT_ANALYSIS, TELEGRAPH_KNOWLEDGE, TEXT_CLASSIFICATION, TWITTER_SEARCH, VIDEO_VERIFICATION), nothing can beat it on the current fixtures, because separation must be strictly greater and 1 is the maximum. 131 `lost_separation` rejections were against a champion at 1.0. The one way in is if the fixture set changes.

**Real-traffic agreement is the hidden wall.** 206 rejections passed the fixtures, often by a lot, and then failed Spearman 0.60 against the incumbent on replayed real answers. Median agreement among them was 0.385; some were negative. FX_NOW (id 3208, 2026-10-01) is the clearest case: fixture margin 0.730 against the default scorer's 0.316, won 6 of 6, then rejected at agreement 0.172 over 148 real rows. On an intent with no champion, the incumbent is the default MiniLM scorer from `telegraphprotocol/telegraph-wasm-baseline`. So a strict numeric checker that ranks real answers very differently from MiniLM will be rejected even if it is "more correct". A module has to stay roughly in step with the incumbent's ordering on real traffic while beating it on the fixtures. The practical way: start from the baseline's own signals (its code and weights are public) and add intent-specific correctness on top, so the ranking moves but does not flip.

**The 128 KiB cap kills whole intents for a while.** Any replayed real answer over 131,072 bytes ends the evaluation. It is host-side and has nothing to do with the module. ACADEMIC_SEARCH, RESEARCH_QUERY, TVL_LOOKUP, URL_SCAN, FRAUD_RISK and KEYWORD_EXTRACTION have all been hit, the last two on 2026-10-01. Before targeting an intent, check whether any of its miners return very large answers (`/daemon/api/questions` rows, or the `/api/miners` output schemas).

**Speed matters.** 134 rejections were over the roughly 10-minute fixture budget. Several were embedding models that would have won (id 1490 had margin 0.834 against 0.657). Thirty of them came from the author who holds most champions, so even experienced authors hit it. Keep per-call work small; the baseline already runs a full MiniLM per call, so anything heavier is a risk.

**Hosting.** 39 hash mismatches. Hash the exact bytes the URL serves (download it back and run `cast keccak`), and use an immutable URL. A GitHub raw URL pinned to a commit hash, as the champions use, works.

**Burst registration gets throttled.** 248 rate-limit rejections on 2026-08-30 and 2026-08-31, with no evaluation at all. One registration at a time, waiting for the verdict, is cheaper.

**The basics still trip people.** 52 rejections were plain mistakes: self-match below 0.75, self-match not beating an unrelated answer, constant scores, traps on Unicode, WASI imports, an HTML page instead of a `.wasm`. The docs' go-tester and `wasm-tools print | grep -c '(import'` catch all of these before spending gas.

## Appendix: every registration

Columns: id, intent, author (first 10 chars), registered date, status, fixture margin candidate vs champion, wins candidate/champion/cases, reason code. Full text in `raw/api/wasm_registrations_2026-10-07.tsv`.

| Id | Intent | Author | Registered | Status | Margin (cand vs champ) | Wins c/ch/cases | Reason |
|---|---|---|---|---|---|---|---|
| 5 | CHAT_COMPLETION | 0xffe89e1f | 2026-08-15 | rejected | - | - | real_traffic_disagree |
| 6 | CHAT_COMPLETION | 0xa5fdb69f | 2026-08-15 | deregistered | - | - | real_traffic_disagree |
| 7 | WEATHER_FORECAST | 0x6d4192bc | 2026-08-24 | rejected | 0.406 vs 0.728 | 15/15/15 | lost_separation |
| 8 | SPORTS_SCORE | 0xd4c73e99 | 2026-08-16 | rejected | - | - | self_vs_unrelated |
| 9 | ONCHAIN_TX_LOOKUP | 0x89fa0983 | 2026-08-24 | rejected | 0.000 vs 0.693 | 0/10/10 | weak_margin |
| 10 | WEATHER_FORECAST | 0x89fa0983 | 2026-08-24 | rejected | 0.133 vs 0.793 | 2/15/15 | weak_margin |
| 11 | WEATHER_CHECK | 0x89fa0983 | 2026-08-16 | rejected | - | - | scores_collapsed |
| 12 | WEATHER_CHECK | 0x89fa0983 | 2026-08-24 | rejected | 0.038 vs 0.983 | 4/14/14 | weak_margin |
| 13 | SPORTS_SCORE | 0xd4c73e99 | 2026-08-16 | rejected | - | - | real_traffic_disagree |
| 14 | CHAT_COMPLETION | 0x38850b8f | 2026-08-24 | rejected | 0.332 vs 0.404 | 13/15/15 | lost_ordering |
| 15 | CHAT_COMPLETION | 0xb82e4de0 | 2026-08-16 | rejected | 0.052 vs 0.374 | 19/32/32 | self_match_low |
| 16 | CHAT_COMPLETION | 0xb82e4de0 | 2026-08-16 | deregistered | 0.374 vs 0.374 | 32/32/32 | - |
| 17 | CHAT_COMPLETION | 0x38850b8f | 2026-08-16 | rejected | 0.074 vs 0.374 | 20/32/32 | weak_margin |
| 18 | CHAT_COMPLETION | 0x6597ea0a | 2026-08-16 | rejected | 0.074 vs 0.374 | 20/32/32 | weak_margin |
| 19 | WEATHER_FORECAST | 0x7dc9c9d5 | 2026-08-16 | rejected | 0.312 vs 0.374 | 31/32/32 | lost_ordering |
| 20 | FINANCIAL_DATA | 0x58a17a30 | 2026-08-17 | superseded | 0.504 vs 0.374 | 32/32/32 | - |
| 21 | SPORTS_SCORE | 0xdd969841 | 2026-08-17 | rejected | 0.074 vs 0.374 | 20/32/32 | weak_margin |
| 22 | SPORTS_SCORE | 0xdd969841 | 2026-08-17 | rejected | 0.341 vs 0.374 | 24/32/32 | lost_ordering |
| 23 | SPORTS_SCORE | 0xdd969841 | 2026-08-17 | rejected | 0.341 vs 0.374 | 24/32/32 | lost_ordering |
| 24 | CHAT_COMPLETION | 0x8b224783 | 2026-08-17 | rejected | 0.711 vs 0.374 | 31/32/32 | lost_ordering |
| 25 | CHAT_COMPLETION | 0x8b224783 | 2026-08-17 | rejected | 0.818 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 26 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-17 | superseded | 0.793 vs 0.374 | 32/32/32 | - |
| 27 | FACT_CHECK | 0x8b224783 | 2026-08-17 | superseded | 0.789 vs 0.374 | 32/32/32 | - |
| 28 | URL_SCAN | 0x8b224783 | 2026-08-17 | superseded | 0.789 vs 0.374 | 32/32/32 | - |
| 29 | DEEPFAKE_DETECTION | 0x8b224783 | 2026-08-17 | superseded | 0.789 vs 0.374 | 32/32/32 | - |
| 30 | SSL_VERIFICATION | 0x8b224783 | 2026-08-17 | superseded | 0.789 vs 0.374 | 32/32/32 | - |
| 31 | SENTIMENT_ANALYSIS | 0x8b224783 | 2026-08-17 | superseded | 0.789 vs 0.374 | 32/32/32 | - |
| 32 | CVE_LOOKUP | 0x8b224783 | 2026-08-17 | superseded | 0.808 vs 0.374 | 32/32/32 | - |
| 33 | ACADEMIC_SEARCH | 0x8b224783 | 2026-08-17 | superseded | 0.808 vs 0.374 | 32/32/32 | - |
| 34 | SPORTS_SCORE | 0xdd969841 | 2026-08-17 | rejected | 0.363 vs 0.374 | 31/32/32 | lost_ordering |
| 35 | AI_TEXT_DETECTION | 0x2ff06249 | 2026-08-17 | rejected | - | - | load_failed |
| 36 | SPORTS_SCORE | 0xd4c73e99 | 2026-08-17 | rejected | 0.313 vs 0.374 | 31/32/32 | lost_ordering |
| 37 | SPORTS_SCORE | 0xdd969841 | 2026-08-17 | rejected | 0.313 vs 0.374 | 31/32/32 | lost_ordering |
| 38 | CHAT_COMPLETION | 0x8b224783 | 2026-08-17 | rejected | 0.770 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 39 | CHAT_COMPLETION | 0x8b224783 | 2026-08-17 | rejected | 0.798 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 40 | SPORTS_SCORE | 0xdd969841 | 2026-08-17 | rejected | 0.228 vs 0.374 | 26/32/32 | lost_ordering |
| 41 | WEATHER_FORECAST | 0x7dc9c9d5 | 2026-08-17 | rejected | 0.379 vs 0.374 | 31/32/32 | lost_ordering |
| 42 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-17 | rejected | 0.491 vs 0.374 | 29/32/32 | lost_ordering |
| 43 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-17 | rejected | 0.228 vs 0.374 | 26/32/32 | lost_ordering |
| 44 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-17 | rejected | 0.532 vs 0.374 | 30/32/32 | lost_ordering |
| 45 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-17 | rejected | 0.559 vs 0.374 | 30/32/32 | lost_ordering |
| 46 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-17 | rejected | 0.626 vs 0.374 | 31/32/32 | lost_ordering |
| 47 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-17 | superseded | 0.796 vs 0.374 | 32/32/32 | - |
| 48 | STOCK_PRICE | 0x8b224783 | 2026-08-17 | superseded | 0.796 vs 0.374 | 32/32/32 | - |
| 49 | TVL_LOOKUP | 0x8b224783 | 2026-08-17 | active (champion) | 0.796 vs 0.374 | 32/32/32 | - |
| 50 | IMAGE_VERIFICATION | 0x8b224783 | 2026-08-17 | superseded | 0.777 vs 0.374 | 32/32/32 | - |
| 51 | VIDEO_VERIFICATION | 0x8b224783 | 2026-08-17 | superseded | 0.777 vs 0.374 | 32/32/32 | - |
| 52 | MEDIA_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-17 | superseded | 0.777 vs 0.374 | 32/32/32 | - |
| 53 | CONTENT_VERIFICATION | 0x8b224783 | 2026-08-17 | superseded | 0.777 vs 0.374 | 32/32/32 | - |
| 54 | IP_GEOLOCATION | 0x8b224783 | 2026-08-17 | superseded | 0.797 vs 0.374 | 32/32/32 | - |
| 55 | NEWS_HEADLINES | 0x8b224783 | 2026-08-17 | superseded | 0.797 vs 0.374 | 32/32/32 | - |
| 56 | CRYPTO_PRICE | 0x8b224783 | 2026-08-17 | superseded | 0.796 vs 0.374 | 32/32/32 | - |
| 57 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-18 | rejected | 0.777 vs 0.793 | 32/32/32 | lost_separation |
| 58 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-18 | rejected | 0.000 vs 0.000 | 0/0/0 | load_failed |
| 59 | CONTENT_MODERATION | 0x8b224783 | 2026-08-18 | superseded | 0.789 vs 0.374 | 32/32/32 | - |
| 60 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-18 | superseded | 0.809 vs 0.374 | 32/32/32 | - |
| 61 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-18 | superseded | 0.789 vs 0.374 | 32/32/32 | - |
| 62 | TEXT_CLASSIFICATION | 0x8b224783 | 2026-08-18 | superseded | 0.789 vs 0.374 | 32/32/32 | - |
| 63 | FRAUD_DETECTION | 0x8b224783 | 2026-08-18 | superseded | 0.789 vs 0.374 | 32/32/32 | - |
| 64 | GAME_RESULT | 0x8b224783 | 2026-08-18 | superseded | 0.809 vs 0.374 | 32/32/32 | - |
| 65 | SPORTS_SCORE | 0x8b224783 | 2026-08-18 | superseded | 0.808 vs 0.374 | 32/32/32 | - |
| 66 | FINANCIAL_DATA | 0x8b224783 | 2026-08-18 | superseded | 0.808 vs 0.504 | 32/32/32 | - |
| 67 | ONCHAIN_TX_LOOKUP | 0x8b224783 | 2026-08-18 | superseded | 0.809 vs 0.374 | 32/32/32 | - |
| 68 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-18 | superseded | 0.793 vs 0.374 | 32/32/32 | - |
| 69 | RESEARCH_QUERY | 0x8b224783 | 2026-08-18 | superseded | 0.793 vs 0.374 | 32/32/32 | - |
| 70 | RESEARCH_SYNTHESIS | 0x8b224783 | 2026-08-18 | superseded | 0.793 vs 0.374 | 32/32/32 | - |
| 71 | TWITTER_SEARCH | 0x8b224783 | 2026-08-18 | superseded | 0.793 vs 0.374 | 32/32/32 | - |
| 72 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-18 | rejected | 0.594 vs 0.796 | 31/32/32 | lost_ordering |
| 73 | CHAT_COMPLETION | 0x8b224783 | 2026-08-18 | rejected | 0.698 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 74 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-18 | rejected | 0.596 vs 0.796 | 31/32/32 | lost_ordering |
| 75 | CHAT_COMPLETION | 0x8b224783 | 2026-08-18 | rejected | 0.763 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 76 | CHAT_COMPLETION | 0x8b224783 | 2026-08-18 | rejected | 0.641 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 77 | CHAT_COMPLETION | 0x8b224783 | 2026-08-18 | superseded | 0.572 vs 0.374 | 32/32/32 | - |
| 78 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-18 | rejected | 0.452 vs 0.796 | 31/32/32 | lost_ordering |
| 79 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-19 | rejected | 0.572 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 80 | TASK_COMPLETION | 0x8b224783 | 2026-08-19 | rejected | 0.572 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 81 | AGENT_TASK | 0x8b224783 | 2026-08-24 | rejected | 0.572 vs 0.888 | 32/32/32 | lost_separation |
| 82 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | rejected | 0.729 vs 0.914 | 15/15/15 | lost_separation |
| 83 | TASK_COMPLETION | 0x8b224783 | 2026-08-24 | rejected | 0.576 vs 0.954 | 13/15/15 | lost_ordering |
| 84 | AGENT_TASK | 0x8b224783 | 2026-08-24 | rejected | 0.793 vs 0.888 | 32/32/32 | lost_separation |
| 85 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-19 | rejected | 0.000 vs 0.000 | 0/0/0 | runtime_error |
| 86 | URL_SCAN | 0x98ec4d72 | 2026-08-19 | rejected | 0.691 vs 0.789 | 30/32/32 | lost_ordering |
| 87 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-19 | rejected | - | - | runtime_error |
| 88 | URL_SCAN | 0x98ec4d72 | 2026-08-19 | rejected | 0.691 vs 0.789 | 30/32/32 | lost_ordering |
| 89 | URL_SCAN | 0x98ec4d72 | 2026-08-19 | rejected | 0.691 vs 0.789 | 30/32/32 | lost_ordering |
| 90 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-19 | deregistered | 0.026 vs 0.789 | 20/32/32 | weak_margin |
| 91 | ONCHAIN_TX_LOOKUP | 0xb3fb14fe | 2026-08-19 | rejected | 0.022 vs 0.809 | 2/32/32 | weak_margin |
| 92 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-19 | rejected | 0.026 vs 0.789 | 20/32/32 | weak_margin |
| 93 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-19 | rejected | - | - | other |
| 94 | URL_SCAN | 0x98ec4d72 | 2026-08-19 | rejected | 0.691 vs 0.789 | 30/32/32 | lost_ordering |
| 95 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-19 | rejected | - | - | hash_mismatch |
| 96 | WEATHER_FORECAST | 0x7dc9c9d5 | 2026-08-19 | rejected | 0.371 vs 0.374 | 31/32/32 | lost_ordering |
| 97 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-19 | deregistered | - | - | hash_mismatch |
| 98 | WEATHER_FORECAST | 0x7dc9c9d5 | 2026-08-19 | rejected | 0.367 vs 0.374 | 28/32/32 | lost_ordering |
| 99 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-19 | rejected | - | - | hash_mismatch |
| 100 | ONCHAIN_TX_LOOKUP | 0xb3fb14fe | 2026-08-19 | rejected | 0.049 vs 0.809 | 25/32/32 | weak_margin |
| 101 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-19 | rejected | 0.393 vs 0.796 | 29/32/32 | lost_ordering |
| 102 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-19 | rejected | 0.616 vs 0.796 | 31/32/32 | lost_ordering |
| 103 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-20 | rejected | 0.729 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 104 | TASK_COMPLETION | 0x8b224783 | 2026-08-20 | rejected | 0.712 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 105 | AGENT_TASK | 0x8b224783 | 2026-08-20 | rejected | 0.789 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 106 | WEB_SEARCH | 0x8b224783 | 2026-08-20 | rejected | 0.680 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 107 | STORM_ALERT | 0x8b224783 | 2026-08-20 | superseded | 0.759 vs 0.374 | 32/32/32 | - |
| 108 | TELEGRAPH_KNOWLEDGE | 0x8b224783 | 2026-08-20 | superseded | 0.806 vs 0.374 | 32/32/32 | - |
| 109 | TEXT_GENERATION | 0x8b224783 | 2026-08-20 | superseded | 0.793 vs 0.374 | 32/32/32 | - |
| 110 | NEWS_SEARCH | 0x8b224783 | 2026-08-20 | superseded | 0.733 vs 0.374 | 32/32/32 | - |
| 111 | WEB_SEARCH | 0x8b224783 | 2026-08-20 | rejected | 0.572 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 112 | TASK_COMPLETION | 0x8b224783 | 2026-08-20 | rejected | 0.566 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 113 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-20 | rejected | 0.438 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 114 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-20 | rejected | 0.060 vs 0.789 | 28/32/32 | weak_margin |
| 115 | FINANCIAL_DATA | 0x9cfd6ba3 | 2026-08-20 | rejected | 0.000 vs 0.808 | 0/32/32 | weak_margin |
| 116 | TASK_COMPLETION | 0x8b224783 | 2026-08-20 | rejected | 0.541 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 117 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-20 | rejected | -0.187 vs 0.796 | 8/32/32 | self_match_low |
| 118 | TASK_COMPLETION | 0x8b224783 | 2026-08-20 | rejected | 0.374 vs 0.374 | 32/32/32 | lost_separation |
| 119 | ONCHAIN_TX_LOOKUP | 0xb3fb14fe | 2026-08-20 | rejected | 0.084 vs 0.809 | 25/32/32 | weak_margin |
| 120 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-20 | rejected | 0.337 vs 0.789 | 28/32/32 | lost_ordering |
| 121 | FINANCIAL_DATA | 0x22db3a96 | 2026-08-20 | rejected | 0.797 vs 0.808 | 32/32/32 | lost_separation |
| 122 | FINANCIAL_DATA | 0x22db3a96 | 2026-08-20 | superseded | 0.895 vs 0.808 | 32/32/32 | - |
| 123 | WEATHER_CHECK | 0x8b8a3f6b | 2026-08-20 | rejected | 0.313 vs 0.374 | 24/32/32 | lost_ordering |
| 124 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-20 | rejected | 0.368 vs 0.789 | 30/32/32 | lost_ordering |
| 125 | TASK_COMPLETION | 0x8b224783 | 2026-08-20 | superseded | 0.406 vs 0.374 | 32/32/32 | - |
| 126 | AGENT_TASK | 0x8b224783 | 2026-08-20 | superseded | 0.406 vs 0.374 | 32/32/32 | - |
| 127 | WEB_SEARCH | 0x8b224783 | 2026-08-20 | rejected | 0.406 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 128 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-20 | superseded | 0.406 vs 0.374 | 32/32/32 | - |
| 129 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-20 | rejected | 0.616 vs 0.796 | 31/32/32 | lost_ordering |
| 130 | ONCHAIN_TX_LOOKUP | 0xb3fb14fe | 2026-08-20 | rejected | 0.082 vs 0.809 | 23/32/32 | weak_margin |
| 131 | GAS_PRICE | 0x8b224783 | 2026-08-20 | superseded | 0.808 vs 0.374 | 32/32/32 | - |
| 132 | TOKEN_HOLDER_COUNT | 0x8b224783 | 2026-08-20 | superseded | 0.808 vs 0.374 | 32/32/32 | - |
| 133 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-20 | superseded | 0.808 vs 0.374 | 32/32/32 | - |
| 134 | WEATHER_CHECK | 0x8b224783 | 2026-08-20 | superseded | 0.793 vs 0.374 | 32/32/32 | - |
| 135 | WEATHER_FORECAST | 0x8b224783 | 2026-08-20 | rejected | 0.793 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 136 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-20 | rejected | 0.503 vs 0.789 | 29/32/32 | lost_ordering |
| 137 | WEB_SEARCH | 0x8b224783 | 2026-08-20 | rejected | 0.437 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 138 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-20 | rejected | 0.503 vs 0.789 | 30/32/32 | lost_ordering |
| 139 | WEATHER_FORECAST | 0x8b224783 | 2026-08-20 | rejected | 0.744 vs 0.374 | 32/32/32 | real_traffic_disagree |
| 140 | FINANCIAL_DATA | 0x8b224783 | 2026-08-20 | rejected | 0.810 vs 0.895 | 32/32/32 | lost_separation |
| 141 | WEB_SEARCH | 0x8b224783 | 2026-08-20 | superseded | 0.388 vs 0.374 | 32/32/32 | - |
| 142 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-20 | rejected | 0.503 vs 0.789 | 30/32/32 | lost_ordering |
| 143 | WEATHER_FORECAST | 0x8b224783 | 2026-08-20 | superseded | 0.454 vs 0.374 | 32/32/32 | - |
| 144 | FINANCIAL_DATA | 0x8b224783 | 2026-08-20 | rejected | 0.811 vs 0.895 | 32/32/32 | lost_separation |
| 145 | FINANCIAL_DATA | 0x8b224783 | 2026-08-20 | rejected | 0.560 vs 0.895 | 32/32/32 | lost_separation |
| 146 | FINANCIAL_DATA | 0x8b224783 | 2026-08-20 | rejected | 0.842 vs 0.895 | 32/32/32 | lost_separation |
| 147 | CVE_LOOKUP | 0x1691565c | 2026-08-20 | rejected | 0.394 vs 0.808 | 32/32/32 | lost_separation |
| 148 | FINANCIAL_DATA | 0x8b224783 | 2026-08-20 | rejected | 0.834 vs 0.895 | 32/32/32 | lost_separation |
| 149 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-20 | rejected | - | - | hash_mismatch |
| 150 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-20 | rejected | 0.452 vs 0.796 | 32/32/32 | lost_separation |
| 151 | FINANCIAL_DATA | 0x8b224783 | 2026-08-20 | rejected | 0.872 vs 0.895 | 32/32/32 | lost_separation |
| 152 | CVE_LOOKUP | 0x1691565c | 2026-08-20 | superseded | 0.881 vs 0.808 | 32/32/32 | - |
| 153 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-20 | rejected | 0.520 vs 0.796 | 32/32/32 | lost_separation |
| 154 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-20 | rejected | 0.535 vs 0.796 | 32/32/32 | self_match_low |
| 155 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-20 | rejected | 0.464 vs 0.796 | 32/32/32 | lost_separation |
| 156 | FINANCIAL_DATA | 0x9cfd6ba3 | 2026-08-20 | rejected | 0.423 vs 0.895 | 30/32/32 | lost_ordering |
| 157 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-20 | rejected | 0.726 vs 0.796 | 32/32/32 | lost_separation |
| 158 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-20 | rejected | 0.470 vs 0.796 | 32/32/32 | lost_separation |
| 159 | CRYPTO_PRICE | 0xd4c73e99 | 2026-08-20 | rejected | 0.433 vs 0.796 | 32/32/32 | lost_separation |
| 160 | WEB_SEARCH | 0xd4c73e99 | 2026-08-20 | superseded | 0.786 vs 0.388 | 32/32/32 | - |
| 161 | URL_SCAN | 0x98ec4d72 | 2026-08-20 | rejected | 0.659 vs 0.789 | 30/32/32 | lost_ordering |
| 162 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-20 | rejected | 0.503 vs 0.789 | 30/32/32 | lost_ordering |
| 163 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-20 | rejected | 0.499 vs 0.789 | 30/32/32 | lost_ordering |
| 164 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-20 | rejected | 0.469 vs 0.789 | 30/32/32 | lost_ordering |
| 165 | WEB_SEARCH | 0xd4c73e99 | 2026-08-20 | rejected | 0.856 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 166 | FINANCIAL_DATA | 0x58a17a30 | 2026-08-20 | rejected | 0.491 vs 0.895 | 32/32/32 | lost_separation |
| 167 | LANGUAGE_GENERATION | 0xd4c73e99 | 2026-08-20 | superseded | 0.786 vs 0.406 | 32/32/32 | - |
| 168 | FINANCIAL_DATA | 0x58a17a30 | 2026-08-20 | rejected | 0.491 vs 0.895 | 32/32/32 | lost_separation |
| 169 | TASK_COMPLETION | 0xd4c73e99 | 2026-08-20 | superseded | 0.786 vs 0.406 | 32/32/32 | - |
| 170 | AGENT_TASK | 0xd4c73e99 | 2026-08-20 | superseded | 0.786 vs 0.406 | 32/32/32 | - |
| 171 | WEB_SEARCH | 0xd4c73e99 | 2026-08-20 | rejected | 0.786 vs 0.786 | 32/32/32 | lost_separation |
| 172 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.878 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 173 | CVE_LOOKUP | 0x8b224783 | 2026-08-21 | rejected | 0.809 vs 0.881 | 32/32/32 | lost_separation |
| 174 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.904 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 175 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.406 vs 0.786 | 32/32/32 | lost_separation |
| 176 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | rejected | 0.406 vs 0.786 | 32/32/32 | lost_separation |
| 177 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.388 vs 0.786 | 32/32/32 | lost_separation |
| 178 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.406 vs 0.786 | 32/32/32 | lost_separation |
| 179 | FINANCIAL_DATA | 0x8b224783 | 2026-08-21 | rejected | 0.892 vs 0.895 | 32/32/32 | lost_separation |
| 180 | FINANCIAL_DATA | 0x8b224783 | 2026-08-21 | rejected | 0.891 vs 0.895 | 32/32/32 | lost_separation |
| 181 | FINANCIAL_DATA | 0x8b224783 | 2026-08-21 | rejected | 0.893 vs 0.895 | 32/32/32 | lost_separation |
| 182 | FINANCIAL_DATA | 0x8b224783 | 2026-08-21 | rejected | 0.874 vs 0.895 | 32/32/32 | lost_separation |
| 183 | WEATHER_FORECAST | 0xd4c73e99 | 2026-08-21 | superseded | 0.786 vs 0.454 | 32/32/32 | - |
| 184 | CHAT_COMPLETION | 0xd4c73e99 | 2026-08-21 | rejected | 0.786 vs 0.572 | 32/32/32 | real_traffic_disagree |
| 185 | CVE_LOOKUP | 0x8b224783 | 2026-08-21 | rejected | 0.835 vs 0.881 | 32/32/32 | lost_separation |
| 186 | STORM_ALERT | 0x39d2bae5 | 2026-08-21 | rejected | 0.742 vs 0.759 | 32/32/32 | lost_separation |
| 187 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.810 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 188 | STORM_ALERT | 0x39d2bae5 | 2026-08-21 | superseded | 0.836 vs 0.759 | 32/32/32 | - |
| 189 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.810 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 190 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | rejected | 0.810 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 191 | WEATHER_CHECK | 0x39d2bae5 | 2026-08-21 | superseded | 0.844 vs 0.793 | 32/32/32 | - |
| 192 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.810 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 193 | WEATHER_FORECAST | 0x8b224783 | 2026-08-21 | rejected | 0.454 vs 0.786 | 32/32/32 | lost_separation |
| 194 | STORM_ALERT | 0x8b224783 | 2026-08-21 | rejected | 0.759 vs 0.836 | 32/32/32 | lost_separation |
| 195 | WEATHER_CHECK | 0x8b224783 | 2026-08-21 | rejected | 0.793 vs 0.844 | 32/32/32 | lost_separation |
| 196 | CHAT_COMPLETION | 0xd4c73e99 | 2026-08-21 | rejected | 0.795 vs 0.572 | 32/32/32 | real_traffic_disagree |
| 197 | STORM_ALERT | 0x8b224783 | 2026-08-21 | rejected | 0.439 vs 0.836 | 32/32/32 | lost_separation |
| 198 | WEATHER_CHECK | 0x8b224783 | 2026-08-21 | rejected | 0.439 vs 0.844 | 32/32/32 | lost_separation |
| 199 | WEATHER_FORECAST | 0x8b224783 | 2026-08-21 | rejected | 0.439 vs 0.786 | 32/32/32 | lost_separation |
| 200 | TELEGRAPH_KNOWLEDGE | 0xd4c73e99 | 2026-08-21 | superseded | 0.856 vs 0.806 | 32/32/32 | - |
| 201 | CRYPTO_PRICE | 0x39d2bae5 | 2026-08-21 | superseded | 0.845 vs 0.796 | 32/32/32 | - |
| 202 | URL_SCAN | 0x39d2bae5 | 2026-08-21 | superseded | 0.826 vs 0.789 | 32/32/32 | - |
| 203 | WEATHER_FORECAST | 0x39d2bae5 | 2026-08-21 | rejected | 0.835 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 204 | CRYPTO_PRICE | 0x8b224783 | 2026-08-21 | rejected | 0.796 vs 0.845 | 32/32/32 | lost_separation |
| 205 | TELEGRAPH_KNOWLEDGE | 0x8b224783 | 2026-08-21 | rejected | 0.806 vs 0.856 | 32/32/32 | lost_separation |
| 206 | URL_SCAN | 0x8b224783 | 2026-08-21 | rejected | 0.789 vs 0.826 | 32/32/32 | lost_separation |
| 207 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.745 vs 0.786 | 32/32/32 | lost_separation |
| 208 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.671 vs 0.786 | 32/32/32 | lost_separation |
| 209 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.684 vs 0.786 | 32/32/32 | lost_separation |
| 210 | SSL_VERIFICATION | 0x98ec4d72 | 2026-08-21 | rejected | 0.665 vs 0.789 | 30/32/32 | lost_ordering |
| 211 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.788 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 212 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | rejected | 0.784 vs 0.786 | 32/32/32 | lost_separation |
| 213 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.784 vs 0.786 | 32/32/32 | lost_separation |
| 214 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.784 vs 0.786 | 32/32/32 | lost_separation |
| 215 | WEATHER_FORECAST | 0x8b224783 | 2026-08-21 | rejected | 0.784 vs 0.786 | 32/32/32 | lost_separation |
| 216 | FINANCIAL_DATA | 0x9cfd6ba3 | 2026-08-21 | rejected | 0.413 vs 0.895 | 30/32/32 | lost_ordering |
| 217 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | rejected | 0.787 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 218 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.885 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 219 | FINANCIAL_DATA | 0x8b224783 | 2026-08-21 | superseded | 0.961 vs 0.895 | 32/32/32 | - |
| 220 | URL_SCAN | 0x8b224783 | 2026-08-21 | active (champion) | 0.948 vs 0.826 | 32/32/32 | - |
| 221 | CVE_LOOKUP | 0x8b224783 | 2026-08-21 | superseded | 0.971 vs 0.881 | 32/32/32 | - |
| 222 | CRYPTO_PRICE | 0x8b224783 | 2026-08-21 | superseded | 0.960 vs 0.845 | 32/32/32 | - |
| 223 | STORM_ALERT | 0x8b224783 | 2026-08-21 | superseded | 0.948 vs 0.836 | 32/32/32 | - |
| 224 | WEATHER_CHECK | 0x8b224783 | 2026-08-21 | superseded | 0.948 vs 0.844 | 32/32/32 | - |
| 225 | TELEGRAPH_KNOWLEDGE | 0x8b224783 | 2026-08-21 | superseded | 0.958 vs 0.856 | 32/32/32 | - |
| 226 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.511 vs 0.786 | 32/32/32 | lost_separation |
| 227 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.782 vs 0.786 | 32/32/32 | lost_separation |
| 228 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.470 vs 0.786 | 32/32/32 | lost_separation |
| 229 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.470 vs 0.786 | 32/32/32 | lost_separation |
| 230 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.558 vs 0.786 | 32/32/32 | lost_separation |
| 231 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.558 vs 0.786 | 32/32/32 | lost_separation |
| 232 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.540 vs 0.786 | 32/32/32 | lost_separation |
| 233 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.367 vs 0.786 | 32/32/32 | lost_separation |
| 234 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.242 vs 0.786 | 32/32/32 | lost_separation |
| 235 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.181 vs 0.786 | 32/32/32 | lost_separation |
| 236 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.540 vs 0.786 | 32/32/32 | lost_separation |
| 237 | FINANCIAL_DATA | 0x58a17a30 | 2026-08-21 | rejected | 0.440 vs 0.961 | 32/32/32 | lost_separation |
| 238 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.670 vs 0.786 | 32/32/32 | lost_separation |
| 239 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.697 vs 0.786 | 32/32/32 | lost_separation |
| 240 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-21 | rejected | 0.290 vs 0.789 | 29/32/32 | lost_ordering |
| 241 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.664 vs 0.786 | 32/32/32 | lost_separation |
| 242 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.687 vs 0.786 | 32/32/32 | lost_separation |
| 243 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-21 | rejected | 0.420 vs 0.789 | 29/32/32 | lost_ordering |
| 244 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.745 vs 0.786 | 32/32/32 | lost_separation |
| 245 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | rejected | 0.745 vs 0.786 | 32/32/32 | lost_separation |
| 246 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.745 vs 0.786 | 32/32/32 | lost_separation |
| 247 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.745 vs 0.786 | 32/32/32 | lost_separation |
| 248 | WEATHER_FORECAST | 0x8b224783 | 2026-08-21 | rejected | 0.745 vs 0.786 | 32/32/32 | lost_separation |
| 249 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-21 | rejected | - | - | runtime_error |
| 250 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.653 vs 0.786 | 32/32/32 | lost_separation |
| 251 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | rejected | 0.623 vs 0.786 | 32/32/32 | lost_separation |
| 252 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.469 vs 0.786 | 32/32/32 | lost_separation |
| 253 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.347 vs 0.786 | 32/32/32 | lost_separation |
| 254 | WEATHER_FORECAST | 0x8b224783 | 2026-08-21 | rejected | 0.224 vs 0.786 | 32/32/32 | lost_separation |
| 255 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-21 | rejected | 0.462 vs 0.789 | 32/32/32 | lost_separation |
| 256 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.806 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 257 | WEATHER_FORECAST | 0x8b224783 | 2026-08-21 | superseded | 0.898 vs 0.786 | 32/32/32 | - |
| 258 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | rejected | 0.959 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 259 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.959 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 260 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.778 vs 0.786 | 32/32/32 | lost_separation |
| 261 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-21 | rejected | 0.439 vs 0.789 | 32/32/32 | lost_separation |
| 262 | WEATHER_FORECAST | 0x8b224783 | 2026-08-21 | rejected | 0.890 vs 0.898 | 32/32/32 | lost_separation |
| 263 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | rejected | 0.890 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 264 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.890 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 265 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.890 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 266 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | superseded | 0.890 vs 0.786 | 32/32/32 | - |
| 267 | WEATHER_FORECAST | 0xd4c73e99 | 2026-08-21 | rejected | 0.868 vs 0.898 | 32/32/32 | lost_separation |
| 268 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.830 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 269 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | superseded | 0.869 vs 0.786 | 32/32/32 | - |
| 270 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.778 vs 0.869 | 32/32/32 | lost_separation |
| 271 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.814 vs 0.869 | 32/32/32 | lost_separation |
| 272 | NEWS_SEARCH | 0xd4c73e99 | 2026-08-21 | superseded | 0.786 vs 0.733 | 32/32/32 | - |
| 273 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.727 vs 0.786 | 32/32/32 | lost_separation |
| 274 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | rejected | 0.727 vs 0.786 | 32/32/32 | lost_separation |
| 275 | WEB_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.727 vs 0.890 | 32/32/32 | lost_separation |
| 276 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.727 vs 0.869 | 32/32/32 | lost_separation |
| 277 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.764 vs 0.869 | 32/32/32 | lost_separation |
| 278 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | superseded | 0.874 vs 0.869 | 32/32/32 | - |
| 279 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.788 vs 0.874 | 32/32/32 | lost_separation |
| 280 | TASK_COMPLETION | 0x8b224783 | 2026-08-21 | rejected | 0.748 vs 0.874 | 32/32/32 | lost_separation |
| 281 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.829 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 282 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | rejected | 0.871 vs 0.914 | 15/15/15 | lost_separation |
| 283 | WEB_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.411 vs 0.884 | 15/15/15 | lost_separation |
| 284 | TASK_COMPLETION | 0x8b224783 | 2026-08-24 | rejected | 0.351 vs 0.954 | 13/15/15 | lost_ordering |
| 285 | AGENT_TASK | 0x8b224783 | 2026-08-24 | rejected | 0.800 vs 0.888 | 32/32/32 | lost_separation |
| 286 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | rejected | 0.964 vs 0.914 | 15/15/15 | real_traffic_disagree |
| 287 | WEB_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.450 vs 0.884 | 15/15/15 | lost_separation |
| 288 | AGENT_TASK | 0x8b224783 | 2026-08-24 | rejected | 0.829 vs 0.888 | 32/32/32 | lost_separation |
| 289 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | rejected | 0.871 vs 0.914 | 15/15/15 | lost_separation |
| 290 | AGENT_TASK | 0x8b224783 | 2026-08-24 | rejected | 0.768 vs 0.888 | 32/32/32 | lost_separation |
| 291 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | rejected | 0.809 vs 0.914 | 15/15/15 | lost_separation |
| 292 | WEB_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.487 vs 0.884 | 15/15/15 | lost_separation |
| 293 | TASK_COMPLETION | 0x8b224783 | 2026-08-24 | rejected | 0.388 vs 0.954 | 15/15/15 | lost_separation |
| 294 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | rejected | 0.986 vs 0.914 | 15/15/15 | real_traffic_disagree |
| 295 | AGENT_TASK | 0x8b224783 | 2026-08-24 | active (champion) | 0.888 vs 0.834 | 32/32/32 | - |
| 296 | WEB_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.399 vs 0.884 | 15/15/15 | lost_separation |
| 297 | TASK_COMPLETION | 0x8b224783 | 2026-08-24 | rejected | 0.481 vs 0.954 | 13/15/15 | lost_ordering |
| 298 | TASK_COMPLETION | 0x8b224783 | 2026-08-24 | rejected | 0.387 vs 0.954 | 13/15/15 | lost_ordering |
| 299 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | superseded | 0.914 vs 0.914 | 15/15/15 | - |
| 300 | AGENT_TASK | 0x8b224783 | 2026-08-24 | rejected | 0.831 vs 0.888 | 32/32/32 | lost_separation |
| 301 | WEB_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.831 vs 0.990 | 32/32/32 | lost_separation |
| 302 | NEWS_SEARCH | 0xd4c73e99 | 2026-08-24 | rejected | 0.619 vs 0.776 | 14/14/14 | lost_separation |
| 303 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | rejected | 0.913 vs 0.914 | 15/15/15 | lost_separation |
| 304 | AGENT_TASK | 0x8b224783 | 2026-08-24 | rejected | 0.828 vs 0.888 | 32/32/32 | lost_separation |
| 305 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | rejected | 0.815 vs 0.914 | 15/15/15 | lost_separation |
| 306 | AGENT_TASK | 0x8b224783 | 2026-08-24 | rejected | 0.770 vs 0.888 | 32/32/32 | lost_separation |
| 307 | FINANCIAL_DATA | 0x58a17a30 | 2026-08-24 | rejected | 0.515 vs 0.787 | 10/9/10 | lost_separation |
| 308 | TASK_COMPLETION | 0x8b224783 | 2026-08-24 | rejected | 0.395 vs 0.954 | 13/15/15 | lost_ordering |
| 309 | TASK_COMPLETION | 0x8b224783 | 2026-08-24 | rejected | 0.406 vs 0.954 | 13/15/15 | lost_ordering |
| 310 | TASK_COMPLETION | 0x8b224783 | 2026-08-24 | rejected | 0.381 vs 0.954 | 13/15/15 | lost_ordering |
| 311 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | superseded | 0.914 vs 0.913 | 15/15/15 | - |
| 312 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | superseded | 0.913 vs 0.913 | 15/15/15 | - |
| 313 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-21 | rejected | 0.443 vs 0.789 | 32/32/32 | lost_separation |
| 314 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-21 | rejected | 0.429 vs 0.789 | 32/32/32 | lost_separation |
| 315 | CVE_LOOKUP | 0x1691565c | 2026-08-21 | rejected | 0.876 vs 0.971 | 32/32/32 | lost_separation |
| 316 | CVE_LOOKUP | 0x1691565c | 2026-08-21 | rejected | 0.905 vs 0.971 | 32/32/32 | lost_separation |
| 317 | NEWS_SEARCH | 0x8b224783 | 2026-08-21 | rejected | 0.733 vs 0.786 | 32/32/32 | lost_separation |
| 318 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | rejected | 0.743 vs 0.786 | 32/32/32 | lost_separation |
| 319 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | rejected | 0.834 vs 0.786 | 32/32/32 | real_traffic_disagree |
| 320 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | rejected | 0.657 vs 0.786 | 32/32/32 | lost_separation |
| 321 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-21 | superseded | 0.825 vs 0.786 | 32/32/32 | - |
| 322 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.743 vs 0.786 | 32/32/32 | lost_separation |
| 323 | AGENT_TASK | 0x8b224783 | 2026-08-21 | superseded | 0.834 vs 0.786 | 32/32/32 | - |
| 324 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.657 vs 0.834 | 32/32/32 | lost_separation |
| 325 | AGENT_TASK | 0x8b224783 | 2026-08-21 | rejected | 0.825 vs 0.834 | 32/32/32 | lost_separation |
| 326 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.867 vs 0.890 | 32/32/32 | lost_separation |
| 327 | TASK_COMPLETION | 0xd4c73e99 | 2026-08-21 | rejected | 0.867 vs 0.874 | 32/32/32 | lost_separation |
| 328 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-21 | deregistered | - | - | self_vs_unrelated |
| 329 | CVE_LOOKUP | 0x1691565c | 2026-08-21 | rejected | 0.905 vs 0.971 | 32/32/32 | lost_separation |
| 330 | NEWS_SEARCH | 0x8b224783 | 2026-08-21 | superseded | 0.890 vs 0.786 | 32/32/32 | - |
| 331 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | rejected | 0.908 vs 0.913 | 15/15/15 | lost_separation |
| 332 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | rejected | 0.909 vs 0.913 | 15/15/15 | lost_separation |
| 333 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | rejected | 0.891 vs 0.913 | 15/15/15 | lost_separation |
| 334 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-24 | rejected | 0.896 vs 0.913 | 15/15/15 | lost_separation |
| 335 | SSL_VERIFICATION | 0x98ec4d72 | 2026-08-24 | rejected | 0.373 vs 0.913 | 13/13/13 | self_match_low |
| 336 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-21 | rejected | 0.455 vs 0.789 | 32/32/32 | lost_separation |
| 337 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.849 vs 0.890 | 32/32/32 | lost_separation |
| 338 | NEWS_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.811 vs 0.890 | 32/32/32 | lost_separation |
| 339 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.684 vs 0.890 | 32/32/32 | lost_separation |
| 340 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.844 vs 0.890 | 32/32/32 | lost_separation |
| 341 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-21 | rejected | 0.507 vs 0.789 | 32/32/32 | lost_separation |
| 342 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.525 vs 0.890 | 32/32/32 | lost_separation |
| 343 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-21 | rejected | 0.510 vs 0.789 | 32/32/32 | lost_separation |
| 344 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.566 vs 0.890 | 32/32/32 | lost_separation |
| 345 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-21 | rejected | 0.507 vs 0.789 | 32/32/32 | lost_separation |
| 346 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.854 vs 0.890 | 32/32/32 | lost_separation |
| 347 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.814 vs 0.890 | 32/32/32 | lost_separation |
| 348 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.868 vs 0.890 | 32/32/32 | lost_separation |
| 349 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-21 | rejected | 0.479 vs 0.789 | 32/32/32 | lost_separation |
| 350 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.868 vs 0.890 | 32/32/32 | lost_separation |
| 351 | IMAGE_VERIFICATION | 0xd4c73e99 | 2026-08-21 | superseded | 0.867 vs 0.777 | 32/32/32 | - |
| 352 | WEB_SEARCH | 0xd4c73e99 | 2026-08-21 | rejected | 0.821 vs 0.890 | 32/32/32 | lost_separation |
| 353 | TEXT_GENERATION | 0xd4c73e99 | 2026-08-21 | superseded | 0.867 vs 0.793 | 32/32/32 | - |
| 354 | FACT_CHECK | 0xd4c73e99 | 2026-08-21 | superseded | 0.867 vs 0.789 | 32/32/32 | - |
| 355 | SENTIMENT_ANALYSIS | 0xd4c73e99 | 2026-08-21 | superseded | 0.867 vs 0.789 | 32/32/32 | - |
| 356 | RESEARCH_QUERY | 0xd4c73e99 | 2026-08-21 | superseded | 0.867 vs 0.793 | 32/32/32 | - |
| 357 | CONTENT_MODERATION | 0xd4c73e99 | 2026-08-21 | superseded | 0.867 vs 0.789 | 32/32/32 | - |
| 358 | WEB_SEARCH | 0xd4c73e99 | 2026-08-22 | rejected | 0.000 vs 0.890 | 19/32/32 | scores_collapsed |
| 359 | WEB_SEARCH | 0xd4c73e99 | 2026-08-22 | rejected | 0.012 vs 0.890 | 20/32/32 | scores_collapsed |
| 360 | WEB_SEARCH | 0xd4c73e99 | 2026-08-22 | rejected | 0.082 vs 0.890 | 31/32/32 | weak_margin |
| 361 | WEB_SEARCH | 0xd4c73e99 | 2026-08-22 | rejected | 0.215 vs 0.890 | 30/32/32 | lost_ordering |
| 362 | WEB_SEARCH | 0xd4c73e99 | 2026-08-22 | rejected | 0.525 vs 0.890 | 31/32/32 | lost_ordering |
| 363 | CONTENT_MODERATION | 0x8b224783 | 2026-08-22 | rejected | 0.834 vs 0.867 | 32/32/32 | lost_separation |
| 364 | FACT_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.834 vs 0.867 | 32/32/32 | lost_separation |
| 365 | IMAGE_VERIFICATION | 0x8b224783 | 2026-08-22 | rejected | 0.834 vs 0.867 | 32/32/32 | lost_separation |
| 366 | RESEARCH_QUERY | 0x8b224783 | 2026-08-22 | rejected | 0.834 vs 0.867 | 32/32/32 | lost_separation |
| 367 | SENTIMENT_ANALYSIS | 0x8b224783 | 2026-08-22 | rejected | 0.834 vs 0.867 | 32/32/32 | lost_separation |
| 368 | TEXT_GENERATION | 0x8b224783 | 2026-08-22 | rejected | 0.834 vs 0.867 | 32/32/32 | lost_separation |
| 369 | WEB_SEARCH | 0xd4c73e99 | 2026-08-22 | rejected | 0.604 vs 0.890 | 31/32/32 | lost_ordering |
| 370 | CONTENT_MODERATION | 0x8b224783 | 2026-08-22 | superseded | 0.927 vs 0.867 | 32/32/32 | - |
| 371 | FACT_CHECK | 0x8b224783 | 2026-08-22 | superseded | 0.927 vs 0.867 | 32/32/32 | - |
| 372 | IMAGE_VERIFICATION | 0x8b224783 | 2026-08-22 | superseded | 0.927 vs 0.867 | 32/32/32 | - |
| 373 | RESEARCH_QUERY | 0x8b224783 | 2026-08-22 | superseded | 0.927 vs 0.867 | 32/32/32 | - |
| 374 | SENTIMENT_ANALYSIS | 0x8b224783 | 2026-08-22 | superseded | 0.927 vs 0.867 | 32/32/32 | - |
| 375 | TEXT_GENERATION | 0x8b224783 | 2026-08-22 | superseded | 0.927 vs 0.867 | 32/32/32 | - |
| 376 | WEB_SEARCH | 0xd4c73e99 | 2026-08-22 | rejected | 0.604 vs 0.890 | 31/32/32 | lost_ordering |
| 377 | WEB_SEARCH | 0xd4c73e99 | 2026-08-22 | rejected | 0.727 vs 0.890 | 32/32/32 | lost_separation |
| 378 | FINANCIAL_DATA | 0xaabb93da | 2026-08-22 | rejected | - | - | hash_mismatch |
| 379 | WEB_SEARCH | 0xd4c73e99 | 2026-08-22 | superseded | 0.965 vs 0.890 | 32/32/32 | - |
| 380 | FINANCIAL_DATA | 0xaabb93da | 2026-08-22 | rejected | 0.565 vs 0.961 | 30/32/32 | lost_ordering |
| 381 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-22 | deregistered | 0.000 vs 0.809 | 0/32/32 | weak_margin |
| 382 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-22 | rejected | 0.000 vs 0.960 | 8/32/32 | self_match_low |
| 383 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-22 | rejected | - | - | self_vs_unrelated |
| 384 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-22 | rejected | 0.225 vs 0.960 | 24/32/32 | lost_ordering |
| 385 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-22 | rejected | 0.278 vs 0.960 | 26/32/32 | lost_ordering |
| 386 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.928 vs 0.965 | 32/32/32 | lost_separation |
| 387 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.927 vs 0.965 | 32/32/32 | lost_separation |
| 388 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.952 vs 0.965 | 32/32/32 | lost_separation |
| 389 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-22 | rejected | 0.510 vs 0.789 | 32/32/32 | lost_separation |
| 390 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.938 vs 0.965 | 32/32/32 | lost_separation |
| 391 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.954 vs 0.965 | 32/32/32 | lost_separation |
| 392 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.954 vs 0.965 | 32/32/32 | lost_separation |
| 393 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-22 | rejected | 0.187 vs 0.960 | 26/32/32 | lost_ordering |
| 394 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.754 vs 0.965 | 32/32/32 | lost_separation |
| 395 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.781 vs 0.965 | 32/32/32 | lost_separation |
| 396 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.735 vs 0.965 | 32/32/32 | lost_separation |
| 397 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.772 vs 0.965 | 32/32/32 | lost_separation |
| 398 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.755 vs 0.965 | 32/32/32 | lost_separation |
| 399 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.139 vs 0.965 | 32/32/32 | weak_margin |
| 400 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.958 vs 0.965 | 32/32/32 | lost_separation |
| 401 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.958 vs 0.965 | 32/32/32 | lost_separation |
| 402 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.958 vs 0.965 | 32/32/32 | lost_separation |
| 403 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.958 vs 0.965 | 32/32/32 | lost_separation |
| 404 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.958 vs 0.965 | 32/32/32 | lost_separation |
| 405 | TASK_COMPLETION | 0xd4c73e99 | 2026-08-22 | superseded | 0.965 vs 0.874 | 32/32/32 | - |
| 406 | LANGUAGE_GENERATION | 0xd4c73e99 | 2026-08-22 | rejected | 0.965 vs 0.825 | 32/32/32 | real_traffic_disagree |
| 407 | AGENT_TASK | 0xd4c73e99 | 2026-08-22 | rejected | 0.965 vs 0.834 | 32/32/32 | real_traffic_disagree |
| 408 | NEWS_SEARCH | 0xd4c73e99 | 2026-08-22 | rejected | 0.965 vs 0.890 | 32/32/32 | real_traffic_disagree |
| 409 | WEATHER_FORECAST | 0xd4c73e99 | 2026-08-22 | rejected | 0.965 vs 0.898 | 32/32/32 | real_traffic_disagree |
| 410 | WEATHER_CHECK | 0xd4c73e99 | 2026-08-22 | superseded | 0.965 vs 0.948 | 32/32/32 | - |
| 411 | CHAT_COMPLETION | 0xd4c73e99 | 2026-08-22 | rejected | 0.965 vs 0.572 | 32/32/32 | real_traffic_disagree |
| 412 | TELEGRAPH_KNOWLEDGE | 0xd4c73e99 | 2026-08-22 | superseded | 0.965 vs 0.958 | 32/32/32 | - |
| 413 | STORM_ALERT | 0xd4c73e99 | 2026-08-22 | superseded | 0.965 vs 0.948 | 32/32/32 | - |
| 414 | IMAGE_VERIFICATION | 0xd4c73e99 | 2026-08-22 | superseded | 0.965 vs 0.927 | 32/32/32 | - |
| 415 | CONTENT_MODERATION | 0xd4c73e99 | 2026-08-22 | superseded | 0.965 vs 0.927 | 32/32/32 | - |
| 416 | TEXT_GENERATION | 0xd4c73e99 | 2026-08-22 | superseded | 0.965 vs 0.927 | 32/32/32 | - |
| 417 | RESEARCH_QUERY | 0xd4c73e99 | 2026-08-22 | superseded | 0.965 vs 0.927 | 32/32/32 | - |
| 418 | LANGUAGE_GENERATION | 0xd4c73e99 | 2026-08-22 | rejected | 0.873 vs 0.825 | 32/32/32 | real_traffic_disagree |
| 419 | AGENT_TASK | 0xd4c73e99 | 2026-08-22 | rejected | 0.873 vs 0.834 | 32/32/32 | real_traffic_disagree |
| 420 | TASK_COMPLETION | 0xd4c73e99 | 2026-08-22 | rejected | 0.873 vs 0.965 | 32/32/32 | lost_separation |
| 421 | NEWS_SEARCH | 0xd4c73e99 | 2026-08-22 | rejected | 0.942 vs 0.890 | 32/32/32 | real_traffic_disagree |
| 422 | WEATHER_FORECAST | 0xd4c73e99 | 2026-08-22 | superseded | 0.942 vs 0.898 | 32/32/32 | - |
| 423 | CONTENT_MODERATION | 0x8b224783 | 2026-08-22 | rejected | 0.935 vs 0.965 | 32/32/32 | lost_separation |
| 424 | IMAGE_VERIFICATION | 0x8b224783 | 2026-08-22 | rejected | 0.935 vs 0.965 | 32/32/32 | lost_separation |
| 425 | RESEARCH_QUERY | 0x8b224783 | 2026-08-22 | rejected | 0.935 vs 0.965 | 32/32/32 | lost_separation |
| 426 | TEXT_GENERATION | 0x8b224783 | 2026-08-22 | rejected | 0.935 vs 0.965 | 32/32/32 | lost_separation |
| 427 | STORM_ALERT | 0x8b224783 | 2026-08-22 | rejected | 0.935 vs 0.965 | 32/32/32 | lost_separation |
| 428 | TELEGRAPH_KNOWLEDGE | 0x8b224783 | 2026-08-22 | rejected | 0.935 vs 0.965 | 32/32/32 | lost_separation |
| 429 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.915 vs 0.965 | 32/32/32 | lost_separation |
| 430 | TASK_COMPLETION | 0x8b224783 | 2026-08-22 | rejected | 0.777 vs 0.965 | 32/32/32 | lost_separation |
| 431 | NEWS_SEARCH | 0xd4c73e99 | 2026-08-22 | rejected | 0.922 vs 0.890 | 32/32/32 | real_traffic_disagree |
| 432 | FINANCIAL_DATA | 0xaabb93da | 2026-08-22 | rejected | 0.575 vs 0.961 | 27/32/32 | lost_ordering |
| 433 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.860 vs 0.965 | 32/32/32 | lost_separation |
| 434 | CONTENT_MODERATION | 0x8b224783 | 2026-08-22 | rejected | 0.895 vs 0.965 | 32/32/32 | lost_separation |
| 435 | IMAGE_VERIFICATION | 0x8b224783 | 2026-08-22 | rejected | 0.895 vs 0.965 | 32/32/32 | lost_separation |
| 436 | TEXT_GENERATION | 0x8b224783 | 2026-08-22 | rejected | 0.895 vs 0.965 | 32/32/32 | lost_separation |
| 437 | WEATHER_FORECAST | 0x8b224783 | 2026-08-22 | rejected | 0.890 vs 0.942 | 32/32/32 | lost_separation |
| 438 | FINANCIAL_DATA | 0xaabb93da | 2026-08-22 | rejected | 0.710 vs 0.961 | 31/32/32 | lost_ordering |
| 439 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.929 vs 0.965 | 32/32/32 | lost_separation |
| 440 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.918 vs 0.965 | 32/32/32 | lost_separation |
| 441 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | rejected | 0.932 vs 0.965 | 32/32/32 | lost_separation |
| 442 | WEATHER_FORECAST | 0x8b224783 | 2026-08-22 | superseded | 0.952 vs 0.942 | 32/32/32 | - |
| 443 | TELEGRAPH_KNOWLEDGE | 0xd4c73e99 | 2026-08-22 | superseded | 0.970 vs 0.965 | 32/32/32 | - |
| 444 | CONTENT_MODERATION | 0xd4c73e99 | 2026-08-22 | superseded | 0.970 vs 0.965 | 32/32/32 | - |
| 445 | IMAGE_VERIFICATION | 0xd4c73e99 | 2026-08-22 | superseded | 0.970 vs 0.965 | 32/32/32 | - |
| 446 | TEXT_GENERATION | 0xd4c73e99 | 2026-08-22 | superseded | 0.970 vs 0.965 | 32/32/32 | - |
| 447 | WEB_SEARCH | 0x8b224783 | 2026-08-22 | superseded | 0.990 vs 0.965 | 32/32/32 | - |
| 448 | STORM_ALERT | 0xd4c73e99 | 2026-08-22 | superseded | 0.970 vs 0.965 | 32/32/32 | - |
| 449 | RESEARCH_QUERY | 0xd4c73e99 | 2026-08-22 | superseded | 0.970 vs 0.965 | 32/32/32 | - |
| 450 | CONTENT_MODERATION | 0x8b224783 | 2026-08-22 | superseded | 0.990 vs 0.970 | 32/32/32 | - |
| 451 | IMAGE_VERIFICATION | 0x8b224783 | 2026-08-22 | superseded | 0.990 vs 0.970 | 32/32/32 | - |
| 452 | RESEARCH_QUERY | 0x8b224783 | 2026-08-22 | active (champion) | 0.990 vs 0.970 | 32/32/32 | - |
| 453 | STORM_ALERT | 0x8b224783 | 2026-08-22 | active (champion) | 0.990 vs 0.970 | 32/32/32 | - |
| 454 | TELEGRAPH_KNOWLEDGE | 0x8b224783 | 2026-08-22 | superseded | 0.990 vs 0.970 | 32/32/32 | - |
| 455 | TEXT_GENERATION | 0x8b224783 | 2026-08-22 | superseded | 0.990 vs 0.970 | 32/32/32 | - |
| 456 | TASK_COMPLETION | 0x8b224783 | 2026-08-22 | rejected | 0.990 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 457 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.990 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 458 | FINANCIAL_DATA | 0xaabb93da | 2026-08-22 | rejected | 0.710 vs 0.961 | 31/32/32 | lost_ordering |
| 459 | WEATHER_FORECAST | 0xd4c73e99 | 2026-08-22 | rejected | 0.970 vs 0.952 | 32/32/32 | real_traffic_disagree |
| 460 | TASK_COMPLETION | 0x8b224783 | 2026-08-22 | rejected | 0.958 vs 0.965 | 32/32/32 | lost_separation |
| 461 | TASK_COMPLETION | 0x8b224783 | 2026-08-22 | superseded | 0.989 vs 0.965 | 32/32/32 | - |
| 462 | RESEARCH_QUERY | 0xd4c73e99 | 2026-08-22 | rejected | 0.977 vs 0.990 | 32/32/32 | lost_separation |
| 463 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.989 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 464 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.972 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 465 | RESEARCH_QUERY | 0xd4c73e99 | 2026-08-22 | rejected | 0.609 vs 0.990 | 32/32/32 | lost_separation |
| 466 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.958 vs 0.965 | 32/32/32 | lost_separation |
| 467 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.958 vs 0.965 | 32/32/32 | lost_separation |
| 468 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.958 vs 0.965 | 32/32/32 | lost_separation |
| 469 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.958 vs 0.965 | 32/32/32 | lost_separation |
| 470 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.959 vs 0.965 | 32/32/32 | lost_separation |
| 471 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.958 vs 0.965 | 32/32/32 | lost_separation |
| 472 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.989 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 473 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.958 vs 0.965 | 32/32/32 | lost_separation |
| 474 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.928 vs 0.965 | 32/32/32 | lost_separation |
| 475 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-22 | rejected | 0.187 vs 0.960 | 26/32/32 | lost_ordering |
| 476 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.247 vs 0.965 | 32/32/32 | lost_separation |
| 477 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.060 vs 0.965 | 32/32/32 | weak_margin |
| 478 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.489 vs 0.965 | 32/32/32 | lost_separation |
| 479 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.976 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 480 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.966 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 481 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.946 vs 0.965 | 32/32/32 | lost_separation |
| 482 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.974 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 483 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.966 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 484 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.966 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 485 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-22 | rejected | 0.374 vs 0.960 | 32/32/32 | lost_separation |
| 486 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.896 vs 0.965 | 32/32/32 | lost_separation |
| 487 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.971 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 488 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.946 vs 0.965 | 32/32/32 | lost_separation |
| 489 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.973 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 490 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.975 vs 0.965 | 32/32/32 | real_traffic_disagree |
| 491 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.965 vs 0.965 | 32/32/32 | lost_separation |
| 492 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.984 vs 0.510 | 11/8/11 | real_traffic_disagree |
| 493 | WEATHER_CHECK | 0x8b224783 | 2026-08-24 | rejected | 0.983 vs 0.984 | 8/8/8 | lost_separation |
| 494 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-24 | rejected | - | - | hash_mismatch |
| 495 | SSL_VERIFICATION | 0x98ec4d72 | 2026-08-22 | rejected | 0.665 vs 0.789 | 30/32/32 | lost_ordering |
| 496 | WEATHER_FORECAST | 0x7dc9c9d5 | 2026-08-22 | rejected | 0.193 vs 0.494 | 11/10/12 | self_match_low |
| 497 | FINANCIAL_DATA | 0xaabb93da | 2026-08-22 | rejected | 0.478 vs 0.814 | 9/11/12 | lost_ordering |
| 498 | SSL_VERIFICATION | 0x98ec4d72 | 2026-08-22 | rejected | 0.374 vs 0.499 | 10/8/10 | self_match_low |
| 499 | SSL_VERIFICATION | 0x98ec4d72 | 2026-08-22 | rejected | 0.375 vs 0.473 | 10/8/10 | self_match_low |
| 500 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-22 | rejected | 0.646 vs 0.780 | 15/15/15 | lost_separation |
| 501 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-22 | rejected | 0.636 vs 0.780 | 15/15/15 | lost_separation |
| 502 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.936 vs 0.468 | 12/9/12 | real_traffic_disagree |
| 503 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.907 vs 0.468 | 12/9/12 | real_traffic_disagree |
| 504 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.854 vs 0.468 | 12/9/12 | real_traffic_disagree |
| 505 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-22 | rejected | 0.644 vs 0.780 | 15/15/15 | lost_separation |
| 506 | WEATHER_FORECAST | 0x7dc9c9d5 | 2026-08-22 | rejected | 0.193 vs 0.494 | 11/10/12 | lost_separation |
| 507 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.984 vs 0.468 | 12/9/12 | real_traffic_disagree |
| 508 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.984 vs 0.468 | 12/9/12 | real_traffic_disagree |
| 509 | WEATHER_CHECK | 0x8b224783 | 2026-08-22 | rejected | 0.983 vs 0.468 | 12/9/12 | real_traffic_disagree |
| 510 | WEATHER_CHECK | 0x8b224783 | 2026-08-23 | active (champion) | 0.983 vs 0.468 | 12/9/12 | - |
| 511 | WEATHER_CHECK | 0x8b224783 | 2026-08-23 | rejected | 0.863 vs 0.984 | 8/8/8 | lost_separation |
| 512 | WEATHER_CHECK | 0x8b224783 | 2026-08-23 | rejected | 0.845 vs 0.983 | 7/7/7 | lost_separation |
| 513 | WEATHER_CHECK | 0x8b224783 | 2026-08-23 | rejected | 0.983 vs 0.984 | 8/8/8 | lost_separation |
| 514 | WEATHER_CHECK | 0x8b224783 | 2026-08-23 | rejected | 0.983 vs 0.984 | 10/10/10 | lost_separation |
| 515 | WEATHER_CHECK | 0x8b224783 | 2026-08-23 | rejected | 0.984 vs 0.984 | 5/5/5 | lost_separation |
| 516 | FACT_CHECK | 0x5d27fee6 | 2026-08-23 | rejected | 0.305 vs 0.489 | 10/13/13 | lost_ordering |
| 517 | FINANCIAL_DATA | 0xaabb93da | 2026-08-24 | rejected | - | - | eval_gave_up |
| 518 | WEATHER_FORECAST | 0x7dc9c9d5 | 2026-08-23 | rejected | 0.203 vs 0.456 | 12/11/13 | lost_separation |
| 519 | WEATHER_FORECAST | 0x7dc9c9d5 | 2026-08-23 | rejected | 0.358 vs 0.456 | 12/11/13 | lost_separation |
| 520 | WEATHER_FORECAST | 0x7dc9c9d5 | 2026-08-23 | rejected | 0.415 vs 0.456 | 12/11/13 | lost_separation |
| 521 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-23 | rejected | 0.554 vs 0.780 | 15/15/15 | lost_separation |
| 522 | ONCHAIN_TX_LOOKUP | 0xdde7b987 | 2026-08-23 | rejected | 0.195 vs 0.557 | 13/15/15 | lost_ordering |
| 523 | WEATHER_FORECAST | 0x7dc9c9d5 | 2026-08-23 | rejected | 0.415 vs 0.456 | 11/11/13 | lost_separation |
| 524 | AI_TEXT_DETECTION | 0x98ec4d72 | 2026-08-23 | superseded | 0.605 vs 0.506 | 15/15/15 | - |
| 525 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-23 | rejected | 0.376 vs 0.605 | 15/15/15 | lost_separation |
| 526 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-23 | superseded | 0.912 vs 0.605 | 15/15/15 | - |
| 527 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-23 | superseded | 0.924 vs 0.912 | 15/15/15 | - |
| 528 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-23 | rejected | 0.761 vs 0.960 | 32/32/32 | lost_separation |
| 529 | ONCHAIN_TX_LOOKUP | 0xcd0a2370 | 2026-08-23 | rejected | 0.351 vs 0.557 | 13/15/15 | lost_ordering |
| 530 | WEATHER_FORECAST | 0x7dc9c9d5 | 2026-08-23 | rejected | 0.512 vs 0.456 | 11/11/13 | real_traffic_disagree |
| 531 | ONCHAIN_TX_LOOKUP | 0x98ec4d72 | 2026-08-23 | rejected | 0.491 vs 0.557 | 15/15/15 | lost_separation |
| 532 | ONCHAIN_TX_LOOKUP | 0xcd0a2370 | 2026-08-23 | rejected | 0.576 vs 0.557 | 15/15/15 | real_traffic_disagree |
| 533 | WEATHER_FORECAST | 0x7dc9c9d5 | 2026-08-23 | superseded | 0.472 vs 0.424 | 13/12/14 | - |
| 534 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-23 | rejected | 0.419 vs 0.981 | 6/14/14 | lost_ordering |
| 535 | AI_TEXT_DETECTION | 0x98ec4d72 | 2026-08-23 | rejected | 0.893 vs 0.924 | 15/15/15 | lost_separation |
| 536 | WEATHER_FORECAST | 0x8b224783 | 2026-08-23 | rejected | 0.717 vs 0.472 | 12/13/14 | lost_ordering |
| 537 | WEATHER_FORECAST | 0x8b224783 | 2026-08-23 | rejected | 0.717 vs 0.472 | 12/13/14 | lost_ordering |
| 538 | WEATHER_FORECAST | 0x8b224783 | 2026-08-23 | rejected | 0.401 vs 0.472 | 12/13/14 | lost_ordering |
| 539 | WEATHER_FORECAST | 0x8b224783 | 2026-08-23 | rejected | 0.387 vs 0.472 | 12/13/14 | lost_ordering |
| 540 | WEATHER_FORECAST | 0x8b224783 | 2026-08-23 | rejected | 0.424 vs 0.472 | 12/13/14 | lost_ordering |
| 541 | WEATHER_FORECAST | 0x8b224783 | 2026-08-23 | rejected | 0.424 vs 0.472 | 12/13/14 | lost_ordering |
| 542 | WEATHER_FORECAST | 0x8b224783 | 2026-08-23 | rejected | 0.424 vs 0.472 | 12/13/14 | lost_ordering |
| 543 | WEATHER_FORECAST | 0x8b224783 | 2026-08-23 | rejected | 0.423 vs 0.472 | 12/13/14 | lost_ordering |
| 544 | ONCHAIN_TX_LOOKUP | 0xcd0a2370 | 2026-08-23 | superseded | 0.565 vs 0.557 | 15/15/15 | - |
| 545 | WEATHER_FORECAST | 0x8b224783 | 2026-08-23 | rejected | 0.783 vs 0.472 | 12/13/14 | lost_ordering |
| 546 | WEATHER_FORECAST | 0x8b224783 | 2026-08-23 | rejected | 0.752 vs 0.472 | 12/13/14 | lost_ordering |
| 547 | WEATHER_FORECAST | 0x8b224783 | 2026-08-23 | rejected | 0.614 vs 0.409 | 6/7/8 | lost_ordering |
| 548 | ONCHAIN_TX_LOOKUP | 0x8b224783 | 2026-08-23 | rejected | 0.483 vs 0.565 | 15/15/15 | lost_separation |
| 549 | WEATHER_FORECAST | 0x8b224783 | 2026-08-23 | rejected | 0.801 vs 0.506 | 15/14/15 | real_traffic_disagree |
| 550 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-23 | rejected | 0.638 vs 0.982 | 15/15/15 | lost_separation |
| 551 | ONCHAIN_TX_LOOKUP | 0xdde7b987 | 2026-08-23 | superseded | 0.597 vs 0.565 | 15/15/15 | - |
| 552 | CONTENT_EXTRACTION | 0xd4c73e99 | 2026-08-23 | superseded | 0.932 vs 0.717 | 15/15/15 | - |
| 553 | IP_GEOLOCATION | 0xd4c73e99 | 2026-08-23 | rejected | 0.415 vs 0.493 | 12/13/15 | lost_ordering |
| 554 | NEWS_HEADLINES | 0xd4c73e99 | 2026-08-23 | rejected | 0.609 vs 0.797 | 32/32/32 | lost_separation |
| 555 | ACADEMIC_SEARCH | 0xd4c73e99 | 2026-08-23 | superseded | 0.542 vs 0.467 | 7/7/11 | - |
| 556 | LANGUAGE_TRANSLATION | 0xd4c73e99 | 2026-08-23 | rejected | 0.295 vs 0.598 | 15/15/15 | lost_separation |
| 557 | CONTENT_EXTRACTION | 0xd4c73e99 | 2026-08-23 | rejected | 0.618 vs 0.932 | 15/15/15 | lost_separation |
| 558 | CVE_LOOKUP | 0x1691565c | 2026-08-23 | rejected | 0.769 vs 0.966 | 15/15/15 | lost_separation |
| 559 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-23 | rejected | 0.594 vs 0.982 | 9/15/15 | lost_ordering |
| 560 | CONTENT_EXTRACTION | 0xd4c73e99 | 2026-08-23 | superseded | 1.000 vs 0.932 | 15/15/15 | - |
| 561 | SSL_VERIFICATION | 0xd4c73e99 | 2026-08-23 | rejected | 0.520 vs 0.545 | 8/9/10 | lost_ordering |
| 562 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-23 | rejected | 0.703 vs 0.780 | 15/15/15 | lost_separation |
| 563 | CVE_LOOKUP | 0x1691565c | 2026-08-23 | rejected | 0.884 vs 0.966 | 15/15/15 | lost_separation |
| 564 | SSL_VERIFICATION | 0xd4c73e99 | 2026-08-23 | superseded | 0.520 vs 0.477 | 8/8/10 | - |
| 565 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-23 | rejected | 0.659 vs 0.982 | 10/15/15 | lost_ordering |
| 566 | NEWS_HEADLINES | 0xd4c73e99 | 2026-08-23 | superseded | 0.935 vs 0.797 | 32/32/32 | - |
| 567 | CONTENT_VERIFICATION | 0xd4c73e99 | 2026-08-23 | superseded | 0.866 vs 0.688 | 15/15/15 | - |
| 568 | MEDIA_AUTHENTICITY_CHECK | 0xd4c73e99 | 2026-08-23 | superseded | 0.833 vs 0.733 | 6/6/6 | - |
| 569 | VIDEO_VERIFICATION | 0xd4c73e99 | 2026-08-23 | superseded | 0.835 vs 0.736 | 6/6/6 | - |
| 570 | TEXT_AUTHENTICITY_CHECK | 0xd4c73e99 | 2026-08-23 | rejected | 0.231 vs 0.388 | 12/13/15 | lost_ordering |
| 571 | TEXT_CLASSIFICATION | 0xd4c73e99 | 2026-08-23 | superseded | 1.000 vs 0.768 | 15/15/15 | - |
| 572 | DEEPFAKE_DETECTION | 0xd4c73e99 | 2026-08-23 | superseded | 1.000 vs 0.769 | 6/6/6 | - |
| 573 | LANGUAGE_TRANSLATION | 0xd4c73e99 | 2026-08-23 | rejected | 0.543 vs 0.598 | 15/15/15 | lost_separation |
| 574 | RESEARCH_SYNTHESIS | 0xd4c73e99 | 2026-08-23 | superseded | 0.935 vs 0.793 | 32/32/32 | - |
| 575 | TWITTER_SEARCH | 0xd4c73e99 | 2026-08-23 | superseded | 0.935 vs 0.793 | 32/32/32 | - |
| 576 | AI_TEXT_DETECTION | 0xd4c73e99 | 2026-08-23 | rejected | 0.865 vs 0.924 | 15/15/15 | lost_separation |
| 577 | IP_GEOLOCATION | 0xd4c73e99 | 2026-08-23 | superseded | 0.513 vs 0.493 | 14/13/15 | - |
| 578 | ACADEMIC_SEARCH | 0xd4c73e99 | 2026-08-23 | superseded | 0.636 vs 0.542 | 7/7/11 | - |
| 579 | FACT_CHECK | 0xd4c73e99 | 2026-08-23 | superseded | 0.742 vs 0.423 | 15/14/15 | - |
| 580 | SENTIMENT_ANALYSIS | 0xd4c73e99 | 2026-08-23 | superseded | 1.000 vs 0.985 | 15/15/15 | - |
| 581 | GAME_RESULT | 0xd4c73e99 | 2026-08-23 | rejected | 0.425 vs 0.742 | 14/14/14 | lost_separation |
| 582 | SPORTS_SCORE | 0xd4c73e99 | 2026-08-23 | rejected | 0.501 vs 0.674 | 13/14/14 | lost_ordering |
| 583 | CURRENCY_EXCHANGE | 0xd4c73e99 | 2026-08-23 | rejected | 0.742 vs 0.863 | 15/15/15 | lost_separation |
| 584 | STOCK_PRICE | 0xd4c73e99 | 2026-08-23 | rejected | 0.473 vs 0.763 | 10/15/15 | lost_ordering |
| 585 | TVL_LOOKUP | 0xd4c73e99 | 2026-08-23 | rejected | 0.335 vs 0.681 | 14/15/15 | lost_ordering |
| 586 | GAS_PRICE | 0xd4c73e99 | 2026-08-23 | rejected | 0.411 vs 0.686 | 14/14/14 | lost_separation |
| 587 | TOKEN_HOLDER_COUNT | 0xd4c73e99 | 2026-08-23 | superseded | 0.816 vs 0.631 | 13/13/13 | - |
| 588 | WALLET_BALANCE_CHECK | 0xd4c73e99 | 2026-08-23 | rejected | 0.598 vs 0.665 | 7/10/10 | lost_ordering |
| 589 | ONCHAIN_TX_LOOKUP | 0xd4c73e99 | 2026-08-23 | rejected | 0.542 vs 0.597 | 14/15/15 | lost_ordering |
| 590 | FRAUD_DETECTION | 0xd4c73e99 | 2026-08-23 | rejected | 0.868 vs 0.780 | 15/15/15 | real_traffic_disagree |
| 591 | URL_SCAN | 0xd4c73e99 | 2026-08-23 | rejected | 0.813 vs 0.948 | 15/15/15 | lost_separation |
| 592 | CVE_LOOKUP | 0xd4c73e99 | 2026-08-23 | rejected | 0.539 vs 0.966 | 14/15/15 | lost_ordering |
| 593 | ONCHAIN_TX_LOOKUP | 0xb3fb14fe | 2026-08-23 | rejected | 0.180 vs 0.597 | 11/15/15 | lost_ordering |
| 594 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-23 | rejected | 0.741 vs 0.780 | 15/15/15 | lost_separation |
| 595 | ONCHAIN_TX_LOOKUP | 0xb3fb14fe | 2026-08-23 | rejected | 0.118 vs 0.597 | 11/15/15 | weak_margin |
| 596 | FINANCIAL_DATA | 0xaabb93da | 2026-08-24 | rejected | - | - | eval_gave_up |
| 597 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-24 | rejected | 0.673 vs 0.780 | 15/15/15 | lost_separation |
| 598 | TVL_LOOKUP | 0xd4c73e99 | 2026-08-24 | rejected | 0.538 vs 0.690 | 14/15/15 | lost_ordering |
| 599 | ONCHAIN_TX_LOOKUP | 0x8b224783 | 2026-08-24 | rejected | 0.470 vs 0.792 | 8/15/15 | lost_ordering |
| 600 | ONCHAIN_TX_LOOKUP | 0x8b224783 | 2026-08-24 | rejected | 0.485 vs 0.792 | 12/15/15 | lost_ordering |
| 601 | GAS_PRICE | 0xd4c73e99 | 2026-08-24 | rejected | 0.424 vs 0.658 | 15/15/15 | lost_separation |
| 602 | STOCK_PRICE | 0xd4c73e99 | 2026-08-23 | rejected | 0.473 vs 0.763 | 10/15/15 | lost_ordering |
| 603 | CURRENCY_EXCHANGE | 0xd4c73e99 | 2026-08-23 | rejected | 0.767 vs 0.863 | 15/15/15 | lost_separation |
| 604 | WALLET_BALANCE_CHECK | 0xd4c73e99 | 2026-08-23 | rejected | 0.498 vs 0.665 | 6/10/10 | lost_ordering |
| 605 | ONCHAIN_TX_LOOKUP | 0xd4c73e99 | 2026-08-23 | rejected | 0.447 vs 0.597 | 14/15/15 | lost_ordering |
| 606 | SPORTS_SCORE | 0xd4c73e99 | 2026-08-23 | rejected | 0.502 vs 0.674 | 13/14/14 | lost_ordering |
| 607 | TOKEN_HOLDER_COUNT | 0xd4c73e99 | 2026-08-23 | rejected | 0.818 vs 0.816 | 13/13/13 | self_match_low |
| 608 | FRAUD_DETECTION | 0xd4c73e99 | 2026-08-23 | rejected | 1.000 vs 0.780 | 15/15/15 | real_traffic_disagree |
| 609 | URL_SCAN | 0xd4c73e99 | 2026-08-23 | rejected | 0.811 vs 0.948 | 15/15/15 | lost_separation |
| 610 | AI_TEXT_DETECTION | 0xd4c73e99 | 2026-08-23 | rejected | 0.865 vs 0.924 | 15/15/15 | lost_separation |
| 611 | CVE_LOOKUP | 0xd4c73e99 | 2026-08-23 | rejected | 0.539 vs 0.966 | 14/15/15 | lost_ordering |
| 612 | LANGUAGE_TRANSLATION | 0xd4c73e99 | 2026-08-23 | rejected | 0.543 vs 0.598 | 15/15/15 | lost_separation |
| 613 | TEXT_AUTHENTICITY_CHECK | 0xd4c73e99 | 2026-08-23 | superseded | 0.404 vs 0.388 | 14/13/15 | - |
| 614 | WEATHER_CHECK | 0xd4c73e99 | 2026-08-23 | rejected | 0.999 vs 0.982 | 10/10/10 | time_budget |
| 615 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-23 | rejected | 0.644 vs 0.780 | 15/15/15 | lost_separation |
| 616 | ONCHAIN_TX_LOOKUP | 0xb3fb14fe | 2026-08-23 | rejected | 0.438 vs 0.597 | 14/15/15 | lost_ordering |
| 617 | ONCHAIN_TX_LOOKUP | 0xcd0a2370 | 2026-08-23 | superseded | 0.619 vs 0.597 | 15/15/15 | - |
| 618 | FACT_CHECK | 0x8b224783 | 2026-08-24 | rejected | 0.987 vs 0.988 | 6/6/6 | lost_separation |
| 619 | MEDIA_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-24 | rejected | 0.988 vs 0.991 | 6/6/6 | lost_separation |
| 620 | VIDEO_VERIFICATION | 0x8b224783 | 2026-08-24 | rejected | 0.988 vs 0.992 | 6/6/6 | lost_separation |
| 621 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-23 | rejected | 0.673 vs 0.780 | 15/15/15 | lost_separation |
| 622 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-23 | rejected | 0.656 vs 0.780 | 15/15/15 | lost_separation |
| 623 | FACT_CHECK | 0x8b224783 | 2026-08-23 | superseded | 0.857 vs 0.742 | 15/15/15 | - |
| 624 | MEDIA_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-23 | superseded | 0.991 vs 0.833 | 6/6/6 | - |
| 625 | VIDEO_VERIFICATION | 0x8b224783 | 2026-08-23 | superseded | 0.992 vs 0.835 | 6/6/6 | - |
| 626 | CONTENT_VERIFICATION | 0x8b224783 | 2026-08-24 | superseded | 0.990 vs 0.866 | 15/15/15 | - |
| 627 | RESEARCH_SYNTHESIS | 0x8b224783 | 2026-08-24 | active (champion) | 0.992 vs 0.935 | 32/32/32 | - |
| 628 | TWITTER_SEARCH | 0x8b224783 | 2026-08-24 | superseded | 0.992 vs 0.935 | 32/32/32 | - |
| 629 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-24 | rejected | 0.446 vs 0.780 | 15/15/15 | lost_separation |
| 630 | IP_GEOLOCATION | 0x8b224783 | 2026-08-24 | active (champion) | 0.857 vs 0.513 | 15/14/15 | - |
| 631 | SSL_VERIFICATION | 0x8b224783 | 2026-08-24 | active (champion) | 0.899 vs 0.536 | 11/9/11 | - |
| 632 | ACADEMIC_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.631 vs 0.636 | 7/7/11 | lost_separation |
| 633 | ONCHAIN_TX_LOOKUP | 0x8b224783 | 2026-08-24 | rejected | 0.596 vs 0.619 | 15/15/15 | lost_separation |
| 634 | TOKEN_HOLDER_COUNT | 0x8b224783 | 2026-08-24 | superseded | 0.990 vs 0.816 | 13/13/13 | - |
| 635 | NEWS_HEADLINES | 0x8b224783 | 2026-08-24 | active (champion) | 0.994 vs 0.932 | 15/15/15 | - |
| 636 | WEATHER_FORECAST | 0x8b224783 | 2026-08-24 | superseded | 0.530 vs 0.506 | 15/14/15 | - |
| 637 | DEEPFAKE_DETECTION | 0x8b224783 | 2026-08-24 | rejected | 0.998 vs 1.000 | 6/6/6 | lost_separation |
| 638 | SENTIMENT_ANALYSIS | 0x8b224783 | 2026-08-24 | rejected | 0.999 vs 1.000 | 15/15/15 | lost_separation |
| 639 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-24 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 640 | TEXT_CLASSIFICATION | 0x8b224783 | 2026-08-24 | rejected | 0.799 vs 1.000 | 15/15/15 | lost_separation |
| 641 | ACADEMIC_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.631 vs 0.636 | 7/7/11 | lost_separation |
| 642 | ONCHAIN_TX_LOOKUP | 0x8b224783 | 2026-08-24 | active (champion) | 0.792 vs 0.619 | 15/15/15 | - |
| 643 | TOKEN_HOLDER_COUNT | 0x8b224783 | 2026-08-24 | rejected | 0.839 vs 0.990 | 13/13/13 | lost_separation |
| 644 | NEWS_HEADLINES | 0x8b224783 | 2026-08-24 | rejected | 0.994 vs 0.994 | 15/15/15 | lost_separation |
| 645 | DEEPFAKE_DETECTION | 0x8b224783 | 2026-08-24 | active (champion) | 1.000 vs 1.000 | 6/6/6 | - |
| 646 | SENTIMENT_ANALYSIS | 0x8b224783 | 2026-08-24 | active (champion) | 1.000 vs 1.000 | 15/15/15 | - |
| 647 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-24 | rejected | 0.800 vs 1.000 | 12/15/15 | lost_ordering |
| 648 | TEXT_CLASSIFICATION | 0x8b224783 | 2026-08-24 | rejected | 0.933 vs 1.000 | 14/15/15 | lost_ordering |
| 649 | ACADEMIC_SEARCH | 0x39d2bae5 | 2026-08-24 | rejected | 0.474 vs 0.636 | 7/7/11 | lost_separation |
| 650 | TEXT_AUTHENTICITY_CHECK | 0x39d2bae5 | 2026-08-24 | rejected | 0.425 vs 0.404 | 12/14/15 | lost_ordering |
| 651 | WEATHER_FORECAST | 0x39d2bae5 | 2026-08-24 | rejected | 0.431 vs 0.530 | 15/15/15 | lost_separation |
| 652 | ONCHAIN_TX_LOOKUP | 0x39d2bae5 | 2026-08-24 | rejected | 0.386 vs 0.792 | 11/15/15 | lost_ordering |
| 653 | CHAT_COMPLETION | 0x39d2bae5 | 2026-08-24 | rejected | 0.845 vs 0.572 | 32/32/32 | real_traffic_disagree |
| 654 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-24 | rejected | 0.463 vs 0.404 | 13/14/15 | lost_ordering |
| 655 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-24 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 656 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-24 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 657 | TEXT_CLASSIFICATION | 0x8b224783 | 2026-08-24 | rejected | 0.470 vs 1.000 | 15/15/15 | lost_separation |
| 658 | TEXT_CLASSIFICATION | 0x8b224783 | 2026-08-24 | rejected | 0.339 vs 1.000 | 15/15/15 | lost_separation |
| 659 | ACADEMIC_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.610 vs 0.680 | 9/9/13 | lost_separation |
| 660 | ACADEMIC_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.459 vs 0.680 | 9/9/13 | lost_separation |
| 661 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-24 | rejected | - | - | hash_mismatch |
| 662 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-24 | rejected | 0.715 vs 0.986 | 15/15/15 | lost_separation |
| 663 | ACADEMIC_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.504 vs 0.680 | 9/9/13 | lost_separation |
| 664 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-24 | rejected | 0.388 vs 0.404 | 13/14/15 | lost_ordering |
| 665 | ONCHAIN_TX_LOOKUP | 0x89fa0983 | 2026-08-24 | rejected | 0.217 vs 0.742 | 11/12/12 | lost_ordering |
| 666 | WEATHER_FORECAST | 0x89fa0983 | 2026-08-24 | rejected | 0.265 vs 0.596 | 13/15/15 | lost_ordering |
| 667 | WEATHER_CHECK | 0x89fa0983 | 2026-08-24 | rejected | 0.285 vs 0.983 | 9/9/9 | lost_separation |
| 668 | NEWS_SEARCH | 0x89fa0983 | 2026-08-24 | rejected | 0.253 vs 0.890 | 26/32/32 | lost_ordering |
| 669 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-24 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 670 | TEXT_CLASSIFICATION | 0x8b224783 | 2026-08-24 | rejected | 0.867 vs 1.000 | 13/15/15 | lost_ordering |
| 671 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-24 | rejected | 0.733 vs 1.000 | 11/15/15 | lost_ordering |
| 672 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-24 | rejected | 0.434 vs 0.780 | 15/15/15 | lost_separation |
| 673 | ACADEMIC_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.467 vs 0.636 | 7/7/11 | lost_separation |
| 674 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-24 | rejected | 0.388 vs 0.404 | 13/14/15 | lost_ordering |
| 675 | TEXT_AUTHENTICITY_CHECK | 0x39d2bae5 | 2026-08-24 | rejected | 0.412 vs 0.404 | 12/14/15 | lost_ordering |
| 676 | WEATHER_FORECAST | 0x39d2bae5 | 2026-08-24 | rejected | 0.462 vs 0.596 | 15/15/15 | lost_separation |
| 677 | ACADEMIC_SEARCH | 0x39d2bae5 | 2026-08-24 | rejected | 0.408 vs 0.636 | 7/7/11 | lost_separation |
| 678 | ONCHAIN_TX_LOOKUP | 0x39d2bae5 | 2026-08-24 | rejected | 0.387 vs 0.792 | 11/15/15 | lost_ordering |
| 679 | TEXT_AUTHENTICITY_CHECK | 0x39d2bae5 | 2026-08-24 | rejected | 0.412 vs 0.404 | 12/14/15 | lost_ordering |
| 680 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-24 | rejected | 0.333 vs 0.404 | 12/14/15 | lost_ordering |
| 681 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-24 | rejected | 0.267 vs 0.404 | 12/14/15 | lost_ordering |
| 682 | ACADEMIC_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.545 vs 0.636 | 6/7/11 | lost_ordering |
| 683 | ACADEMIC_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.545 vs 0.636 | 6/7/11 | lost_ordering |
| 684 | FACT_CHECK | 0xbea5a23d | 2026-08-24 | rejected | 0.451 vs 0.923 | 14/15/15 | lost_ordering |
| 685 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-24 | rejected | - | - | load_failed |
| 686 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-24 | rejected | 0.737 vs 1.000 | 12/15/15 | lost_ordering |
| 687 | TEXT_CLASSIFICATION | 0x8b224783 | 2026-08-24 | active (champion) | 1.000 vs 1.000 | 15/15/15 | - |
| 688 | ACADEMIC_SEARCH | 0x8b224783 | 2026-08-24 | active (champion) | 0.680 vs 0.562 | 9/9/13 | - |
| 689 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-24 | rejected | 0.462 vs 0.404 | 13/14/15 | lost_ordering |
| 690 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-24 | rejected | 0.709 vs 0.780 | 15/15/15 | lost_separation |
| 691 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-24 | rejected | 0.519 vs 0.404 | 13/14/15 | lost_ordering |
| 692 | ACADEMIC_SEARCH | 0x8b224783 | 2026-08-24 | rejected | 0.573 vs 0.636 | 7/7/11 | lost_separation |
| 693 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-24 | rejected | 0.712 vs 0.780 | 15/15/15 | lost_separation |
| 694 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-24 | rejected | 0.654 vs 0.780 | 15/15/15 | lost_separation |
| 695 | CVE_LOOKUP | 0x1691565c | 2026-08-24 | rejected | 0.718 vs 0.945 | 15/15/15 | lost_separation |
| 696 | CVE_LOOKUP | 0x1691565c | 2026-08-24 | superseded | 0.948 vs 0.945 | 15/15/15 | - |
| 697 | URL_SCAN | 0xd12c6e82 | 2026-08-24 | rejected | 0.677 vs 0.948 | 14/15/15 | lost_ordering |
| 698 | URL_SCAN | 0xd12c6e82 | 2026-08-24 | rejected | 0.726 vs 0.948 | 14/15/15 | lost_ordering |
| 699 | URL_SCAN | 0xd12c6e82 | 2026-08-24 | rejected | 0.726 vs 0.948 | 14/15/15 | lost_ordering |
| 700 | URL_SCAN | 0xd12c6e82 | 2026-08-24 | rejected | 0.726 vs 0.948 | 14/15/15 | lost_ordering |
| 701 | URL_SCAN | 0xd12c6e82 | 2026-08-24 | rejected | 0.598 vs 0.948 | 14/15/15 | lost_ordering |
| 702 | AI_TEXT_DETECTION | 0x98ec4d72 | 2026-08-24 | rejected | 0.897 vs 0.924 | 15/15/15 | lost_separation |
| 703 | URL_SCAN | 0xd12c6e82 | 2026-08-24 | rejected | 0.726 vs 0.948 | 14/15/15 | lost_ordering |
| 704 | ONCHAIN_TX_LOOKUP | 0xb3fb14fe | 2026-08-24 | rejected | 0.616 vs 0.661 | 9/9/9 | lost_separation |
| 705 | URL_SCAN | 0xd12c6e82 | 2026-08-24 | rejected | 0.497 vs 0.948 | 14/15/15 | lost_ordering |
| 706 | TWITTER_SEARCH | 0xd4c73e99 | 2026-08-24 | rejected | 0.935 vs 0.992 | 32/32/32 | lost_separation |
| 707 | URL_SCAN | 0xd12c6e82 | 2026-08-24 | rejected | 0.724 vs 0.948 | 14/15/15 | lost_ordering |
| 708 | ONCHAIN_TX_LOOKUP | 0xb3fb14fe | 2026-08-24 | rejected | 0.581 vs 0.720 | 11/11/11 | lost_separation |
| 709 | URL_SCAN | 0xd12c6e82 | 2026-08-24 | rejected | 0.306 vs 0.948 | 13/15/15 | lost_ordering |
| 710 | ONCHAIN_TX_LOOKUP | 0xdde7b987 | 2026-08-24 | rejected | 0.529 vs 0.792 | 15/15/15 | lost_separation |
| 711 | TEXT_AUTHENTICITY_CHECK | 0xd12c6e82 | 2026-08-24 | rejected | 0.337 vs 0.404 | 10/14/15 | lost_ordering |
| 712 | ACADEMIC_SEARCH | 0xd12c6e82 | 2026-08-24 | rejected | 0.528 vs 0.680 | 8/9/13 | lost_ordering |
| 713 | AI_TEXT_DETECTION | 0x98ec4d72 | 2026-08-24 | rejected | 0.897 vs 0.924 | 15/15/15 | lost_separation |
| 714 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-24 | rejected | 0.658 vs 0.780 | 15/15/15 | lost_separation |
| 715 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-24 | rejected | 0.658 vs 0.780 | 15/15/15 | lost_separation |
| 716 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-24 | rejected | 0.658 vs 0.780 | 15/15/15 | lost_separation |
| 717 | STORM_ALERT | 0xd4c73e99 | 2026-08-24 | rejected | 0.626 vs 0.859 | 12/14/15 | lost_ordering |
| 718 | DEEPFAKE_DETECTION | 0xd4c73e99 | 2026-08-24 | rejected | 1.000 vs 1.000 | 6/6/6 | lost_separation |
| 719 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.587 vs 0.659 | 13/14/15 | lost_ordering |
| 720 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.528 vs 0.404 | 13/14/15 | lost_ordering |
| 721 | CVE_LOOKUP | 0x8b224783 | 2026-08-25 | superseded | 0.989 vs 0.948 | 15/15/15 | - |
| 722 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 723 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 724 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 725 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 15/15/15 | lost_separation |
| 726 | FACT_CHECK | 0xbea5a23d | 2026-08-25 | rejected | 0.247 vs 0.923 | 15/15/15 | lost_separation |
| 727 | CVE_LOOKUP | 0x236891fe | 2026-08-25 | rejected | 0.341 vs 0.719 | 11/10/11 | lost_separation |
| 728 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 729 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 730 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 731 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.392 vs 0.659 | 13/14/15 | lost_ordering |
| 732 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.447 vs 0.404 | 13/14/15 | lost_ordering |
| 733 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 734 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 735 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 736 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.601 vs 1.000 | 15/15/15 | lost_separation |
| 737 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.384 vs 0.404 | 13/14/15 | lost_ordering |
| 738 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.383 vs 0.404 | 12/14/15 | lost_ordering |
| 739 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.449 vs 0.404 | 13/14/15 | lost_ordering |
| 740 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.322 vs 0.404 | 12/14/15 | lost_ordering |
| 741 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 742 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 743 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 744 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.799 vs 1.000 | 15/15/15 | lost_separation |
| 745 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.799 vs 1.000 | 15/15/15 | lost_separation |
| 746 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.799 vs 1.000 | 15/15/15 | lost_separation |
| 747 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 748 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 749 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 750 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 751 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 752 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 753 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 754 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 755 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 756 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 757 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.799 vs 1.000 | 15/15/15 | lost_separation |
| 758 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | -0.097 vs 0.440 | 6/8/9 | weak_margin |
| 759 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.118 vs 0.132 | 6/7/8 | weak_margin |
| 760 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.135 vs 1.000 | 15/15/15 | weak_margin |
| 761 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.268 vs 1.000 | 15/15/15 | lost_separation |
| 762 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.268 vs 1.000 | 15/15/15 | lost_separation |
| 763 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 15/15/15 | lost_separation |
| 764 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 765 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | -0.225 vs 0.493 | 6/7/8 | weak_margin |
| 766 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.009 vs 0.494 | 6/7/8 | weak_margin |
| 767 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | -0.164 vs 0.538 | 8/10/11 | weak_margin |
| 768 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.104 vs 0.494 | 8/9/10 | weak_margin |
| 769 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.566 vs 0.659 | 12/14/15 | lost_ordering |
| 770 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.318 vs 0.494 | 5/5/6 | lost_separation |
| 771 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.018 vs 0.494 | 6/7/8 | weak_margin |
| 772 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.720 vs 0.549 | 7/8/9 | lost_ordering |
| 773 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 15/15/15 | lost_separation |
| 774 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 15/15/15 | lost_separation |
| 775 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.733 vs 1.000 | 14/15/15 | lost_ordering |
| 776 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.268 vs 1.000 | 15/15/15 | lost_separation |
| 777 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.106 vs 0.591 | 8/9/10 | weak_margin |
| 778 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.014 vs 0.593 | 8/9/10 | weak_margin |
| 779 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 15/15/15 | lost_separation |
| 780 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.268 vs 1.000 | 15/15/15 | lost_separation |
| 781 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 782 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.268 vs 1.000 | 15/15/15 | lost_separation |
| 783 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 15/15/15 | lost_separation |
| 784 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 15/15/15 | lost_separation |
| 785 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.268 vs 1.000 | 15/15/15 | lost_separation |
| 786 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 15/15/15 | lost_separation |
| 787 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.106 vs 0.593 | 8/9/10 | weak_margin |
| 788 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.008 vs 0.494 | 6/7/8 | weak_margin |
| 789 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.110 vs 0.494 | 8/9/10 | weak_margin |
| 790 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | -0.157 vs 0.188 | 8/10/11 | weak_margin |
| 791 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.534 vs 1.000 | 15/15/15 | lost_separation |
| 792 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.268 vs 1.000 | 15/15/15 | lost_separation |
| 793 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.268 vs 1.000 | 15/15/15 | lost_separation |
| 794 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.401 vs 1.000 | 15/15/15 | lost_separation |
| 795 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 796 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 797 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 798 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 799 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 800 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 801 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 802 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 803 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.799 vs 1.000 | 15/15/15 | lost_separation |
| 804 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.857 vs 1.000 | 15/15/15 | lost_separation |
| 805 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.795 vs 1.000 | 15/15/15 | lost_separation |
| 806 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.666 vs 1.000 | 15/15/15 | lost_separation |
| 807 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.852 vs 1.000 | 15/15/15 | lost_separation |
| 808 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.802 vs 1.000 | 15/15/15 | lost_separation |
| 809 | WALLET_BALANCE_CHECK | 0xdde7b987 | 2026-08-25 | superseded | 0.738 vs 0.665 | 10/10/10 | - |
| 810 | ONCHAIN_TX_LOOKUP | 0xdde7b987 | 2026-08-25 | rejected | 0.755 vs 0.792 | 15/15/15 | lost_separation |
| 811 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.236 vs 0.659 | 13/14/15 | lost_ordering |
| 812 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.290 vs 0.659 | 13/14/15 | lost_ordering |
| 813 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.295 vs 0.659 | 13/14/15 | lost_ordering |
| 814 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.304 vs 0.659 | 13/14/15 | lost_ordering |
| 815 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.201 vs 0.659 | 13/14/15 | lost_ordering |
| 816 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.206 vs 0.659 | 13/14/15 | lost_ordering |
| 817 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.199 vs 0.659 | 13/14/15 | lost_ordering |
| 818 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.212 vs 0.659 | 13/14/15 | lost_ordering |
| 819 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.209 vs 0.404 | 13/14/15 | lost_ordering |
| 820 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.309 vs 0.659 | 13/14/15 | lost_ordering |
| 821 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.160 vs 0.439 | 9/8/9 | lost_separation |
| 822 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.167 vs 0.659 | 12/14/15 | lost_ordering |
| 823 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.209 vs 0.404 | 13/14/15 | lost_ordering |
| 824 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.206 vs 0.404 | 13/14/15 | lost_ordering |
| 825 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.837 vs 1.000 | 15/15/15 | lost_separation |
| 826 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.833 vs 1.000 | 15/15/15 | lost_separation |
| 827 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.841 vs 1.000 | 15/15/15 | lost_separation |
| 828 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.801 vs 1.000 | 13/15/15 | lost_ordering |
| 829 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-25 | rejected | 0.658 vs 0.780 | 15/15/15 | lost_separation |
| 830 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.265 vs 0.659 | 14/14/15 | lost_separation |
| 831 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.276 vs 0.659 | 14/14/15 | lost_separation |
| 832 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.281 vs 0.659 | 14/14/15 | lost_separation |
| 833 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.264 vs 0.404 | 14/14/15 | lost_separation |
| 834 | FINANCIAL_DATA | 0x9cfd6ba3 | 2026-08-25 | rejected | 0.326 vs 0.858 | 12/14/15 | lost_ordering |
| 835 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.317 vs 0.659 | 12/14/15 | lost_ordering |
| 836 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.313 vs 0.659 | 12/14/15 | lost_ordering |
| 837 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.028 vs 0.493 | 8/9/10 | weak_margin |
| 838 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.300 vs 0.659 | 12/14/15 | lost_ordering |
| 839 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 840 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 841 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.848 vs 1.000 | 15/15/15 | lost_separation |
| 842 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.798 vs 1.000 | 15/15/15 | lost_separation |
| 843 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.309 vs 0.659 | 13/14/15 | lost_ordering |
| 844 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.259 vs 0.659 | 10/14/15 | lost_ordering |
| 845 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.260 vs 0.659 | 11/14/15 | lost_ordering |
| 846 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.079 vs 0.659 | 12/14/15 | weak_margin |
| 847 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.326 vs 0.659 | 14/14/15 | lost_separation |
| 848 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.506 vs 0.659 | 14/14/15 | lost_separation |
| 849 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.528 vs 0.659 | 14/14/15 | lost_separation |
| 850 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | superseded | 0.659 vs 0.404 | 14/14/15 | - |
| 851 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.319 vs 0.659 | 14/14/15 | lost_separation |
| 852 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.380 vs 0.659 | 12/14/15 | lost_ordering |
| 853 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.506 vs 0.659 | 14/14/15 | lost_separation |
| 854 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.506 vs 0.659 | 14/14/15 | lost_separation |
| 855 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.508 vs 0.659 | 15/14/15 | lost_separation |
| 856 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-25 | rejected | 0.506 vs 0.659 | 14/14/15 | lost_separation |
| 857 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 858 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 859 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 860 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.799 vs 1.000 | 15/15/15 | lost_separation |
| 861 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 862 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 863 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 864 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 865 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 866 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 867 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 868 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 869 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 870 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.667 vs 1.000 | 14/15/15 | lost_ordering |
| 871 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 872 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.799 vs 1.000 | 14/15/15 | lost_ordering |
| 873 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.999 vs 1.000 | 15/15/15 | lost_separation |
| 874 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 875 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 876 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 877 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 878 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 879 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 880 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.932 vs 1.000 | 15/15/15 | lost_separation |
| 881 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 882 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 12/15/15 | lost_ordering |
| 883 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.666 vs 1.000 | 15/15/15 | lost_separation |
| 884 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.400 vs 1.000 | 12/15/15 | lost_ordering |
| 885 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 12/15/15 | lost_ordering |
| 886 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.400 vs 1.000 | 12/15/15 | lost_ordering |
| 887 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 888 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 889 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.400 vs 1.000 | 12/15/15 | lost_ordering |
| 890 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 12/15/15 | lost_ordering |
| 891 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 12/15/15 | lost_ordering |
| 892 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.400 vs 1.000 | 12/15/15 | lost_ordering |
| 893 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 12/15/15 | lost_ordering |
| 894 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 12/15/15 | lost_ordering |
| 895 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.467 vs 1.000 | 12/15/15 | lost_ordering |
| 896 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 897 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 898 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.932 vs 1.000 | 15/15/15 | lost_separation |
| 899 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 900 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 901 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.867 vs 1.000 | 13/15/15 | lost_ordering |
| 902 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.858 vs 1.000 | 15/15/15 | lost_separation |
| 903 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-25 | rejected | 0.712 vs 0.780 | 15/15/15 | lost_separation |
| 904 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.933 vs 1.000 | 14/15/15 | lost_ordering |
| 905 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.929 vs 1.000 | 15/15/15 | lost_separation |
| 906 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 907 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.932 vs 1.000 | 15/15/15 | lost_separation |
| 908 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 909 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.932 vs 1.000 | 15/15/15 | lost_separation |
| 910 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 911 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.932 vs 1.000 | 15/15/15 | lost_separation |
| 912 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.799 vs 1.000 | 15/15/15 | lost_separation |
| 913 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.999 vs 1.000 | 15/15/15 | lost_separation |
| 914 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.999 vs 1.000 | 15/15/15 | lost_separation |
| 915 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 916 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.883 vs 1.000 | 15/15/15 | lost_separation |
| 917 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.999 vs 1.000 | 15/15/15 | lost_separation |
| 918 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 919 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 920 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.932 vs 1.000 | 15/15/15 | lost_separation |
| 921 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 922 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.865 vs 1.000 | 15/15/15 | lost_separation |
| 923 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.799 vs 1.000 | 15/15/15 | lost_separation |
| 924 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.799 vs 1.000 | 15/15/15 | lost_separation |
| 925 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.533 vs 1.000 | 15/15/15 | lost_separation |
| 926 | ONCHAIN_TX_LOOKUP | 0xb3fb14fe | 2026-08-25 | rejected | 0.581 vs 0.720 | 11/11/11 | lost_separation |
| 927 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.932 vs 1.000 | 15/15/15 | lost_separation |
| 928 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 929 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.866 vs 1.000 | 15/15/15 | lost_separation |
| 930 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 0.932 vs 1.000 | 15/15/15 | lost_separation |
| 931 | FRAUD_DETECTION | 0xa8ef72d3 | 2026-08-25 | rejected | 0.545 vs 0.780 | 13/15/15 | lost_ordering |
| 932 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 933 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 934 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 935 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | active (champion) | 1.000 vs 1.000 | 15/15/15 | - |
| 936 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | superseded | 1.000 vs 1.000 | 15/15/15 | - |
| 937 | CONTENT_EXTRACTION | 0x8b224783 | 2026-08-25 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 938 | FRAUD_DETECTION | 0xa8ef72d3 | 2026-08-25 | rejected | 0.657 vs 0.780 | 15/15/15 | lost_separation |
| 939 | FRAUD_DETECTION | 0xa8ef72d3 | 2026-08-25 | rejected | 0.765 vs 0.780 | 15/15/15 | lost_separation |
| 940 | ONCHAIN_TX_LOOKUP | 0xcd0a2370 | 2026-08-25 | rejected | 0.724 vs 0.792 | 15/15/15 | lost_separation |
| 941 | FRAUD_DETECTION | 0xa8ef72d3 | 2026-08-25 | rejected | 0.765 vs 0.780 | 15/15/15 | lost_separation |
| 942 | ONCHAIN_TX_LOOKUP | 0xcd0a2370 | 2026-08-25 | rejected | 0.712 vs 0.743 | 12/12/12 | lost_separation |
| 943 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-25 | rejected | 0.469 vs 0.780 | 15/15/15 | lost_separation |
| 944 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-25 | deregistered | - | - | load_failed |
| 945 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-25 | rejected | 0.474 vs 0.969 | 15/15/15 | lost_separation |
| 946 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-25 | rejected | 0.658 vs 0.780 | 15/15/15 | lost_separation |
| 947 | ONCHAIN_TX_LOOKUP | 0xcd0a2370 | 2026-08-25 | rejected | 0.857 vs 0.693 | 10/10/10 | time_budget |
| 948 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-25 | rejected | 0.471 vs 0.969 | 10/15/15 | lost_ordering |
| 949 | CVE_LOOKUP | 0x1691565c | 2026-08-25 | rejected | 0.675 vs 0.726 | 12/14/15 | lost_ordering |
| 950 | TEXT_AUTHENTICITY_CHECK | 0x39d2bae5 | 2026-08-25 | rejected | 0.381 vs 0.659 | 13/14/15 | lost_ordering |
| 951 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-25 | rejected | 0.269 vs 0.969 | 15/15/15 | lost_separation |
| 952 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-25 | rejected | 0.658 vs 0.780 | 15/15/15 | lost_separation |
| 953 | ONCHAIN_TX_LOOKUP | 0xdde7b987 | 2026-08-25 | rejected | 0.751 vs 0.761 | 13/13/13 | lost_separation |
| 954 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-25 | rejected | 0.455 vs 0.969 | 15/15/15 | lost_separation |
| 955 | FRAUD_DETECTION | 0x22db3a96 | 2026-08-25 | rejected | 1.000 vs 0.780 | 15/15/15 | real_traffic_disagree |
| 956 | FACT_CHECK | 0x5d27fee6 | 2026-08-25 | rejected | 0.330 vs 0.741 | 4/6/8 | self_match_low |
| 957 | TVL_LOOKUP | 0x22db3a96 | 2026-08-25 | rejected | 0.550 vs 0.629 | 14/15/15 | lost_ordering |
| 958 | GAS_PRICE | 0x22db3a96 | 2026-08-25 | rejected | 0.700 vs 0.530 | 13/15/15 | lost_ordering |
| 959 | WALLET_BALANCE_CHECK | 0x22db3a96 | 2026-08-25 | rejected | 0.400 vs 0.665 | 6/10/10 | lost_ordering |
| 960 | CURRENCY_EXCHANGE | 0x22db3a96 | 2026-08-25 | superseded | 0.774 vs 0.700 | 15/15/15 | - |
| 961 | STOCK_PRICE | 0x22db3a96 | 2026-08-25 | rejected | 0.612 vs 0.603 | 13/15/15 | lost_ordering |
| 962 | SPORTS_SCORE | 0x22db3a96 | 2026-08-25 | rejected | 0.617 vs 0.694 | 15/15/15 | lost_separation |
| 963 | GAME_RESULT | 0x22db3a96 | 2026-08-25 | rejected | 0.484 vs 0.546 | 15/15/15 | lost_separation |
| 964 | LANGUAGE_TRANSLATION | 0x22db3a96 | 2026-08-25 | rejected | 0.467 vs 0.598 | 10/15/15 | self_match_low |
| 965 | FACT_CHECK | 0x22db3a96 | 2026-08-25 | rejected | 0.584 vs 0.726 | 15/13/15 | lost_separation |
| 966 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-25 | rejected | 0.658 vs 0.780 | 15/15/15 | lost_separation |
| 967 | FACT_CHECK | 0x5d27fee6 | 2026-08-25 | rejected | - | - | hash_mismatch |
| 968 | FACT_CHECK | 0x5d27fee6 | 2026-08-25 | rejected | 0.647 vs 0.659 | 9/7/9 | lost_separation |
| 969 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-25 | rejected | 0.524 vs 0.793 | 9/10/10 | lost_ordering |
| 970 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-26 | rejected | 0.751 vs 0.892 | 10/10/10 | lost_separation |
| 971 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-26 | rejected | 0.514 vs 0.800 | 4/4/4 | lost_separation |
| 972 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-26 | superseded | 0.910 vs 0.692 | 15/15/15 | - |
| 973 | GAME_RESULT | 0x5d27fee6 | 2026-08-26 | rejected | 0.768 vs 0.546 | 14/15/15 | lost_ordering |
| 974 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-26 | deregistered | - | - | eval_gave_up |
| 975 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.416 vs 0.495 | 5/4/6 | lost_separation |
| 976 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-26 | rejected | 0.733 vs 0.867 | 8/8/8 | lost_separation |
| 977 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-26 | rejected | 0.204 vs 0.661 | 2/9/9 | lost_ordering |
| 978 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-26 | rejected | 0.545 vs 0.711 | 6/6/6 | lost_separation |
| 979 | CVE_LOOKUP | 0x236891fe | 2026-08-26 | rejected | 0.517 vs 0.659 | 12/11/12 | lost_separation |
| 980 | ONCHAIN_TX_LOOKUP | 0xdde7b987 | 2026-08-26 | rejected | 0.766 vs 0.792 | 15/15/15 | lost_separation |
| 981 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.310 vs 0.792 | 12/13/15 | lost_ordering |
| 982 | FRAUD_DETECTION | 0xdde7b987 | 2026-08-26 | superseded | 0.797 vs 0.780 | 15/15/15 | - |
| 983 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-26 | rejected | 0.778 vs 0.849 | 7/7/7 | lost_separation |
| 984 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-26 | rejected | 0.515 vs 0.700 | 6/6/6 | lost_separation |
| 985 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.749 vs 0.660 | 6/5/6 | time_budget |
| 986 | ONCHAIN_TX_LOOKUP | 0xdde7b987 | 2026-08-26 | rejected | 0.744 vs 0.778 | 14/14/14 | lost_separation |
| 987 | CVE_LOOKUP | 0x236891fe | 2026-08-26 | rejected | 0.561 vs 0.659 | 12/11/12 | lost_separation |
| 988 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-26 | superseded | 0.990 vs 0.707 | 15/15/15 | - |
| 989 | FRAUD_DETECTION | 0x8b224783 | 2026-08-26 | rejected | 0.994 vs 0.963 | 10/10/10 | time_budget |
| 990 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | superseded | 0.992 vs 0.867 | 15/15/15 | - |
| 991 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.763 vs 0.743 | 13/13/13 | real_traffic_disagree |
| 992 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-26 | rejected | 0.697 vs 0.990 | 15/15/15 | lost_separation |
| 993 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.308 vs 0.743 | 7/13/13 | lost_ordering |
| 994 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.614 vs 0.910 | 15/15/15 | lost_separation |
| 995 | FRAUD_DETECTION | 0x8b224783 | 2026-08-26 | rejected | 0.943 vs 0.962 | 10/10/10 | lost_separation |
| 996 | ONCHAIN_TX_LOOKUP | 0xdde7b987 | 2026-08-26 | rejected | 0.803 vs 0.761 | 13/13/13 | time_budget |
| 997 | FRAUD_DETECTION | 0x8b224783 | 2026-08-26 | superseded | 0.872 vs 0.797 | 15/15/15 | - |
| 998 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.479 vs 0.743 | 13/13/13 | lost_separation |
| 999 | CVE_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | 0.117 vs 0.726 | 13/14/15 | weak_margin |
| 1000 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | - | - | hash_mismatch |
| 1001 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | - | - | hash_mismatch |
| 1002 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | - | - | hash_mismatch |
| 1003 | STOCK_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | - | - | hash_mismatch |
| 1004 | GAS_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | - | - | hash_mismatch |
| 1005 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.487 vs 0.743 | 12/13/13 | lost_ordering |
| 1006 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.490 vs 0.743 | 11/13/13 | lost_ordering |
| 1007 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.486 vs 0.895 | 9/10/10 | lost_ordering |
| 1008 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.514 vs 0.910 | 14/15/15 | lost_ordering |
| 1009 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-26 | rejected | 0.434 vs 0.911 | 15/15/15 | lost_separation |
| 1010 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | - | - | hash_mismatch |
| 1011 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | - | - | hash_mismatch |
| 1012 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.832 vs 0.910 | 15/15/15 | lost_separation |
| 1013 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | - | - | hash_mismatch |
| 1014 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.632 vs 0.743 | 13/13/13 | lost_separation |
| 1015 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.584 vs 0.743 | 12/13/13 | lost_ordering |
| 1016 | STOCK_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | - | - | hash_mismatch |
| 1017 | GAS_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | - | - | hash_mismatch |
| 1018 | CVE_LOOKUP | 0x236891fe | 2026-08-26 | rejected | 0.531 vs 0.706 | 14/13/14 | lost_separation |
| 1019 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.647 vs 0.743 | 12/13/13 | lost_ordering |
| 1020 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | 0.538 vs 0.619 | 12/15/15 | lost_ordering |
| 1021 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.308 vs 0.743 | 10/13/13 | lost_ordering |
| 1022 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.742 vs 0.911 | 15/15/15 | lost_separation |
| 1023 | STOCK_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.663 vs 0.637 | 13/15/15 | lost_ordering |
| 1024 | GAS_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.708 vs 0.487 | 12/15/15 | lost_ordering |
| 1025 | FRAUD_DETECTION | 0xdde7b987 | 2026-08-26 | rejected | 0.797 vs 0.872 | 15/15/15 | lost_separation |
| 1026 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.933 vs 0.910 | 15/15/15 | real_traffic_disagree |
| 1027 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.933 vs 0.910 | 15/15/15 | real_traffic_disagree |
| 1028 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.717 vs 0.910 | 15/15/15 | lost_separation |
| 1029 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.704 vs 0.877 | 11/11/11 | lost_separation |
| 1030 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.550 vs 0.743 | 13/13/13 | lost_separation |
| 1031 | CVE_LOOKUP | 0x236891fe | 2026-08-26 | rejected | 0.579 vs 0.806 | 15/14/15 | lost_separation |
| 1032 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-26 | rejected | 0.643 vs 0.911 | 15/15/15 | lost_separation |
| 1033 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.842 vs 0.877 | 11/11/11 | lost_separation |
| 1034 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.894 vs 0.910 | 15/15/15 | lost_separation |
| 1035 | FRAUD_DETECTION | 0xdde7b987 | 2026-08-26 | deregistered | 0.797 vs 0.872 | 15/15/15 | lost_separation |
| 1036 | CHAT_COMPLETION | 0x6981b47b | 2026-08-26 | deregistered | 0.424 vs 0.404 | 15/15/15 | - |
| 1037 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.715 vs 0.770 | 7/8/9 | time_budget |
| 1038 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | 0.547 vs 0.631 | 12/15/15 | lost_ordering |
| 1039 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.308 vs 0.743 | 10/13/13 | lost_ordering |
| 1040 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.742 vs 0.911 | 15/15/15 | lost_separation |
| 1041 | STOCK_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.663 vs 0.638 | 13/15/15 | lost_ordering |
| 1042 | GAS_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.701 vs 0.486 | 11/14/14 | lost_ordering |
| 1043 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-26 | rejected | 0.691 vs 0.990 | 14/15/15 | lost_ordering |
| 1044 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | superseded | 0.933 vs 0.930 | 15/15/15 | - |
| 1045 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 1046 | FACT_CHECK | 0xbea5a23d | 2026-08-26 | rejected | 0.201 vs 0.792 | 14/13/15 | lost_separation |
| 1047 | CVE_LOOKUP | 0x236891fe | 2026-08-26 | rejected | 0.463 vs 0.685 | 13/12/13 | lost_separation |
| 1048 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.877 vs 0.758 | 13/14/14 | lost_ordering |
| 1049 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.915 vs 0.743 | 12/13/13 | lost_ordering |
| 1050 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-26 | rejected | 0.714 vs 0.872 | 14/15/15 | lost_ordering |
| 1051 | CHAT_COMPLETION | 0x8b224783 | 2026-08-26 | rejected | 0.735 vs 0.594 | 15/15/15 | real_traffic_disagree |
| 1052 | CHAT_COMPLETION | 0x8b224783 | 2026-08-26 | rejected | 0.731 vs 0.594 | 15/15/15 | real_traffic_disagree |
| 1053 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.927 vs 0.930 | 15/15/15 | lost_separation |
| 1054 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.822 vs 0.758 | 13/14/14 | lost_ordering |
| 1055 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.853 vs 0.758 | 13/14/14 | lost_ordering |
| 1056 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.871 vs 0.758 | 13/14/14 | lost_ordering |
| 1057 | CHAT_COMPLETION | 0x8b224783 | 2026-08-26 | superseded | 0.594 vs 0.581 | 15/15/15 | - |
| 1058 | CHAT_COMPLETION | 0x8b224783 | 2026-08-26 | rejected | 0.524 vs 0.581 | 15/15/15 | lost_separation |
| 1059 | CHAT_COMPLETION | 0x8b224783 | 2026-08-26 | superseded | 0.581 vs 0.424 | 15/15/15 | - |
| 1060 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.619 vs 0.930 | 15/15/15 | lost_separation |
| 1061 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.633 vs 0.930 | 15/15/15 | lost_separation |
| 1062 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.821 vs 0.930 | 15/15/15 | lost_separation |
| 1063 | SPORTS_SCORE | 0x8b224783 | 2026-08-26 | rejected | 0.642 vs 0.930 | 15/15/15 | lost_separation |
| 1064 | FRAUD_DETECTION | 0xa8ef72d3 | 2026-08-26 | rejected | 0.765 vs 0.872 | 15/15/15 | lost_separation |
| 1065 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.782 vs 0.782 | 14/14/14 | lost_separation |
| 1066 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | superseded | 0.782 vs 0.758 | 14/14/14 | - |
| 1067 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-26 | rejected | 0.723 vs 0.758 | 14/14/14 | lost_separation |
| 1068 | CVE_LOOKUP | 0x236891fe | 2026-08-26 | rejected | 0.334 vs 0.565 | 6/6/7 | lost_separation |
| 1069 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-26 | rejected | 0.702 vs 0.872 | 14/15/15 | lost_ordering |
| 1070 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-26 | deregistered | - | - | runtime_error |
| 1071 | CHAT_COMPLETION | 0x6981b47b | 2026-08-26 | deregistered | 0.460 vs 0.594 | 15/15/15 | lost_separation |
| 1072 | FACT_CHECK | 0xbea5a23d | 2026-08-26 | rejected | 0.240 vs 0.792 | 14/13/15 | lost_separation |
| 1073 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-26 | rejected | 0.450 vs 0.781 | 15/15/15 | lost_separation |
| 1074 | CVE_LOOKUP | 0x236891fe | 2026-08-26 | rejected | 0.450 vs 0.660 | 15/14/15 | lost_separation |
| 1075 | CHAT_COMPLETION | 0x6981b47b | 2026-08-26 | deregistered | 0.535 vs 0.594 | 15/15/15 | lost_separation |
| 1076 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-26 | deregistered | - | - | self_vs_unrelated |
| 1077 | CVE_LOOKUP | 0x236891fe | 2026-08-26 | rejected | 0.449 vs 0.660 | 15/14/15 | lost_separation |
| 1078 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-26 | rejected | 0.680 vs 0.872 | 14/15/15 | lost_ordering |
| 1079 | FRAUD_DETECTION | 0xa8ef72d3 | 2026-08-26 | rejected | 0.706 vs 0.872 | 13/15/15 | lost_ordering |
| 1080 | FACT_CHECK | 0xbea5a23d | 2026-08-26 | rejected | 0.241 vs 0.792 | 14/13/15 | lost_separation |
| 1081 | CHAT_COMPLETION | 0x6981b47b | 2026-08-26 | deregistered | 0.547 vs 0.594 | 15/15/15 | lost_separation |
| 1082 | CVE_LOOKUP | 0x236891fe | 2026-08-26 | rejected | 0.450 vs 0.660 | 15/14/15 | lost_separation |
| 1083 | FACT_CHECK | 0x75cc548c | 2026-08-26 | rejected | 0.298 vs 0.792 | 15/13/15 | lost_separation |
| 1084 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-26 | deregistered | - | - | self_vs_unrelated |
| 1085 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-26 | rejected | 0.600 vs 0.781 | 15/15/15 | lost_separation |
| 1086 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.610 vs 0.872 | 15/15/15 | lost_separation |
| 1087 | ONCHAIN_TX_LOOKUP | 0x98ec4d72 | 2026-08-26 | rejected | 0.647 vs 0.792 | 15/15/15 | lost_separation |
| 1088 | FACT_CHECK | 0x75cc548c | 2026-08-26 | rejected | 0.472 vs 0.792 | 15/13/15 | lost_separation |
| 1089 | FACT_CHECK | 0x75cc548c | 2026-08-26 | rejected | - | - | hash_mismatch |
| 1090 | CVE_LOOKUP | 0x236891fe | 2026-08-26 | rejected | 0.501 vs 0.659 | 12/11/12 | lost_separation |
| 1091 | ONCHAIN_TX_LOOKUP | 0x98ec4d72 | 2026-08-26 | rejected | 0.685 vs 0.693 | 10/10/10 | lost_separation |
| 1092 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.608 vs 0.872 | 15/15/15 | lost_separation |
| 1093 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.596 vs 0.872 | 15/15/15 | lost_separation |
| 1094 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.577 vs 0.872 | 15/15/15 | lost_separation |
| 1095 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.625 vs 0.872 | 15/15/15 | lost_separation |
| 1096 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.591 vs 0.872 | 15/15/15 | lost_separation |
| 1097 | FRAUD_DETECTION | 0xa8ef72d3 | 2026-08-26 | rejected | 0.687 vs 0.872 | 15/15/15 | lost_separation |
| 1098 | FACT_CHECK | 0x75cc548c | 2026-08-26 | rejected | 0.419 vs 0.792 | 15/13/15 | lost_separation |
| 1099 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-26 | rejected | 0.717 vs 0.732 | 15/15/15 | lost_separation |
| 1100 | FACT_CHECK | 0x75cc548c | 2026-08-26 | rejected | 0.572 vs 0.792 | 12/13/15 | lost_ordering |
| 1101 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.648 vs 0.872 | 15/15/15 | lost_separation |
| 1102 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.644 vs 0.872 | 15/15/15 | lost_separation |
| 1103 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.639 vs 0.872 | 15/15/15 | lost_separation |
| 1104 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.653 vs 0.872 | 15/15/15 | lost_separation |
| 1105 | CVE_LOOKUP | 0x236891fe | 2026-08-26 | rejected | 0.469 vs 0.806 | 15/14/15 | lost_separation |
| 1106 | CVE_LOOKUP | 0x1691565c | 2026-08-26 | rejected | 0.666 vs 0.725 | 14/14/15 | lost_separation |
| 1107 | FACT_CHECK | 0x75cc548c | 2026-08-26 | rejected | 0.635 vs 0.793 | 13/13/15 | lost_separation |
| 1108 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-26 | rejected | 0.658 vs 0.732 | 15/15/15 | lost_separation |
| 1109 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-26 | rejected | 0.554 vs 0.666 | 15/15/15 | lost_separation |
| 1110 | CVE_LOOKUP | 0x1691565c | 2026-08-26 | superseded | 0.806 vs 0.792 | 14/14/15 | - |
| 1111 | CVE_LOOKUP | 0x73b16058 | 2026-08-26 | rejected | 0.207 vs 0.806 | 13/14/15 | lost_ordering |
| 1112 | WEATHER_FORECAST | 0x39d2bae5 | 2026-08-26 | rejected | 0.821 vs 0.990 | 15/15/15 | lost_separation |
| 1113 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.623 vs 0.872 | 15/15/15 | lost_separation |
| 1114 | FACT_CHECK | 0x75cc548c | 2026-08-26 | rejected | 0.654 vs 0.793 | 12/13/15 | lost_ordering |
| 1115 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-26 | deregistered | 0.380 vs 0.990 | 14/15/15 | lost_ordering |
| 1116 | FACT_CHECK | 0x75cc548c | 2026-08-26 | rejected | 0.501 vs 0.793 | 11/13/15 | lost_ordering |
| 1117 | AI_TEXT_DETECTION | 0x5d27fee6 | 2026-08-26 | rejected | - | - | self_vs_unrelated |
| 1118 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.656 vs 0.872 | 15/15/15 | lost_separation |
| 1119 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.694 vs 0.872 | 15/15/15 | lost_separation |
| 1120 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.687 vs 0.872 | 15/15/15 | lost_separation |
| 1121 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.639 vs 0.872 | 15/15/15 | lost_separation |
| 1122 | AI_TEXT_DETECTION | 0x5d27fee6 | 2026-08-26 | superseded | 1.000 vs 0.924 | 15/15/15 | - |
| 1123 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.646 vs 0.872 | 15/15/15 | lost_separation |
| 1124 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.692 vs 0.872 | 15/15/15 | lost_separation |
| 1125 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.697 vs 0.872 | 15/15/15 | lost_separation |
| 1126 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.697 vs 0.872 | 15/15/15 | lost_separation |
| 1127 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.674 vs 0.872 | 15/15/15 | lost_separation |
| 1128 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.687 vs 0.872 | 15/15/15 | lost_separation |
| 1129 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.671 vs 0.872 | 15/15/15 | lost_separation |
| 1130 | WALLET_BALANCE_CHECK | 0x98ec4d72 | 2026-08-26 | rejected | 0.609 vs 0.798 | 13/15/15 | lost_ordering |
| 1131 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.703 vs 0.872 | 14/15/15 | lost_ordering |
| 1132 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.708 vs 0.872 | 13/15/15 | lost_ordering |
| 1133 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.708 vs 0.872 | 13/15/15 | lost_ordering |
| 1134 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.699 vs 0.872 | 15/15/15 | lost_separation |
| 1135 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.695 vs 0.872 | 15/15/15 | lost_separation |
| 1136 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.574 vs 0.811 | 10/10/11 | time_budget |
| 1137 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.533 vs 0.798 | 12/15/15 | lost_ordering |
| 1138 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | 0.789 vs 0.650 | 8/9/9 | lost_ordering |
| 1139 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.429 vs 0.770 | 8/7/9 | time_budget |
| 1140 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.799 vs 0.798 | 14/15/15 | lost_ordering |
| 1141 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.708 vs 0.872 | 13/15/15 | lost_ordering |
| 1142 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.708 vs 0.872 | 13/15/15 | lost_ordering |
| 1143 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.799 vs 0.798 | 14/15/15 | lost_ordering |
| 1144 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | 0.532 vs 0.499 | 13/12/15 | real_traffic_disagree |
| 1145 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.408 vs 0.848 | 6/6/7 | time_budget |
| 1146 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.605 vs 0.867 | 7/7/8 | time_budget |
| 1147 | FACT_CHECK | 0x75cc548c | 2026-08-26 | rejected | 0.718 vs 0.793 | 14/13/15 | lost_separation |
| 1148 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.597 vs 0.793 | 11/13/15 | lost_ordering |
| 1149 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.288 vs 0.793 | 11/13/15 | lost_ordering |
| 1150 | FACT_CHECK | 0x75cc548c | 2026-08-26 | rejected | 0.779 vs 0.793 | 14/13/15 | lost_separation |
| 1151 | FRAUD_DETECTION | 0x5d27fee6 | 2026-08-26 | rejected | 0.666 vs 0.872 | 13/15/15 | lost_ordering |
| 1152 | GAS_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.333 vs 0.476 | 10/14/15 | lost_ordering |
| 1153 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.317 vs 0.771 | 7/8/9 | time_budget |
| 1154 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-26 | rejected | 0.200 vs 0.925 | 12/15/15 | lost_ordering |
| 1155 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | 0.768 vs 0.761 | 11/13/13 | time_budget |
| 1156 | STOCK_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.267 vs 0.559 | 11/15/15 | lost_ordering |
| 1157 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.466 vs 0.666 | 10/15/15 | lost_ordering |
| 1158 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-26 | rejected | 0.222 vs 0.804 | 4/9/9 | lost_ordering |
| 1159 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.200 vs 0.659 | 6/14/15 | lost_ordering |
| 1160 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-26 | rejected | 0.466 vs 0.990 | 10/15/15 | lost_ordering |
| 1161 | GAS_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.333 vs 0.476 | 10/14/15 | lost_ordering |
| 1162 | CVE_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | 0.333 vs 0.806 | 10/14/15 | lost_ordering |
| 1163 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.287 vs 0.693 | 6/8/10 | time_budget |
| 1164 | FACT_CHECK | 0x75cc548c | 2026-08-26 | rejected | 0.791 vs 0.793 | 14/13/15 | lost_separation |
| 1165 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.708 vs 0.872 | 13/15/15 | lost_ordering |
| 1166 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.683 vs 0.872 | 13/15/15 | lost_ordering |
| 1167 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.654 vs 0.872 | 13/15/15 | lost_ordering |
| 1168 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.711 vs 0.872 | 13/15/15 | lost_ordering |
| 1169 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.683 vs 0.872 | 13/15/15 | lost_ordering |
| 1170 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | 0.785 vs 0.778 | 12/14/14 | time_budget |
| 1171 | FRAUD_DETECTION | 0x5d27fee6 | 2026-08-26 | rejected | 0.666 vs 0.872 | 13/15/15 | lost_ordering |
| 1172 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.466 vs 0.666 | 11/15/15 | lost_ordering |
| 1173 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-26 | rejected | 0.466 vs 0.990 | 10/15/15 | lost_ordering |
| 1174 | STOCK_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.267 vs 0.559 | 11/15/15 | lost_ordering |
| 1175 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.232 vs 0.660 | 6/7/9 | time_budget |
| 1176 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-26 | rejected | 0.222 vs 0.804 | 4/9/9 | lost_ordering |
| 1177 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-26 | rejected | 0.200 vs 0.925 | 12/15/15 | lost_ordering |
| 1178 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-26 | deregistered | 0.520 vs 0.990 | 13/15/15 | lost_ordering |
| 1179 | CRYPTO_PRICE | 0xfbfb2256 | 2026-08-26 | deregistered | 0.000 vs 0.666 | 0/15/15 | weak_margin |
| 1180 | STOCK_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.533 vs 0.559 | 13/15/15 | lost_ordering |
| 1181 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | 0.799 vs 0.792 | 13/15/15 | lost_ordering |
| 1182 | FRAUD_DETECTION | 0x5d27fee6 | 2026-08-26 | rejected | 0.666 vs 0.872 | 13/15/15 | lost_ordering |
| 1183 | GAS_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.533 vs 0.476 | 11/14/15 | lost_ordering |
| 1184 | GAS_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.333 vs 0.485 | 10/14/15 | lost_ordering |
| 1185 | CVE_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | 0.333 vs 0.930 | 10/15/15 | lost_ordering |
| 1186 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-26 | rejected | 0.732 vs 0.925 | 14/15/15 | lost_ordering |
| 1187 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.200 vs 0.659 | 6/14/15 | lost_ordering |
| 1188 | FACT_CHECK | 0x75cc548c | 2026-08-26 | deregistered | 0.864 vs 0.793 | 14/13/15 | - |
| 1189 | FACT_CHECK | 0x5d27fee6 | 2026-08-26 | rejected | 0.308 vs 0.693 | 8/8/10 | time_budget |
| 1190 | FRAUD_DETECTION | 0x5d27fee6 | 2026-08-26 | rejected | 0.666 vs 0.872 | 13/15/15 | lost_ordering |
| 1191 | STOCK_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.267 vs 0.589 | 11/15/15 | lost_ordering |
| 1192 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-26 | deregistered | 0.990 vs 0.990 | 11/11/11 | time_budget |
| 1193 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-26 | rejected | 0.466 vs 0.990 | 10/15/15 | lost_ordering |
| 1194 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-26 | rejected | 0.133 vs 0.597 | 6/15/15 | weak_margin |
| 1195 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.466 vs 0.666 | 10/15/15 | lost_ordering |
| 1196 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.721 vs 0.872 | 13/15/15 | lost_ordering |
| 1197 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.710 vs 0.872 | 13/15/15 | lost_ordering |
| 1198 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-26 | rejected | 0.683 vs 0.872 | 13/15/15 | lost_ordering |
| 1199 | STOCK_PRICE | 0x5d27fee6 | 2026-08-26 | rejected | 0.533 vs 0.589 | 13/15/15 | lost_ordering |
| 1200 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-26 | rejected | 0.768 vs 0.761 | 11/13/13 | time_budget |
| 1201 | FRAUD_DETECTION | 0x5d27fee6 | 2026-08-26 | rejected | 0.666 vs 0.872 | 13/15/15 | lost_ordering |
| 1202 | STOCK_PRICE | 0x5d27fee6 | 2026-08-27 | rejected | 0.400 vs 0.589 | 13/15/15 | lost_ordering |
| 1203 | FACT_CHECK | 0x5d27fee6 | 2026-08-27 | rejected | 0.200 vs 0.864 | 8/14/15 | lost_ordering |
| 1204 | GAS_PRICE | 0x5d27fee6 | 2026-08-27 | rejected | 0.533 vs 0.485 | 11/14/15 | lost_ordering |
| 1205 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-27 | rejected | 0.599 vs 0.673 | 12/15/15 | lost_ordering |
| 1206 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-27 | rejected | 0.732 vs 0.925 | 13/15/15 | lost_ordering |
| 1207 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-27 | rejected | 0.200 vs 0.659 | 5/14/15 | lost_ordering |
| 1208 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-27 | rejected | 0.799 vs 0.792 | 13/15/15 | lost_ordering |
| 1209 | CVE_LOOKUP | 0x5d27fee6 | 2026-08-27 | rejected | 0.333 vs 0.806 | 10/14/15 | lost_ordering |
| 1210 | FRAUD_DETECTION | 0x5d27fee6 | 2026-08-27 | rejected | 0.666 vs 0.872 | 13/15/15 | lost_ordering |
| 1211 | FRAUD_DETECTION | 0x5d27fee6 | 2026-08-27 | rejected | 0.666 vs 0.872 | 13/15/15 | lost_ordering |
| 1212 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-27 | rejected | 0.538 vs 0.990 | 9/13/13 | time_budget |
| 1213 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-27 | rejected | 0.466 vs 0.990 | 10/15/15 | lost_ordering |
| 1214 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-27 | rejected | 0.111 vs 0.334 | 4/9/9 | time_budget |
| 1215 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-27 | rejected | 0.133 vs 0.597 | 6/15/15 | weak_margin |
| 1216 | FACT_CHECK | 0x5d27fee6 | 2026-08-27 | rejected | 0.864 vs 0.864 | 14/14/15 | lost_separation |
| 1217 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-27 | rejected | 0.133 vs 0.597 | 6/15/15 | weak_margin |
| 1218 | FACT_CHECK | 0x5d27fee6 | 2026-08-27 | rejected | 0.729 vs 0.864 | 12/14/15 | lost_ordering |
| 1219 | AI_TEXT_DETECTION | 0x5d27fee6 | 2026-08-27 | rejected | 0.333 vs 1.000 | 7/15/15 | lost_ordering |
| 1220 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-27 | rejected | 0.599 vs 0.666 | 12/15/15 | lost_ordering |
| 1221 | FACT_CHECK | 0x5d27fee6 | 2026-08-27 | rejected | 0.603 vs 0.864 | 12/14/15 | lost_ordering |
| 1222 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-27 | rejected | 0.733 vs 0.925 | 13/15/15 | lost_ordering |
| 1223 | CVE_LOOKUP | 0x5d27fee6 | 2026-08-27 | rejected | 0.333 vs 0.930 | 10/15/15 | lost_ordering |
| 1224 | CVE_LOOKUP | 0x236891fe | 2026-08-27 | rejected | 0.643 vs 0.930 | 15/15/15 | lost_separation |
| 1225 | CVE_LOOKUP | 0x8b224783 | 2026-08-27 | rejected | 0.923 vs 0.930 | 15/15/15 | lost_separation |
| 1226 | FACT_CHECK | 0x8b224783 | 2026-08-27 | rejected | 0.790 vs 0.864 | 13/14/15 | lost_ordering |
| 1227 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 0.400 vs 1.000 | 15/15/15 | lost_separation |
| 1228 | CVE_LOOKUP | 0x8b224783 | 2026-08-27 | rejected | 0.667 vs 0.930 | 15/15/15 | lost_separation |
| 1229 | FACT_CHECK | 0x8b224783 | 2026-08-27 | rejected | 0.733 vs 0.864 | 12/14/15 | lost_ordering |
| 1230 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 0.467 vs 1.000 | 15/15/15 | lost_separation |
| 1231 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1232 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1233 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1234 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 1235 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 1236 | CVE_LOOKUP | 0x8b224783 | 2026-08-27 | rejected | 0.733 vs 0.930 | 11/15/15 | lost_ordering |
| 1237 | CVE_LOOKUP | 0x8b224783 | 2026-08-27 | rejected | 0.867 vs 0.930 | 13/15/15 | lost_ordering |
| 1238 | FACT_CHECK | 0x8b224783 | 2026-08-27 | rejected | 0.733 vs 0.864 | 11/14/15 | lost_ordering |
| 1239 | FACT_CHECK | 0x8b224783 | 2026-08-27 | rejected | 0.733 vs 0.864 | 11/14/15 | lost_ordering |
| 1240 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 1241 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 1242 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 0.800 vs 1.000 | 12/15/15 | lost_ordering |
| 1243 | CVE_LOOKUP | 0x8b224783 | 2026-08-27 | rejected | 0.733 vs 0.930 | 11/15/15 | lost_ordering |
| 1244 | CVE_LOOKUP | 0x8b224783 | 2026-08-27 | rejected | 0.533 vs 0.930 | 8/15/15 | lost_ordering |
| 1245 | CVE_LOOKUP | 0x8b224783 | 2026-08-27 | rejected | 0.267 vs 0.930 | 4/15/15 | lost_ordering |
| 1246 | FACT_CHECK | 0x8b224783 | 2026-08-27 | rejected | 0.667 vs 0.864 | 10/14/15 | lost_ordering |
| 1247 | FACT_CHECK | 0x8b224783 | 2026-08-27 | rejected | 0.467 vs 0.930 | 7/14/15 | lost_ordering |
| 1248 | FACT_CHECK | 0x8b224783 | 2026-08-27 | rejected | 0.133 vs 0.864 | 2/14/15 | weak_margin |
| 1249 | ACADEMIC_SEARCH | 0x39d2bae5 | 2026-08-27 | rejected | 0.471 vs 0.591 | 15/15/15 | lost_separation |
| 1250 | GAS_PRICE | 0x39d2bae5 | 2026-08-27 | rejected | 0.645 vs 0.485 | 14/14/15 | real_traffic_disagree |
| 1251 | TVL_LOOKUP | 0x39d2bae5 | 2026-08-27 | rejected | 0.489 vs 0.504 | 13/12/15 | lost_separation |
| 1252 | IP_GEOLOCATION | 0x39d2bae5 | 2026-08-27 | rejected | 0.668 vs 0.992 | 15/15/15 | lost_separation |
| 1253 | GAME_RESULT | 0x39d2bae5 | 2026-08-27 | superseded | 0.701 vs 0.417 | 15/15/15 | - |
| 1254 | CVE_LOOKUP | 0x8b224783 | 2026-08-27 | superseded | 0.933 vs 0.930 | 15/15/15 | - |
| 1255 | FACT_CHECK | 0x8b224783 | 2026-08-27 | superseded | 0.867 vs 0.864 | 14/14/15 | - |
| 1256 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1257 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1258 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1259 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-27 | rejected | 0.563 vs 0.673 | 15/15/15 | lost_separation |
| 1260 | GAME_RESULT | 0x8b224783 | 2026-08-27 | rejected | 0.417 vs 0.701 | 15/15/15 | lost_separation |
| 1261 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | - | - | self_vs_unrelated |
| 1262 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | - | - | self_vs_unrelated |
| 1263 | CVE_LOOKUP | 0x236891fe | 2026-08-27 | rejected | 0.930 vs 0.933 | 15/15/15 | lost_separation |
| 1264 | GAME_RESULT | 0x8b224783 | 2026-08-27 | superseded | 0.709 vs 0.701 | 15/15/15 | - |
| 1265 | GAME_RESULT | 0x8b224783 | 2026-08-27 | active (champion) | 0.715 vs 0.709 | 15/15/15 | - |
| 1266 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | - | - | self_vs_unrelated |
| 1267 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | - | - | self_vs_unrelated |
| 1268 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | - | - | self_vs_unrelated |
| 1269 | CVE_LOOKUP | 0x236891fe | 2026-08-27 | rejected | 0.930 vs 0.933 | 15/15/15 | lost_separation |
| 1270 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 1271 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 0.973 vs 1.000 | 15/15/15 | lost_separation |
| 1272 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 0.985 vs 1.000 | 15/15/15 | lost_separation |
| 1273 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1274 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1275 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1276 | CVE_LOOKUP | 0x236891fe | 2026-08-27 | rejected | 0.930 vs 0.933 | 15/15/15 | lost_separation |
| 1277 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 1278 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 1279 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 0.867 vs 1.000 | 13/15/15 | lost_ordering |
| 1280 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 1281 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 1282 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 1283 | CVE_LOOKUP | 0x236891fe | 2026-08-27 | rejected | 0.930 vs 0.933 | 15/15/15 | lost_separation |
| 1284 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-27 | rejected | 0.528 vs 0.673 | 11/15/15 | lost_ordering |
| 1285 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1286 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | active (champion) | 1.000 vs 1.000 | 15/15/15 | - |
| 1287 | AI_TEXT_DETECTION | 0x8b224783 | 2026-08-27 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1288 | CVE_LOOKUP | 0x236891fe | 2026-08-27 | rejected | 0.930 vs 0.933 | 15/15/15 | lost_separation |
| 1289 | CHAT_COMPLETION | 0x6981b47b | 2026-08-27 | deregistered | 0.634 vs 0.594 | 15/15/15 | - |
| 1290 | FINANCIAL_DATA | 0x9cfd6ba3 | 2026-08-27 | rejected | 0.733 vs 0.973 | 13/15/15 | lost_ordering |
| 1291 | CVE_LOOKUP | 0x236891fe | 2026-08-27 | rejected | 0.930 vs 0.933 | 15/15/15 | lost_separation |
| 1292 | FRAUD_DETECTION | 0xa8ef72d3 | 2026-08-27 | rejected | 0.678 vs 0.872 | 15/15/15 | lost_separation |
| 1293 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-27 | rejected | 0.989 vs 0.989 | 8/8/8 | time_budget |
| 1294 | CVE_LOOKUP | 0x236891fe | 2026-08-27 | rejected | 0.930 vs 0.933 | 15/15/15 | lost_separation |
| 1295 | CHAT_COMPLETION | 0x8b224783 | 2026-08-27 | superseded | 0.820 vs 0.634 | 15/15/15 | - |
| 1296 | CHAT_COMPLETION | 0x8b224783 | 2026-08-27 | superseded | 0.880 vs 0.820 | 15/15/15 | - |
| 1297 | CHAT_COMPLETION | 0x8b224783 | 2026-08-27 | superseded | 0.899 vs 0.880 | 15/15/15 | - |
| 1298 | CHAT_COMPLETION | 0x8b224783 | 2026-08-27 | rejected | 0.876 vs 0.880 | 15/15/15 | lost_separation |
| 1299 | CHAT_COMPLETION | 0x8b224783 | 2026-08-27 | rejected | 0.826 vs 0.880 | 15/15/15 | lost_separation |
| 1300 | FINANCIAL_DATA | 0x9cfd6ba3 | 2026-08-27 | rejected | 0.733 vs 0.973 | 13/15/15 | lost_ordering |
| 1301 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.225 vs 0.867 | 11/14/15 | lost_ordering |
| 1302 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.473 vs 0.867 | 15/14/15 | lost_separation |
| 1303 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-27 | rejected | 0.659 vs 0.673 | 11/15/15 | lost_ordering |
| 1304 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.722 vs 0.867 | 15/14/15 | lost_separation |
| 1305 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.721 vs 0.867 | 15/14/15 | lost_separation |
| 1306 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.664 vs 0.867 | 15/14/15 | lost_separation |
| 1307 | CHAT_COMPLETION | 0x6981b47b | 2026-08-27 | deregistered | 0.793 vs 0.899 | 15/15/15 | lost_separation |
| 1308 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.705 vs 0.867 | 15/14/15 | lost_separation |
| 1309 | CHAT_COMPLETION | 0x6981b47b | 2026-08-27 | deregistered | 0.813 vs 0.899 | 15/15/15 | lost_separation |
| 1310 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.735 vs 0.867 | 15/14/15 | lost_separation |
| 1311 | FRAUD_DETECTION | 0x43605143 | 2026-08-27 | deregistered | 0.449 vs 0.872 | 13/15/15 | lost_ordering |
| 1312 | CHAT_COMPLETION | 0x6981b47b | 2026-08-27 | deregistered | - | - | hash_mismatch |
| 1313 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-27 | rejected | 0.614 vs 0.669 | 15/15/15 | lost_separation |
| 1314 | CVE_LOOKUP | 0x236891fe | 2026-08-27 | rejected | 0.997 vs 0.999 | 15/15/15 | lost_separation |
| 1315 | FRAUD_DETECTION | 0x43605143 | 2026-08-27 | deregistered | 0.523 vs 0.872 | 13/15/15 | lost_ordering |
| 1316 | CHAT_COMPLETION | 0x6981b47b | 2026-08-27 | deregistered | 0.796 vs 0.899 | 14/15/15 | lost_ordering |
| 1317 | CHAT_COMPLETION | 0x6981b47b | 2026-08-27 | deregistered | 0.802 vs 0.899 | 15/15/15 | lost_separation |
| 1318 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.717 vs 0.872 | 13/15/15 | lost_ordering |
| 1319 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.722 vs 0.872 | 13/15/15 | lost_ordering |
| 1320 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.721 vs 0.872 | 13/15/15 | lost_ordering |
| 1321 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.721 vs 0.872 | 13/15/15 | lost_ordering |
| 1322 | CVE_LOOKUP | 0x236891fe | 2026-08-27 | rejected | 0.999 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 1323 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.705 vs 0.872 | 13/15/15 | lost_ordering |
| 1324 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.691 vs 0.872 | 13/15/15 | lost_ordering |
| 1325 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.674 vs 0.872 | 15/15/15 | lost_separation |
| 1326 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.656 vs 0.872 | 15/15/15 | lost_separation |
| 1327 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-27 | rejected | 0.211 vs 0.661 | 2/9/9 | time_budget |
| 1328 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.705 vs 0.872 | 13/15/15 | lost_ordering |
| 1329 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.728 vs 0.872 | 13/15/15 | lost_ordering |
| 1330 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.734 vs 0.872 | 13/15/15 | lost_ordering |
| 1331 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.728 vs 0.872 | 13/15/15 | lost_ordering |
| 1332 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.696 vs 0.872 | 13/15/15 | lost_ordering |
| 1333 | ACADEMIC_SEARCH | 0x98ec4d72 | 2026-08-27 | rejected | 0.169 vs 0.562 | 11/14/14 | lost_ordering |
| 1334 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.759 vs 0.872 | 13/15/15 | lost_ordering |
| 1335 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.836 vs 0.872 | 13/15/15 | lost_ordering |
| 1336 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.857 vs 0.872 | 13/15/15 | lost_ordering |
| 1337 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.846 vs 0.872 | 13/15/15 | lost_ordering |
| 1338 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.792 vs 0.872 | 13/15/15 | lost_ordering |
| 1339 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.803 vs 0.872 | 13/15/15 | lost_ordering |
| 1340 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.785 vs 0.872 | 13/15/15 | lost_ordering |
| 1341 | CHAT_COMPLETION | 0x6981b47b | 2026-08-27 | deregistered | 0.812 vs 0.899 | 15/15/15 | lost_separation |
| 1342 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.857 vs 0.872 | 13/15/15 | lost_ordering |
| 1343 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.786 vs 0.872 | 13/15/15 | lost_ordering |
| 1344 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.828 vs 0.872 | 13/15/15 | lost_ordering |
| 1345 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.842 vs 0.872 | 13/15/15 | lost_ordering |
| 1346 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.768 vs 0.872 | 13/15/15 | lost_ordering |
| 1347 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.776 vs 0.872 | 13/15/15 | lost_ordering |
| 1348 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.831 vs 0.872 | 13/15/15 | lost_ordering |
| 1349 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.857 vs 0.872 | 13/15/15 | lost_ordering |
| 1350 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.814 vs 0.872 | 13/15/15 | lost_ordering |
| 1351 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-27 | rejected | 0.550 vs 0.990 | 8/13/13 | time_budget |
| 1352 | STORM_ALERT | 0xb307beca | 2026-08-27 | rejected | 0.188 vs 0.937 | 13/15/15 | lost_ordering |
| 1353 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.695 vs 0.872 | 15/15/15 | lost_separation |
| 1354 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.703 vs 0.872 | 15/15/15 | lost_separation |
| 1355 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.708 vs 0.872 | 15/15/15 | lost_separation |
| 1356 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.709 vs 0.872 | 15/15/15 | lost_separation |
| 1357 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.692 vs 0.872 | 15/15/15 | lost_separation |
| 1358 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.737 vs 0.872 | 15/15/15 | lost_separation |
| 1359 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.767 vs 0.867 | 15/14/15 | lost_separation |
| 1360 | CVE_LOOKUP | 0x236891fe | 2026-08-27 | superseded | 0.999 vs 0.999 | 15/15/15 | - |
| 1361 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.799 vs 0.867 | 15/14/15 | lost_separation |
| 1362 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.729 vs 0.872 | 15/15/15 | lost_separation |
| 1363 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.731 vs 0.872 | 15/15/15 | lost_separation |
| 1364 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.727 vs 0.872 | 15/15/15 | lost_separation |
| 1365 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.749 vs 0.872 | 15/15/15 | lost_separation |
| 1366 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.727 vs 0.872 | 15/15/15 | lost_separation |
| 1367 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.766 vs 0.872 | 15/15/15 | lost_separation |
| 1368 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.662 vs 0.872 | 15/15/15 | lost_separation |
| 1369 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.676 vs 0.872 | 15/15/15 | lost_separation |
| 1370 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.788 vs 0.872 | 15/15/15 | lost_separation |
| 1371 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.662 vs 0.872 | 15/15/15 | lost_separation |
| 1372 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.662 vs 0.872 | 15/15/15 | lost_separation |
| 1373 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.791 vs 0.872 | 15/15/15 | lost_separation |
| 1374 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.662 vs 0.872 | 15/15/15 | lost_separation |
| 1375 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.662 vs 0.872 | 15/15/15 | lost_separation |
| 1376 | CVE_LOOKUP | 0x236891fe | 2026-08-27 | rejected | 0.997 vs 0.999 | 15/15/15 | lost_separation |
| 1377 | IP_GEOLOCATION | 0xdad201ef | 2026-08-27 | rejected | 0.878 vs 0.992 | 14/15/15 | lost_ordering |
| 1378 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.727 vs 0.872 | 15/15/15 | lost_separation |
| 1379 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.791 vs 0.872 | 15/15/15 | lost_separation |
| 1380 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.692 vs 0.872 | 15/15/15 | lost_separation |
| 1381 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.727 vs 0.872 | 15/15/15 | lost_separation |
| 1382 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.791 vs 0.872 | 15/15/15 | lost_separation |
| 1383 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.712 vs 0.872 | 15/15/15 | lost_separation |
| 1384 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.686 vs 0.854 | 13/13/13 | time_budget |
| 1385 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.791 vs 0.872 | 15/15/15 | lost_separation |
| 1386 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.722 vs 0.872 | 15/15/15 | lost_separation |
| 1387 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.666 vs 0.733 | 15/12/15 | lost_separation |
| 1388 | CVE_LOOKUP | 0x1691565c | 2026-08-27 | rejected | 0.909 vs 0.999 | 15/15/15 | lost_separation |
| 1389 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.733 vs 0.867 | 15/14/15 | lost_separation |
| 1390 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.666 vs 0.867 | 15/14/15 | lost_separation |
| 1391 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.727 vs 0.872 | 15/15/15 | lost_separation |
| 1392 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.727 vs 0.872 | 15/15/15 | lost_separation |
| 1393 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.742 vs 0.872 | 15/15/15 | lost_separation |
| 1394 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.791 vs 0.872 | 15/15/15 | lost_separation |
| 1395 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.742 vs 0.872 | 15/15/15 | lost_separation |
| 1396 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-27 | rejected | 0.723 vs 0.872 | 15/15/15 | lost_separation |
| 1397 | CVE_LOOKUP | 0x1691565c | 2026-08-27 | rejected | 0.853 vs 0.999 | 15/15/15 | lost_separation |
| 1398 | WEATHER_FORECAST | 0xb3fb14fe | 2026-08-27 | rejected | 0.808 vs 0.989 | 11/11/11 | time_budget |
| 1399 | TEXT_AUTHENTICITY_CHECK | 0xb3fb14fe | 2026-08-27 | rejected | 0.406 vs 0.659 | 14/14/15 | lost_separation |
| 1400 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-27 | rejected | 0.681 vs 0.583 | 13/13/13 | time_budget |
| 1401 | GAME_RESULT | 0xb3fb14fe | 2026-08-27 | rejected | 0.652 vs 0.709 | 15/15/15 | lost_separation |
| 1402 | WALLET_BALANCE_CHECK | 0xb3fb14fe | 2026-08-27 | rejected | 0.466 vs 0.844 | 13/13/13 | lost_separation |
| 1403 | LANGUAGE_TRANSLATION | 0xb3fb14fe | 2026-08-27 | rejected | 0.859 vs 0.598 | 15/15/15 | real_traffic_disagree |
| 1404 | FACT_CHECK | 0x75cc548c | 2026-08-27 | rejected | 0.799 vs 0.867 | 15/14/15 | lost_separation |
| 1405 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-27 | rejected | 0.042 vs 0.660 | 1/9/9 | time_budget |
| 1406 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-27 | rejected | 0.620 vs 0.990 | 15/15/15 | lost_separation |
| 1407 | FACT_CHECK | 0x75cc548c | 2026-08-27 | deregistered | 0.932 vs 0.867 | 15/14/15 | - |
| 1408 | WEATHER_FORECAST | 0xb3fb14fe | 2026-08-27 | rejected | 0.724 vs 0.990 | 13/15/15 | lost_ordering |
| 1409 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-27 | rejected | 0.531 vs 0.583 | 11/13/13 | lost_ordering |
| 1410 | LANGUAGE_TRANSLATION | 0xb3fb14fe | 2026-08-27 | rejected | 0.744 vs 0.598 | 15/15/15 | real_traffic_disagree |
| 1411 | LANGUAGE_TRANSLATION | 0xb3fb14fe | 2026-08-27 | rejected | 0.770 vs 0.598 | 15/15/15 | real_traffic_disagree |
| 1412 | LANGUAGE_TRANSLATION | 0xb3fb14fe | 2026-08-27 | rejected | 0.711 vs 0.598 | 15/15/15 | real_traffic_disagree |
| 1413 | WEATHER_FORECAST | 0xb3fb14fe | 2026-08-27 | rejected | 0.787 vs 0.990 | 13/15/15 | lost_ordering |
| 1414 | WEATHER_FORECAST | 0xb3fb14fe | 2026-08-27 | rejected | 0.656 vs 0.990 | 13/15/15 | lost_ordering |
| 1415 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-27 | rejected | 0.473 vs 0.583 | 11/13/13 | lost_ordering |
| 1416 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-27 | rejected | 0.454 vs 0.583 | 11/13/13 | lost_ordering |
| 1417 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-27 | rejected | 0.668 vs 0.990 | 15/15/15 | lost_separation |
| 1418 | TEXT_AUTHENTICITY_CHECK | 0xd4c73e99 | 2026-08-27 | rejected | 0.282 vs 0.659 | 12/14/15 | lost_ordering |
| 1419 | TEXT_AUTHENTICITY_CHECK | 0xd4c73e99 | 2026-08-28 | rejected | 0.411 vs 0.659 | 12/14/15 | lost_ordering |
| 1420 | CVE_LOOKUP | 0x236891fe | 2026-08-28 | rejected | 0.998 vs 0.999 | 15/15/15 | lost_separation |
| 1421 | FACT_CHECK | 0x8b224783 | 2026-08-28 | superseded | 0.933 vs 0.932 | 15/15/15 | - |
| 1422 | FACT_CHECK | 0x8b224783 | 2026-08-28 | superseded | 0.933 vs 0.933 | 15/15/15 | - |
| 1423 | FACT_CHECK | 0x8b224783 | 2026-08-28 | superseded | 0.933 vs 0.933 | 15/15/15 | - |
| 1424 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.867 vs 0.999 | 15/15/15 | lost_separation |
| 1425 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.867 vs 0.999 | 15/15/15 | lost_separation |
| 1426 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.867 vs 0.999 | 15/15/15 | lost_separation |
| 1427 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.999 | 15/15/15 | lost_separation |
| 1428 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 1429 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.267 vs 0.999 | 15/15/15 | lost_separation |
| 1430 | CVE_LOOKUP | 0x236891fe | 2026-08-28 | rejected | 0.999 vs 0.999 | 15/15/15 | lost_separation |
| 1431 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 1432 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 1433 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 1434 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 1435 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.932 vs 0.999 | 15/15/15 | lost_separation |
| 1436 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.932 vs 0.999 | 15/15/15 | lost_separation |
| 1437 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.932 vs 0.999 | 15/15/15 | lost_separation |
| 1438 | CVE_LOOKUP | 0x236891fe | 2026-08-28 | superseded | 0.999 vs 0.999 | 15/15/15 | - |
| 1439 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.799 vs 0.999 | 12/15/15 | lost_ordering |
| 1440 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.799 vs 0.999 | 15/15/15 | lost_separation |
| 1441 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.999 | 15/15/15 | lost_separation |
| 1442 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.999 | 15/15/15 | lost_separation |
| 1443 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 1444 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1445 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | superseded | 1.000 vs 0.999 | 15/15/15 | - |
| 1446 | CVE_LOOKUP | 0x8b224783 | 2026-08-28 | superseded | 1.000 vs 1.000 | 15/15/15 | - |
| 1447 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.864 | 11/15/15 | lost_ordering |
| 1448 | STOCK_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.556 | 15/15/15 | lost_separation |
| 1449 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-28 | rejected | 0.665 vs 0.550 | 11/12/15 | lost_ordering |
| 1450 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.864 | 11/15/15 | lost_ordering |
| 1451 | STOCK_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.556 | 15/15/15 | lost_separation |
| 1452 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-28 | rejected | 0.665 vs 0.550 | 11/12/15 | lost_ordering |
| 1453 | STOCK_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.600 vs 0.556 | 9/15/15 | lost_ordering |
| 1454 | TVL_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.733 vs 0.550 | 11/12/15 | lost_ordering |
| 1455 | GAS_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.733 vs 0.534 | 11/14/15 | lost_ordering |
| 1456 | CRYPTO_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.733 vs 0.669 | 11/15/15 | lost_ordering |
| 1457 | FINANCIAL_DATA | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.861 | 14/14/15 | real_traffic_disagree |
| 1458 | URL_SCAN | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.948 | 14/15/15 | lost_ordering |
| 1459 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.864 | 11/15/15 | lost_ordering |
| 1460 | STOCK_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.556 | 15/15/15 | lost_separation |
| 1461 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-28 | rejected | 0.629 vs 0.550 | 11/12/15 | lost_ordering |
| 1462 | STOCK_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.600 vs 0.556 | 9/15/15 | lost_ordering |
| 1463 | TVL_LOOKUP | 0x8b224783 | 2026-08-28 | rejected | 0.667 vs 0.550 | 11/12/15 | lost_ordering |
| 1464 | GAS_PRICE | 0x8b224783 | 2026-08-28 | rejected | 1.000 vs 0.534 | 15/14/15 | real_traffic_disagree |
| 1465 | CRYPTO_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.733 vs 0.669 | 11/15/15 | lost_ordering |
| 1466 | URL_SCAN | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.948 | 14/15/15 | lost_ordering |
| 1467 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.864 | 11/15/15 | lost_ordering |
| 1468 | STOCK_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.556 | 15/15/15 | lost_separation |
| 1469 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-28 | rejected | 0.629 vs 0.550 | 11/12/15 | lost_ordering |
| 1470 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-28 | rejected | 0.282 vs 0.659 | 12/14/15 | lost_ordering |
| 1471 | CONTENT_VERIFICATION | 0x8b224783 | 2026-08-28 | rejected | 0.775 vs 0.990 | 15/15/15 | lost_separation |
| 1472 | MEDIA_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-28 | rejected | 0.632 vs 0.991 | 6/6/6 | lost_separation |
| 1473 | VIDEO_VERIFICATION | 0x8b224783 | 2026-08-28 | rejected | 0.643 vs 0.992 | 6/6/6 | lost_separation |
| 1474 | RESEARCH_SYNTHESIS | 0x8b224783 | 2026-08-28 | rejected | 0.615 vs 0.991 | 6/6/6 | lost_separation |
| 1475 | TWITTER_SEARCH | 0x8b224783 | 2026-08-28 | rejected | 0.662 vs 0.992 | 32/32/32 | lost_separation |
| 1476 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.571 vs 0.855 | 10/14/14 | lost_ordering |
| 1477 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.571 vs 0.855 | 10/14/14 | lost_ordering |
| 1478 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.571 vs 0.855 | 10/14/14 | lost_ordering |
| 1479 | STOCK_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.556 | 15/15/15 | lost_separation |
| 1480 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-28 | rejected | 0.610 vs 0.511 | 11/12/15 | lost_ordering |
| 1481 | GAS_PRICE | 0x5d27fee6 | 2026-08-28 | superseded | 0.788 vs 0.591 | 15/14/15 | - |
| 1482 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.652 vs 0.608 | 14/14/15 | real_traffic_disagree |
| 1483 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-28 | rejected | 0.860 vs 0.926 | 15/15/15 | lost_separation |
| 1484 | WEATHER_FORECAST | 0xb3fb14fe | 2026-08-28 | rejected | 0.889 vs 0.989 | 10/10/10 | time_budget |
| 1485 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.656 vs 0.631 | 12/12/12 | answer_over_128KiB |
| 1486 | WEATHER_FORECAST | 0xb3fb14fe | 2026-08-28 | rejected | 0.788 vs 0.990 | 13/15/15 | lost_ordering |
| 1487 | WEATHER_FORECAST | 0xb3fb14fe | 2026-08-28 | rejected | 0.821 vs 0.990 | 11/12/12 | time_budget |
| 1488 | WEATHER_FORECAST | 0xb3fb14fe | 2026-08-28 | rejected | 0.628 vs 0.989 | 11/11/11 | time_budget |
| 1489 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.741 vs 0.629 | 12/12/12 | time_budget |
| 1490 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.834 vs 0.657 | 13/13/13 | time_budget |
| 1491 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.787 vs 0.655 | 10/10/10 | time_budget |
| 1492 | WEATHER_FORECAST | 0xb3fb14fe | 2026-08-28 | rejected | 0.505 vs 0.989 | 12/12/12 | time_budget |
| 1493 | WEATHER_FORECAST | 0xb3fb14fe | 2026-08-28 | rejected | 0.460 vs 0.990 | 14/14/14 | time_budget |
| 1494 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.705 vs 0.655 | 10/10/10 | time_budget |
| 1495 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.539 vs 0.596 | 11/11/11 | time_budget |
| 1496 | CVE_LOOKUP | 0x236891fe | 2026-08-28 | rejected | 0.867 vs 1.000 | 13/15/15 | lost_ordering |
| 1497 | GAS_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.591 vs 0.788 | 14/15/15 | lost_ordering |
| 1498 | GAS_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.661 vs 0.788 | 15/15/15 | lost_separation |
| 1499 | GAS_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.663 vs 0.788 | 15/15/15 | lost_separation |
| 1500 | GAS_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.581 vs 0.788 | 15/15/15 | lost_separation |
| 1501 | GAS_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.798 vs 0.801 | 15/15/15 | lost_separation |
| 1502 | GAS_PRICE | 0x8b224783 | 2026-08-28 | superseded | 0.801 vs 0.788 | 15/15/15 | - |
| 1503 | GAS_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.805 vs 0.788 | 14/15/15 | lost_ordering |
| 1504 | STOCK_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.556 | 15/15/15 | lost_separation |
| 1505 | FINANCIAL_DATA | 0xa89112ab | 2026-08-28 | rejected | 0.666 vs 0.860 | 13/14/15 | lost_ordering |
| 1506 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-28 | rejected | 0.925 vs 0.926 | 15/15/15 | lost_separation |
| 1507 | GAS_PRICE | 0x5d27fee6 | 2026-08-28 | superseded | 0.813 vs 0.801 | 15/15/15 | - |
| 1508 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.659 vs 0.701 | 14/15/15 | lost_ordering |
| 1509 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.673 vs 0.701 | 14/15/15 | lost_ordering |
| 1510 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.688 vs 0.701 | 14/15/15 | lost_ordering |
| 1511 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.691 vs 0.701 | 15/15/15 | lost_separation |
| 1512 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.722 vs 0.701 | 14/15/15 | lost_ordering |
| 1513 | FACT_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.817 vs 0.933 | 15/15/15 | lost_separation |
| 1514 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-28 | superseded | 0.933 vs 0.926 | 15/15/15 | - |
| 1515 | CVE_LOOKUP | 0x236891fe | 2026-08-28 | rejected | 0.867 vs 1.000 | 13/15/15 | lost_ordering |
| 1516 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.723 vs 0.701 | 15/15/15 | answer_over_128KiB |
| 1517 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.723 vs 0.701 | 14/15/15 | lost_ordering |
| 1518 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.723 vs 0.701 | 14/15/15 | lost_ordering |
| 1519 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.723 vs 0.701 | 15/15/15 | answer_over_128KiB |
| 1520 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-28 | rejected | - | - | load_failed |
| 1521 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | - | - | load_failed |
| 1522 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | - | - | load_failed |
| 1523 | STOCK_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | - | - | load_failed |
| 1524 | FRAUD_DETECTION | 0x43605143 | 2026-08-28 | deregistered | 0.394 vs 0.872 | 15/15/15 | self_match_low |
| 1525 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-28 | rejected | 0.606 vs 0.511 | 11/12/15 | lost_ordering |
| 1526 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.864 | 10/15/15 | lost_ordering |
| 1527 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.642 vs 0.608 | 14/14/15 | real_traffic_disagree |
| 1528 | STOCK_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.556 | 15/15/15 | lost_separation |
| 1529 | FRAUD_DETECTION | 0x43605143 | 2026-08-28 | deregistered | 0.394 vs 0.872 | 15/15/15 | time_budget |
| 1530 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.723 vs 0.701 | 15/15/15 | answer_over_128KiB |
| 1531 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.767 vs 0.618 | 9/9/9 | time_budget |
| 1532 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.718 vs 0.596 | 11/11/11 | time_budget |
| 1533 | GAS_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.824 vs 0.827 | 15/15/15 | lost_separation |
| 1534 | GAS_PRICE | 0x8b224783 | 2026-08-28 | rejected | 0.825 vs 0.827 | 15/15/15 | lost_separation |
| 1535 | GAS_PRICE | 0x8b224783 | 2026-08-28 | superseded | 0.827 vs 0.813 | 15/15/15 | - |
| 1536 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 1537 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 1538 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 1539 | FACT_CHECK | 0xbea5a23d | 2026-08-28 | rejected | 0.241 vs 0.933 | 13/15/15 | lost_ordering |
| 1540 | CHAT_COMPLETION | 0x6981b47b | 2026-08-28 | deregistered | 0.613 vs 0.899 | 15/15/15 | lost_separation |
| 1541 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.927 vs 0.933 | 15/15/15 | lost_separation |
| 1542 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.862 vs 0.933 | 15/15/15 | lost_separation |
| 1543 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.924 vs 0.933 | 15/15/15 | lost_separation |
| 1544 | FRAUD_DETECTION | 0x43605143 | 2026-08-28 | deregistered | 0.542 vs 0.872 | 13/15/15 | lost_ordering |
| 1545 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.932 vs 0.933 | 15/15/15 | lost_separation |
| 1546 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 14/15/15 | lost_ordering |
| 1547 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 14/15/15 | lost_ordering |
| 1548 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 14/15/15 | lost_ordering |
| 1549 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 14/15/15 | lost_ordering |
| 1550 | ACADEMIC_SEARCH | 0xd4c73e99 | 2026-08-28 | rejected | 0.210 vs 0.572 | 8/8/8 | time_budget |
| 1551 | CHAT_COMPLETION | 0x6981b47b | 2026-08-28 | deregistered | 0.613 vs 0.899 | 15/15/15 | lost_separation |
| 1552 | FACT_CHECK | 0x75cc548c | 2026-08-28 | deregistered | 0.933 vs 0.933 | 15/15/15 | - |
| 1553 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 14/15/15 | lost_ordering |
| 1554 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.867 vs 0.933 | 13/15/15 | lost_ordering |
| 1555 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.800 vs 0.933 | 12/15/15 | lost_ordering |
| 1556 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 1557 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 1558 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 1559 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.789 vs 0.557 | 10/10/10 | time_budget |
| 1560 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.723 vs 0.701 | 15/15/15 | answer_over_128KiB |
| 1561 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.723 vs 0.701 | 15/15/15 | time_budget |
| 1562 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.741 vs 0.629 | 12/12/12 | time_budget |
| 1563 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.723 vs 0.701 | 15/15/15 | answer_over_128KiB |
| 1564 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.723 vs 0.701 | 15/15/15 | answer_over_128KiB |
| 1565 | CHAT_COMPLETION | 0x6981b47b | 2026-08-28 | deregistered | 0.632 vs 0.899 | 15/15/15 | lost_separation |
| 1566 | CHAT_COMPLETION | 0x6981b47b | 2026-08-28 | deregistered | 0.565 vs 0.899 | 15/15/15 | self_match_low |
| 1567 | CRYPTO_PRICE | 0x3c4c9ca9 | 2026-08-28 | rejected | 0.306 vs 0.608 | 12/14/15 | lost_ordering |
| 1568 | TVL_LOOKUP | 0x3c4c9ca9 | 2026-08-28 | rejected | 0.099 vs 0.511 | 11/12/15 | weak_margin |
| 1569 | CRYPTO_PRICE | 0x3c4c9ca9 | 2026-08-28 | rejected | 0.335 vs 0.608 | 7/14/15 | lost_ordering |
| 1570 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.723 vs 0.701 | 15/15/15 | answer_over_128KiB |
| 1571 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.723 vs 0.701 | 15/15/15 | answer_over_128KiB |
| 1572 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.789 vs 0.557 | 10/10/10 | time_budget |
| 1573 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.723 vs 0.701 | 15/15/15 | answer_over_128KiB |
| 1574 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.704 vs 0.681 | 14/14/14 | time_budget |
| 1575 | FACT_CHECK | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 14/15/15 | lost_ordering |
| 1576 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.867 vs 0.933 | 15/15/15 | lost_separation |
| 1577 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.867 vs 0.933 | 15/15/15 | lost_separation |
| 1578 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.867 vs 0.933 | 15/15/15 | lost_separation |
| 1579 | ACADEMIC_SEARCH | 0x98ec4d72 | 2026-08-28 | rejected | 0.253 vs 0.701 | 12/15/15 | lost_ordering |
| 1580 | FACT_CHECK | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 1581 | FACT_CHECK | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 1582 | FACT_CHECK | 0x8b224783 | 2026-08-28 | active (champion) | 0.933 vs 0.933 | 15/15/15 | - |
| 1583 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 14/15/15 | lost_ordering |
| 1584 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 14/15/15 | lost_ordering |
| 1585 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.845 vs 0.933 | 13/15/15 | lost_ordering |
| 1586 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.620 vs 0.608 | 14/14/15 | real_traffic_disagree |
| 1587 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-28 | rejected | 0.665 vs 0.511 | 13/12/15 | answer_over_128KiB |
| 1588 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.666 vs 0.864 | 14/15/15 | lost_ordering |
| 1589 | TEXT_AUTHENTICITY_CHECK | 0x98ec4d72 | 2026-08-28 | rejected | 0.137 vs 0.659 | 10/14/15 | weak_margin |
| 1590 | STOCK_PRICE | 0x98ec4d72 | 2026-08-28 | rejected | 0.563 vs 0.556 | 13/15/15 | lost_ordering |
| 1591 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 14/15/15 | lost_ordering |
| 1592 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 14/15/15 | lost_ordering |
| 1593 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.933 | 14/15/15 | lost_ordering |
| 1594 | CVE_LOOKUP | 0x236891fe | 2026-08-28 | rejected | 0.933 vs 1.000 | 14/15/15 | lost_ordering |
| 1595 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.864 | 10/15/15 | lost_ordering |
| 1596 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | - | - | load_failed |
| 1597 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.800 vs 0.867 | 14/14/15 | lost_separation |
| 1598 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.867 | 14/14/15 | real_traffic_disagree |
| 1599 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.733 vs 0.867 | 14/14/15 | lost_separation |
| 1600 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.800 vs 0.867 | 14/14/15 | lost_separation |
| 1601 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.867 vs 0.867 | 15/14/15 | lost_separation |
| 1602 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.867 | 15/14/15 | real_traffic_disagree |
| 1603 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.867 | 15/14/15 | real_traffic_disagree |
| 1604 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.867 | 15/14/15 | real_traffic_disagree |
| 1605 | IP_GEOLOCATION | 0x98ec4d72 | 2026-08-28 | rejected | 0.007 vs 0.925 | 7/15/15 | weak_margin |
| 1606 | CRYPTO_PRICE | 0x98ec4d72 | 2026-08-28 | rejected | 0.512 vs 0.630 | 11/14/15 | lost_ordering |
| 1607 | SSL_VERIFICATION | 0x98ec4d72 | 2026-08-28 | rejected | 0.253 vs 0.924 | 13/15/15 | lost_ordering |
| 1608 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-28 | rejected | 0.972 vs 0.967 | 12/12/12 | time_budget |
| 1609 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.867 vs 0.999 | 14/15/15 | lost_ordering |
| 1610 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.867 vs 0.999 | 14/15/15 | lost_ordering |
| 1611 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.867 vs 0.999 | 14/15/15 | lost_ordering |
| 1612 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.999 vs 0.999 | 15/15/15 | lost_separation |
| 1613 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.999 | 15/15/15 | lost_separation |
| 1614 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.999 | 15/15/15 | lost_separation |
| 1615 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | rejected | 0.933 vs 0.999 | 15/15/15 | lost_separation |
| 1616 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-28 | superseded | 0.999 vs 0.867 | 15/14/15 | - |
| 1617 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.533 vs 0.864 | 10/15/15 | lost_ordering |
| 1618 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-28 | rejected | 0.698 vs 0.562 | 11/12/14 | lost_ordering |
| 1619 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.689 vs 0.630 | 14/14/15 | real_traffic_disagree |
| 1620 | GAS_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.865 vs 0.890 | 15/15/15 | lost_separation |
| 1621 | STOCK_PRICE | 0x98ec4d72 | 2026-08-28 | rejected | 0.467 vs 0.552 | 13/15/15 | lost_ordering |
| 1622 | GAS_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.869 vs 0.890 | 15/15/15 | lost_separation |
| 1623 | FINANCIAL_DATA | 0x9cfd6ba3 | 2026-08-28 | rejected | 0.666 vs 0.860 | 13/14/15 | lost_ordering |
| 1624 | CVE_LOOKUP | 0x236891fe | 2026-08-28 | rejected | 0.933 vs 1.000 | 14/15/15 | lost_ordering |
| 1625 | FACT_CHECK | 0x75cc548c | 2026-08-28 | rejected | 0.867 vs 0.867 | 15/15/15 | lost_separation |
| 1626 | ACADEMIC_SEARCH | 0xb3fb14fe | 2026-08-28 | rejected | 0.657 vs 0.701 | 15/15/15 | lost_separation |
| 1627 | FACT_CHECK | 0x75cc548c | 2026-08-28 | rejected | 0.666 vs 0.867 | 15/15/15 | lost_separation |
| 1628 | WEATHER_CHECK | 0x6981b47b | 2026-08-28 | deregistered | 0.983 vs 0.982 | 12/12/12 | time_budget |
| 1629 | FACT_CHECK | 0x75cc548c | 2026-08-28 | deregistered | 0.666 vs 0.867 | 15/15/15 | lost_separation |
| 1630 | FACT_CHECK | 0x75cc548c | 2026-08-28 | rejected | 0.866 vs 0.867 | 15/15/15 | lost_separation |
| 1631 | FACT_CHECK | 0x75cc548c | 2026-08-28 | rejected | 0.666 vs 0.867 | 15/15/15 | lost_separation |
| 1632 | FACT_CHECK | 0x75cc548c | 2026-08-28 | rejected | 0.666 vs 0.867 | 15/15/15 | lost_separation |
| 1633 | CRYPTO_PRICE | 0xfbfb2256 | 2026-08-28 | rejected | 0.152 vs 0.630 | 5/14/15 | lost_ordering |
| 1634 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-28 | rejected | - | - | hash_mismatch |
| 1635 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-28 | rejected | - | - | hash_mismatch |
| 1636 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-28 | rejected | 0.928 vs 0.925 | 14/15/15 | lost_ordering |
| 1637 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-28 | rejected | - | - | hash_mismatch |
| 1638 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-28 | rejected | 0.928 vs 0.925 | 14/15/15 | lost_ordering |
| 1639 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-28 | rejected | - | - | hash_mismatch |
| 1640 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-28 | rejected | 0.928 vs 0.925 | 14/15/15 | lost_ordering |
| 1641 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-28 | rejected | 0.705 vs 0.872 | 15/15/15 | lost_separation |
| 1642 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-28 | rejected | 0.731 vs 0.872 | 15/15/15 | lost_separation |
| 1643 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-28 | rejected | 0.694 vs 0.872 | 15/15/15 | lost_separation |
| 1644 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-28 | rejected | - | - | hash_mismatch |
| 1645 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-28 | rejected | 0.333 vs 0.864 | 11/15/15 | lost_ordering |
| 1646 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-28 | rejected | 0.285 vs 0.562 | 10/12/14 | lost_ordering |
| 1647 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.400 vs 0.630 | 8/14/15 | lost_ordering |
| 1648 | GAS_PRICE | 0x5d27fee6 | 2026-08-28 | rejected | 0.333 vs 0.890 | 11/15/15 | lost_ordering |
| 1649 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-28 | rejected | - | - | eval_gave_up |
| 1650 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-28 | rejected | - | - | hash_mismatch |
| 1651 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-28 | rejected | 0.928 vs 0.925 | 14/15/15 | lost_ordering |
| 1652 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | - | - | hash_mismatch |
| 1653 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | 0.312 vs 0.925 | 15/15/15 | lost_separation |
| 1654 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | deregistered | - | - | eval_gave_up |
| 1655 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | - | - | hash_mismatch |
| 1656 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | 0.312 vs 0.925 | 15/15/15 | lost_separation |
| 1657 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | - | - | hash_mismatch |
| 1658 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.542 vs 0.872 | 13/15/15 | lost_ordering |
| 1659 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | 0.519 vs 0.925 | 15/15/15 | lost_separation |
| 1660 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | - | - | hash_mismatch |
| 1661 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | 0.610 vs 0.925 | 15/15/15 | lost_separation |
| 1662 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | - | - | hash_mismatch |
| 1663 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.414 vs 0.872 | 15/15/15 | lost_separation |
| 1664 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | 0.308 vs 0.925 | 15/15/15 | lost_separation |
| 1665 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-29 | rejected | 0.725 vs 0.872 | 15/15/15 | lost_separation |
| 1666 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-29 | rejected | 0.738 vs 0.872 | 15/15/15 | lost_separation |
| 1667 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-29 | rejected | 0.709 vs 0.872 | 15/15/15 | lost_separation |
| 1668 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-29 | rejected | 0.766 vs 0.872 | 15/15/15 | lost_separation |
| 1669 | TEXT_AUTHENTICITY_CHECK | 0xb3fb14fe | 2026-08-29 | rejected | 0.380 vs 0.659 | 14/14/15 | lost_separation |
| 1670 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.535 vs 0.872 | 15/15/15 | lost_separation |
| 1671 | TEXT_AUTHENTICITY_CHECK | 0xdad201ef | 2026-08-29 | rejected | 0.327 vs 0.659 | 9/14/15 | lost_ordering |
| 1672 | CVE_LOOKUP | 0x236891fe | 2026-08-29 | rejected | 0.933 vs 1.000 | 14/15/15 | lost_ordering |
| 1673 | TEXT_AUTHENTICITY_CHECK | 0xdad201ef | 2026-08-29 | rejected | 0.270 vs 0.659 | 8/14/15 | lost_ordering |
| 1674 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | - | - | hash_mismatch |
| 1675 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | 0.859 vs 0.925 | 15/15/15 | lost_separation |
| 1676 | TEXT_AUTHENTICITY_CHECK | 0xc9cb94f5 | 2026-08-29 | rejected | 0.337 vs 0.659 | 12/14/15 | lost_ordering |
| 1677 | ACADEMIC_SEARCH | 0xc9cb94f5 | 2026-08-29 | rejected | 0.412 vs 0.701 | 14/15/15 | lost_ordering |
| 1678 | GAME_RESULT | 0xc9cb94f5 | 2026-08-29 | rejected | 0.699 vs 0.697 | 15/15/15 | real_traffic_disagree |
| 1679 | LANGUAGE_TRANSLATION | 0xc9cb94f5 | 2026-08-29 | rejected | 0.504 vs 0.598 | 15/15/15 | lost_separation |
| 1680 | STOCK_PRICE | 0xc9cb94f5 | 2026-08-29 | rejected | 0.430 vs 0.552 | 15/15/15 | lost_separation |
| 1681 | TVL_LOOKUP | 0xc9cb94f5 | 2026-08-29 | rejected | 0.636 vs 0.582 | 14/13/15 | answer_over_128KiB |
| 1682 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | - | - | hash_mismatch |
| 1683 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | 0.888 vs 0.925 | 15/15/15 | time_budget |
| 1684 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | - | - | hash_mismatch |
| 1685 | FINANCIAL_DATA | 0x9cfd6ba3 | 2026-08-29 | rejected | 0.666 vs 0.859 | 13/14/15 | lost_ordering |
| 1686 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | 0.894 vs 0.925 | 15/15/15 | lost_separation |
| 1687 | STOCK_PRICE | 0x22db3a96 | 2026-08-29 | rejected | 0.600 vs 0.615 | 10/15/15 | lost_ordering |
| 1688 | URL_SCAN | 0x22db3a96 | 2026-08-29 | rejected | 0.554 vs 0.948 | 15/15/15 | lost_separation |
| 1689 | URL_SCAN | 0x22db3a96 | 2026-08-29 | rejected | 0.554 vs 0.948 | 15/15/15 | lost_separation |
| 1690 | TVL_LOOKUP | 0x22db3a96 | 2026-08-29 | rejected | 0.557 vs 0.634 | 13/13/14 | lost_separation |
| 1691 | CRYPTO_PRICE | 0x22db3a96 | 2026-08-29 | rejected | 0.553 vs 0.630 | 15/14/15 | lost_separation |
| 1692 | LANGUAGE_TRANSLATION | 0x22db3a96 | 2026-08-29 | superseded | 0.755 vs 0.598 | 15/15/15 | - |
| 1693 | LANGUAGE_TRANSLATION | 0x22db3a96 | 2026-08-29 | rejected | 0.755 vs 0.755 | 15/15/15 | lost_separation |
| 1694 | URL_SCAN | 0x22db3a96 | 2026-08-29 | rejected | 0.554 vs 0.948 | 15/15/15 | lost_separation |
| 1695 | LANGUAGE_GENERATION | 0xdad201ef | 2026-08-29 | rejected | 0.816 vs 0.914 | 14/15/15 | lost_ordering |
| 1696 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-29 | rejected | 0.249 vs 0.792 | 5/15/15 | lost_ordering |
| 1697 | TEXT_AUTHENTICITY_CHECK | 0xc9cb94f5 | 2026-08-29 | rejected | 0.268 vs 0.659 | 12/14/15 | lost_ordering |
| 1698 | ACADEMIC_SEARCH | 0xc9cb94f5 | 2026-08-29 | rejected | 0.416 vs 0.701 | 14/15/15 | lost_ordering |
| 1699 | LANGUAGE_TRANSLATION | 0xc9cb94f5 | 2026-08-29 | rejected | 0.547 vs 0.755 | 15/15/15 | lost_separation |
| 1700 | STOCK_PRICE | 0xc9cb94f5 | 2026-08-29 | rejected | 0.508 vs 0.615 | 15/15/15 | lost_separation |
| 1701 | CRYPTO_PRICE | 0xfbfb2256 | 2026-08-29 | rejected | 0.292 vs 0.630 | 5/14/15 | lost_ordering |
| 1702 | CRYPTO_PRICE | 0xfbfb2256 | 2026-08-29 | rejected | 0.392 vs 0.630 | 8/14/15 | lost_ordering |
| 1703 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.592 vs 0.872 | 15/15/15 | lost_separation |
| 1704 | TEXT_AUTHENTICITY_CHECK | 0xc9cb94f5 | 2026-08-29 | rejected | 0.251 vs 0.659 | 12/14/15 | lost_ordering |
| 1705 | ACADEMIC_SEARCH | 0xc9cb94f5 | 2026-08-29 | rejected | 0.416 vs 0.701 | 15/15/15 | lost_separation |
| 1706 | LANGUAGE_TRANSLATION | 0xc9cb94f5 | 2026-08-29 | rejected | 0.547 vs 0.755 | 15/15/15 | lost_separation |
| 1707 | STOCK_PRICE | 0xc9cb94f5 | 2026-08-29 | rejected | 0.508 vs 0.615 | 15/15/15 | lost_separation |
| 1708 | SSL_VERIFICATION | 0xc9cb94f5 | 2026-08-29 | rejected | 0.471 vs 0.924 | 13/15/15 | lost_ordering |
| 1709 | AGENT_TASK | 0xc9cb94f5 | 2026-08-29 | rejected | 0.673 vs 0.888 | 32/32/32 | lost_separation |
| 1710 | URL_SCAN | 0xc9cb94f5 | 2026-08-29 | rejected | 0.532 vs 0.948 | 15/15/15 | lost_separation |
| 1711 | CRYPTO_PRICE | 0xc9cb94f5 | 2026-08-29 | rejected | 0.717 vs 0.630 | 15/14/15 | real_traffic_disagree |
| 1712 | FINANCIAL_DATA | 0xc9cb94f5 | 2026-08-29 | rejected | 0.875 vs 0.859 | 15/14/15 | real_traffic_disagree |
| 1713 | WALLET_BALANCE_CHECK | 0xc9cb94f5 | 2026-08-29 | rejected | 0.730 vs 0.864 | 15/15/15 | lost_separation |
| 1714 | ONCHAIN_TX_LOOKUP | 0xc9cb94f5 | 2026-08-29 | rejected | 0.731 vs 0.693 | 10/10/10 | time_budget |
| 1715 | CRYPTO_PRICE | 0xfbfb2256 | 2026-08-29 | rejected | 0.445 vs 0.630 | 10/14/15 | lost_ordering |
| 1716 | GAS_PRICE | 0xc9cb94f5 | 2026-08-29 | rejected | 0.617 vs 0.957 | 15/15/15 | lost_separation |
| 1717 | IP_GEOLOCATION | 0xc9cb94f5 | 2026-08-29 | rejected | 0.635 vs 0.925 | 15/15/15 | lost_separation |
| 1718 | NEWS_SEARCH | 0xc9cb94f5 | 2026-08-29 | rejected | 0.792 vs 0.990 | 15/15/15 | lost_separation |
| 1719 | CURRENCY_EXCHANGE | 0xc9cb94f5 | 2026-08-29 | rejected | 0.639 vs 0.999 | 15/15/15 | lost_separation |
| 1720 | FRAUD_DETECTION | 0xc9cb94f5 | 2026-08-29 | rejected | 0.862 vs 0.872 | 15/15/15 | lost_separation |
| 1721 | WEATHER_FORECAST | 0x98ec4d72 | 2026-08-29 | rejected | 0.465 vs 0.990 | 11/13/13 | lost_ordering |
| 1722 | CVE_LOOKUP | 0x236891fe | 2026-08-29 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 1723 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.606 vs 0.872 | 15/15/15 | lost_separation |
| 1724 | TVL_LOOKUP | 0xdad201ef | 2026-08-29 | rejected | 0.780 vs 0.634 | 12/13/14 | lost_ordering |
| 1725 | CRYPTO_PRICE | 0xdad201ef | 2026-08-29 | rejected | 0.722 vs 0.630 | 14/14/15 | real_traffic_disagree |
| 1726 | STOCK_PRICE | 0xdad201ef | 2026-08-29 | rejected | 0.765 vs 0.615 | 14/15/15 | lost_ordering |
| 1727 | ONCHAIN_TX_LOOKUP | 0xdad201ef | 2026-08-29 | rejected | 0.588 vs 0.792 | 13/15/15 | lost_ordering |
| 1728 | ACADEMIC_SEARCH | 0xdad201ef | 2026-08-29 | rejected | 0.587 vs 0.701 | 14/15/15 | lost_ordering |
| 1729 | LANGUAGE_TRANSLATION | 0xdad201ef | 2026-08-29 | rejected | 0.727 vs 0.755 | 14/15/15 | lost_ordering |
| 1730 | WALLET_BALANCE_CHECK | 0xdad201ef | 2026-08-29 | rejected | 0.835 vs 0.864 | 14/15/15 | lost_ordering |
| 1731 | FACT_CHECK | 0xdad201ef | 2026-08-29 | rejected | 0.727 vs 0.867 | 13/15/15 | lost_ordering |
| 1732 | CVE_LOOKUP | 0x236891fe | 2026-08-29 | deregistered | 1.000 vs 1.000 | 15/15/15 | - |
| 1733 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-29 | superseded | 0.874 vs 0.872 | 15/15/15 | - |
| 1734 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.612 vs 0.874 | 14/15/15 | lost_ordering |
| 1735 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.736 vs 0.755 | 12/15/15 | lost_ordering |
| 1736 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.736 vs 0.755 | 12/15/15 | lost_ordering |
| 1737 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.693 vs 0.755 | 15/15/15 | lost_separation |
| 1738 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.812 vs 0.874 | 15/15/15 | lost_separation |
| 1739 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.871 vs 0.874 | 15/15/15 | lost_separation |
| 1740 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.812 vs 0.874 | 15/15/15 | lost_separation |
| 1741 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.933 vs 0.942 | 15/15/15 | lost_separation |
| 1742 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.933 vs 0.942 | 15/15/15 | lost_separation |
| 1743 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.933 vs 0.942 | 15/15/15 | lost_separation |
| 1744 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | superseded | 0.757 vs 0.755 | 15/15/15 | - |
| 1745 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | superseded | 0.759 vs 0.757 | 15/15/15 | - |
| 1746 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.612 vs 0.759 | 15/15/15 | lost_separation |
| 1747 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.626 vs 0.759 | 15/15/15 | lost_separation |
| 1748 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.874 vs 0.874 | 15/15/15 | lost_separation |
| 1749 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.875 vs 0.877 | 15/15/15 | lost_separation |
| 1750 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | superseded | 0.877 vs 0.874 | 15/15/15 | - |
| 1751 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.940 vs 0.942 | 15/15/15 | lost_separation |
| 1752 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.939 vs 0.942 | 15/15/15 | lost_separation |
| 1753 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.937 vs 0.942 | 15/15/15 | lost_separation |
| 1754 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.621 vs 0.879 | 14/15/15 | lost_ordering |
| 1755 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | superseded | 0.879 vs 0.877 | 15/15/15 | - |
| 1756 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | superseded | 0.877 vs 0.877 | 15/15/15 | - |
| 1757 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.868 vs 0.877 | 15/15/15 | lost_separation |
| 1758 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.933 vs 0.942 | 15/15/15 | lost_separation |
| 1759 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.933 vs 0.942 | 15/15/15 | lost_separation |
| 1760 | IP_GEOLOCATION | 0x5c4b38cf | 2026-08-29 | rejected | 0.861 vs 0.925 | 14/15/15 | lost_ordering |
| 1761 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.867 vs 0.942 | 15/15/15 | lost_separation |
| 1762 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.667 vs 0.942 | 15/15/15 | lost_separation |
| 1763 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.860 vs 0.942 | 15/15/15 | lost_separation |
| 1764 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.664 vs 0.942 | 15/15/15 | lost_separation |
| 1765 | LANGUAGE_TRANSLATION | 0xdad201ef | 2026-08-29 | rejected | 0.761 vs 0.759 | 12/15/15 | lost_ordering |
| 1766 | FRAUD_DETECTION | 0xb467f683 | 2026-08-29 | deregistered | - | - | self_vs_unrelated |
| 1767 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-29 | rejected | 0.838 vs 0.792 | 14/15/15 | lost_ordering |
| 1768 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.733 vs 0.942 | 12/15/15 | lost_ordering |
| 1769 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.733 vs 0.942 | 12/15/15 | lost_ordering |
| 1770 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.504 vs 0.942 | 15/15/15 | lost_separation |
| 1771 | CRYPTO_PRICE | 0xfbfb2256 | 2026-08-29 | rejected | 0.416 vs 0.696 | 9/14/15 | lost_ordering |
| 1772 | FRAUD_DETECTION | 0xb467f683 | 2026-08-29 | deregistered | 0.553 vs 0.879 | 15/15/15 | lost_separation |
| 1773 | FRAUD_DETECTION | 0xdad201ef | 2026-08-29 | rejected | 0.877 vs 0.879 | 15/15/15 | lost_separation |
| 1774 | LANGUAGE_TRANSLATION | 0xdad201ef | 2026-08-29 | superseded | 0.759 vs 0.759 | 15/15/15 | - |
| 1775 | CVE_LOOKUP | 0xdad201ef | 2026-08-29 | rejected | 0.937 vs 0.942 | 15/15/15 | lost_separation |
| 1776 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.616 vs 0.759 | 15/15/15 | lost_separation |
| 1777 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.621 vs 0.759 | 15/15/15 | lost_separation |
| 1778 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.630 vs 0.759 | 15/15/15 | lost_separation |
| 1779 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.638 vs 0.759 | 15/15/15 | lost_separation |
| 1780 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.661 vs 0.759 | 15/15/15 | lost_separation |
| 1781 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.600 vs 0.759 | 15/15/15 | lost_separation |
| 1782 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.602 vs 0.759 | 15/15/15 | lost_separation |
| 1783 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.605 vs 0.759 | 15/15/15 | lost_separation |
| 1784 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.607 vs 0.759 | 15/15/15 | lost_separation |
| 1785 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.609 vs 0.759 | 15/15/15 | lost_separation |
| 1786 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.612 vs 0.759 | 15/15/15 | lost_separation |
| 1787 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.613 vs 0.759 | 15/15/15 | lost_separation |
| 1788 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.613 vs 0.759 | 15/15/15 | lost_separation |
| 1789 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.614 vs 0.759 | 15/15/15 | lost_separation |
| 1790 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.615 vs 0.759 | 15/15/15 | lost_separation |
| 1791 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.616 vs 0.759 | 15/15/15 | lost_separation |
| 1792 | FRAUD_DETECTION | 0xb467f683 | 2026-08-29 | deregistered | - | - | load_failed |
| 1793 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.621 vs 0.879 | 14/15/15 | lost_ordering |
| 1794 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.602 vs 0.759 | 15/15/15 | lost_separation |
| 1795 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.666 vs 0.795 | 15/15/15 | lost_separation |
| 1796 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | rejected | 0.730 vs 0.795 | 15/15/15 | lost_separation |
| 1797 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-29 | superseded | 0.795 vs 0.759 | 15/15/15 | - |
| 1798 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-29 | rejected | - | - | hash_mismatch |
| 1799 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.600 vs 0.942 | 9/15/15 | lost_ordering |
| 1800 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.666 vs 0.942 | 11/15/15 | lost_ordering |
| 1801 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.799 vs 0.942 | 15/15/15 | lost_separation |
| 1802 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.402 vs 0.942 | 15/15/15 | lost_separation |
| 1803 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.867 vs 0.942 | 15/15/15 | lost_separation |
| 1804 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.867 vs 0.942 | 15/15/15 | lost_separation |
| 1805 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.867 vs 0.942 | 15/15/15 | lost_separation |
| 1806 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.867 vs 0.942 | 15/15/15 | lost_separation |
| 1807 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-29 | rejected | - | - | hash_mismatch |
| 1808 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.622 vs 0.879 | 15/15/15 | lost_separation |
| 1809 | FRAUD_DETECTION | 0xb467f683 | 2026-08-29 | deregistered | - | - | other |
| 1810 | URL_SCAN | 0x2589cd4a | 2026-08-29 | rejected | 0.740 vs 0.948 | 12/15/15 | lost_ordering |
| 1811 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.933 vs 0.942 | 15/15/15 | lost_separation |
| 1812 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.934 vs 0.942 | 15/15/15 | lost_separation |
| 1813 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.933 vs 0.942 | 15/15/15 | lost_separation |
| 1814 | URL_SCAN | 0x2589cd4a | 2026-08-29 | rejected | 0.736 vs 0.948 | 12/15/15 | lost_ordering |
| 1815 | TEXT_AUTHENTICITY_CHECK | 0x5c4b38cf | 2026-08-29 | rejected | 0.266 vs 0.659 | 12/14/15 | lost_ordering |
| 1816 | URL_SCAN | 0x2589cd4a | 2026-08-29 | rejected | 0.719 vs 0.948 | 12/15/15 | lost_ordering |
| 1817 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.627 vs 0.879 | 15/15/15 | lost_separation |
| 1818 | FRAUD_DETECTION | 0xb467f683 | 2026-08-29 | deregistered | 0.677 vs 0.879 | 14/15/15 | lost_ordering |
| 1819 | CRYPTO_PRICE | 0xfbfb2256 | 2026-08-29 | rejected | 0.417 vs 0.696 | 9/14/15 | lost_ordering |
| 1820 | TEXT_AUTHENTICITY_CHECK | 0x5c4b38cf | 2026-08-29 | rejected | 0.329 vs 0.659 | 8/14/15 | lost_ordering |
| 1821 | FRAUD_DETECTION | 0xb467f683 | 2026-08-29 | deregistered | 0.640 vs 0.879 | 14/15/15 | lost_ordering |
| 1822 | TEXT_AUTHENTICITY_CHECK | 0x5c4b38cf | 2026-08-29 | rejected | 0.503 vs 0.659 | 14/14/15 | lost_separation |
| 1823 | TEXT_AUTHENTICITY_CHECK | 0x5c4b38cf | 2026-08-29 | rejected | 0.399 vs 0.659 | 14/14/15 | lost_separation |
| 1824 | TEXT_AUTHENTICITY_CHECK | 0x5c4b38cf | 2026-08-29 | rejected | 0.533 vs 0.659 | 14/14/15 | lost_separation |
| 1825 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-29 | rejected | - | - | hash_mismatch |
| 1826 | TEXT_AUTHENTICITY_CHECK | 0x5c4b38cf | 2026-08-29 | rejected | 0.413 vs 0.659 | 12/14/15 | lost_ordering |
| 1827 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-29 | rejected | - | - | hash_mismatch |
| 1828 | CVE_LOOKUP | 0xdad201ef | 2026-08-29 | rejected | 0.933 vs 0.942 | 15/15/15 | lost_separation |
| 1829 | FRAUD_DETECTION | 0xdad201ef | 2026-08-29 | superseded | 0.933 vs 0.879 | 15/15/15 | - |
| 1830 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.627 vs 0.879 | 15/15/15 | lost_separation |
| 1831 | LANGUAGE_TRANSLATION | 0xdad201ef | 2026-08-29 | rejected | 0.666 vs 0.795 | 15/15/15 | lost_separation |
| 1832 | TEXT_AUTHENTICITY_CHECK | 0x5c4b38cf | 2026-08-29 | superseded | 0.665 vs 0.659 | 14/14/15 | - |
| 1833 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-29 | rejected | 0.878 vs 0.933 | 15/15/15 | lost_separation |
| 1834 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.627 vs 0.933 | 14/15/15 | lost_ordering |
| 1835 | FRAUD_DETECTION | 0x43605143 | 2026-08-29 | rejected | 0.604 vs 0.933 | 14/15/15 | lost_ordering |
| 1836 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-29 | rejected | 0.558 vs 0.720 | 7/11/11 | time_budget |
| 1837 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-29 | rejected | 0.766 vs 0.933 | 15/15/15 | lost_separation |
| 1838 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.933 vs 0.942 | 15/15/15 | lost_separation |
| 1839 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.933 vs 0.942 | 15/15/15 | lost_separation |
| 1840 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.942 vs 0.942 | 15/15/15 | lost_separation |
| 1841 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-29 | rejected | 0.731 vs 0.933 | 15/15/15 | lost_separation |
| 1842 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | superseded | 0.973 vs 0.942 | 15/15/15 | - |
| 1843 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.956 vs 0.973 | 15/15/15 | lost_separation |
| 1844 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.957 vs 0.973 | 15/15/15 | lost_separation |
| 1845 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.964 vs 0.973 | 15/15/15 | lost_separation |
| 1846 | CVE_LOOKUP | 0x8b224783 | 2026-08-29 | rejected | 0.946 vs 0.973 | 15/15/15 | lost_separation |
| 1847 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-29 | rejected | 0.705 vs 0.933 | 15/15/15 | lost_separation |
| 1848 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-29 | rejected | 0.694 vs 0.933 | 15/15/15 | lost_separation |
| 1849 | WEATHER_FORECAST | 0xc721912d | 2026-08-29 | rejected | 0.769 vs 0.991 | 15/15/15 | lost_separation |
| 1850 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.999 vs 0.999 | 10/10/10 | time_budget |
| 1851 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.999 vs 0.999 | 11/11/11 | time_budget |
| 1852 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | superseded | 0.999 vs 0.933 | 15/15/15 | - |
| 1853 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | rejected | 0.471 vs 0.665 | 13/14/15 | lost_ordering |
| 1854 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | rejected | 0.471 vs 0.665 | 13/14/15 | lost_ordering |
| 1855 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | rejected | 0.392 vs 0.666 | 13/14/15 | lost_ordering |
| 1856 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | rejected | 0.205 vs 0.666 | 13/14/15 | lost_ordering |
| 1857 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | rejected | 0.313 vs 0.666 | 13/14/15 | lost_ordering |
| 1858 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | rejected | 0.207 vs 0.666 | 13/14/15 | lost_ordering |
| 1859 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | rejected | 0.361 vs 0.666 | 13/14/15 | lost_ordering |
| 1860 | WEATHER_FORECAST | 0xc721912d | 2026-08-29 | rejected | 0.800 vs 0.991 | 14/15/15 | lost_ordering |
| 1861 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.999 vs 0.999 | 11/11/11 | time_budget |
| 1862 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.918 vs 0.999 | 15/15/15 | time_budget |
| 1863 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.835 vs 0.999 | 15/15/15 | lost_separation |
| 1864 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.933 vs 0.999 | 15/15/15 | lost_separation |
| 1865 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.933 vs 0.999 | 15/15/15 | lost_separation |
| 1866 | FRAUD_DETECTION | 0x8b224783 | 2026-08-29 | rejected | 0.934 vs 0.999 | 15/15/15 | lost_separation |
| 1867 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | rejected | 0.665 vs 0.666 | 14/14/15 | time_budget |
| 1868 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | rejected | 0.638 vs 0.666 | 14/14/15 | lost_separation |
| 1869 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | rejected | 0.529 vs 0.666 | 14/14/15 | lost_separation |
| 1870 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | rejected | 0.666 vs 0.666 | 14/14/15 | lost_separation |
| 1871 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | superseded | 0.666 vs 0.665 | 14/14/15 | - |
| 1872 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-29 | rejected | 0.666 vs 0.666 | 14/14/15 | lost_separation |
| 1873 | WEATHER_FORECAST | 0xc721912d | 2026-08-30 | rejected | 0.800 vs 0.991 | 14/15/15 | lost_ordering |
| 1874 | ONCHAIN_TX_LOOKUP | 0xcd0a2370 | 2026-08-30 | rejected | 0.779 vs 0.720 | 11/11/11 | time_budget |
| 1875 | ONCHAIN_TX_LOOKUP | 0xcd0a2370 | 2026-08-30 | rejected | 0.769 vs 0.792 | 14/15/15 | lost_ordering |
| 1876 | ONCHAIN_TX_LOOKUP | 0xcd0a2370 | 2026-08-30 | rejected | 0.769 vs 0.792 | 14/15/15 | lost_ordering |
| 1877 | ONCHAIN_TX_LOOKUP | 0xdad201ef | 2026-08-30 | rejected | 0.588 vs 0.792 | 13/15/15 | lost_ordering |
| 1878 | TVL_LOOKUP | 0xdad201ef | 2026-08-30 | rejected | 0.793 vs 0.727 | 13/15/15 | lost_ordering |
| 1879 | CRYPTO_PRICE | 0xdad201ef | 2026-08-30 | rejected | 0.655 vs 0.713 | 14/14/15 | lost_separation |
| 1880 | FRAUD_DETECTION | 0xdad201ef | 2026-08-30 | rejected | 1.000 vs 0.999 | 14/14/14 | time_budget |
| 1881 | LANGUAGE_TRANSLATION | 0xdad201ef | 2026-08-30 | superseded | 0.800 vs 0.795 | 15/15/15 | - |
| 1882 | TEXT_AUTHENTICITY_CHECK | 0xdad201ef | 2026-08-30 | active (champion) | 0.667 vs 0.666 | 14/14/15 | - |
| 1883 | FACT_CHECK | 0xbea5a23d | 2026-08-30 | rejected | 0.210 vs 0.933 | 11/15/15 | lost_ordering |
| 1884 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 15/15/15 | lost_separation |
| 1885 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | superseded | 0.800 vs 0.800 | 15/15/15 | - |
| 1886 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | superseded | 0.800 vs 0.800 | 15/15/15 | - |
| 1887 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.790 vs 0.800 | 15/15/15 | lost_separation |
| 1888 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.713 vs 0.800 | 15/15/15 | lost_separation |
| 1889 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 15/15/15 | lost_separation |
| 1890 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.767 vs 0.800 | 15/15/15 | lost_separation |
| 1891 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.767 vs 0.800 | 15/15/15 | lost_separation |
| 1892 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.727 vs 0.800 | 15/15/15 | lost_separation |
| 1893 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.727 vs 0.800 | 15/15/15 | lost_separation |
| 1894 | ONCHAIN_TX_LOOKUP | 0xcd0a2370 | 2026-08-30 | rejected | 0.766 vs 0.792 | 14/15/15 | lost_ordering |
| 1895 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1896 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1897 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1898 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.666 vs 0.667 | 14/14/15 | lost_separation |
| 1899 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.295 vs 0.667 | 13/14/15 | lost_ordering |
| 1900 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.478 vs 0.667 | 13/14/15 | lost_ordering |
| 1901 | GAS_PRICE | 0xdad201ef | 2026-08-30 | rejected | 0.808 vs 0.972 | 15/15/15 | lost_separation |
| 1902 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.500 vs 0.500 | 9/9/10 | time_budget |
| 1903 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.625 vs 0.625 | 7/7/8 | time_budget |
| 1904 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1905 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1906 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1907 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1908 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1909 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1910 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1911 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1912 | FRAUD_DETECTION | 0xdad201ef | 2026-08-30 | rejected | 1.000 vs 0.999 | 12/12/12 | time_budget |
| 1913 | LANGUAGE_TRANSLATION | 0xdad201ef | 2026-08-30 | superseded | 0.800 vs 0.800 | 15/15/15 | - |
| 1914 | GAS_PRICE | 0xdad201ef | 2026-08-30 | rejected | 0.999 vs 0.972 | 15/15/15 | real_traffic_disagree |
| 1915 | GAME_RESULT | 0xdad201ef | 2026-08-30 | rejected | 0.472 vs 0.561 | 15/15/15 | lost_separation |
| 1916 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.612 vs 0.667 | 14/14/15 | lost_separation |
| 1917 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.612 vs 0.667 | 14/14/15 | lost_separation |
| 1918 | URL_SCAN | 0xdad201ef | 2026-08-30 | rejected | 0.934 vs 0.948 | 15/15/15 | lost_separation |
| 1919 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1920 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.239 vs 0.643 | 13/13/14 | time_budget |
| 1921 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.612 vs 0.667 | 14/14/15 | lost_separation |
| 1922 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1923 | CVE_LOOKUP | 0xdad201ef | 2026-08-30 | superseded | 0.999 vs 0.973 | 15/15/15 | - |
| 1924 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.248 vs 0.667 | 14/14/15 | lost_separation |
| 1925 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 1926 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.248 vs 0.667 | 14/14/15 | lost_separation |
| 1927 | CRYPTO_PRICE | 0xdad201ef | 2026-08-30 | superseded | 0.732 vs 0.713 | 14/14/15 | - |
| 1928 | STORM_ALERT | 0xdad201ef | 2026-08-30 | rejected | 0.867 vs 0.872 | 15/15/15 | lost_separation |
| 1929 | WEB_SEARCH | 0xdad201ef | 2026-08-30 | rejected | 0.470 vs 0.481 | 14/14/15 | lost_separation |
| 1930 | TASK_COMPLETION | 0xdad201ef | 2026-08-30 | superseded | 0.998 vs 0.954 | 15/15/15 | - |
| 1931 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-30 | rejected | 0.766 vs 0.999 | 15/15/15 | lost_separation |
| 1932 | FRAUD_DETECTION | 0xb3fb14fe | 2026-08-30 | rejected | 0.766 vs 0.999 | 15/15/15 | lost_separation |
| 1933 | TEXT_AUTHENTICITY_CHECK | 0x5c4b38cf | 2026-08-30 | rejected | 0.666 vs 0.667 | 14/14/15 | lost_separation |
| 1934 | FACT_CHECK | 0x75cc548c | 2026-08-30 | rejected | 0.667 vs 0.933 | 15/15/15 | lost_separation |
| 1935 | TWITTER_SEARCH | 0x5c4b38cf | 2026-08-30 | superseded | 0.998 vs 0.992 | 32/32/32 | - |
| 1936 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.533 vs 0.667 | 8/14/15 | lost_ordering |
| 1937 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.357 vs 0.643 | 5/13/14 | time_budget |
| 1938 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.467 vs 0.667 | 12/14/15 | lost_ordering |
| 1939 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.200 vs 0.667 | 3/14/15 | lost_ordering |
| 1940 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.000 vs 0.667 | 0/14/15 | scores_collapsed |
| 1941 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.666 vs 0.667 | 12/14/15 | lost_ordering |
| 1942 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.600 vs 0.667 | 12/14/15 | lost_ordering |
| 1943 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.600 vs 0.667 | 11/14/15 | lost_ordering |
| 1944 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.467 vs 0.667 | 12/14/15 | lost_ordering |
| 1945 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.333 vs 0.667 | 8/14/15 | lost_ordering |
| 1946 | CVE_LOOKUP | 0x236891fe | 2026-08-30 | rejected | 0.942 vs 0.999 | 15/15/15 | lost_separation |
| 1947 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | superseded | 1.000 vs 0.999 | 15/15/15 | - |
| 1948 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | superseded | 0.999 vs 0.999 | 15/15/15 | - |
| 1949 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | superseded | 0.999 vs 0.999 | 15/15/15 | - |
| 1950 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.997 vs 0.999 | 15/15/15 | lost_separation |
| 1951 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.977 vs 0.999 | 15/15/15 | lost_separation |
| 1952 | CRYPTO_PRICE | 0x8b224783 | 2026-08-30 | superseded | 0.733 vs 0.732 | 14/14/15 | - |
| 1953 | CRYPTO_PRICE | 0x8b224783 | 2026-08-30 | superseded | 0.732 vs 0.732 | 14/14/15 | - |
| 1954 | CRYPTO_PRICE | 0x8b224783 | 2026-08-30 | rejected | 0.732 vs 0.732 | 14/14/15 | lost_separation |
| 1955 | CRYPTO_PRICE | 0x8b224783 | 2026-08-30 | rejected | 0.731 vs 0.732 | 14/14/15 | lost_separation |
| 1956 | CRYPTO_PRICE | 0x8b224783 | 2026-08-30 | rejected | 0.707 vs 0.732 | 14/14/15 | lost_separation |
| 1957 | CHAT_COMPLETION | 0x6981b47b | 2026-08-30 | rejected | 0.632 vs 0.899 | 15/15/15 | lost_separation |
| 1958 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.386 vs 0.667 | 13/14/15 | lost_ordering |
| 1959 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.389 vs 0.667 | 13/14/15 | lost_ordering |
| 1960 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.400 vs 0.667 | 13/14/15 | lost_ordering |
| 1961 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.416 vs 0.667 | 13/14/15 | lost_ordering |
| 1962 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.823 vs 0.998 | 14/15/15 | lost_ordering |
| 1963 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.907 vs 0.998 | 14/15/15 | lost_ordering |
| 1964 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.889 vs 0.998 | 14/15/15 | lost_ordering |
| 1965 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.862 vs 0.998 | 14/15/15 | lost_ordering |
| 1966 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.809 vs 0.998 | 14/15/15 | lost_ordering |
| 1967 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.388 vs 0.667 | 13/14/15 | lost_ordering |
| 1968 | ACADEMIC_SEARCH | 0x5c4b38cf | 2026-08-30 | rejected | 0.308 vs 0.721 | 13/13/13 | time_budget |
| 1969 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.879 vs 0.998 | 14/15/15 | lost_ordering |
| 1970 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.889 vs 0.998 | 14/15/15 | lost_ordering |
| 1971 | FRAUD_DETECTION | 0xc9cb94f5 | 2026-08-30 | rejected | 0.828 vs 0.999 | 15/15/15 | lost_separation |
| 1972 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.889 vs 0.999 | 14/15/15 | lost_ordering |
| 1973 | AGENT_TASK | 0xc9cb94f5 | 2026-08-30 | rejected | 0.773 vs 0.888 | 32/32/32 | lost_separation |
| 1974 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.889 vs 0.998 | 14/15/15 | lost_ordering |
| 1975 | STOCK_PRICE | 0xc9cb94f5 | 2026-08-30 | rejected | 0.706 vs 0.785 | 15/15/15 | lost_separation |
| 1976 | URL_SCAN | 0xc9cb94f5 | 2026-08-30 | rejected | 0.497 vs 0.948 | 15/15/15 | lost_separation |
| 1977 | WALLET_BALANCE_CHECK | 0xc9cb94f5 | 2026-08-30 | rejected | 0.729 vs 0.863 | 15/15/15 | lost_separation |
| 1978 | TOKEN_HOLDER_COUNT | 0xc9cb94f5 | 2026-08-30 | rejected | 0.712 vs 0.859 | 15/15/15 | lost_separation |
| 1979 | NEWS_SEARCH | 0xc9cb94f5 | 2026-08-30 | rejected | 0.752 vs 0.990 | 12/12/12 | lost_separation |
| 1980 | GAS_PRICE | 0xc9cb94f5 | 2026-08-30 | rejected | 0.671 vs 0.972 | 15/15/15 | lost_separation |
| 1981 | IP_GEOLOCATION | 0xc9cb94f5 | 2026-08-30 | rejected | 0.490 vs 0.923 | 14/15/15 | lost_ordering |
| 1982 | SSL_VERIFICATION | 0xc9cb94f5 | 2026-08-30 | rejected | 0.587 vs 0.925 | 14/15/15 | lost_ordering |
| 1983 | LANGUAGE_TRANSLATION | 0xc9cb94f5 | 2026-08-30 | rejected | 0.547 vs 0.800 | 15/15/15 | lost_separation |
| 1984 | ACADEMIC_SEARCH | 0xc9cb94f5 | 2026-08-30 | rejected | 0.424 vs 0.751 | 14/14/14 | lost_separation |
| 1985 | TEXT_AUTHENTICITY_CHECK | 0xc9cb94f5 | 2026-08-30 | rejected | 0.251 vs 0.667 | 12/14/15 | lost_ordering |
| 1986 | CURRENCY_EXCHANGE | 0xc9cb94f5 | 2026-08-30 | rejected | 0.637 vs 0.999 | 15/15/15 | lost_separation |
| 1987 | TWITTER_SEARCH | 0x5c4b38cf | 2026-08-30 | superseded | 0.999 vs 0.998 | 32/32/32 | - |
| 1988 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.639 vs 0.667 | 14/14/15 | lost_separation |
| 1989 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.613 vs 0.667 | 14/14/15 | lost_separation |
| 1990 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.613 vs 0.667 | 14/14/15 | lost_separation |
| 1991 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.613 vs 0.667 | 14/14/15 | lost_separation |
| 1992 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.559 vs 0.667 | 14/14/15 | lost_separation |
| 1993 | CVE_LOOKUP | 0xdad201ef | 2026-08-30 | superseded | 1.000 vs 1.000 | 15/15/15 | - |
| 1994 | CRYPTO_PRICE | 0xdad201ef | 2026-08-30 | superseded | 0.800 vs 0.800 | 14/14/15 | - |
| 1995 | FRAUD_DETECTION | 0xdad201ef | 2026-08-30 | rejected | 1.000 vs 0.999 | 10/10/10 | time_budget |
| 1996 | LANGUAGE_TRANSLATION | 0xdad201ef | 2026-08-30 | superseded | 0.800 vs 0.800 | 15/15/15 | - |
| 1997 | STORM_ALERT | 0xdad201ef | 2026-08-30 | rejected | 0.933 vs 0.922 | 15/15/15 | real_traffic_disagree |
| 1998 | CHAT_COMPLETION | 0xdad201ef | 2026-08-30 | rejected | 0.899 vs 0.899 | 15/15/15 | lost_separation |
| 1999 | ACADEMIC_SEARCH | 0xdad201ef | 2026-08-30 | rejected | 0.797 vs 0.738 | 10/10/10 | time_budget |
| 2000 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | superseded | 0.999 vs 0.998 | 15/15/15 | - |
| 2001 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.998 vs 0.999 | 15/15/15 | lost_separation |
| 2002 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.998 vs 0.999 | 15/15/15 | lost_separation |
| 2003 | CONTENT_MODERATION | 0xdad201ef | 2026-08-30 | superseded | 1.000 vs 0.990 | 32/32/32 | - |
| 2004 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.992 vs 0.999 | 15/15/15 | lost_separation |
| 2005 | TASK_COMPLETION | 0x8b224783 | 2026-08-30 | rejected | 0.998 vs 0.999 | 15/15/15 | lost_separation |
| 2006 | TEXT_GENERATION | 0xdad201ef | 2026-08-30 | superseded | 1.000 vs 0.984 | 15/15/15 | - |
| 2007 | TELEGRAPH_KNOWLEDGE | 0xdad201ef | 2026-08-30 | superseded | 1.000 vs 0.985 | 15/15/15 | - |
| 2008 | IMAGE_VERIFICATION | 0xdad201ef | 2026-08-30 | superseded | 1.000 vs 0.989 | 6/6/6 | - |
| 2009 | RESEARCH_QUERY | 0xdad201ef | 2026-08-30 | rejected | 1.000 vs 0.990 | 32/32/32 | answer_over_128KiB |
| 2010 | LANGUAGE_GENERATION | 0xdad201ef | 2026-08-30 | superseded | 0.999 vs 0.914 | 15/15/15 | - |
| 2011 | AGENT_TASK | 0xdad201ef | 2026-08-30 | rejected | 0.876 vs 0.888 | 32/32/32 | lost_separation |
| 2012 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.640 vs 0.667 | 14/14/15 | lost_separation |
| 2013 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 2014 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.553 vs 0.615 | 12/12/13 | time_budget |
| 2015 | CHAT_COMPLETION | 0x6981b47b | 2026-08-30 | rejected | 0.660 vs 0.899 | 15/15/15 | lost_separation |
| 2016 | WEATHER_CHECK | 0xdad201ef | 2026-08-30 | rejected | 1.000 vs 0.983 | 7/7/7 | time_budget |
| 2017 | TOKEN_HOLDER_COUNT | 0xdad201ef | 2026-08-30 | superseded | 0.867 vs 0.859 | 15/15/15 | - |
| 2018 | SSL_VERIFICATION | 0xdad201ef | 2026-08-30 | rejected | 0.923 vs 0.914 | 13/13/13 | time_budget |
| 2019 | CHAT_COMPLETION | 0x6981b47b | 2026-08-30 | rejected | 0.660 vs 0.899 | 15/15/15 | lost_separation |
| 2020 | CONTENT_VERIFICATION | 0xdad201ef | 2026-08-30 | superseded | 1.000 vs 0.990 | 15/15/15 | - |
| 2021 | NEWS_SEARCH | 0xdad201ef | 2026-08-30 | rejected | 1.000 vs 0.990 | 12/12/12 | real_traffic_disagree |
| 2022 | IP_GEOLOCATION | 0xdad201ef | 2026-08-30 | rejected | 0.923 vs 0.914 | 13/13/13 | time_budget |
| 2023 | WEATHER_FORECAST | 0xdad201ef | 2026-08-30 | rejected | 0.909 vs 0.901 | 11/11/11 | time_budget |
| 2024 | FACT_CHECK | 0xbea5a23d | 2026-08-30 | rejected | 0.380 vs 0.933 | 15/15/15 | lost_separation |
| 2025 | CRYPTO_PRICE | 0x3c4c9ca9 | 2026-08-30 | rejected | 0.200 vs 0.733 | 10/14/15 | lost_ordering |
| 2026 | CRYPTO_PRICE | 0x3c4c9ca9 | 2026-08-30 | rejected | 0.321 vs 0.733 | 12/14/15 | lost_ordering |
| 2027 | CRYPTO_PRICE | 0x3c4c9ca9 | 2026-08-30 | deregistered | 0.293 vs 0.800 | 11/14/15 | lost_ordering |
| 2028 | CRYPTO_PRICE | 0x3c4c9ca9 | 2026-08-30 | rejected | 0.293 vs 0.800 | 11/14/15 | lost_ordering |
| 2029 | CRYPTO_PRICE | 0x3c4c9ca9 | 2026-08-30 | rejected | 0.353 vs 0.800 | 12/14/15 | lost_ordering |
| 2030 | ACADEMIC_SEARCH | 0x5c4b38cf | 2026-08-30 | rejected | 0.200 vs 0.640 | 10/10/10 | time_budget |
| 2031 | CRYPTO_PRICE | 0x3c4c9ca9 | 2026-08-30 | rejected | 0.317 vs 0.800 | 12/14/15 | lost_ordering |
| 2032 | CRYPTO_PRICE | 0x3c4c9ca9 | 2026-08-30 | rejected | 0.532 vs 0.800 | 12/14/15 | lost_ordering |
| 2033 | ONCHAIN_TX_LOOKUP | 0xdde7b987 | 2026-08-30 | rejected | 0.817 vs 0.720 | 11/11/11 | time_budget |
| 2034 | FRAUD_DETECTION | 0xb467f683 | 2026-08-30 | deregistered | 0.360 vs 0.999 | 11/11/11 | time_budget |
| 2035 | FRAUD_DETECTION | 0xdde7b987 | 2026-08-30 | rejected | 0.786 vs 0.999 | 15/15/15 | lost_separation |
| 2036 | ONCHAIN_TX_LOOKUP | 0xdde7b987 | 2026-08-30 | rejected | 0.811 vs 0.742 | 12/12/12 | time_budget |
| 2037 | FRAUD_DETECTION | 0xdde7b987 | 2026-08-30 | rejected | 0.755 vs 0.999 | 15/15/15 | lost_separation |
| 2038 | ONCHAIN_TX_LOOKUP | 0xdde7b987 | 2026-08-30 | rejected | 0.826 vs 0.762 | 13/13/13 | time_budget |
| 2039 | FRAUD_DETECTION | 0xdde7b987 | 2026-08-30 | rejected | 0.756 vs 0.999 | 15/15/15 | lost_separation |
| 2040 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-30 | rejected | 0.474 vs 0.800 | 14/14/15 | lost_separation |
| 2041 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-30 | rejected | 0.573 vs 0.800 | 12/14/15 | lost_ordering |
| 2042 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-30 | rejected | 0.480 vs 0.720 | 7/11/11 | time_budget |
| 2043 | FRAUD_DETECTION | 0x43605143 | 2026-08-30 | rejected | 0.646 vs 0.999 | 14/15/15 | lost_ordering |
| 2044 | FRAUD_DETECTION | 0x43605143 | 2026-08-30 | rejected | 0.604 vs 0.999 | 14/15/15 | lost_ordering |
| 2045 | FACT_CHECK | 0xbea5a23d | 2026-08-30 | rejected | - | - | hash_mismatch |
| 2046 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-30 | rejected | 0.764 vs 0.800 | 14/14/15 | lost_separation |
| 2047 | FACT_CHECK | 0xbea5a23d | 2026-08-30 | rejected | 0.915 vs 0.933 | 15/15/15 | lost_separation |
| 2048 | FRAUD_DETECTION | 0x43605143 | 2026-08-30 | rejected | 0.604 vs 0.999 | 14/15/15 | lost_ordering |
| 2049 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-30 | rejected | 0.728 vs 0.800 | 13/14/15 | lost_ordering |
| 2050 | FACT_CHECK | 0xbea5a23d | 2026-08-30 | rejected | 0.517 vs 0.933 | 15/15/15 | lost_separation |
| 2051 | FRAUD_DETECTION | 0xb467f683 | 2026-08-30 | rejected | 0.365 vs 0.999 | 15/15/15 | lost_separation |
| 2052 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-30 | rejected | 0.728 vs 0.800 | 13/14/15 | lost_ordering |
| 2053 | FRAUD_DETECTION | 0x43605143 | 2026-08-30 | rejected | 0.604 vs 0.999 | 14/15/15 | lost_ordering |
| 2054 | ONCHAIN_TX_LOOKUP | 0x89fa0983 | 2026-08-30 | deregistered | 0.456 vs 0.661 | 9/9/9 | time_budget |
| 2055 | CONTENT_MODERATION | 0x8b224783 | 2026-08-30 | active (champion) | 0.800 vs 0.800 | 15/15/15 | - |
| 2056 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-30 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2057 | TOKEN_HOLDER_COUNT | 0x8b224783 | 2026-08-30 | active (champion) | 0.857 vs 0.857 | 14/14/14 | - |
| 2058 | CRYPTO_PRICE | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 14/14/15 | lost_separation |
| 2059 | WEATHER_FORECAST | 0x89fa0983 | 2026-08-30 | rejected | 0.904 vs 0.892 | 10/10/10 | time_budget |
| 2060 | CRYPTO_PRICE | 0x8b224783 | 2026-08-30 | superseded | 0.800 vs 0.800 | 14/14/15 | - |
| 2061 | TWITTER_SEARCH | 0x8b224783 | 2026-08-30 | active (champion) | 1.000 vs 0.999 | 32/32/32 | - |
| 2062 | CONTENT_VERIFICATION | 0x8b224783 | 2026-08-30 | active (champion) | 1.000 vs 1.000 | 15/15/15 | - |
| 2063 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2064 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 12/15/15 | lost_ordering |
| 2065 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 12/15/15 | lost_ordering |
| 2066 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 12/15/15 | lost_ordering |
| 2067 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 12/15/15 | lost_ordering |
| 2068 | NEWS_SEARCH | 0x89fa0983 | 2026-08-30 | deregistered | 0.765 vs 0.879 | 11/11/12 | time_budget |
| 2069 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 2070 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 2071 | WEATHER_CHECK | 0x89fa0983 | 2026-08-30 | deregistered | 0.767 vs 0.845 | 7/7/7 | time_budget |
| 2072 | TEXT_AUTHENTICITY_CHECK | 0x39d2bae5 | 2026-08-30 | rejected | 0.345 vs 0.667 | 13/14/15 | lost_ordering |
| 2073 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 0.800 | 15/15/15 | lost_separation |
| 2074 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.534 vs 0.800 | 15/15/15 | lost_separation |
| 2075 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 15/15/15 | lost_separation |
| 2076 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 15/15/15 | lost_separation |
| 2077 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.134 vs 0.800 | 15/15/15 | weak_margin |
| 2078 | ONCHAIN_TX_LOOKUP | 0x89fa0983 | 2026-08-30 | rejected | 0.269 vs 0.693 | 10/10/10 | time_budget |
| 2079 | WEATHER_CHECK | 0x89fa0983 | 2026-08-30 | rejected | 0.225 vs 0.875 | 8/9/9 | time_budget |
| 2080 | NEWS_SEARCH | 0x89fa0983 | 2026-08-30 | rejected | 0.366 vs 0.901 | 13/14/15 | lost_ordering |
| 2081 | FRAUD_DETECTION | 0x43605143 | 2026-08-30 | rejected | 0.678 vs 0.999 | 15/15/15 | lost_separation |
| 2082 | DEEPFAKE_DETECTION | 0x58a17a30 | 2026-08-30 | rejected | 1.000 vs 1.000 | 6/6/6 | lost_separation |
| 2083 | LANGUAGE_GENERATION | 0x58a17a30 | 2026-08-30 | rejected | 0.866 vs 0.999 | 15/15/15 | lost_separation |
| 2084 | FRAUD_DETECTION | 0xb467f683 | 2026-08-30 | deregistered | 0.351 vs 0.998 | 11/11/11 | time_budget |
| 2085 | NEWS_SEARCH | 0x58a17a30 | 2026-08-30 | rejected | 0.667 vs 0.836 | 14/14/15 | lost_separation |
| 2086 | RESEARCH_SYNTHESIS | 0x58a17a30 | 2026-08-30 | rejected | 0.509 vs 0.660 | 11/11/12 | time_budget |
| 2087 | SENTIMENT_ANALYSIS | 0x58a17a30 | 2026-08-30 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 2088 | FRAUD_DETECTION | 0xdad201ef | 2026-08-30 | rejected | 1.000 vs 0.999 | 10/10/10 | time_budget |
| 2089 | WEATHER_FORECAST | 0xdad201ef | 2026-08-30 | rejected | 0.900 vs 0.892 | 10/10/10 | time_budget |
| 2090 | IP_GEOLOCATION | 0xdad201ef | 2026-08-30 | rejected | 1.000 vs 0.988 | 8/8/8 | time_budget |
| 2091 | SSL_VERIFICATION | 0xdad201ef | 2026-08-30 | rejected | 0.889 vs 0.881 | 9/9/9 | time_budget |
| 2092 | ACADEMIC_SEARCH | 0xdad201ef | 2026-08-30 | rejected | 0.797 vs 0.737 | 10/10/10 | time_budget |
| 2093 | RESEARCH_QUERY | 0xdad201ef | 2026-08-30 | rejected | 1.000 vs 0.990 | 32/32/32 | answer_over_128KiB |
| 2094 | CHAT_COMPLETION | 0xdad201ef | 2026-08-30 | rejected | 0.899 vs 0.899 | 15/15/15 | lost_separation |
| 2095 | AGENT_TASK | 0xdad201ef | 2026-08-30 | rejected | 0.846 vs 0.888 | 32/32/32 | lost_separation |
| 2096 | URL_SCAN | 0xdad201ef | 2026-08-30 | rejected | 0.934 vs 0.948 | 15/15/15 | lost_separation |
| 2097 | WEB_SEARCH | 0xdad201ef | 2026-08-30 | rejected | 0.337 vs 0.326 | 9/9/9 | time_budget |
| 2098 | GAME_RESULT | 0xdad201ef | 2026-08-30 | rejected | 0.345 vs 0.561 | 15/15/15 | lost_separation |
| 2099 | GAS_PRICE | 0xd1cf22e7 | 2026-08-30 | rejected | 0.220 vs 0.908 | 15/14/15 | lost_separation |
| 2100 | TEXT_AUTHENTICITY_CHECK | 0xd4c73e99 | 2026-08-30 | rejected | 0.248 vs 0.667 | 7/14/15 | lost_ordering |
| 2101 | IMAGE_VERIFICATION | 0x8b224783 | 2026-08-30 | active (champion) | 1.000 vs 1.000 | 6/6/6 | - |
| 2102 | IMAGE_VERIFICATION | 0x8b224783 | 2026-08-30 | rejected | 1.000 vs 1.000 | 6/6/6 | lost_separation |
| 2103 | IMAGE_VERIFICATION | 0x8b224783 | 2026-08-30 | rejected | 1.000 vs 1.000 | 6/6/6 | lost_separation |
| 2104 | TELEGRAPH_KNOWLEDGE | 0x8b224783 | 2026-08-30 | active (champion) | 1.000 vs 1.000 | 14/14/14 | - |
| 2105 | TELEGRAPH_KNOWLEDGE | 0x8b224783 | 2026-08-30 | rejected | 1.000 vs 1.000 | 11/11/11 | time_budget |
| 2106 | TELEGRAPH_KNOWLEDGE | 0x8b224783 | 2026-08-30 | rejected | - | - | rate_limit |
| 2107 | TEXT_GENERATION | 0x8b224783 | 2026-08-30 | rejected | - | - | rate_limit |
| 2108 | TEXT_GENERATION | 0x8b224783 | 2026-08-30 | rejected | - | - | rate_limit |
| 2109 | TEXT_GENERATION | 0x8b224783 | 2026-08-30 | rejected | - | - | rate_limit |
| 2110 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-30 | rejected | - | - | rate_limit |
| 2111 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-30 | rejected | - | - | rate_limit |
| 2112 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-30 | rejected | - | - | rate_limit |
| 2113 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2114 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2115 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2116 | FRAUD_DETECTION | 0x43605143 | 2026-08-30 | rejected | 0.615 vs 0.999 | 15/15/15 | lost_separation |
| 2117 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2118 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.867 vs 1.000 | 15/15/15 | lost_separation |
| 2119 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.867 vs 1.000 | 15/15/15 | lost_separation |
| 2120 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 2121 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 2122 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 2123 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 2124 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.533 vs 1.000 | 15/15/15 | lost_separation |
| 2125 | FACT_CHECK | 0x75cc548c | 2026-08-30 | rejected | 0.667 vs 0.867 | 15/15/15 | lost_separation |
| 2126 | AI_TEXT_DETECTION | 0x9add0ac3 | 2026-08-30 | rejected | - | - | load_failed |
| 2127 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 2128 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2129 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 2130 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2131 | CVE_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 1.000 vs 1.000 | 15/15/15 | real_traffic_disagree |
| 2132 | NEWS_SEARCH | 0x89fa0983 | 2026-08-30 | rejected | 0.426 vs 0.836 | 14/14/15 | lost_separation |
| 2133 | MEDIA_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.833 vs 0.991 | 6/6/6 | lost_separation |
| 2134 | VIDEO_VERIFICATION | 0x8b224783 | 2026-08-30 | rejected | 0.833 vs 0.992 | 6/6/6 | lost_separation |
| 2135 | RESEARCH_SYNTHESIS | 0x8b224783 | 2026-08-30 | rejected | 0.714 vs 0.848 | 7/7/7 | time_budget |
| 2136 | TVL_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.749 | 13/15/15 | lost_ordering |
| 2137 | STOCK_PRICE | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.740 | 12/15/15 | lost_ordering |
| 2138 | URL_SCAN | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.948 | 12/15/15 | lost_ordering |
| 2139 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 12/15/15 | lost_ordering |
| 2140 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 12/15/15 | lost_ordering |
| 2141 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 12/15/15 | lost_ordering |
| 2142 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 12/15/15 | lost_ordering |
| 2143 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.800 | 12/15/15 | lost_ordering |
| 2144 | TVL_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.749 | 15/15/15 | answer_over_128KiB |
| 2145 | TVL_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.749 | 15/15/15 | answer_over_128KiB |
| 2146 | TVL_LOOKUP | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.749 | 15/15/15 | answer_over_128KiB |
| 2147 | STOCK_PRICE | 0x8b224783 | 2026-08-30 | superseded | 0.800 vs 0.740 | 15/15/15 | - |
| 2148 | STOCK_PRICE | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.740 | 14/15/15 | lost_ordering |
| 2149 | STOCK_PRICE | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 0.740 | 14/15/15 | lost_ordering |
| 2150 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-30 | rejected | 0.439 vs 0.693 | 6/10/10 | time_budget |
| 2151 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-30 | rejected | 1.000 vs 0.999 | 11/11/11 | time_budget |
| 2152 | NEWS_SEARCH | 0x89fa0983 | 2026-08-30 | rejected | 0.538 vs 0.836 | 14/14/15 | lost_separation |
| 2153 | FACT_CHECK | 0x75cc548c | 2026-08-30 | rejected | 0.798 vs 0.867 | 13/15/15 | lost_ordering |
| 2154 | GAS_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | 0.800 vs 0.908 | 14/14/15 | lost_separation |
| 2155 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.533 vs 0.798 | 12/15/15 | lost_ordering |
| 2156 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | 0.666 vs 0.800 | 11/14/15 | lost_ordering |
| 2157 | STOCK_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | 0.733 vs 0.800 | 13/15/15 | lost_ordering |
| 2158 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-30 | rejected | 0.582 vs 0.778 | 10/14/14 | time_budget |
| 2159 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | 0.406 vs 0.749 | 14/15/15 | lost_ordering |
| 2160 | IMAGE_VERIFICATION | 0x8b224783 | 2026-08-30 | rejected | 1.000 vs 1.000 | 6/6/6 | lost_separation |
| 2161 | IMAGE_VERIFICATION | 0x8b224783 | 2026-08-30 | rejected | 1.000 vs 1.000 | 6/6/6 | lost_separation |
| 2162 | TELEGRAPH_KNOWLEDGE | 0x8b224783 | 2026-08-30 | rejected | - | - | rate_limit |
| 2163 | TELEGRAPH_KNOWLEDGE | 0x8b224783 | 2026-08-30 | rejected | 0.929 vs 1.000 | 14/14/14 | lost_separation |
| 2164 | TEXT_GENERATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 2165 | TEXT_GENERATION | 0x8b224783 | 2026-08-30 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 2166 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-30 | rejected | 0.867 vs 0.999 | 15/15/15 | lost_separation |
| 2167 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-30 | rejected | 0.867 vs 0.999 | 15/15/15 | lost_separation |
| 2168 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-30 | rejected | 0.933 vs 0.999 | 14/15/15 | lost_ordering |
| 2169 | FACT_CHECK | 0x75cc548c | 2026-08-30 | rejected | 0.601 vs 0.867 | 13/15/15 | lost_ordering |
| 2170 | FACT_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | - | - | trap_unicode |
| 2171 | GAME_RESULT | 0x5d27fee6 | 2026-08-30 | rejected | - | - | trap_unicode |
| 2172 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | - | - | trap_unicode |
| 2173 | STOCK_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | - | - | trap_unicode |
| 2174 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | - | - | trap_unicode |
| 2175 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | - | - | trap_unicode |
| 2176 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.200 vs 0.667 | 6/14/15 | lost_ordering |
| 2177 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.333 vs 0.991 | 4/6/6 | lost_ordering |
| 2178 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | 0.583 vs 0.743 | 11/12/12 | time_budget |
| 2179 | CVE_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | 0.533 vs 1.000 | 11/15/15 | lost_ordering |
| 2180 | FRAUD_DETECTION | 0x5d27fee6 | 2026-08-30 | rejected | 0.667 vs 0.999 | 13/15/15 | lost_ordering |
| 2181 | FACT_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.400 vs 0.867 | 11/15/15 | lost_ordering |
| 2182 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-30 | rejected | 0.667 vs 0.925 | 13/15/15 | lost_ordering |
| 2183 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-30 | rejected | 0.333 vs 0.756 | 8/15/15 | lost_ordering |
| 2184 | FACT_CHECK | 0x75cc548c | 2026-08-30 | rejected | 0.866 vs 0.867 | 15/15/15 | lost_separation |
| 2185 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.333 vs 0.667 | 13/14/15 | lost_ordering |
| 2186 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.333 vs 0.667 | 13/14/15 | lost_ordering |
| 2187 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-30 | rejected | 0.200 vs 0.667 | 12/14/15 | lost_ordering |
| 2188 | FACT_CHECK | 0x75cc548c | 2026-08-30 | rejected | 0.867 vs 0.867 | 15/15/15 | lost_separation |
| 2189 | GAS_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2190 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2191 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2192 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2193 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2194 | STOCK_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2195 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2196 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2197 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2198 | CVE_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2199 | FRAUD_DETECTION | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2200 | FACT_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2201 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2202 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-30 | rejected | 0.333 vs 0.756 | 8/15/15 | lost_ordering |
| 2203 | FACT_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.042 vs 0.867 | 9/15/15 | weak_margin |
| 2204 | GAS_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2205 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2206 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2207 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2208 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2209 | STOCK_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2210 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.200 vs 0.667 | 6/14/15 | lost_ordering |
| 2211 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.333 vs 0.991 | 4/6/6 | lost_ordering |
| 2212 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | 0.636 vs 0.720 | 11/11/11 | time_budget |
| 2213 | CVE_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | 0.533 vs 1.000 | 11/15/15 | lost_ordering |
| 2214 | FRAUD_DETECTION | 0x5d27fee6 | 2026-08-30 | rejected | 0.667 vs 0.999 | 13/15/15 | lost_ordering |
| 2215 | FACT_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.400 vs 0.867 | 11/15/15 | lost_ordering |
| 2216 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-30 | rejected | 0.667 vs 0.925 | 13/15/15 | lost_ordering |
| 2217 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-30 | rejected | 0.333 vs 0.756 | 8/15/15 | lost_ordering |
| 2218 | FACT_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.042 vs 0.867 | 9/15/15 | weak_margin |
| 2219 | GAME_RESULT | 0x5d27fee6 | 2026-08-30 | rejected | 0.207 vs 0.517 | 14/15/15 | lost_ordering |
| 2220 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.203 vs 0.798 | 12/15/15 | lost_ordering |
| 2221 | STOCK_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | 0.286 vs 0.800 | 14/15/15 | lost_ordering |
| 2222 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | 0.217 vs 0.720 | 7/11/11 | time_budget |
| 2223 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | 0.222 vs 0.749 | 14/15/15 | lost_ordering |
| 2224 | FACT_CHECK | 0x75cc548c | 2026-08-30 | rejected | 0.667 vs 0.867 | 15/15/15 | lost_separation |
| 2225 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-30 | rejected | 1.000 vs 0.999 | 10/10/10 | time_budget |
| 2226 | GAS_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | 0.267 vs 0.908 | 14/14/15 | lost_separation |
| 2227 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | 0.267 vs 0.800 | 11/14/15 | lost_ordering |
| 2228 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-30 | rejected | 0.933 vs 0.999 | 14/15/15 | lost_ordering |
| 2229 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | 0.249 vs 0.749 | 14/15/15 | lost_ordering |
| 2230 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.267 vs 0.798 | 11/15/15 | lost_ordering |
| 2231 | STOCK_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | 0.467 vs 0.800 | 14/15/15 | lost_ordering |
| 2232 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.133 vs 0.667 | 6/14/15 | weak_margin |
| 2233 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.333 vs 0.991 | 4/6/6 | lost_ordering |
| 2234 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | 0.400 vs 0.693 | 10/10/10 | time_budget |
| 2235 | CVE_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | 0.133 vs 1.000 | 8/15/15 | weak_margin |
| 2236 | FRAUD_DETECTION | 0x5d27fee6 | 2026-08-30 | rejected | 0.267 vs 0.999 | 10/15/15 | lost_ordering |
| 2237 | FACT_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | - | - | rate_limit |
| 2238 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-30 | rejected | 0.333 vs 0.925 | 12/15/15 | lost_ordering |
| 2239 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-30 | rejected | 0.133 vs 0.756 | 5/15/15 | weak_margin |
| 2240 | FACT_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.042 vs 0.867 | 9/15/15 | weak_margin |
| 2241 | GAME_RESULT | 0x5d27fee6 | 2026-08-30 | rejected | 0.207 vs 0.517 | 14/15/15 | lost_ordering |
| 2242 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-30 | rejected | 0.237 vs 0.798 | 12/15/15 | lost_ordering |
| 2243 | STOCK_PRICE | 0x5d27fee6 | 2026-08-30 | rejected | 0.304 vs 0.800 | 14/15/15 | lost_ordering |
| 2244 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | 0.172 vs 0.792 | 11/15/15 | lost_ordering |
| 2245 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-30 | rejected | 0.222 vs 0.749 | 14/15/15 | lost_ordering |
| 2246 | FACT_CHECK | 0x75cc548c | 2026-08-30 | rejected | 0.600 vs 0.867 | 9/15/15 | lost_ordering |
| 2247 | TEXT_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 2248 | TEXT_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 2249 | TEXT_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 2250 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 0.999 | 15/15/15 | lost_separation |
| 2251 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2252 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 0.999 | 15/15/15 | lost_separation |
| 2253 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 0.999 | 15/15/15 | lost_separation |
| 2254 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2255 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 0.999 | 15/15/15 | lost_separation |
| 2256 | AI_TEXT_DETECTION | 0x9add0ac3 | 2026-08-31 | rejected | - | - | self_vs_unrelated |
| 2257 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.999 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2258 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2259 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2260 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2261 | FACT_CHECK | 0x75cc548c | 2026-08-31 | rejected | 0.667 vs 0.867 | 15/15/15 | lost_separation |
| 2262 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | 0.008 vs 0.867 | 7/15/15 | weak_margin |
| 2263 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | 0.113 vs 0.517 | 13/15/15 | weak_margin |
| 2264 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | 0.259 vs 0.798 | 11/15/15 | lost_ordering |
| 2265 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.296 vs 0.800 | 13/15/15 | lost_ordering |
| 2266 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.205 vs 0.660 | 7/9/9 | time_budget |
| 2267 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.148 vs 0.749 | 13/15/15 | weak_margin |
| 2268 | FACT_CHECK | 0x75cc548c | 2026-08-31 | rejected | 0.652 vs 0.867 | 15/15/15 | lost_separation |
| 2269 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.267 vs 0.667 | 12/14/15 | lost_ordering |
| 2270 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.267 vs 0.667 | 12/14/15 | lost_ordering |
| 2271 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.133 vs 0.667 | 12/14/15 | weak_margin |
| 2272 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.428 vs 0.999 | 15/15/15 | lost_separation |
| 2273 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.428 vs 0.999 | 15/15/15 | lost_separation |
| 2274 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.428 vs 0.999 | 15/15/15 | lost_separation |
| 2275 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.267 vs 0.908 | 14/14/15 | lost_separation |
| 2276 | CVE_LOOKUP | 0x1691565c | 2026-08-31 | rejected | 0.814 vs 1.000 | 13/15/15 | lost_ordering |
| 2277 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-31 | rejected | 0.802 vs 0.742 | 11/12/12 | time_budget |
| 2278 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2279 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2280 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2281 | TEXT_GENERATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2282 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2283 | TEXT_GENERATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2284 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2285 | TEXT_GENERATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2286 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2287 | TEXT_GENERATION | 0x8b224783 | 2026-08-31 | active (champion) | 1.000 vs 1.000 | 15/15/15 | - |
| 2288 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.666 vs 0.908 | 14/14/15 | lost_separation |
| 2289 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2290 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2291 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2292 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 1.000 | 14/15/15 | lost_ordering |
| 2293 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2294 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2295 | CVE_LOOKUP | 0x1691565c | 2026-08-31 | rejected | 0.759 vs 1.000 | 15/15/15 | lost_separation |
| 2296 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | active (champion) | 0.933 vs 0.867 | 15/15/15 | - |
| 2297 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 0.867 | 15/15/15 | lost_separation |
| 2298 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 0.867 | 15/15/15 | lost_separation |
| 2299 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 0.867 | 15/15/15 | lost_separation |
| 2300 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 0.867 | 15/15/15 | lost_separation |
| 2301 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 0.867 | 15/15/15 | lost_separation |
| 2302 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | 0.733 vs 0.867 | 15/15/15 | lost_separation |
| 2303 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | superseded | 0.867 vs 0.800 | 15/15/15 | - |
| 2304 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2305 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2306 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2307 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2308 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2309 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2310 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.400 vs 0.667 | 12/14/15 | rate_limit |
| 2311 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.400 vs 0.667 | 12/14/15 | lost_ordering |
| 2312 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.231 vs 0.615 | 11/12/13 | time_budget |
| 2313 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.200 vs 0.667 | 12/14/15 | lost_ordering |
| 2314 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 2315 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.600 vs 1.000 | 14/15/15 | lost_ordering |
| 2316 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.600 vs 1.000 | 14/15/15 | lost_ordering |
| 2317 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 2318 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 2319 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 0.933 | 15/15/15 | lost_separation |
| 2320 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 2321 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 2322 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 2323 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 2324 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 2325 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 2326 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 2327 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 2328 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2329 | FACT_CHECK | 0xbea5a23d | 2026-08-31 | rejected | - | - | hash_mismatch |
| 2330 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2331 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.666 vs 0.908 | 14/14/15 | lost_separation |
| 2332 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.400 vs 0.667 | 13/14/15 | time_budget |
| 2333 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.200 vs 0.667 | 13/14/15 | lost_ordering |
| 2334 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.462 vs 0.615 | 11/12/13 | time_budget |
| 2335 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2336 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2337 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2338 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2339 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.666 vs 0.908 | 14/14/15 | lost_separation |
| 2340 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2341 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.666 vs 0.908 | 13/14/15 | lost_ordering |
| 2342 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.666 vs 0.908 | 14/14/15 | lost_separation |
| 2343 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2344 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2345 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2346 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2347 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2348 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2349 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2350 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2351 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2352 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.859 vs 0.908 | 14/14/15 | lost_separation |
| 2353 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2354 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2355 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2356 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2357 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2358 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2359 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2360 | WEATHER_FORECAST | 0xdad201ef | 2026-08-31 | rejected | 0.833 vs 0.826 | 12/12/12 | time_budget |
| 2361 | ACADEMIC_SEARCH | 0xdad201ef | 2026-08-31 | rejected | 0.710 vs 0.710 | 8/8/8 | time_budget |
| 2362 | CONTENT_MODERATION | 0xdad201ef | 2026-08-31 | rejected | 0.800 vs 0.800 | 15/15/15 | lost_separation |
| 2363 | TOKEN_HOLDER_COUNT | 0xdad201ef | 2026-08-31 | rejected | 0.867 vs 0.867 | 15/15/15 | lost_separation |
| 2364 | IP_GEOLOCATION | 0xdad201ef | 2026-08-31 | rejected | 1.000 vs 0.988 | 8/8/8 | time_budget |
| 2365 | CRYPTO_PRICE | 0xdad201ef | 2026-08-31 | superseded | 0.865 vs 0.800 | 14/14/15 | - |
| 2366 | TASK_COMPLETION | 0xdad201ef | 2026-08-31 | rejected | 0.998 vs 0.999 | 15/15/15 | lost_separation |
| 2367 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.887 vs 0.917 | 14/14/15 | lost_separation |
| 2368 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.890 vs 0.917 | 14/14/15 | lost_separation |
| 2369 | WEATHER_CHECK | 0xdad201ef | 2026-08-31 | rejected | 0.833 vs 0.822 | 6/6/6 | time_budget |
| 2370 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.869 vs 0.917 | 14/14/15 | lost_separation |
| 2371 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.883 vs 0.917 | 14/14/15 | lost_separation |
| 2372 | FRAUD_DETECTION | 0xdad201ef | 2026-08-31 | rejected | 1.000 vs 0.999 | 9/9/9 | time_budget |
| 2373 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.798 vs 0.908 | 14/14/15 | lost_separation |
| 2374 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.860 vs 0.908 | 14/14/15 | lost_separation |
| 2375 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.867 vs 0.908 | 14/14/15 | lost_separation |
| 2376 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.827 vs 0.908 | 14/14/15 | lost_separation |
| 2377 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2378 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2379 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2380 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2381 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2382 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2383 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2384 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2385 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2386 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2387 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2388 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2389 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2390 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2391 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.883 vs 0.917 | 14/14/15 | lost_separation |
| 2392 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.870 vs 0.917 | 14/14/15 | lost_separation |
| 2393 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.897 vs 0.917 | 14/14/15 | lost_separation |
| 2394 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.873 vs 0.917 | 14/14/15 | lost_separation |
| 2395 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.883 vs 0.917 | 14/14/15 | lost_separation |
| 2396 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.887 vs 0.917 | 14/14/15 | lost_separation |
| 2397 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2398 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2399 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2400 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2401 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2402 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2403 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2404 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2405 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2406 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2407 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2408 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2409 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2410 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2411 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2412 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2413 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2414 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2415 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2416 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2417 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2418 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2419 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2420 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2421 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2422 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2423 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2424 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2425 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2426 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.200 vs 0.667 | 13/14/15 | lost_ordering |
| 2427 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.467 vs 0.667 | 13/14/15 | lost_ordering |
| 2428 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.385 vs 0.615 | 11/12/13 | time_budget |
| 2429 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 2430 | LANGUAGE_TRANSLATION | 0x8b224783 | 2026-08-31 | rejected | 0.867 vs 0.933 | 15/15/15 | lost_separation |
| 2431 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.133 vs 1.000 | 15/15/15 | weak_margin |
| 2432 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.200 vs 1.000 | 12/15/15 | lost_ordering |
| 2433 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | - | - | rate_limit |
| 2434 | ONCHAIN_TX_LOOKUP | 0xd1cf22e7 | 2026-08-31 | rejected | 0.147 vs 0.660 | 9/9/9 | time_budget |
| 2435 | CRYPTO_PRICE | 0xd1cf22e7 | 2026-08-31 | deregistered | 0.327 vs 0.800 | 14/14/15 | lost_separation |
| 2436 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.999 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2437 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.999 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2438 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.999 vs 0.999 | 10/10/10 | time_budget |
| 2439 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.807 vs 0.908 | 14/14/15 | lost_separation |
| 2440 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.855 vs 0.916 | 14/14/15 | lost_separation |
| 2441 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.883 vs 0.916 | 14/14/15 | lost_separation |
| 2442 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.992 vs 0.999 | 15/15/15 | lost_separation |
| 2443 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.398 vs 0.999 | 15/15/15 | lost_separation |
| 2444 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.861 vs 0.999 | 15/15/15 | lost_separation |
| 2445 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.855 vs 0.908 | 14/14/15 | lost_separation |
| 2446 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.733 vs 1.000 | 14/15/15 | lost_ordering |
| 2447 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 2448 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 2449 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 2450 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.891 vs 0.908 | 14/14/15 | lost_separation |
| 2451 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.885 vs 0.916 | 14/14/15 | lost_separation |
| 2452 | NEWS_SEARCH | 0xd1cf22e7 | 2026-08-31 | rejected | 0.365 vs 0.835 | 14/14/15 | self_match_low |
| 2453 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.877 vs 0.916 | 14/14/15 | lost_separation |
| 2454 | STOCK_PRICE | 0xd1cf22e7 | 2026-08-31 | rejected | 0.243 vs 0.867 | 15/15/15 | lost_separation |
| 2455 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.876 vs 0.916 | 14/14/15 | lost_separation |
| 2456 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.871 vs 0.916 | 14/14/15 | lost_separation |
| 2457 | TVL_LOOKUP | 0xd1cf22e7 | 2026-08-31 | rejected | 0.261 vs 0.764 | 15/15/15 | lost_separation |
| 2458 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.870 vs 0.916 | 14/14/15 | lost_separation |
| 2459 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.860 vs 0.916 | 14/14/15 | lost_separation |
| 2460 | CRYPTO_PRICE | 0xd1cf22e7 | 2026-08-31 | rejected | 0.321 vs 0.800 | 14/14/15 | lost_separation |
| 2461 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2462 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2463 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2464 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2465 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2466 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2467 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2468 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2469 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2470 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2471 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2472 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2473 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2474 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2475 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 2476 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 2477 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 2478 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 2479 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.143 vs 0.643 | 12/13/14 | time_budget |
| 2480 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2481 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.533 vs 0.667 | 13/14/15 | lost_ordering |
| 2482 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2483 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2484 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.467 vs 0.667 | 13/14/15 | lost_ordering |
| 2485 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2486 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2487 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2488 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2489 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2490 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2491 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2492 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2493 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2494 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2495 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2496 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2497 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2498 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2499 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2500 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2501 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2502 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2503 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2504 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2505 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2506 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2507 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2508 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2509 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2510 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2511 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.876 vs 0.916 | 14/14/15 | lost_separation |
| 2512 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.886 vs 0.916 | 14/14/15 | lost_separation |
| 2513 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2514 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2515 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2516 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2517 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2518 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2519 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2520 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2521 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2522 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2523 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2524 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2525 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2526 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2527 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.877 vs 0.916 | 14/14/15 | lost_separation |
| 2528 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2529 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2530 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2531 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2532 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2533 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2534 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2535 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2536 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2537 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2538 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2539 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2540 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2541 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2542 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2543 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2544 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2545 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2546 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2547 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2548 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2549 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2550 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2551 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2552 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2553 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2554 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2555 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2556 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2557 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2558 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2559 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2560 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2561 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2562 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2563 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2564 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2565 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2566 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2567 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2568 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2569 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2570 | FINANCIAL_DATA | 0x9cfd6ba3 | 2026-08-31 | rejected | 0.409 vs 0.775 | 13/14/15 | lost_ordering |
| 2571 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.999 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2572 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.999 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2573 | ONCHAIN_TX_LOOKUP | 0xdde7b987 | 2026-08-31 | rejected | 0.503 vs 0.498 | 6/6/6 | time_budget |
| 2574 | FRAUD_DETECTION | 0xdde7b987 | 2026-08-31 | rejected | 0.998 vs 0.999 | 11/11/11 | time_budget |
| 2575 | WALLET_BALANCE_CHECK | 0xdde7b987 | 2026-08-31 | superseded | 0.732 vs 0.731 | 14/14/15 | - |
| 2576 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.133 vs 0.916 | 14/14/15 | weak_margin |
| 2577 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | 0.333 vs 0.732 | 13/14/15 | lost_ordering |
| 2578 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.200 vs 0.800 | 14/14/15 | lost_separation |
| 2579 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.466 vs 0.867 | 14/15/15 | lost_ordering |
| 2580 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.133 vs 0.764 | 14/15/15 | weak_margin |
| 2581 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | 0.333 vs 0.999 | 14/15/15 | lost_ordering |
| 2582 | ONCHAIN_TX_LOOKUP | 0xd1cf22e7 | 2026-08-31 | rejected | 0.093 vs 0.620 | 5/8/8 | time_budget |
| 2583 | STOCK_PRICE | 0xd1cf22e7 | 2026-08-31 | rejected | 0.324 vs 0.867 | 13/15/15 | lost_ordering |
| 2584 | TVL_LOOKUP | 0xd1cf22e7 | 2026-08-31 | rejected | 0.193 vs 0.764 | 13/15/15 | lost_ordering |
| 2585 | CRYPTO_PRICE | 0xd1cf22e7 | 2026-08-31 | rejected | 0.404 vs 0.800 | 13/14/15 | lost_ordering |
| 2586 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2587 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2588 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2589 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2590 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2591 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2592 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2593 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2594 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2595 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2596 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2597 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2598 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2599 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2600 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2601 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2602 | ONCHAIN_TX_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2603 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2604 | FACT_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2605 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2606 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2607 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2608 | GAME_RESULT | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2609 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2610 | TEXT_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2611 | MEDIA_AUTHENTICITY_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2612 | SPORTS_SCORE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2613 | ACADEMIC_SEARCH | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2614 | FRAUD_DETECTION | 0xdde7b987 | 2026-08-31 | rejected | 0.800 vs 0.999 | 15/15/15 | lost_separation |
| 2615 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | 0.645 vs 0.899 | 15/15/15 | lost_separation |
| 2616 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | 0.643 vs 0.899 | 15/15/15 | lost_separation |
| 2617 | CVE_LOOKUP | 0x236891fe | 2026-08-31 | rejected | 0.928 vs 1.000 | 15/15/15 | lost_separation |
| 2618 | FRAUD_DETECTION | 0xb467f683 | 2026-08-31 | deregistered | 0.141 vs 0.999 | 15/15/15 | weak_margin |
| 2619 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.870 vs 0.916 | 14/14/15 | lost_separation |
| 2620 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.870 vs 0.916 | 14/14/15 | lost_separation |
| 2621 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.864 vs 0.916 | 14/14/15 | lost_separation |
| 2622 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.847 vs 0.916 | 14/14/15 | lost_separation |
| 2623 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | 0.775 vs 0.899 | 15/15/15 | lost_separation |
| 2624 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.869 vs 0.917 | 14/14/15 | lost_separation |
| 2625 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | superseded | 0.917 vs 0.916 | 14/14/15 | - |
| 2626 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.874 vs 0.916 | 14/14/15 | lost_separation |
| 2627 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.891 vs 0.916 | 14/14/15 | lost_separation |
| 2628 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.863 vs 0.916 | 14/14/15 | lost_separation |
| 2629 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.915 vs 0.916 | 14/14/15 | lost_separation |
| 2630 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2631 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2632 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2633 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2634 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2635 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2636 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2637 | WEATHER_FORECAST | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2638 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.870 vs 0.916 | 14/14/15 | lost_separation |
| 2639 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.861 vs 0.916 | 14/14/15 | lost_separation |
| 2640 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2641 | FRAUD_DETECTION | 0xdde7b987 | 2026-08-31 | rejected | 0.998 vs 0.999 | 9/9/9 | time_budget |
| 2642 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-31 | rejected | 1.000 vs 0.999 | 12/12/12 | time_budget |
| 2643 | RESEARCH_SYNTHESIS | 0xdde7b987 | 2026-08-31 | rejected | 0.472 vs 0.707 | 12/13/14 | lost_ordering |
| 2644 | TEXT_GENERATION | 0xdde7b987 | 2026-08-31 | rejected | 0.668 vs 1.000 | 15/15/15 | lost_separation |
| 2645 | WEB_SEARCH | 0xdde7b987 | 2026-08-31 | superseded | 0.708 vs 0.661 | 13/13/13 | - |
| 2646 | FRAUD_DETECTION | 0xb467f683 | 2026-08-31 | deregistered | 0.141 vs 0.999 | 15/15/15 | weak_margin |
| 2647 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.366 vs 0.916 | 11/14/15 | lost_ordering |
| 2648 | GAS_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | load_failed |
| 2649 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | 0.775 vs 0.899 | 15/15/15 | lost_separation |
| 2650 | GAME_RESULT | 0x39d2bae5 | 2026-08-31 | rejected | 0.622 vs 0.557 | 14/15/15 | lost_ordering |
| 2651 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-31 | rejected | 0.933 vs 0.999 | 15/15/15 | lost_separation |
| 2652 | GAME_RESULT | 0x39d2bae5 | 2026-08-31 | rejected | 0.645 vs 0.557 | 14/15/15 | lost_ordering |
| 2653 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | 0.579 vs 0.899 | 15/15/15 | lost_separation |
| 2654 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.133 vs 0.867 | 2/15/15 | weak_margin |
| 2655 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.212 vs 0.764 | 6/15/15 | lost_ordering |
| 2656 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | 0.403 vs 0.999 | 12/15/15 | lost_ordering |
| 2657 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | 0.093 vs 0.732 | 2/14/15 | weak_margin |
| 2658 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | 0.893 vs 0.899 | 15/15/15 | lost_separation |
| 2659 | CVE_LOOKUP | 0x236891fe | 2026-08-31 | superseded | 1.000 vs 1.000 | 15/15/15 | - |
| 2660 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | - | - | rate_limit |
| 2661 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.133 vs 0.867 | 2/15/15 | weak_margin |
| 2662 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.188 vs 0.764 | 5/15/15 | lost_ordering |
| 2663 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | 0.892 vs 0.899 | 15/15/15 | lost_separation |
| 2664 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.084 vs 0.865 | 11/14/15 | weak_margin |
| 2665 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | 0.205 vs 0.999 | 9/15/15 | lost_ordering |
| 2666 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | 0.137 vs 0.732 | 8/14/15 | weak_margin |
| 2667 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.045 vs 0.865 | 2/14/15 | weak_margin |
| 2668 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | 0.891 vs 0.899 | 15/15/15 | lost_separation |
| 2669 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.084 vs 0.865 | 11/14/15 | weak_margin |
| 2670 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-31 | superseded | 1.000 vs 0.999 | 15/15/15 | - |
| 2671 | WEB_SEARCH | 0xd1cf22e7 | 2026-08-31 | rejected | 0.307 vs 0.719 | 14/15/15 | lost_ordering |
| 2672 | TVL_LOOKUP | 0xd1cf22e7 | 2026-08-31 | rejected | 0.211 vs 0.764 | 13/15/15 | lost_ordering |
| 2673 | CRYPTO_PRICE | 0xd1cf22e7 | 2026-08-31 | rejected | 0.467 vs 0.865 | 15/14/15 | lost_separation |
| 2674 | STOCK_PRICE | 0xd1cf22e7 | 2026-08-31 | rejected | 0.382 vs 0.867 | 14/15/15 | lost_ordering |
| 2675 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.291 vs 0.865 | 12/14/15 | lost_ordering |
| 2676 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | 0.227 vs 0.999 | 13/15/15 | lost_ordering |
| 2677 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.211 vs 0.867 | 11/15/15 | lost_ordering |
| 2678 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.223 vs 0.764 | 13/15/15 | lost_ordering |
| 2679 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.283 vs 0.865 | 12/14/15 | lost_ordering |
| 2680 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | 0.224 vs 0.999 | 13/15/15 | lost_ordering |
| 2681 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.205 vs 0.867 | 11/15/15 | lost_ordering |
| 2682 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.219 vs 0.764 | 13/15/15 | lost_ordering |
| 2683 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | 0.899 vs 0.899 | 15/15/15 | lost_separation |
| 2684 | CRYPTO_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.284 vs 0.865 | 12/14/15 | lost_ordering |
| 2685 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | 0.224 vs 0.999 | 13/15/15 | lost_ordering |
| 2686 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.209 vs 0.867 | 11/15/15 | lost_ordering |
| 2687 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.216 vs 0.764 | 13/15/15 | lost_ordering |
| 2688 | CURRENCY_EXCHANGE | 0x5d27fee6 | 2026-08-31 | rejected | 0.067 vs 0.999 | 1/15/15 | weak_margin |
| 2689 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | 0.900 vs 0.899 | 15/15/15 | real_traffic_disagree |
| 2690 | WEB_SEARCH | 0xd1cf22e7 | 2026-08-31 | rejected | 0.307 vs 0.719 | 14/15/15 | lost_ordering |
| 2691 | TVL_LOOKUP | 0xd1cf22e7 | 2026-08-31 | rejected | 0.211 vs 0.764 | 13/15/15 | lost_ordering |
| 2692 | CRYPTO_PRICE | 0xd1cf22e7 | 2026-08-31 | rejected | 0.467 vs 0.865 | 15/14/15 | lost_separation |
| 2693 | STOCK_PRICE | 0xd1cf22e7 | 2026-08-31 | rejected | 0.382 vs 0.867 | 14/15/15 | lost_ordering |
| 2694 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.269 vs 0.867 | 9/15/15 | lost_ordering |
| 2695 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.079 vs 0.764 | 9/15/15 | weak_margin |
| 2696 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | 0.899 vs 0.899 | 15/15/15 | lost_separation |
| 2697 | FRAUD_DETECTION | 0xb467f683 | 2026-08-31 | deregistered | 0.141 vs 1.000 | 15/15/15 | weak_margin |
| 2698 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.212 vs 0.764 | 6/15/15 | lost_ordering |
| 2699 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.212 vs 0.764 | 6/15/15 | lost_ordering |
| 2700 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.212 vs 0.764 | 6/15/15 | lost_ordering |
| 2701 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-31 | rejected | 0.836 vs 0.792 | 14/15/15 | lost_ordering |
| 2702 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.212 vs 0.764 | 6/15/15 | lost_ordering |
| 2703 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.212 vs 0.764 | 6/15/15 | lost_ordering |
| 2704 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.133 vs 0.867 | 2/15/15 | weak_margin |
| 2705 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.133 vs 0.867 | 2/15/15 | weak_margin |
| 2706 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.133 vs 0.867 | 2/15/15 | weak_margin |
| 2707 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.133 vs 0.867 | 2/15/15 | weak_margin |
| 2708 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.133 vs 0.867 | 2/15/15 | weak_margin |
| 2709 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | 0.895 vs 0.899 | 15/15/15 | lost_separation |
| 2710 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-31 | rejected | 0.698 vs 0.859 | 12/15/15 | lost_ordering |
| 2711 | CRYPTO_PRICE | 0xd1cf22e7 | 2026-08-31 | rejected | 0.489 vs 0.865 | 15/14/15 | lost_separation |
| 2712 | STOCK_PRICE | 0xd1cf22e7 | 2026-08-31 | rejected | 0.284 vs 0.867 | 14/15/15 | lost_ordering |
| 2713 | WEB_SEARCH | 0xd1cf22e7 | 2026-08-31 | rejected | 0.305 vs 0.719 | 14/15/15 | lost_ordering |
| 2714 | TVL_LOOKUP | 0xd1cf22e7 | 2026-08-31 | rejected | 0.197 vs 0.764 | 13/15/15 | lost_ordering |
| 2715 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | rejected | 0.899 vs 0.899 | 15/15/15 | lost_separation |
| 2716 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-31 | rejected | - | - | self_vs_unrelated |
| 2717 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2718 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2719 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2720 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 2721 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.999 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2722 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2723 | WEB_SEARCH | 0xdad201ef | 2026-08-31 | rejected | 0.769 vs 0.857 | 14/14/14 | lost_separation |
| 2724 | AGENT_TASK | 0xdad201ef | 2026-08-31 | rejected | 0.937 vs 0.888 | 32/32/32 | real_traffic_disagree |
| 2725 | NEWS_SEARCH | 0xdad201ef | 2026-08-31 | superseded | 0.784 vs 0.753 | 13/13/14 | - |
| 2726 | CHAT_COMPLETION | 0xdad201ef | 2026-08-31 | rejected | 0.840 vs 0.866 | 15/15/15 | lost_separation |
| 2727 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | deregistered | - | - | - |
| 2728 | FACT_CHECK | 0xdad201ef | 2026-08-31 | rejected | 0.857 vs 0.857 | 12/14/14 | lost_ordering |
| 2729 | URL_SCAN | 0xdad201ef | 2026-08-31 | rejected | 0.867 vs 0.854 | 15/15/15 | answer_over_128KiB |
| 2730 | FINANCIAL_DATA | 0xdad201ef | 2026-08-31 | rejected | 0.865 vs 0.867 | 14/14/15 | lost_separation |
| 2731 | VIDEO_VERIFICATION | 0xdad201ef | 2026-08-31 | rejected | 1.000 vs 1.000 | 6/6/6 | lost_separation |
| 2732 | RESEARCH_SYNTHESIS | 0xdad201ef | 2026-08-31 | rejected | 0.500 vs 0.495 | 7/7/8 | time_budget |
| 2733 | NEWS_HEADLINES | 0xdad201ef | 2026-08-31 | rejected | 0.875 vs 0.868 | 8/8/8 | time_budget |
| 2734 | LANGUAGE_TRANSLATION | 0xdad201ef | 2026-08-31 | rejected | 0.467 vs 0.467 | 12/12/15 | lost_separation |
| 2735 | FRAUD_DETECTION | 0xdad201ef | 2026-08-31 | rejected | 0.909 vs 0.909 | 11/11/11 | time_budget |
| 2736 | SPORTS_SCORE | 0xdad201ef | 2026-08-31 | rejected | 0.800 vs 0.800 | 15/15/15 | lost_separation |
| 2737 | GAME_RESULT | 0xdad201ef | 2026-08-31 | rejected | 0.707 vs 0.511 | 14/14/14 | real_traffic_disagree |
| 2738 | GAS_PRICE | 0xdad201ef | 2026-08-31 | rejected | 0.933 vs 0.933 | 14/15/15 | lost_ordering |
| 2739 | MEDIA_AUTHENTICITY_CHECK | 0xdad201ef | 2026-08-31 | superseded | 1.000 vs 0.991 | 6/6/6 | - |
| 2740 | WEATHER_FORECAST | 0xdad201ef | 2026-08-31 | superseded | 0.857 vs 0.850 | 14/14/14 | - |
| 2741 | STOCK_PRICE | 0xdad201ef | 2026-08-31 | superseded | 0.733 vs 0.733 | 15/15/15 | - |
| 2742 | WALLET_BALANCE_CHECK | 0xdad201ef | 2026-08-31 | rejected | 0.733 vs 0.733 | 14/14/15 | lost_separation |
| 2743 | CRYPTO_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.866 vs 0.866 | 15/15/15 | lost_separation |
| 2744 | CRYPTO_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.866 vs 0.866 | 15/15/15 | lost_separation |
| 2745 | CRYPTO_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.865 vs 0.866 | 15/15/15 | lost_separation |
| 2746 | ONCHAIN_TX_LOOKUP | 0xdad201ef | 2026-08-31 | rejected | 0.818 vs 0.813 | 11/11/11 | time_budget |
| 2747 | TVL_LOOKUP | 0xdad201ef | 2026-08-31 | rejected | 0.862 vs 0.749 | 15/15/15 | answer_over_128KiB |
| 2748 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 2749 | CURRENCY_EXCHANGE | 0xdad201ef | 2026-08-31 | rejected | 0.800 vs 0.800 | 14/14/15 | lost_separation |
| 2750 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 2751 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 2752 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 2753 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-31 | rejected | 0.800 vs 0.859 | 13/15/15 | lost_ordering |
| 2754 | GAME_RESULT | 0x39d2bae5 | 2026-08-31 | rejected | 0.740 vs 0.511 | 14/14/14 | real_traffic_disagree |
| 2755 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 2756 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.375 vs 0.500 | 7/7/8 | time_budget |
| 2757 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 2758 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 2759 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.462 vs 0.404 | 15/13/15 | real_traffic_disagree |
| 2760 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.462 vs 0.404 | 15/13/15 | real_traffic_disagree |
| 2761 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.462 vs 0.404 | 15/13/15 | real_traffic_disagree |
| 2762 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.634 vs 0.999 | 15/15/15 | lost_separation |
| 2763 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.533 vs 1.000 | 15/15/15 | lost_separation |
| 2764 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.400 vs 0.667 | 13/14/15 | lost_ordering |
| 2765 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.467 vs 0.667 | 13/14/15 | lost_ordering |
| 2766 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.467 vs 0.667 | 13/14/15 | lost_ordering |
| 2767 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-31 | rejected | 0.748 vs 0.860 | 15/15/15 | lost_separation |
| 2768 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.133 vs 0.667 | 7/14/15 | weak_margin |
| 2769 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.200 vs 0.667 | 12/14/15 | lost_ordering |
| 2770 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.333 vs 0.667 | 12/14/15 | lost_ordering |
| 2771 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.200 vs 0.667 | 12/14/15 | lost_ordering |
| 2772 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.200 vs 0.667 | 12/14/15 | lost_ordering |
| 2773 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.200 vs 0.667 | 12/14/15 | lost_ordering |
| 2774 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-31 | rejected | 0.734 vs 0.860 | 15/15/15 | lost_separation |
| 2775 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-31 | rejected | 0.748 vs 0.860 | 15/15/15 | lost_separation |
| 2776 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-31 | rejected | 0.755 vs 0.865 | 14/14/15 | lost_separation |
| 2777 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.603 vs 0.404 | 15/13/15 | real_traffic_disagree |
| 2778 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2779 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.428 vs 0.999 | 15/15/15 | lost_separation |
| 2780 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.428 vs 0.999 | 15/15/15 | lost_separation |
| 2781 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.428 vs 0.999 | 15/15/15 | lost_separation |
| 2782 | CVE_LOOKUP | 0x1691565c | 2026-08-31 | rejected | 0.798 vs 1.000 | 15/15/15 | lost_separation |
| 2783 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 2784 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 2785 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 2786 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.733 vs 1.000 | 15/15/15 | lost_separation |
| 2787 | CHAT_COMPLETION | 0x6981b47b | 2026-08-31 | superseded | 0.900 vs 0.899 | 15/15/15 | - |
| 2788 | WEB_SEARCH | 0x8b224783 | 2026-08-31 | rejected | 0.668 vs 0.800 | 15/15/15 | lost_separation |
| 2789 | WEB_SEARCH | 0x8b224783 | 2026-08-31 | active (champion) | 0.800 vs 0.752 | 15/15/15 | - |
| 2790 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.714 vs 0.714 | 13/13/14 | lost_separation |
| 2791 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-31 | superseded | 0.714 vs 0.713 | 13/13/14 | - |
| 2792 | FRAUD_DETECTION | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 1.000 | 11/11/11 | time_budget |
| 2793 | FRAUD_DETECTION | 0x8b224783 | 2026-08-31 | active (champion) | 1.000 vs 1.000 | 15/15/15 | - |
| 2794 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.733 vs 0.917 | 15/14/15 | lost_separation |
| 2795 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 0.917 | 14/14/15 | real_traffic_disagree |
| 2796 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-31 | rejected | 0.755 vs 0.865 | 14/14/15 | lost_separation |
| 2797 | TEXT_AUTHENTICITY_CHECK | 0x5c4b38cf | 2026-08-31 | rejected | 0.340 vs 0.667 | 11/14/15 | lost_ordering |
| 2798 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.712 vs 0.713 | 13/13/14 | lost_separation |
| 2799 | WEB_SEARCH | 0x8b224783 | 2026-08-31 | superseded | 0.752 vs 0.709 | 15/15/15 | - |
| 2800 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.733 vs 0.917 | 15/14/15 | lost_separation |
| 2801 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.733 vs 0.917 | 15/14/15 | lost_separation |
| 2802 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.899 vs 0.900 | 15/15/15 | lost_separation |
| 2803 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.899 vs 0.900 | 15/15/15 | lost_separation |
| 2804 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.840 vs 0.866 | 15/15/15 | lost_separation |
| 2805 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-31 | rejected | 0.756 vs 0.792 | 14/15/15 | lost_ordering |
| 2806 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.733 vs 0.917 | 15/14/15 | lost_separation |
| 2807 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.732 vs 0.917 | 15/14/15 | lost_separation |
| 2808 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.733 vs 0.917 | 15/14/15 | lost_separation |
| 2809 | CVE_LOOKUP | 0x1691565c | 2026-08-31 | rejected | 0.798 vs 1.000 | 15/15/15 | lost_separation |
| 2810 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | active (champion) | 0.867 vs 0.866 | 15/15/15 | - |
| 2811 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 0.867 | 15/15/15 | lost_separation |
| 2812 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.801 vs 0.867 | 15/15/15 | lost_separation |
| 2813 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.867 vs 0.900 | 15/15/15 | lost_separation |
| 2814 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.733 vs 0.867 | 15/15/15 | lost_separation |
| 2815 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.846 vs 0.923 | 13/13/13 | time_budget |
| 2816 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.866 vs 0.900 | 15/15/15 | lost_separation |
| 2817 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.203 vs 0.999 | 15/15/15 | lost_separation |
| 2818 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.860 vs 0.999 | 15/15/15 | lost_separation |
| 2819 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.926 vs 0.999 | 15/15/15 | lost_separation |
| 2820 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.861 vs 0.917 | 14/14/15 | lost_separation |
| 2821 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.795 vs 0.917 | 14/14/15 | lost_separation |
| 2822 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.795 vs 0.917 | 14/14/15 | lost_separation |
| 2823 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-31 | rejected | 0.725 vs 0.865 | 15/14/15 | lost_separation |
| 2824 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.730 vs 0.917 | 14/14/15 | lost_separation |
| 2825 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.730 vs 0.917 | 14/14/15 | lost_separation |
| 2826 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.598 vs 0.917 | 14/14/15 | lost_separation |
| 2827 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.867 vs 0.900 | 15/15/15 | lost_separation |
| 2828 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.867 vs 0.900 | 15/15/15 | lost_separation |
| 2829 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.867 vs 0.900 | 15/15/15 | lost_separation |
| 2830 | CVE_LOOKUP | 0x1691565c | 2026-08-31 | rejected | 0.854 vs 0.929 | 14/14/14 | time_budget |
| 2831 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.000 vs 0.404 | 15/13/15 | self_match_low |
| 2832 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.000 vs 0.999 | 15/15/15 | self_match_low |
| 2833 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.000 vs 0.999 | 15/15/15 | self_match_low |
| 2834 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.397 vs 0.999 | 15/15/15 | self_match_low |
| 2835 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.601 vs 0.867 | 15/15/15 | lost_separation |
| 2836 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.864 vs 0.867 | 15/15/15 | lost_separation |
| 2837 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.668 vs 0.867 | 15/15/15 | lost_separation |
| 2838 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.866 vs 0.867 | 15/15/15 | lost_separation |
| 2839 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-31 | rejected | 0.748 vs 0.860 | 15/15/15 | lost_separation |
| 2840 | WEATHER_FORECAST | 0x5c4b38cf | 2026-08-31 | rejected | - | - | load_failed |
| 2841 | TOKEN_HOLDER_COUNT | 0x5c4b38cf | 2026-08-31 | rejected | 0.769 vs 0.923 | 12/13/13 | lost_ordering |
| 2842 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.596 vs 0.404 | 15/13/15 | self_match_low |
| 2843 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.794 vs 0.999 | 15/15/15 | lost_separation |
| 2844 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.860 vs 0.999 | 15/15/15 | lost_separation |
| 2845 | WEATHER_FORECAST | 0x5c4b38cf | 2026-08-31 | rejected | 0.738 vs 0.860 | 14/15/15 | lost_ordering |
| 2846 | WEATHER_FORECAST | 0xb3dcb836 | 2026-08-31 | rejected | 0.732 vs 0.860 | 14/15/15 | lost_ordering |
| 2847 | GAME_RESULT | 0x5c4b38cf | 2026-08-31 | rejected | 0.529 vs 0.562 | 15/15/15 | lost_separation |
| 2848 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.900 vs 0.900 | 10/10/10 | time_budget |
| 2849 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.900 vs 0.900 | 10/10/10 | time_budget |
| 2850 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.909 vs 0.909 | 11/11/11 | time_budget |
| 2851 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.467 vs 0.404 | 11/13/15 | lost_ordering |
| 2852 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2853 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 1.000 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2854 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.664 vs 0.917 | 14/14/15 | lost_separation |
| 2855 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.730 vs 0.917 | 14/14/15 | lost_separation |
| 2856 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.730 vs 0.917 | 14/14/15 | lost_separation |
| 2857 | CRYPTO_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.866 vs 0.866 | 14/14/15 | lost_separation |
| 2858 | CRYPTO_PRICE | 0x8b224783 | 2026-08-31 | superseded | 0.866 vs 0.865 | 14/14/15 | - |
| 2859 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.732 vs 0.933 | 14/14/15 | lost_separation |
| 2860 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.732 vs 0.933 | 14/14/15 | lost_separation |
| 2861 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.666 vs 0.933 | 15/15/15 | lost_separation |
| 2862 | CRYPTO_PRICE | 0xd1cf22e7 | 2026-08-31 | rejected | 0.491 vs 0.866 | 15/14/15 | lost_separation |
| 2863 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.467 vs 1.000 | 15/15/15 | lost_separation |
| 2864 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.333 vs 1.000 | 15/15/15 | lost_separation |
| 2865 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.067 vs 1.000 | 12/15/15 | weak_margin |
| 2866 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.200 vs 1.000 | 15/15/15 | lost_separation |
| 2867 | ONCHAIN_TX_LOOKUP | 0xd1cf22e7 | 2026-08-31 | rejected | 0.125 vs 0.720 | 11/11/11 | time_budget |
| 2868 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.404 vs 0.404 | 13/13/15 | lost_separation |
| 2869 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.469 vs 0.404 | 13/13/15 | real_traffic_disagree |
| 2870 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.401 vs 0.404 | 13/13/15 | lost_separation |
| 2871 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.467 vs 0.404 | 13/13/15 | real_traffic_disagree |
| 2872 | TVL_LOOKUP | 0xdad201ef | 2026-08-31 | rejected | 0.862 vs 0.749 | 15/15/15 | answer_over_128KiB |
| 2873 | CRYPTO_PRICE | 0xdad201ef | 2026-08-31 | superseded | 0.867 vs 0.866 | 15/15/15 | - |
| 2874 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.403 vs 0.404 | 14/13/15 | lost_separation |
| 2875 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.865 vs 0.999 | 15/15/15 | lost_separation |
| 2876 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.865 vs 0.999 | 15/15/15 | lost_separation |
| 2877 | URL_SCAN | 0xdad201ef | 2026-08-31 | rejected | 0.934 vs 0.948 | 15/15/15 | lost_separation |
| 2878 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.865 vs 0.999 | 15/15/15 | lost_separation |
| 2879 | FINANCIAL_DATA | 0xdad201ef | 2026-08-31 | superseded | 0.932 vs 0.885 | 15/15/15 | - |
| 2880 | IP_GEOLOCATION | 0xdad201ef | 2026-08-31 | rejected | 0.863 vs 0.923 | 14/15/15 | lost_ordering |
| 2881 | STOCK_PRICE | 0xdad201ef | 2026-08-31 | rejected | 0.867 vs 0.867 | 15/15/15 | lost_separation |
| 2882 | WALLET_BALANCE_CHECK | 0xdad201ef | 2026-08-31 | superseded | 0.714 vs 0.714 | 13/13/14 | - |
| 2883 | GAME_RESULT | 0xdad201ef | 2026-08-31 | rejected | 0.488 vs 0.562 | 15/15/15 | lost_separation |
| 2884 | GAS_PRICE | 0xdad201ef | 2026-08-31 | superseded | 0.932 vs 0.917 | 14/14/15 | - |
| 2885 | WEB_SEARCH | 0xdad201ef | 2026-08-31 | rejected | 0.800 vs 0.800 | 15/15/15 | lost_separation |
| 2886 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-31 | rejected | 0.609 vs 1.000 | 13/15/15 | lost_ordering |
| 2887 | FACT_CHECK | 0xdad201ef | 2026-08-31 | rejected | 0.929 vs 0.929 | 13/14/14 | lost_ordering |
| 2888 | CRYPTO_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.865 vs 0.867 | 15/15/15 | lost_separation |
| 2889 | CRYPTO_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.865 vs 0.867 | 15/15/15 | lost_separation |
| 2890 | CRYPTO_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.865 vs 0.867 | 15/15/15 | lost_separation |
| 2891 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.403 vs 0.404 | 13/13/15 | lost_separation |
| 2892 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.999 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2893 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.999 vs 0.999 | 15/15/15 | real_traffic_disagree |
| 2894 | STOCK_PRICE | 0xdad201ef | 2026-08-31 | rejected | 0.867 vs 0.867 | 15/15/15 | lost_separation |
| 2895 | FACT_CHECK | 0xdad201ef | 2026-08-31 | rejected | 0.867 vs 0.867 | 13/15/15 | lost_ordering |
| 2896 | TOKEN_HOLDER_COUNT | 0xdad201ef | 2026-08-31 | rejected | 0.923 vs 0.923 | 13/13/13 | lost_separation |
| 2897 | CONTENT_MODERATION | 0xdad201ef | 2026-08-31 | rejected | 0.867 vs 0.867 | 15/15/15 | lost_separation |
| 2898 | AGENT_TASK | 0xdad201ef | 2026-08-31 | rejected | 0.937 vs 0.888 | 32/32/32 | real_traffic_disagree |
| 2899 | ONCHAIN_TX_LOOKUP | 0xdad201ef | 2026-08-31 | rejected | 0.800 vs 0.796 | 10/10/10 | time_budget |
| 2900 | NEWS_SEARCH | 0xdad201ef | 2026-08-31 | rejected | 0.712 vs 0.712 | 14/14/14 | lost_separation |
| 2901 | FACT_CHECK | 0xbea5a23d | 2026-08-31 | rejected | 0.929 vs 0.929 | 14/14/14 | lost_separation |
| 2902 | FRAUD_DETECTION | 0xf97933df | 2026-08-31 | rejected | - | - | self_vs_unrelated |
| 2903 | FRAUD_DETECTION | 0xcc886a72 | 2026-08-31 | rejected | 0.752 vs 0.933 | 15/15/15 | lost_separation |
| 2904 | CRYPTO_PRICE | 0xdad201ef | 2026-08-31 | rejected | 0.867 vs 0.867 | 15/15/15 | lost_separation |
| 2905 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.535 vs 0.867 | 15/15/15 | lost_separation |
| 2906 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.536 vs 0.900 | 15/15/15 | lost_separation |
| 2907 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.801 vs 0.900 | 15/15/15 | lost_separation |
| 2908 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.208 vs 0.758 | 6/15/15 | lost_ordering |
| 2909 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.208 vs 0.758 | 6/15/15 | lost_ordering |
| 2910 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.208 vs 0.758 | 6/15/15 | lost_ordering |
| 2911 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.212 vs 0.758 | 6/15/15 | lost_ordering |
| 2912 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.272 vs 0.733 | 10/15/15 | lost_ordering |
| 2913 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.472 vs 0.404 | 15/13/15 | real_traffic_disagree |
| 2914 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.466 vs 0.404 | 15/13/15 | real_traffic_disagree |
| 2915 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.476 vs 0.404 | 15/13/15 | real_traffic_disagree |
| 2916 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.858 vs 0.999 | 15/15/15 | lost_separation |
| 2917 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2918 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2919 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.272 vs 0.733 | 10/15/15 | lost_ordering |
| 2920 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.265 vs 0.749 | 7/15/15 | lost_ordering |
| 2921 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.265 vs 0.749 | 7/15/15 | lost_ordering |
| 2922 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.265 vs 0.749 | 7/15/15 | lost_ordering |
| 2923 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | 0.242 vs 0.733 | 12/14/15 | lost_ordering |
| 2924 | CHAT_COMPLETION | 0xdad201ef | 2026-08-31 | rejected | 0.844 vs 0.867 | 15/15/15 | lost_separation |
| 2925 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | 0.242 vs 0.733 | 12/14/15 | lost_ordering |
| 2926 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | 0.242 vs 0.733 | 12/14/15 | lost_ordering |
| 2927 | RESEARCH_QUERY | 0xdad201ef | 2026-08-31 | rejected | 1.000 vs 0.988 | 7/7/7 | answer_over_128KiB |
| 2928 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.272 vs 0.733 | 10/15/15 | lost_ordering |
| 2929 | MEDIA_AUTHENTICITY_CHECK | 0xdad201ef | 2026-08-31 | rejected | 1.000 vs 1.000 | 6/6/6 | lost_separation |
| 2930 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.272 vs 0.733 | 10/15/15 | lost_ordering |
| 2931 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.272 vs 0.733 | 10/15/15 | lost_ordering |
| 2932 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.272 vs 0.733 | 10/15/15 | lost_ordering |
| 2933 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.272 vs 0.733 | 10/15/15 | lost_ordering |
| 2934 | VIDEO_VERIFICATION | 0xdad201ef | 2026-08-31 | superseded | 1.000 vs 0.992 | 6/6/6 | - |
| 2935 | RESEARCH_SYNTHESIS | 0xdad201ef | 2026-08-31 | rejected | 0.727 vs 0.721 | 10/10/11 | time_budget |
| 2936 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.079 vs 0.799 | 9/15/15 | weak_margin |
| 2937 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.079 vs 0.799 | 9/15/15 | weak_margin |
| 2938 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.079 vs 0.799 | 9/15/15 | weak_margin |
| 2939 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.079 vs 0.799 | 9/15/15 | weak_margin |
| 2940 | NEWS_SEARCH | 0x89fa0983 | 2026-08-31 | rejected | 0.481 vs 0.835 | 13/14/15 | lost_ordering |
| 2941 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2942 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2943 | SPORTS_SCORE | 0xdad201ef | 2026-08-31 | superseded | 0.933 vs 0.924 | 15/15/15 | - |
| 2944 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2945 | CURRENCY_EXCHANGE | 0xdad201ef | 2026-08-31 | active (champion) | 0.933 vs 0.933 | 15/15/15 | - |
| 2946 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2947 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-08-31 | rejected | 0.680 vs 0.720 | 10/11/11 | time_budget |
| 2948 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2949 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2950 | TASK_COMPLETION | 0xdad201ef | 2026-08-31 | superseded | 1.000 vs 0.999 | 15/15/15 | - |
| 2951 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2952 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2953 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2954 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2955 | STORM_ALERT | 0xdad201ef | 2026-08-31 | rejected | 0.866 vs 0.856 | 15/15/15 | real_traffic_disagree |
| 2956 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2957 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2958 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2959 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2960 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2961 | NEWS_HEADLINES | 0xdad201ef | 2026-08-31 | rejected | 1.000 vs 0.992 | 7/7/7 | time_budget |
| 2962 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2963 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2964 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2965 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2966 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2967 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2968 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2969 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2970 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2971 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2972 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2973 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2974 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2975 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2976 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2977 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2978 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2979 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2980 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2981 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2982 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2983 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2984 | FRAUD_DETECTION | 0x43605143 | 2026-08-31 | rejected | 0.678 vs 1.000 | 15/15/15 | lost_separation |
| 2985 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2986 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2987 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.273 vs 0.867 | 9/15/15 | lost_ordering |
| 2988 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2989 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2990 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2991 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.078 vs 0.758 | 9/15/15 | weak_margin |
| 2992 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.296 vs 0.867 | 7/15/15 | lost_ordering |
| 2993 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.208 vs 0.758 | 10/15/15 | lost_ordering |
| 2994 | WEATHER_CHECK | 0x6981b47b | 2026-08-31 | deregistered | 0.888 vs 0.875 | 9/9/9 | time_budget |
| 2995 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.238 vs 0.867 | 10/15/15 | lost_ordering |
| 2996 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.030 vs 0.758 | 5/15/15 | weak_margin |
| 2997 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.240 vs 0.867 | 12/15/15 | lost_ordering |
| 2998 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.046 vs 0.758 | 12/15/15 | weak_margin |
| 2999 | WEATHER_FORECAST | 0xf6795a9e | 2026-08-31 | rejected | - | - | hash_mismatch |
| 3000 | FRAUD_DETECTION | 0xb467f683 | 2026-08-31 | deregistered | 0.141 vs 1.000 | 15/15/15 | weak_margin |
| 3001 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.865 vs 0.933 | 15/15/15 | lost_separation |
| 3002 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 3003 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.732 vs 0.900 | 15/15/15 | lost_separation |
| 3004 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.598 vs 0.900 | 15/15/15 | lost_separation |
| 3005 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.240 vs 0.867 | 12/15/15 | lost_ordering |
| 3006 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.240 vs 0.867 | 12/15/15 | lost_ordering |
| 3007 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.240 vs 0.867 | 12/15/15 | lost_ordering |
| 3008 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.046 vs 0.758 | 12/15/15 | weak_margin |
| 3009 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.046 vs 0.758 | 12/15/15 | weak_margin |
| 3010 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.046 vs 0.758 | 12/15/15 | weak_margin |
| 3011 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.238 vs 0.867 | 12/15/15 | lost_ordering |
| 3012 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | -0.007 vs 0.799 | 11/15/15 | weak_margin |
| 3013 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | 0.222 vs 0.667 | 12/14/15 | lost_ordering |
| 3014 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.867 vs 0.933 | 15/15/15 | lost_separation |
| 3015 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.801 vs 0.867 | 15/15/15 | lost_separation |
| 3016 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | superseded | 0.933 vs 0.900 | 15/15/15 | - |
| 3017 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.867 vs 0.900 | 15/15/15 | lost_separation |
| 3018 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.259 vs 0.867 | 10/15/15 | lost_ordering |
| 3019 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 3020 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.667 vs 0.667 | 14/14/15 | lost_separation |
| 3021 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | -0.024 vs 0.799 | 5/15/15 | weak_margin |
| 3022 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-31 | active (champion) | 0.692 vs 0.692 | 12/12/13 | - |
| 3023 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.929 vs 0.999 | 15/15/15 | lost_separation |
| 3024 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.929 vs 0.999 | 15/15/15 | lost_separation |
| 3025 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | 0.158 vs 0.692 | 10/12/13 | lost_ordering |
| 3026 | LANGUAGE_GENERATION | 0x8b224783 | 2026-08-31 | rejected | 0.929 vs 0.999 | 15/15/15 | lost_separation |
| 3027 | FINANCIAL_DATA | 0x8b224783 | 2026-08-31 | rejected | 0.867 vs 0.867 | 14/14/15 | lost_separation |
| 3028 | FINANCIAL_DATA | 0x8b224783 | 2026-08-31 | rejected | 0.867 vs 0.867 | 14/14/15 | lost_separation |
| 3029 | FINANCIAL_DATA | 0x8b224783 | 2026-08-31 | active (champion) | 0.867 vs 0.866 | 14/14/15 | - |
| 3030 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | active (champion) | 1.000 vs 1.000 | 15/15/15 | - |
| 3031 | CVE_LOOKUP | 0x8b224783 | 2026-08-31 | rejected | 0.889 vs 0.889 | 9/9/9 | time_budget |
| 3032 | WALLET_BALANCE_CHECK | 0x5d27fee6 | 2026-08-31 | rejected | 0.104 vs 0.692 | 10/12/13 | weak_margin |
| 3033 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.194 vs 0.733 | 12/15/15 | lost_ordering |
| 3034 | TVL_LOOKUP | 0x5d27fee6 | 2026-08-31 | rejected | 0.048 vs 0.799 | 12/15/15 | weak_margin |
| 3035 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.867 vs 0.933 | 15/15/15 | lost_separation |
| 3036 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.867 vs 0.933 | 15/15/15 | lost_separation |
| 3037 | CHAT_COMPLETION | 0x8b224783 | 2026-08-31 | rejected | 0.867 vs 0.933 | 15/15/15 | lost_separation |
| 3038 | CHAT_COMPLETION | 0x5d27fee6 | 2026-08-31 | rejected | -0.015 vs 0.933 | 10/15/15 | weak_margin |
| 3039 | CHAT_COMPLETION | 0x5d27fee6 | 2026-08-31 | rejected | -0.015 vs 0.933 | 10/15/15 | weak_margin |
| 3040 | CHAT_COMPLETION | 0x5d27fee6 | 2026-08-31 | rejected | -0.015 vs 0.933 | 10/15/15 | weak_margin |
| 3041 | CHAT_COMPLETION | 0x5d27fee6 | 2026-08-31 | rejected | -0.015 vs 0.933 | 10/15/15 | weak_margin |
| 3042 | CHAT_COMPLETION | 0x5d27fee6 | 2026-08-31 | rejected | -0.015 vs 0.933 | 10/15/15 | weak_margin |
| 3043 | CHAT_COMPLETION | 0x5d27fee6 | 2026-08-31 | rejected | -0.015 vs 0.933 | 10/15/15 | weak_margin |
| 3044 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 0.933 | 15/15/15 | real_traffic_disagree |
| 3045 | SPORTS_SCORE | 0x8b224783 | 2026-08-31 | active (champion) | 0.867 vs 0.867 | 15/15/15 | - |
| 3046 | TASK_COMPLETION | 0x8b224783 | 2026-08-31 | active (champion) | 1.000 vs 1.000 | 15/15/15 | - |
| 3047 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 0.933 | 15/15/15 | real_traffic_disagree |
| 3048 | SPORTS_SCORE | 0x8b224783 | 2026-08-31 | superseded | 0.867 vs 0.867 | 15/15/15 | - |
| 3049 | TASK_COMPLETION | 0x8b224783 | 2026-08-31 | superseded | 1.000 vs 1.000 | 15/15/15 | - |
| 3050 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-31 | rejected | 0.917 vs 0.917 | 12/12/12 | time_budget |
| 3051 | SPORTS_SCORE | 0x8b224783 | 2026-08-31 | superseded | 0.867 vs 0.866 | 15/15/15 | - |
| 3052 | TASK_COMPLETION | 0x8b224783 | 2026-08-31 | superseded | 1.000 vs 1.000 | 15/15/15 | - |
| 3053 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.238 vs 0.867 | 12/15/15 | lost_ordering |
| 3054 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.238 vs 0.867 | 12/15/15 | lost_ordering |
| 3055 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-31 | rejected | 0.923 vs 0.923 | 13/13/13 | time_budget |
| 3056 | FINANCIAL_DATA | 0x8b224783 | 2026-08-31 | superseded | 0.866 vs 0.865 | 14/14/15 | - |
| 3057 | SPORTS_SCORE | 0x8b224783 | 2026-08-31 | rejected | 0.800 vs 0.800 | 15/15/15 | lost_separation |
| 3058 | TASK_COMPLETION | 0x8b224783 | 2026-08-31 | superseded | 1.000 vs 1.000 | 15/15/15 | - |
| 3059 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-31 | rejected | 0.692 vs 0.692 | 12/12/13 | lost_separation |
| 3060 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 0.933 | 15/15/15 | real_traffic_disagree |
| 3061 | FINANCIAL_DATA | 0x8b224783 | 2026-08-31 | rejected | 0.927 vs 0.927 | 14/14/14 | lost_separation |
| 3062 | SPORTS_SCORE | 0x8b224783 | 2026-08-31 | superseded | 0.866 vs 0.866 | 15/15/15 | - |
| 3063 | TASK_COMPLETION | 0x8b224783 | 2026-08-31 | superseded | 1.000 vs 1.000 | 15/15/15 | - |
| 3064 | WALLET_BALANCE_CHECK | 0x8b224783 | 2026-08-31 | superseded | 0.692 vs 0.692 | 12/12/13 | - |
| 3065 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.718 vs 0.933 | 15/14/15 | lost_separation |
| 3066 | STOCK_PRICE | 0x5d27fee6 | 2026-08-31 | rejected | 0.528 vs 0.867 | 14/15/15 | lost_ordering |
| 3067 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.709 vs 0.933 | 15/14/15 | lost_separation |
| 3068 | GAS_PRICE | 0x8b224783 | 2026-08-31 | rejected | 0.727 vs 0.933 | 15/14/15 | lost_separation |
| 3069 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-08-31 | rejected | 0.933 vs 0.933 | 15/15/15 | real_traffic_disagree |
| 3070 | FINANCIAL_DATA | 0x8b224783 | 2026-08-31 | superseded | 0.927 vs 0.927 | 14/14/14 | - |
| 3071 | SPORTS_SCORE | 0x8b224783 | 2026-08-31 | superseded | 0.866 vs 0.866 | 15/15/15 | - |
| 3072 | TASK_COMPLETION | 0x8b224783 | 2026-08-31 | superseded | 1.000 vs 1.000 | 15/15/15 | - |
| 3073 | FRAUD_DETECTION | 0xb467f683 | 2026-08-31 | deregistered | 0.141 vs 1.000 | 15/15/15 | weak_margin |
| 3074 | CRYPTO_PRICE | 0x6811a9e3 | 2026-08-31 | rejected | 0.706 vs 0.932 | 15/15/15 | lost_separation |
| 3075 | FRAUD_DETECTION | 0xb467f683 | 2026-09-01 | deregistered | 0.141 vs 1.000 | 15/15/15 | weak_margin |
| 3076 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-09-01 | rejected | 0.762 vs 0.720 | 10/11/11 | time_budget |
| 3077 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.800 vs 0.800 | 14/14/15 | lost_separation |
| 3078 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.800 vs 0.800 | 14/14/15 | real_traffic_disagree |
| 3079 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.933 vs 0.933 | 15/15/15 | real_traffic_disagree |
| 3080 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.866 vs 0.999 | 15/15/15 | lost_separation |
| 3081 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.866 vs 0.999 | 15/15/15 | lost_separation |
| 3082 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.866 vs 0.999 | 15/15/15 | lost_separation |
| 3083 | VIDEO_VERIFICATION | 0x8b224783 | 2026-09-01 | rejected | 1.000 vs 1.000 | 6/6/6 | lost_separation |
| 3084 | VIDEO_VERIFICATION | 0x8b224783 | 2026-09-01 | rejected | 1.000 vs 1.000 | 6/6/6 | lost_separation |
| 3085 | VIDEO_VERIFICATION | 0x8b224783 | 2026-09-01 | active (champion) | 1.000 vs 1.000 | 6/6/6 | - |
| 3086 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.333 vs 0.667 | 13/14/15 | lost_ordering |
| 3087 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.333 vs 0.667 | 12/14/15 | lost_ordering |
| 3088 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.267 vs 0.667 | 5/14/15 | lost_ordering |
| 3089 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.933 vs 0.933 | 15/15/15 | real_traffic_disagree |
| 3090 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.933 vs 0.933 | 15/15/15 | real_traffic_disagree |
| 3091 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.933 vs 0.933 | 15/15/15 | real_traffic_disagree |
| 3092 | GAS_PRICE | 0x8b224783 | 2026-09-01 | rejected | 0.777 vs 0.933 | 15/14/15 | lost_separation |
| 3093 | GAS_PRICE | 0x8b224783 | 2026-09-01 | rejected | 0.345 vs 0.933 | 15/14/15 | lost_separation |
| 3094 | GAS_PRICE | 0x8b224783 | 2026-09-01 | rejected | 0.339 vs 0.933 | 14/14/15 | lost_separation |
| 3095 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.858 vs 0.999 | 15/15/15 | lost_separation |
| 3096 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.858 vs 0.999 | 15/15/15 | lost_separation |
| 3097 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.858 vs 0.999 | 15/15/15 | lost_separation |
| 3098 | GAS_PRICE | 0x8b224783 | 2026-09-01 | rejected | 0.782 vs 0.933 | 15/14/15 | lost_separation |
| 3099 | GAS_PRICE | 0x8b224783 | 2026-09-01 | rejected | 0.782 vs 0.933 | 15/14/15 | lost_separation |
| 3100 | GAS_PRICE | 0x8b224783 | 2026-09-01 | rejected | 0.782 vs 0.933 | 15/14/15 | lost_separation |
| 3101 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 3102 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 3103 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 3104 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 3105 | GAS_PRICE | 0x8b224783 | 2026-09-01 | rejected | 0.666 vs 0.933 | 15/14/15 | lost_separation |
| 3106 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.200 vs 0.667 | 11/14/15 | lost_ordering |
| 3107 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.858 vs 0.999 | 15/15/15 | lost_separation |
| 3108 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.858 vs 0.999 | 15/15/15 | lost_separation |
| 3109 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.727 vs 0.999 | 15/15/15 | lost_separation |
| 3110 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.867 vs 0.867 | 15/15/15 | real_traffic_disagree |
| 3111 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.867 vs 0.867 | 15/15/15 | real_traffic_disagree |
| 3112 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.867 vs 0.867 | 15/15/15 | real_traffic_disagree |
| 3113 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 3114 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 3115 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.556 vs 1.000 | 9/9/9 | time_budget |
| 3116 | GAS_PRICE | 0x8b224783 | 2026-09-01 | rejected | 0.931 vs 0.933 | 15/14/15 | lost_separation |
| 3117 | GAS_PRICE | 0x8b224783 | 2026-09-01 | rejected | 0.931 vs 0.933 | 15/14/15 | lost_separation |
| 3118 | GAS_PRICE | 0x8b224783 | 2026-09-01 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 3119 | GAS_PRICE | 0x8b224783 | 2026-09-01 | active (champion) | 0.933 vs 0.933 | 15/15/15 | - |
| 3120 | GAS_PRICE | 0x8b224783 | 2026-09-01 | superseded | 0.933 vs 0.933 | 15/15/15 | - |
| 3121 | GAS_PRICE | 0x8b224783 | 2026-09-01 | superseded | 0.933 vs 0.933 | 15/14/15 | - |
| 3122 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.867 vs 0.867 | 14/15/15 | lost_ordering |
| 3123 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.700 vs 0.700 | 8/9/10 | time_budget |
| 3124 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.867 vs 0.867 | 15/15/15 | real_traffic_disagree |
| 3125 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.790 vs 0.404 | 13/13/15 | real_traffic_disagree |
| 3126 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.856 vs 0.404 | 14/13/15 | real_traffic_disagree |
| 3127 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.856 vs 0.404 | 14/13/15 | real_traffic_disagree |
| 3128 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 3129 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 3130 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 3131 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.867 vs 0.867 | 15/15/15 | real_traffic_disagree |
| 3132 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.867 vs 0.867 | 15/15/15 | real_traffic_disagree |
| 3133 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.867 vs 0.867 | 15/15/15 | real_traffic_disagree |
| 3134 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.933 vs 0.867 | 15/15/15 | real_traffic_disagree |
| 3135 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.933 vs 0.867 | 15/15/15 | real_traffic_disagree |
| 3136 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.933 vs 0.867 | 15/15/15 | real_traffic_disagree |
| 3137 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.401 vs 0.404 | 13/13/15 | lost_separation |
| 3138 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.402 vs 0.404 | 13/13/15 | lost_separation |
| 3139 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 3140 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 3141 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-01 | rejected | 0.600 vs 1.000 | 15/15/15 | lost_separation |
| 3142 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.867 vs 0.867 | 15/15/15 | real_traffic_disagree |
| 3143 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.800 vs 0.800 | 14/14/15 | real_traffic_disagree |
| 3144 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.465 vs 0.404 | 14/13/15 | real_traffic_disagree |
| 3145 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.465 vs 0.404 | 14/13/15 | real_traffic_disagree |
| 3146 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.142 vs 0.404 | 14/13/15 | weak_margin |
| 3147 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.405 vs 0.404 | 13/13/15 | real_traffic_disagree |
| 3148 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.407 vs 0.404 | 13/13/15 | real_traffic_disagree |
| 3149 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-01 | rejected | 0.800 vs 0.867 | 15/15/15 | lost_separation |
| 3150 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.535 vs 0.404 | 13/13/15 | real_traffic_disagree |
| 3151 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.535 vs 0.404 | 13/13/15 | real_traffic_disagree |
| 3152 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-01 | rejected | 0.538 vs 0.404 | 13/13/15 | real_traffic_disagree |
| 3153 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-09-01 | rejected | 0.545 vs 0.861 | 15/15/15 | lost_separation |
| 3154 | FRAUD_DETECTION | 0xb467f683 | 2026-09-01 | deregistered | 0.085 vs 0.933 | 15/15/15 | weak_margin |
| 3155 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-09-01 | rejected | 0.545 vs 0.861 | 15/15/15 | lost_separation |
| 3156 | FRAUD_DETECTION | 0xb467f683 | 2026-09-01 | deregistered | 0.085 vs 0.933 | 15/15/15 | weak_margin |
| 3157 | ONCHAIN_TX_LOOKUP | 0xab705463 | 2026-09-01 | rejected | 0.545 vs 0.861 | 15/15/15 | lost_separation |
| 3158 | FRAUD_DETECTION | 0xb467f683 | 2026-09-02 | deregistered | 0.085 vs 0.933 | 15/15/15 | weak_margin |
| 3159 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-02 | rejected | 0.482 vs 0.404 | 15/13/15 | real_traffic_disagree |
| 3160 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-02 | rejected | 0.468 vs 0.404 | 15/13/15 | real_traffic_disagree |
| 3161 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-02 | rejected | 0.492 vs 0.404 | 15/13/15 | real_traffic_disagree |
| 3162 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-02 | rejected | 0.464 vs 0.404 | 14/13/15 | real_traffic_disagree |
| 3163 | FRAUD_DETECTION | 0xb467f683 | 2026-09-02 | rejected | 0.085 vs 0.933 | 15/15/15 | weak_margin |
| 3164 | MEDIA_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-02 | active (champion) | 1.000 vs 1.000 | 6/6/6 | - |
| 3165 | NEWS_SEARCH | 0x8b224783 | 2026-09-02 | active (champion) | 0.713 vs 0.713 | 14/14/14 | - |
| 3166 | STOCK_PRICE | 0x8b224783 | 2026-09-02 | active (champion) | 0.733 vs 0.733 | 15/15/15 | - |
| 3167 | MEDIA_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-02 | superseded | 1.000 vs 1.000 | 6/6/6 | - |
| 3168 | NEWS_SEARCH | 0x8b224783 | 2026-09-02 | superseded | 0.713 vs 0.712 | 14/14/14 | - |
| 3169 | STOCK_PRICE | 0x8b224783 | 2026-09-02 | superseded | 0.733 vs 0.733 | 15/15/15 | - |
| 3170 | CRYPTO_PRICE | 0x8b224783 | 2026-09-02 | active (champion) | 0.800 vs 0.800 | 15/15/15 | - |
| 3171 | CRYPTO_PRICE | 0x8b224783 | 2026-09-02 | superseded | 0.800 vs 0.800 | 15/15/15 | - |
| 3172 | CRYPTO_PRICE | 0x8b224783 | 2026-09-02 | superseded | 0.800 vs 0.800 | 15/15/15 | - |
| 3173 | WEATHER_FORECAST | 0x8b224783 | 2026-09-02 | active (champion) | 0.857 vs 0.857 | 14/14/14 | - |
| 3174 | WEATHER_FORECAST | 0x8b224783 | 2026-09-02 | superseded | 0.857 vs 0.857 | 14/14/14 | - |
| 3175 | WEATHER_FORECAST | 0x8b224783 | 2026-09-02 | rejected | 0.857 vs 0.857 | 14/14/14 | lost_separation |
| 3176 | MEDIA_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-02 | rejected | 0.833 vs 1.000 | 6/6/6 | lost_separation |
| 3177 | MEDIA_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-02 | rejected | 0.833 vs 1.000 | 6/6/6 | lost_separation |
| 3178 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-02 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 3179 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-02 | rejected | 0.800 vs 1.000 | 15/15/15 | lost_separation |
| 3180 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-02 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 3181 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-02 | rejected | 0.800 vs 0.733 | 14/14/15 | real_traffic_disagree |
| 3182 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-02 | rejected | 0.797 vs 0.733 | 14/14/15 | real_traffic_disagree |
| 3183 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-02 | rejected | 0.798 vs 0.733 | 14/14/15 | real_traffic_disagree |
| 3184 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-02 | rejected | 0.265 vs 0.404 | 14/13/15 | lost_separation |
| 3185 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-02 | rejected | 0.135 vs 0.404 | 14/13/15 | weak_margin |
| 3186 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-02 | rejected | 0.722 vs 0.404 | 14/13/15 | real_traffic_disagree |
| 3187 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-02 | rejected | 0.933 vs 1.000 | 15/15/15 | lost_separation |
| 3188 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-02 | rejected | 0.667 vs 1.000 | 15/15/15 | lost_separation |
| 3189 | FRAUD_DETECTION | 0xb467f683 | 2026-09-02 | rejected | 0.085 vs 0.933 | 15/15/15 | weak_margin |
| 3190 | CRYPTO_PRICE | 0x17548185 | 2026-09-06 | rejected | 0.605 vs 0.533 | 14/13/15 | real_traffic_disagree |
| 3191 | CRYPTO_PRICE | 0x17548185 | 2026-09-06 | rejected | 0.605 vs 0.533 | 14/13/15 | real_traffic_disagree |
| 3192 | ONCHAIN_TX_LOOKUP | 0x44be5240 | 2026-09-07 | rejected | 0.199 vs 0.861 | 9/15/15 | lost_ordering |
| 3193 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-10 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 3194 | LANGUAGE_GENERATION | 0x8b224783 | 2026-09-10 | active (champion) | 0.666 vs 0.404 | 13/13/15 | - |
| 3195 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-10 | rejected | 1.000 vs 1.000 | 15/15/15 | lost_separation |
| 3196 | CHAT_COMPLETION | 0x3b6580f3 | 2026-09-16 | deregistered | - | - | eval_gave_up |
| 3197 | CHAT_COMPLETION | 0xe0909a5a | 2026-09-16 | deregistered | - | - | eval_gave_up |
| 3198 | TEXT_AUTHENTICITY_CHECK | 0x8b224783 | 2026-09-24 | rejected | 0.628 vs 1.000 | 15/15/15 | lost_separation |
| 3199 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-25 | rejected | 0.930 vs 0.933 | 15/15/15 | lost_separation |
| 3200 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-25 | rejected | 0.533 vs 0.933 | 10/15/15 | lost_ordering |
| 3201 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-26 | rejected | 0.864 vs 0.867 | 15/15/15 | lost_separation |
| 3202 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-09-26 | rejected | 0.864 vs 0.867 | 15/15/15 | lost_separation |
| 3203 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-10-01 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 3204 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-10-01 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 3205 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-10-01 | rejected | 0.933 vs 0.933 | 15/15/15 | lost_separation |
| 3206 | KEYWORD_EXTRACTION | 0x8b224783 | 2026-10-01 | rejected | 0.717 vs 0.320 | 12/12/12 | answer_over_128KiB |
| 3207 | FRAUD_RISK | 0x8b224783 | 2026-10-01 | rejected | 0.437 vs 0.176 | 15/13/15 | answer_over_128KiB |
| 3208 | FX_NOW | 0x8b224783 | 2026-10-01 | rejected | 0.730 vs 0.316 | 6/5/6 | real_traffic_disagree |
| 3209 | CURRENCY_EXCHANGE | 0x8b224783 | 2026-10-02 | rejected | 0.999 vs 1.000 | 15/15/15 | lost_separation |
