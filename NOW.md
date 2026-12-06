# Now

Updated 2026-11-01. Read this first in a new session.

## Where we are

- Registered and confirmed for Season II. Kickoff 2026-11-01, close 2026-12-01.
- Track: Evaluators only (`notes/DECISIONS.md`). Budget about 4 to 6 working days across November.
- Research round 1 is done: hackathon site, docs, GitHub, live testnet API, outside sources. Everything is under `research/` and `raw/`.
- Docker toolchain works (`toolchain/`). The official example module builds to 2,594 bytes with 0 imports, and the official tester runs it. It scores a correct paraphrase 0.6667, under the 0.75 self-match floor.

## What we learned that changes the plan

1. The gate, not the idea, decides everything. Most strong modules die on rank agreement (Spearman at least 0.60 against the champion on real miner answers). Being more correct than the champion is not enough if we order answers differently.
2. 86 intents have no champion yet. There the module to agree with is the default scorer (`telegraph-wasm-baseline`), whose source is public. We can measure agreement locally before registering.
3. One address holds 43 of the 45 champions. 12 champions sit at margin 1.0 and cannot be beaten, since ties lose.
4. Live answers are not clean JSON. The node rewrites each miner answer into a short paragraph with a hosted model before scoring, about 47% of those were empty in a late August sample, and ground truths are long Markdown. Test on real rows, not only on tidy fixtures.
5. Season II rules are out (2026-10-22, `research/h2-rules.md`). Evaluators share $2,000: 4 delivery awards of $300, excellence $500 and $300. Score out of 100, need 70 and at least 28/40 on measurement validity. Delivery awards go first to entries that enable the most commercial missions. Evidence must come from 2026-11-01 onward, so build now and register from November 1.

## The V2 reset changes everything below (2026-10-27)

Telegraph moved to Ethereum Sepolia and renamed every intent (`research/reset-2026-10.md`). Our `rank_answer` modules are now refused. Judgment intents take a ModernBERT reward-model adapter instead. The 0.60 Spearman check, the default scorer and the old champions are gone.

Direction since 2026-10-29 (`notes/DECISIONS.md`): lead with evaluation material, meaning signed rows of question, better answer and worse answer uploaded to the pool. 70% of an intent's Evaluator emission goes to material. A pool is used only once 5 different contributors have material in it.

## Work in progress

| Item | Where | State |
|---|---|---|
| Convert our bench sets to pool rows for CORPORATE_REGISTRY_LOOKUP_GENERAL, CRYPTO_TRANSFER_VERIFY_GENERAL, WEATHER_FORECAST_VERIFY_GENERAL, with a local rule checker | `evalpool/` | done, style shortcuts removed, all checks pass |
| New material for two intents whose pools are already live | `evalpool/live/` | done, 120 rows rewritten as matched pairs; hand-reviewed, labelled `synthetic-human-reviewed` (2026-11-01) |
| Old `rank_answer` modules | `scoring/` | retired, kept for their logic |

## Uploaded (2026-11-01)

Testnet address `0xeD75d715Aa9CF3aB85bC40D110207cFe4D5f1E92` (key in untracked `.env`, made by `toolchain/newkey`). Uploaded with `evalpool/upload`:

- TASK_EXECUTION_QUALITY_GENERAL: 60 received, 60 accepted, 0 rejected, all `admitted`.
- CONTRACT_OBLIGATION_AUDIT_GENERAL: 60 received, 60 accepted, 0 rejected, all `admitted` (20 `attested`, 40 `unverified`).

Node responses are in `raw/api/evalpool_*_2026-11-01*`. - CORPORATE_REGISTRY_LOOKUP_GENERAL: 60/60 accepted, `admitted`. Pool now has 3 submitters (2 eligible), so not used until 5.
- CRYPTO_TRANSFER_VERIFY_GENERAL: 60/60 accepted, `admitted`. We are the only submitter.
- WEATHER_FORECAST_VERIFY_GENERAL: 68/68 accepted, `admitted`. Pool has 2 submitters (1 eligible).

- WEATHER_FORECAST_VERIFY_GENERAL add-on: 18/18 accepted (`evalpool/out/WEATHER_FORECAST_VERIFY_GENERAL.add-2026-11.jsonl`), to balance verdict words; the set of 86 passes the kit gate.

Checked 2026-11-01 07:22 UTC: the first 68 weather rows and all 120 live rows are `eligible`. Baseline and audit: `evalpool/baseline/RESULTS.md`.

New intents, uploaded 2026-11-01 after Joel reviewed every row (labels `api-human-reviewed` / `synthetic-human-reviewed`):

- QUESTION_ANSWERING_GENERAL: 91/91 accepted, all `attested`. Bounty #109.
- LIQUIDITY_DEPTH_VERIFY_GENERAL: 80/80 accepted, all `attested`. Bounty #85.
- DELIVERY_WINDOW_VERIFY_GENERAL: 80/80 accepted, 6 `attested`, 74 `unverified`. Bounty #131. We are the only contributor.

