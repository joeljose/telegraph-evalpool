# Integrity and resistance to manipulation

Written 2026-11-01. What could go wrong with our evaluation material, what we did about each risk, the numbers that show it, and what is still weak. Every number here can be rerun with the commands at the end.

## The material in one paragraph

577 preference pairs across 8 intents, uploaded from one address (`0xeD75d715Aa9CF3aB85bC40D110207cFe4D5f1E92`) on 2026-11-01, all `eligible` on the node. Each pair is a question, a better answer and a worse answer. The network uses half of each intent's pool, hidden, to decide which scoring adapter wins, and sends questions from the other half to miners. So a flaw in our pairs would either teach an adapter the wrong lesson or reward the wrong miners. That is what this document is about.

| Intent | Pairs | Source of facts | Provenance on the node |
|---|---|---|---|
| TASK_EXECUTION_QUALITY_GENERAL | 60 | original scenarios | unverified |
| CONTRACT_OBLIGATION_AUDIT_GENERAL | 60 | original scenarios, 20 quote Common Paper clauses (CC BY 4.0) | 20 attested, 40 unverified |
| CORPORATE_REGISTRY_LOOKUP_GENERAL | 60 | GLEIF LEI records | unverified |
| CRYPTO_TRANSFER_VERIFY_GENERAL | 60 | on-chain transaction reads | unverified |
| WEATHER_FORECAST_VERIFY_GENERAL | 86 | Open-Meteo forecast and ERA5 archive | unverified |
| QUESTION_ANSWERING_GENERAL | 91 | Wikipedia, World Bank WDI, Federal Register, OpenAlex | attested |
| LIQUIDITY_DEPTH_VERIFY_GENERAL | 80 | Kraken, Coinbase Exchange, Bitstamp, Gemini order books | attested |
| DELIVERY_WINDOW_VERIFY_GENERAL | 80 | original scenarios, 6 quote USPS rules | 6 attested, 74 unverified |

## Risk 1: an adapter learns a shortcut instead of the task

If the better answers share a surface trait (longer, more numbers, a stock phrase, a format, a verdict word), a reward model learns the trait, passes its own test, and then scores real answers at random. The adapter kit's own documentation names this as the main way preference data fails.

What we did:

- **Matched pairs.** Both answers in a pair have the same shape, style and length, and differ in the one fact that decides the question. No padding on either side.
- **Answer-only tests on every file.** A judge that never sees the question should be at chance. We test with single features (word count, characters, sentences, hedge words, negations, numbers), a 10-fold cross-validated bag-of-words model on the pair (`evalpool/shortcuts.py`), one-sided stock phrases, and the kit's own dataset gate (`tools/adapterkit`, unmodified).
- **Fixes when a test failed.** The first live files scored 78% and 81% on the bag-of-words model; all 120 pairs were rewritten as matched twins. The weather file failed the kit's surface probe at 66% because "did not verify" leaned to the worse side, so we fetched 18 new real cases where the forecast missed and added them; the set of 86 now scores 48%. The delivery-window and question-answering builds each failed a word test once ("No", "confirmed", "Yes" leaning to one side) and were rebalanced before upload.

Numbers on the uploaded files (50% means no tell; the gates fail above 65%):

| Intent | Pick the longer | Bag-of-words, answers only | Kit surface probe | Kit gate |
|---|---|---|---|---|
| TASK_EXECUTION_QUALITY_GENERAL | 50% | 59% | 47% | pass |
| CONTRACT_OBLIGATION_AUDIT_GENERAL | 50% | 53% | 52% | pass |
| CORPORATE_REGISTRY_LOOKUP_GENERAL | 52% | 48% | 53% | pass |
| CRYPTO_TRANSFER_VERIFY_GENERAL | 51% | 54% | 44% | pass |
| WEATHER_FORECAST_VERIFY_GENERAL (86) | 51% | 59% | 48% | pass |
| QUESTION_ANSWERING_GENERAL | 51% | 64% | 55% | pass |
| LIQUIDITY_DEPTH_VERIFY_GENERAL | 53% | 61% | 53% | pass |
| DELIVERY_WINDOW_VERIFY_GENERAL | 58% | 57% | 53% | pass |

Every rejected answer is unique (100% in every file) and no single one exceeds 1.7% of a file, so nothing can be memorised.

The outcome test: Telegraph's adapter, trained with the official kit on our pairs and scored on pairs it never saw, goes from 53% to 67% held out with the default settings, and to 72% to 74% across three longer settings (`evalpool/improve/RESULTS.md`). If it were learning a surface trait, the answer-only tests above would be high too, and they are not.

## Risk 2: wrong labels or invented facts

A pair whose "better" answer is wrong teaches the opposite of the truth, and a miner who answers correctly loses.

What we did:

