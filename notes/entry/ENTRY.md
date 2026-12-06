Entry text for the Season II submission form (https://anjoman.ai/dashboard/hackathon). Draft, not submitted. Written 2026-11-30. Paste each block into the matching field; the form's field names may differ from the rules page headings used here.

---

## 1. Project details

- Contact: Joel Jose, individual. GitHub `joeljose`, X `@joelk1jose`.
- Track: Evaluators.
- Project name: Telegraph evaluation material (evalpool)
- Entry type: evaluation material only. No adapter is registered.
- Intents: TASK_EXECUTION_QUALITY_GENERAL, CONTRACT_OBLIGATION_AUDIT_GENERAL, WEATHER_FORECAST_VERIFY_GENERAL, QUESTION_ANSWERING_GENERAL, DELIVERY_WINDOW_VERIFY_GENERAL, LIQUIDITY_DEPTH_VERIFY_GENERAL, CORPORATE_REGISTRY_LOOKUP_GENERAL, CRYPTO_TRANSFER_VERIFY_GENERAL.
- Missions these intents serve (from the mission labels on bounties #76, #79, #85, #109, #131, #148): Autonomous Systems, Commodities, Conflict Intelligence, Consumer Platform, Mining & Power, Resources & Agriculture, Asset Management, Institutional Markets, Legal, Exchange, Stablecoin, Web3 Native & DeFi, Model Economy, Personal Agent, Consumer Automation.
- Working link: https://github.com/joeljose/telegraph-evalpool
- Contributor address on the testnet: `0xeD75d715Aa9CF3aB85bC40D110207cFe4D5f1E92`
- GitHub username that starred the bounties repository: `joeljose`

## 2. Short demo

Video link: https://youtu.be/jNNJNv4z9lw (public, 3 min 4 s, synthetic voice narration; made by `notes/entry/record_video.py`)

## 3. How to run it

Needs Docker and nothing else. Network: Telegraph V2 testnet (Ethereum Sepolia, node `https://devnode.telegraphprotocol.com`). Cost: none. Uploading evaluation material has no fee or bond, and the wallet needs no funds.

```bash
git clone https://github.com/joeljose/telegraph-evalpool && cd telegraph-evalpool

# 1. Check a file of pairs against the node's rules and the shortcut tests
toolchain/run python3 -I evalpool/live/check.py evalpool/live/TASK_EXECUTION_QUALITY_GENERAL.jsonl
#    expected last line:  == TASK_EXECUTION_QUALITY_GENERAL.jsonl: PASS

# 2. Check the truth sources: rules, plus one live API call per sample question
toolchain/run python3 -I evalpool/truth/check.py
#    expected: "pass" for all 7 sources

# 3. Read back what the node holds for my address (no key needed)
curl -s "https://devnode.telegraphprotocol.com/api/evalpool/submissions/mine?submitter=0xeD75d715Aa9CF3aB85bC40D110207cFe4D5f1E92&intent_id=WEATHER_FORECAST_VERIFY_GENERAL"
#    expected: 89 rows, all "eligible"

# 4. Open the hand-review app
evalpool/live/review/run        # http://localhost:8765

# 5. Optional, needs a GPU with 6 GB: rerun the improvement test (about 20 minutes)
evalpool/improve/safe.sh
```

To add your own material, follow "Tutorial: add your own material" in the README: make a throwaway key with `toolchain/newkey`, write pairs or a truth source, run the checker, then `evalpool/upload <file>` (a dry run unless you add `--send`).

Known limits: the first run builds one Docker image and pulls another (about 870 MB), a few minutes in total. The truth-source check calls public APIs, so it needs network, and GeckoTerminal's free tier can answer 429 on a quick rerun. Step 5 trains one pooled model on my pairs only; it is not the node's hidden test.

## 4. Evidence

What is on the network (read back from the node on 2026-11-30): 584 eligible rows from one address, 0 rejected, 0 on hold. 577 preference pairs across 8 intents and 7 truth sources across 3 intents. All 8 intents were judgment class that day. Node replies to every upload are saved under `raw/api/evalpool_upload_*`.

| Intent | Pairs | Truth sources | Pool contributors on 2026-11-30 |
|---|---|---|---|
| TASK_EXECUTION_QUALITY_GENERAL | 60 | | 10 |
| CONTRACT_OBLIGATION_AUDIT_GENERAL | 60 | | 11 |
| WEATHER_FORECAST_VERIFY_GENERAL | 86 | 3 | 9 |
| QUESTION_ANSWERING_GENERAL | 91 | | 6 |
| DELIVERY_WINDOW_VERIFY_GENERAL | 80 | | 1 |
| LIQUIDITY_DEPTH_VERIFY_GENERAL | 80 | 2 | 10 |
| CORPORATE_REGISTRY_LOOKUP_GENERAL | 60 | 2 | 8 |
| CRYPTO_TRANSFER_VERIFY_GENERAL | 60 | | 5 |

Measurement validity and baseline (`evalpool/baseline/RESULTS.md`):

- A judge that sees only the two answers, not the question, should be at chance. On my files, "pick the longer answer" scores 42% to 53% and a bag-of-words model 48% to 64%. The gate is 65%.
- Judges that read the question do far better: two public reward models (Skywork-Reward-V2, 0.6B and 1.7B) score 65% to 96% zero-shot. The bigger model does better on 7 of 8 files. So the signal is in the question and the facts, and the pairs still leave room: the 1.7B model misses 1 in 4 crypto and liquidity pairs.
- All 8 files pass the dataset gate in Telegraph's own adapter kit, unmodified. The weather file failed it once at 66%; I added 18 real cases where the forecast missed and it now passes.

Demonstrated improvement (`evalpool/improve/RESULTS.md`): Telegraph's adapter kit, unmodified, trained on part of my pairs and scored on pairs it never saw, 5 folds.

- All 8 intents, 577 pairs: 53% untrained to 67% trained at the kit's default 3 epochs; 72% to 74% at three longer settings, all reported.
- The 5 intents that were judgment on 2026-11-07, 377 pairs: 60% to 75%. 106 pairs went from wrong to right and 50 from right to wrong (sign test p = 8.6e-6).
- Limits, stated in the file: one seed, one pooled model, held-out pairs from the same builder as the training pairs, liquidity barely moves (55% to about 60%), question answering at 67%.

Integrity (`evalpool/INTEGRITY.md`, `evalpool/REVIEW_PROCEDURE.md`):

- Matched pairs: both answers have the same shape and length and differ in the one fact that decides the question. The first 120 live rows scored 78% and 81% on the bag-of-words test, so all 120 were rewritten.
- Facts come from named sources: GLEIF, on-chain reads, Open-Meteo and ERA5, Kraken, Coinbase Exchange, Bitstamp and Gemini order books, Wikipedia, World Bank, Federal Register, USPS rules, Common Paper clauses.
- I read every pair before upload, 120 of them blind in a local review app. Limit: the app did not save a per-row record of that pass (a save bug, since fixed), so the review rests on my word and on the scripted checks.
- The 35 pairs that both public models got wrong were re-solved from the prompt and checked against the sources. None was mislabelled; 5 small flaws are listed.
- One contributor address throughout. No second wallet.

Truth sources (`evalpool/truth/`): 7 free, no-key public APIs in the node's miner format, each checked live against sample questions with known answers. GLEIF by name and by LEI for corporate registry, GeckoTerminal and DEX Screener for liquidity, Open-Meteo ERA5, Open-Meteo historical forecast and Iowa Environmental Mesonet station data for weather. All 7 were accepted and became eligible while those intents were deterministic or hybrid.

Bounty threads with my `/submit`: telegraphprotocol/bounties #76, #79, #85, #109, #131, #148 (closed 2026-11-15 when work moved to the mission issues; the submissions stay on them).

Upstream: `telegraphprotocol/telegraph-wasm-baseline` issue #8 reports four kit bugs I hit following the adapter README. PR #9 by another contributor fixes two of them and credits the report. My own PR #10 made the same fix, so I closed it as a duplicate and left my test result there.

## 5. Short public summary

I built evaluation material for eight Telegraph intents, along with the tools to check, review and upload it. 577 preference pairs and 7 truth sources are live on the V2 testnet, all eligible, none rejected.

The pairs are built so that the only way to pick the better answer is to read the question: both answers look alike and differ in one fact. A model that sees only the answers scores near chance on them. Telegraph's own adapter kit, trained on part of the pairs, goes from 53% to about 72% on pairs it never saw.

What does not work yet: I registered no adapter, the delivery-window pool has only my material so it is not in use, and liquidity pairs barely teach the small base model.

Anyone can try it or add material with Docker alone. The README has a four-step tutorial, from a throwaway key to rows that are eligible on the node: https://github.com/joeljose/telegraph-evalpool

Growth evidence:

- Updates on four dates, each stating that I am entered in a prize contest:
  - 2026-11-05: https://x.com/joelk1jose/status/2118272099190210645
  - 2026-11-08: https://x.com/joelk1jose/status/2119323207245406608
  - 2026-11-10: https://x.com/joelk1jose/status/2120008032939815287
  - 2026-12-06: https://x.com/joelk1jose/status/2129607401066438820 (posted after the form was submitted, so it is not in the form's link field)
- Tutorial: the README of the repo above. I ran it myself on a fresh clone with a throwaway key on 2026-11-12.
- Outside testing: one invited tester, `jeffreyjose07`, ran the tutorial at my request and reported four problems in https://github.com/joeljose/telegraph-evalpool/issues/1. All four were fixed the same day. His issue says he was asked, that the Docker images were already on his machine, and that he uploaded nothing, so count it as a light test.
- Technical discussion: kit issue #8 and PR #10 above.
- Adoption: none to claim. The repo has no stars or forks.

## 6. Showcase permission

(Joel to choose.) Suggested: the repo, README, tutorial, the three posts and the demo video may be shared publicly. Buyer introductions: yes or no.