Total on the network: 577 rows across 8 intents. Claimed bounty #148 (CRYPTO_TRANSFER_VERIFY); `/progress` due by 2026-11-04 07:30 UTC.

All 577 rows `eligible` (2026-11-01). `/submit` posted and in review on bounties #76, #79, #85, #109, #131, #148. Keep posting `/progress` within 72 hours where a claim is open.

Crypto adapter built and checked (`evalpool/adapter/README.md`), waiting for 5 contributors on the crypto pool before registering. Kit bug report: telegraph-wasm-baseline issue #8.

Entry must describe the human review and the review app: `evalpool/REVIEW_PROCEDURE.md`.

Improvement test: done 2026-11-01, rerun on the five judgment topics 2026-11-07 (`evalpool/improve/RESULTS.md`).

## Next steps

1. Review the material (quality sample in `evalpool/live/REVIEW.md`) and choose the provenance label honestly.
2. The user creates a fresh testnet-only key (Foundry in Docker), kept in an untracked `.env`.
3. From 2026-11-01, upload, only when the user says go. Then look up each row's state.
4. Ask in Discord: will Telegraph seed our three intents; can material count before 5 contributors join; does the mission list move to the new names.

## Open questions

- Whether we need KYC or a specific wallet to receive prizes.

## 2026-11-04 changes (see research/update-2026-11-04.md)
- Rules: Evaluator score now includes 20 points for public updates, tutorials and developer activation. Deadline 2026-12-01 23:59 UTC. Demo video 2 to 5 minutes.
- Crypto, corporate and liquidity are now deterministic (truth sources and a comparator); weather is hybrid. Our pairs for the three deterministic ones won't be used. The crypto adapter is parked.


## Truth sources uploaded (2026-11-04 05:15 UTC)
Six truth sources, all accepted, 0 duplicates, now `admitted` (waiting to become `eligible`):
- CORPORATE_REGISTRY_LOOKUP_GENERAL: GLEIF by legal name and country, GLEIF by LEI.
- LIQUIDITY_DEPTH_VERIFY_GENERAL: GeckoTerminal pool, DEX Screener pair.
- WEATHER_FORECAST_VERIFY_GENERAL: Open-Meteo ERA5 archive, Open-Meteo historical forecast.
Node responses: `raw/api/evalpool_upload_*_2026-11-04T05*`. Next: read back until `eligible`, then draft `/submit` for #79, #85, #76.
All 6 truth sources `eligible` (checked 2026-11-04 10:57 UTC). `/submit` posted 2026-11-04 on #79, #85, #76 (text in `notes/submit-truth-2026-11-04/`).
Airport station truth source (Iowa Environmental Mesonet) uploaded for WEATHER_FORECAST_VERIFY_GENERAL 2026-11-05 08:22 UTC: 1 accepted, now `admitted`; the 2 Open-Meteo rows came back as duplicates, as expected.

## Public updates (3 needed on separate dates)
1. 2026-11-05 09:19 UTC, X: https://x.com/joelk1jose/status/2118272099190210645 (text in `notes/x-updates/2026-11-05.md`).
2. 2026-11-08 06:56 UTC, X: https://x.com/joelk1jose/status/2119323207245406608 (public repo and tutorial; text in `notes/x-updates/2026-11-08.md`).
3. 2026-11-10 04:17 UTC, X: https://x.com/joelk1jose/status/2120008032939815287 (improvement-test result; text in `notes/x-updates/2026-11-10.md`). Three updates on three dates done.