- **Facts come from a source, never from memory.** Corporate rows render the GLEIF record; crypto rows the chain's reply; weather rows the Open-Meteo archive; liquidity rows a saved order-book snapshot; question-answering rows a fetched passage. Raw responses are saved in `bench/sources/` with fetch time and URL, and the builders are deterministic, so the same inputs give the same bytes.
- **The prompt carries the evidence.** A judgment adapter sees only the question and one answer. Every prompt includes the record or passage needed to decide, so each pair is decidable from the prompt alone.
- **Human review of every row.** Joel Jose read every row of all 8 files before or around upload, with the procedure in `evalpool/REVIEW_PROCEDURE.md`: decide the answer from the prompt first, blind A/B pick, five-point checklist, verdict and note, in the local review app (`evalpool/live/review/`).
- **Independent recomputation.** 20 random liquidity rows re-derived from the raw snapshots by a separate script with exact fractions (20/20 match). Every question-answering chosen answer read against its passage, which found one real defect (a sentence splitter dropped the clause a chosen answer relied on) and three overstatements, all fixed before upload.
- **Disagreement audit.** The 35 pairs that two public reward models both got wrong were re-solved from the prompt, with every date, sum, conversion and quoted clause checked against the source. 0 were mislabelled. 5 small flaws in chosen answers are listed in `evalpool/baseline/RESULTS.md`; none changes which answer is right.

## Risk 3: miners gaming the adapters our material trains

A miner who knows how judges are fooled will answer in that style. The worse answers in our pairs are written to be the mistakes and tricks a miner would actually make, so an adapter trained on them learns to see through them:

- **Confident and kind beats careful.** In 8 of 10 task pairs the public judges missed, the worse answer gave the more lenient score with a made-up rule. These are in the material on purpose.
- **Look-alikes.** A real sibling company with a near-identical name; another venue's order book; another stop's delivery slot; a transaction whose recipient differs from the claimed one by a few hex digits.
- **Scale and unit errors.** Amounts off by a factor of ten in an 18-digit raw value; bps against percent; mph against km/h; F against C; base against quote units.
- **Echo and hedge.** The forecast quoted back as the observation; a "partly verified" hedge; refusing or declaring the passage silent when it is not, and answering when it is silent.
- **Real miner failures.** 4 corporate and 3 crypto worse answers are verbatim answers live miners gave (`raw/api/`), not ones we imagined.

## Risk 4: gaming the pool itself

- **One address.** Everything is uploaded from one contributor address. We did not split material across addresses to reach the 5-contributor minimum faster, though the docs do not forbid it, because sampling draws evenly across contributors and that would buy us extra weight.
- **Under the pool-share cap.** Our largest file is 91 rows; the node holds anything over about 199 per contributor in quarantine. Volume is not the aim.
- **No near-duplicates.** No two prompts in a file are more than 77% alike (33% to 77% across files), under the node's 85% rule, and new files were also checked against all our earlier prompts. The node marked 0 of our 577 rows as duplicates or near-duplicates.
- **No conflict of interest.** We run no miner on any of these intents, so we gain nothing from how our questions rank miners.

## Risk 5: the hidden half leaks

Half of each pool is meant to stay hidden from miners and adapter authors. Our repository holds the full files, so a public copy would leak our share of the hidden half. The repository has no remote. If we publish code, the JSONL files stay out, and we share them with judges privately.

## What is still weak

1. **Provenance labels.** The first three files went up as `synthetic` with no source URL even though their facts come from public APIs, so the node classes them `unverified`; the node keeps a prompt's first upload, so this stays. The last three went up as `api-human-reviewed` or `synthetic-human-reviewed`. Other contributors use plain `api`. Our suffix is honest but non-standard; `attested` on the node means only that a public URL is attached, not that a third party checked the answers.
2. **No per-row record of the human review yet.** The review app's save bug (fixed in `fbc268e`) and passes done outside the app mean `verdicts.json` is empty. A dated second pass in the app is the record we will point judges to.
3. **Two pools have only us.** CRYPTO_TRANSFER_VERIFY_GENERAL and DELIVERY_WINDOW_VERIFY_GENERAL have one contributor, so their material is stored but not used until four more people add theirs.
4. **Crypto prompts run long.** 19 crypto pairs render past the node's 512 tokens; the end of the fact list is cut. No pair becomes identical after cutting, but the last lines are lost.
5. **Format tell in crypto.** In 10 of the 13 crypto pairs both public judges missed, the better answer was terse JSON and the worse a fluent sentence. The answer-only tests do not flag it (54%), but it is a lean we would remove in a new upload.
6. **Easier than live traffic.** Prompts carry the record a careful user would paste. Real users often do not, so an adapter trained only on our pairs may learn to check an answer against a pasted record rather than to know the fact.
7. **Liquidity trains least.** The adapter barely improves on liquidity pairs (54% to 55% at 3 epochs, about 60% at 6): judging them means arithmetic over the book. The pairs are still valid tests, and they are where public judges struggle most.

## How to check all of this

```bash
toolchain/run python3 -I evalpool/check.py                 # node row rules and answer-only shortcuts, every out/ file
toolchain/run python3 -I evalpool/live/check.py            # the two live files
toolchain/mlrun python -I evalpool/baseline/run.py         # kit gate, 512-token fit, public reward models
toolchain/mlrun python -I evalpool/improve/run.py          # train the kit adapter on our pairs, score held out
evalpool/live/review/run                                   # the review app, http://localhost:8765
```

Node readback for every row is saved under `raw/api/evalpool_mine_*_2026-11-01*.json`.