## 2026-11-07 changes
- Weather (#76) is judgment again. Maintainer, 2026-11-05: hybrid is on hold until hybrid scoring is ready, question pairs still count, truth sources aren't needed for now. The node also says `judgment`. This replaces the weather line in the 2026-11-04 section.
- Corporate, liquidity and crypto are still deterministic on the node.
- Airport station source now `eligible`. We have 584 eligible rows: 577 pairs and 7 truth sources.

## 2026-11-08 changes
- Public repo: https://github.com/joeljose/telegraph-evalpool (MIT). It is a filtered copy: third-party pages under `raw/` (except `raw/api/`) are left out, and commits use the GitHub no-reply address. To update it, rebuild the filtered copy the same way and push. Do not push this local repo directly.
- Kit PR for bugs 2 and 3 of issue #8: https://github.com/telegraphprotocol/telegraph-wasm-baseline/pull/10 (text in `notes/kit-pr/pr-10.md`). Closed by us 2026-11-10 as a duplicate of #9 (sadiqkhzn, opened 2026-11-07, same fix, credits #8), with our test result in the closing comment.
- README rewritten with a tutorial for adding material.

## 2026-11-12 tutorial test
Followed the README on a fresh clone of the public repo with a throwaway key: image built from scratch, key made, pair checker, review app, truth checker, three upload dry runs, state calls. All ran. One gap: `evalpool/truth/check.py` crashed with a KeyError for an intent that has no sample questions. It now fails with a message saying to add them. README gained three short notes (first build time, small files are noisy on the shortcut check, the samples message). Nothing was uploaded.

## 2026-11-30, one day before the deadline
- Deadline unchanged: 2026-12-01 23:59 UTC. Final entry goes through https://anjoman.ai/dashboard/hackathon (bounties README), not through GitHub comments.
- Node: all 8 of our intents are judgment class again. 584 rows still eligible. Contributors: task 10, contract 11, weather 9, QA 6, delivery 1, liquidity 10, corporate 8, crypto 5.
- Our six bounty issues were closed on 2026-11-15 when work moved to 15 mission issues (#189 to #203); submissions stay on the closed issues.
- Rules now say adapter-only, material-only and combined entries are each judged on what they contribute. Decision: no adapter, submit material only.
- Entry text: `notes/entry/ENTRY.md`. Video script: `notes/entry/VIDEO_SCRIPT.md`.
- README corrected: it said every review verdict is in `verdicts.json`. That file is empty (the save bug in `evalpool/REVIEW_PROCEDURE.md`), and only the 120 live rows were reviewed in the app.
- Still to do by Joel: star telegraphprotocol/bounties as joeljose, record the video, choose showcase permissions, submit the form.
- Submit form (anjoman.ai/dashboard/submit, seen 2026-11-30): step 1 entry details, then Track 1 miners, Track 2 registered WASM modules only, Track 3 apps. No slot for material-only. Anjoman account wallet is 0x7AA1240bDCcb80Eb70df98c9063Bb91920cF5065, not our contributor address.
- Discord #hackathon, 2026-11-30 04:43 to 04:44 UTC, Muhammad Talha (core team): a material-only Evaluator entry is valid and needs no adapter; where to file it without a WASM module is not confirmed yet and will come with an announcement. Until then: note the wallet used, keep links, IDs and eligibility evidence, prepare the 2 to 5 minute demo, how-to-run steps, a public-safe summary that does not expose protected test material, and the GitHub username that starred the bounties repo.
- joeljose starred telegraphprotocol/bounties on 2026-11-30.
- Open question: our public repo contains all 577 pairs. Half of each pool is the hidden test sample, so judges may see published pairs as exposed test material.

## 2026-12-05: deadline moved, form now has an eval material section

- Announcements (Discord, 2026-12-03 and 2026-12-04): the official form opened on 2026-12-04 at https://anjoman.ai/dashboard/submit. Final development and submission deadline is Tuesday 2026-12-08 08:00 UTC. The form itself says submissions close Mon 2026-12-07 08:00 GMT. Work to the earlier one.
- The form has a new "Eval material" section: "Pick any of the eval material rows you contributed. Every answer here is optional." It lists rows by the wallet of the logged-in Anjoman account.
- Our Anjoman account wallet is 0x7AA1...5065, and the rows were signed by 0xeD75...1E92, so the section shows "No eval material contributed yet". The page says: "Registered miners, WASM modules or eval material with the script? Connect that same wallet and create an account here to see those registrations and make your submissions."
- Nothing submitted yet. Demo video is made (two versions in ~/Videos), not uploaded. Entry text is in notes/entry/ENTRY.md.

## 2026-12-06: form filled, waiting for Joel to submit

- Demo video: https://youtu.be/jNNJNv4z9lw (public, synthetic voice narration stated in the description).
- Joel imported the contributor key into MetaMask himself and signed in to Anjoman with wallet 0xeD75...1E92 (a second Anjoman account; the email account uses 0x7AA1...5065).
- Step 1 saved: project "Telegraph evaluation material (evalpool)", contact @joelk1jose on X, GitHub joeljose (the form confirmed the star), all five sharing boxes, buyer introductions agreed.
- Eval material section: all 584 rows ticked. Each row is its own entry with optional answers. Repo link on every row. Full answers (how to run, evidence, summary, growth links, video, missions from the bounty labels) on the first row of each of the 8 intents. Task and contract rows have no missions because they had no mission bounty.
- Decision: pairs stay public in the repo and the entry says so.
- Form deadline shown: Tue 2026-12-08 08:00 GMT.

## 2026-12-06: submitted

- All 584 eval material rows are submitted on https://anjoman.ai/dashboard/submit under the wallet account 0xeD75...1E92. "My submissions" lists 584 entries: weather 89, liquidity 82, corporate 62, delivery 80, question answering 91, crypto 60, contract 60, task 60.
- One request with all 584 rows failed with "request entity too large" (reference c50b74cc), so the rows went in 8 batches, one per intent. Each batch returned "N submissions sent."
- Each entry can be withdrawn from "My submissions". Nothing was withdrawn.
- Not done: no adapter, no entry in the Miners, WASM or Apps tracks.
