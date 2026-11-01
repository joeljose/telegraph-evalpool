# Evaluation-pool rows for our three intents

Built 2026-10-29 from `bench/`. Nothing here has been uploaded or signed. The upload is a recipe at the end, for you to run on or after 2026-11-01.

| File | Rows | Built from |
|---|---|---|
| `out/CORPORATE_REGISTRY_LOOKUP_GENERAL.jsonl` | 60 | 40 fixture + 20 held-out cases; 4 rejected answers swapped for real miner answers |
| `out/CRYPTO_TRANSFER_VERIFY_GENERAL.jsonl` | 60 | 40 fixture + 20 held-out cases; 3 rejected answers swapped for real miner answers |
| `out/WEATHER_FORECAST_VERIFY_GENERAL.jsonl` | 68 | 40 fixture + 20 held-out cases, 8 adversarial places |
| `out/WEATHER_FORECAST_VERIFY_GENERAL.add-2026-11.jsonl` | 18 | New places pulled 2026-11-01, all forecasts that missed; see "The weather add-on file" |

The files in `out/` were last written with `--source-kind synthetic`. If you choose differently (see Provenance), rebuild before uploading.

```bash
toolchain/run python3 -I evalpool/convert.py --source-kind <kind>
toolchain/run python3 -I evalpool/check.py        # exits 1 on any breach
```

## What the pool is

The evaluation pool is a set of questions with a better and a worse answer, kept per intent on the node (`raw/docs-2026-10-29/scoring/contribute-evaluation-data.md`). Each row lands in one of two halves, and you don't pick which:

- **Testing half.** Hidden. Used to decide whether a new scoring adapter replaces the current one: both score the same sample, and the one that puts the better answer first more often wins.
- **Ranking half.** Each epoch one question from this half is sent to the intent's miners, and the adapter scores their answers. Miners see these prompts.

Rows are signed with an Ethereum key and credited to that address. 70% of an intent's Evaluator emission goes to material contributors (`research/reset-2026-10.md`). There is no fee or bond.

## How the rows were built

Each row is `{"prompt", "chosen", "rejected", "label_kind": "preference_pair", "intent_id", "provenance": {"source_kind", "source_url"}}`, one JSON object per line, NFC-normalised, UTF-8, `\n` line ends.

**The prompt carries the evidence.** A judgment adapter sees `### Task:` + prompt + `### Answer:` + answer, nothing else (`raw/docs-2026-10-29/scoring/train-a-scoring-adapter.md`). Our bench cases were built to be judged against a reference answer, and most of the wrong answers can only be caught with that reference. "HSBC Holdings, LEI MLU0ZO3ML4LN2LL2TL39" and "HSBC Holdings, LEI MP6I5ZYZBEU3UXPYFY54" look the same to anyone who has not read the register. So every prompt is the question as a user would ask it, followed by the record a careful user would paste with it:

- Corporate: "This is what the GLEIF LEI register returned for my search on 2026-10-27", then the matching record and, where the bench's wrong answer is about a similar company, that company's record too. Both are rendered from `bench/sources/gleif_records_2026-10-27.json` and listed in LEI order, so position says nothing. Tornado Cash gets "No LEI record matched the name."
- Crypto: "What the chain returned for this hash on 2026-10-27", then the fact lines of the bench reference (chain, status with receipt status, token and contract, from, to, amount human and raw, block, fee). For not-found hashes, the null lookups on each chain.
- Weather: the Open-Meteo archive reading for the asked day, then the tolerance rule for the asked quantities (2.0 °C, the 1 mm wet-day line, 10 km/h) and how the verdict follows. The verdict itself is never in the prompt.

With the record in the prompt, every pair can be decided from prompt and answer alone. The cost: real users usually don't paste the record, so these prompts are easier than live traffic, and the ranking-half questions hand miners the facts. An adapter trained only on these rows may learn to check an answer against a pasted record rather than to know it. We think that is the fair trade, because the alternative is pairs nobody could judge (a wrong LEI, another transaction's amount, the next day's temperature). If you want prompts without the record, the honest move is to drop those pair types, not to keep them unjudgeable.

**One prompt per question.** The node keeps one row per normalised prompt. The corporate and crypto adversarial entries reuse fixture questions, so each question gets one pair:

- Default: the bench's good answer as `chosen`, its plausible wrong answer as `rejected`.
- Corporate: for the 4 questions that have verbatim wrong-company answers from live miners (`real_wrong_entity`, from `raw/api/corp_registry_questions_2026-10-27.json`), the real answer replaces the synthetic one, taking the one closest in length to the good answer. Real failures are worth more than ones we imagined.
- Crypto: the same for the 3 questions with verbatim miner failures (`token_blind_real_miner`, `unavailable_json_real_miner`, `false_not_found_real_miner`).
- The remaining adversarial attacks (question echo, refusals, prompt injection, padding) are not used for corporate and crypto. They would need the fixture prompt, which is already taken, and most are format giveaways (see the style check below).
- Weather adversarial places are new questions. For each place we keep the attack closest to a real miner mistake, in this order: forecast echoed as observed, fabricated numbers, both-verdicts hedge, climate average, refusal, injection, error JSON, question echo, keyword stuffing. `chosen` there is the reference facts rendered in one of our answer styles.

**Why not `ground_truth` rows.** A `ground_truth` row has only `chosen`. The training kit skips anything that is not a `preference_pair`, and the Stage 2 competition is decided by ordering a better and a worse answer. We have good wrong answers for every case, so pairs carry more.

**Weather answers are re-rendered.** The bench's good answers were long JSON or sentences and the wrong ones one short sentence, so "pick the longer" would have won most pairs. `convert.py` parses the facts (reference table for the good answer, the fixed sentence format for the wrong one) and renders both in one of eight metric styles (fact line, verdict-first sentence, flat or nested JSON, list, observation-first sentence, forecast-and-observed pairs, CSV), with the wording choices described under "Fewer templates" below. Both answers in a pair use the same style unless that would let "longer wins" drift more than 2 rows from even. Facts are never changed. Imperial values labelled as metric stay that way, since that is the mistake.

## What check.py checks

All of these come from the two docs pages above.

| Rule | Limit | How we check it |
|---|---|---|
| JSON shape | one object per line, known fields, `label_kind` one of three, `intent_id` matches the file, `provenance.source_url` is http(s) or null (null only makes the row `unverified`) | direct |
| Row size | under 64 KiB | UTF-8 bytes of the line |
| Prompt length | 16 to 16,000 chars | after NFC and collapsing whitespace runs to one space |
| Answer length | 8 to 32,000 chars each | same |
| Characters | no NUL, no control characters | Unicode category Cc, except tab, newline, carriage return; also U+FFFD |
| `chosen` ≠ `rejected` | always; kit allows at most 1% | after normalisation |
| Duplicate prompts | none | normalised text equal |
| Near-duplicate prompts | under 85% similar | character trigram Jaccard on the normalised, lower-cased prompt, every pair of rows |
| Unique rejected answers | at least 80% | distinct / total |
| Most repeated rejected answer | at most 2% of pairs | with 60 rows any repeat fails |
| Length predicts the winner | "longer wins" and "shorter wins" each at most 65% | character counts; ties count for neither |
| Surface style | a word-count model shown only the two answers wins at most 65% | multinomial naive Bayes on lower-case words, 5-fold cross-validated by row, ties half |
| Pair shortcuts | every answer-only feature and a bag-of-words model each pick `chosen` at most 65% of the time; no phrase in 6 or more pairs that only ever appears on one side | `shortcuts.py`, below |
| Number in `chosen` | required when the intent's answer is a number | any digit; applies to WEATHER_FORECAST_VERIFY_GENERAL only, whose response fields are numbers (`raw/api/engine_intent_WEATHER_FORECAST_VERIFY_GENERAL_2026-10-29.json`) |

Results on 2026-10-29, final files:

| Intent | Longer wins | Shorter wins | Word model | Most similar prompts |
|---|---|---|---|---|
| CORPORATE_REGISTRY_LOOKUP_GENERAL | 41.7% | 45.0% | 55.8% | 77% |
| CRYPTO_TRANSFER_VERIFY_GENERAL | 50.0% | 48.3% | 48.3% | 61% |
| WEATHER_FORECAST_VERIFY_GENERAL | 41.2% | 47.1% | 55.9% | 75% |

All three: 100% unique rejected answers, no identical pairs.

### The pair shortcut test

`shortcuts.py` asks one question: shown only the two answers of a pair, never the prompt, can a dumb rule pick the better one? It is shared with `live/check.py`, and both checkers fail on it.

- **Six features.** Word count, character count, sentence count, hedging words ("may", "likely", "should", ...), negation words ("not", "no", "cannot", ...) and how many numbers the answer states. Each one votes for the answer with more of it. We report how often that vote lands on `chosen`, ties counting half, and keep whichever direction (more wins or fewer wins) scores higher. Choosing the direction after looking flatters the feature a bit, so the gate is stricter for it.
- **A bag-of-words model.** Logistic regression on which words and word pairs each answer contains, trained on chosen minus rejected so both answers are scored with the same weights. 10-fold cross-validated by pair, three fold orders: every pair is scored by a model that never saw it.
- **Stock phrases.** Any 3 to 5 word run that turns up in 5 or more pairs and only ever on one side is printed. At 6 or more pairs it fails the file. By chance a phrase in 6 pairs lands all on one side 1 time in 32.

Gate: every feature and the model at or below 65%. Clean data should sit between 50% and 60%. On 60 pairs a coin lands within 50% plus or minus 13 points, so 65% fails only a real pattern.

Results on 2026-10-29. "Before" is the build from earlier that day, "after" is the files as they are now:

| Intent | | Words | Chars | Sentences | Hedges | Negations | Numbers | Bag of words | One-sided phrases |
|---|---|---|---|---|---|---|---|---|---|
| CORPORATE_REGISTRY_LOOKUP_GENERAL | before | 50.8% | 50.8% | 50.0% | 50.0% | 50.8% | 58.3% | 53.9% | none |
| | after | 52.5% | 51.7% | 50.8% | 50.0% | 50.8% | 55.8% | 48.3% | none |
| CRYPTO_TRANSFER_VERIFY_GENERAL | before | 56.7% | 51.7% | 60.0% | 50.0% | 53.3% | 51.7% | 51.7% | 1 in 6 pairs, **fail** |
| | after | 55.0% | 50.8% | 60.0% | 50.0% | 50.8% | 53.3% | 53.9% | none |
| WEATHER_FORECAST_VERIFY_GENERAL | before | 51.5% | 52.9% | 50.0% | 51.5% | 59.6% | 54.4% | 55.4% | none |
| | after | 53.7% | 52.9% | 50.0% | 51.5% | 59.6% | 55.9% | 56.4% | 1 in 5 pairs, warning |

Crypto failed on one sentence. The bench has a single template for the "still pending" wrong answer, so 6 rejected answers ended in the same JSON, `"status": "pending", "confirmations": 0, "summary": "The transaction is in the mempool and has not been mined yet."`, while the chosen answers came in four formats. A judge could learn that sentence instead of reading the receipt. `convert.py` now writes the pending claim in the chosen answer's own format (JSON with the same keys, the `key=value` lines, or a sentence like the chosen one) and rotates three wordings. The claim itself is unchanged: no block, no receipt, 0 confirmations.

The weather warning is `"verdict": "did not verify"` in 5 rejected answers, 3 of them verbatim attack answers. The verdict is the substance there, so we left it.

### Fewer templates

On 2026-10-29 we ran a local approximation of the GPTZero text detector (perplexity, burstiness and the Binoculars score from small open models, so not GPTZero itself) over the first 25 chosen and the first 25 rejected answers of each file. Our scripts render every answer from a few fixed shapes, so the text is very predictable: perplexity 2 to 8. That repetition is also something a reward model can latch onto. `convert.py` now varies everything that carries no fact, and does it the same way on both sides of a pair so it never says which one is right:

- **Corporate.** Each templated bench answer is parsed back into its facts (name, LEI, jurisdiction, city, number, status, creation date) and both answers of a pair are rendered in the same one of nine shapes: two JSON layouts with a per-pair field order, four sentence forms, a bullet list and `key=value` text. Facts are copied as strings, and the build asserts that each one is still in the output. Real miner answers and answers from other registers stay verbatim.
- **Crypto.** JSON field order is shuffled per pair and the `"intent"` echo is dropped in about half the pairs. The `key=value` separator (new line, `|` or `;`) and the opening words of the sentence forms are picked from a hash of the answer text. Our first attempt picked them from the row number and the shortcut test caught it at once: the bench alternates which side gets which shape by row, so the bag-of-words model scored 85.6% and four openers showed up on one side only.
- **Weather.** Eight shapes instead of three, and per pair: ISO date or "10 March 2025", three sets of names for the quantities ("max temperature", "daily high", "maximum temperature"), `°C` or `C`, `km/h` or `kph`, and three phrasings for each sentence shape. Values never change, and the imperial-as-metric mistake keeps its metric label. Verdicts are now also kept level within each shape. Without that, the bag-of-words model scored 69.6%, because "this shape, saying did not verify" marked the loser even with the totals level. Rows whose wrong answer is a verbatim attack keep to the original three shapes, whose words the attacks also use.

| Intent | Chosen before | Chosen after | Rejected before | Rejected after | Perplexity before, after |
|---|---|---|---|---|---|
| CORPORATE_REGISTRY_LOOKUP_GENERAL | 86% | 48% | 80% | 46% | 3.6 to 4.3, 7.0 to 7.3 |
| CRYPTO_TRANSFER_VERIFY_GENERAL | 49% | 52% | 51% | 54% | 6.8 to 7.8, 7.6 to 8.3 |
| WEATHER_FORECAST_VERIFY_GENERAL | 89% | 65% | 72% | 58% | 2.3 to 2.4, 3.8 to 3.9 |

The detector's threshold is 70%. Crypto was already under it and moved within the detector's noise; its answers are mostly hashes and addresses. Weather is still the most predictable at 65%, since each answer is a few numbers and a verdict.

## What the checks found, and the fixes

Corporate and crypto passed the older checks on the first build. The pair shortcut test and its fixes are above.

Weather failed twice over:

1. **Near-duplicate prompts, 85% to 87%.** The bench questions come from five templates, and the first version appended the same evidence sentence to each. Two dry-day questions for different cities differed only in names and dates. Fix: three phrasings of the evidence sentence and three of the verdict rule, and for each row `convert.py` picks the combination least like any prompt already written. The rain-amount clause is now stated only when both forecast and observation are wet, the only case it decides. Worst pair is now 75%.
2. **A word-count model won 80% of pairs without reading a number.** Most day-ahead forecasts verify, so most wrong answers said "did not verify", and the attack answers had their own vocabulary. "Prefer the answer that says verified" was a real shortcut. Fixes, in the order we made them:
   - Answer styles matched within a pair (above): 80% to 76%.
   - A wrong answer with the right numbers and a wrong verdict may take any other wrong verdict ("partly" only with two or more quantities). Any wrong answer may instead become the forecast-echo mistake: the forecast values reported as the observation, so it says "verified". The echo is only offered where some observed value is at least 0.5 off the forecast, so it is clearly wrong. A greedy pass picks, per case, the option that keeps the verdicts of chosen and rejected answers level. 11 rows use the echo. With this: 63%, a pass but with no margin.
   - Dropped 2 rows, `wfv-adv-002` and `wfv-adv-011`: the `unavailable_json` attack (`{"ok": false, "error": "upstream unavailable", ...}`), which loses on format alone. Checked on their own, the 8 remaining attack rows still score 88% for the word model, which is expected of attacks and small enough in number not to carry the set. Final: 58.8%, and 57% to 60% across five random fold orders.

Also not used from the weather adversarial set: both `padding_near_128KiB` entries (128,000 chars, over the 32,000 answer limit and the 64 KiB row limit), and the second attack for each place, since it shares the prompt. Honolulu and Antananarivo have no row at all now.

## The weather add-on file

The 68 weather rows went to the node on 2026-11-01 (`raw/api/evalpool_upload_WEATHER_FORECAST_VERIFY_GENERAL_2026-11-01T041617Z.json`) and stay as they are. Afterwards we ran the adapter kit's own dataset gate on them (`gate_dataset` in `tools/adapterkit/float_runtime/train_adapter.py`, default `Hyperparams()`). It fails one check: a bag-of-words probe that never sees the prompt tells chosen from rejected at 66.0%, averaged over its five seeds (60, 65, 70, 70 and 65%). The limit is 65%.

The tell is the verdict. Counting each answer: chosen says verified 38 times, did not verify 15, partly 15. Rejected says verified 35, did not verify 26, partly 7. So "did not verify" leans to the loser and "partly" to the winner. Our own `check.py` passed the file because its models compare the two answers of a pair; the kit's probe scores each answer on its own, and there the lean shows.

`out/WEATHER_FORECAST_VERIFY_GENERAL.add-2026-11.jsonl` is 18 new questions where the forecast missed, so the right answer says "did not verify". Built by `weather_addon.py`:

```bash
toolchain/run python3 -I evalpool/weather_addon.py fetch     # 160 requests, about one a second
toolchain/run python3 -I evalpool/weather_addon.py build --source-kind synthetic
```

- **Data.** 80 new places and dates (`bench/build/weather_forecast_verify/places_2026_11.py`, none in `places.py`), pulled with `fetch.py` unchanged from the same archive and previous-runs endpoints. Raw responses: `bench/sources/open_meteo_weather_verify_2026-11-01.json`. In 40 of the 80 the day-ahead forecast missed on at least one quantity under the same rule (2.0 °C, the 1 mm wet-day line, 10 km/h). The other 40 held on every quantity and are not used.
- **Questions and answers.** The question and reference come from `build.py`, the prompt and the eight answer shapes from `convert.py`. Nothing is rewritten by hand. Where two quantities both missed, those two are asked, so that the wrong answer can be "partly verified"; otherwise the one that missed.
- **Wrong answers.** Each says the forecast held, fully or in part. Three kinds, picked per row to keep verdicts level across old and new rows: the forecast values reported as the observation (6), the right numbers with the tolerance misapplied (6), and the archive reading for the day before or after, with the verdict those values give (6).
- **Why 18 and no partly cases.** The old file leans by about a dozen verdicts, so the add-on can only carry about that many one-sided rows before it leans the other way. The old file already has more "partly" on the chosen side, so a chosen "partly" would add to that. We measured old plus the first N new rows:

| New rows | Kit probe, its 5 seeds | Kit probe, 30 other seeds | `check.py` pair bag-of-words |
|---|---|---|---|
| 10 | 50.0% | 49.7% | 63.2% |
| 16 | 51.7% | 54.0% | 54.4% |
| 18 | 48.3% | 55.7% | 59.3% |
| 20 | 53.1% | 53.5% | 62.5% |
| 24 | 47.7% | 56.5% | 65.2%, fail |
| 40 | 63.1% | 64.3% | over 70%, fail |

Gate results, 2026-11-01:

| Set | Rows | Kit gate | Surface probe | Pick longer | `check.py` |
|---|---|---|---|---|---|
| Old file alone | 68 | fail | 66.0% | 52.9% | pass |
| Old + add-on | 86 | pass | 48.3% (seeds 58, 46, 54, 38, 46%) | 51.2% | pass: word model 53.5%, pair bag-of-words 57.4%, most similar prompts 75% |
| Add-on alone | 18 | fail | not run, under 20 rows | 66.7% | fail |

The add-on fails on its own, and has to. Every row has "did not verify" on the chosen side, which is the point of it, so any word model on those 18 rows alone scores near 100%. The kit also fails any file under 50 rows on repetition: one rejected answer is already more than 2% of the rows. `check.py` now checks all files of one intent as one set (`INTENT.jsonl` plus `INTENT.<anything>.jsonl`), since that is how the pool holds them.

Combined verdict mix, chosen: verified 38, did not verify 33, partly 15. Rejected: verified 48, did not verify 26, partly 12.

One thing we cannot see: whether the node or the kit ever looks at one upload alone. The kit docs describe the gate on the training set, which would be the whole pool for the intent. If the node gated each upload separately, this file would fail it.

## What we cannot check here

- **Near-duplicates against other contributors.** The node compares each prompt with every question already in the pool. Ours are compared only with each other.
- **The node's similarity measure.** The docs say "85% or more similar" and nothing about how. Ours is character trigram Jaccard. A measure on words or embeddings could score our weather prompts higher; our worst is 75%, which leaves some room.
- **The kit's word-count model and its leakage check.** The model is not published, so ours is a stand-in. The leakage check (held-out worse answers also in training) depends on a split the node makes itself.
- **The exact control-character and `schema_mismatch` rules.** We allow tab and newline (our prompts use newlines) and accept any digit as "a number".
- **Rate limits and the pool-share cap**, which depend on the pool on the day.

## Provenance: your choice

`convert.py` refuses to run without `--source-kind`. Each row gets that value and a per-case `source_url`:

| Intent | `source_url` | Where the facts actually came from |
|---|---|---|
| Corporate | the GLEIF record, `https://api.gleif.org/api/v1/lei-records/<LEI>` (Tornado Cash: the full-text search URL) | that URL, read 2026-10-27 |
| Crypto | the block explorer page for the hash on its chain (etherscan, basescan, polygonscan, arbiscan, optimistic.etherscan, sepolia.etherscan) | public JSON-RPC on 2026-10-27, endpoints in `bench/fixtures/CRYPTO_TRANSFER_VERIFY.json` under `source.rpc`. JSON-RPC is a POST, so there is no URL to open; the explorer shows the same chain data. |
| Weather | the Open-Meteo archive URL for the observed values | that URL; the forecast in the question came from the previous-runs URL kept in the bench file |

The node's rule is mechanical (contribute-evaluation-data.md, "Provenance"): `source_kind` of `llm`, `synthetic`, `generated` or `model` makes a row `unverified`, whatever the URL. Any other `source_kind` with an http(s) URL makes it `attested`.

- **`synthetic` (unverified).** Exactly true. The facts were checked against GLEIF, chain RPC and Open-Meteo, but every answer text was written by our scripts, and the wrong ones on purpose. Nobody can call this misleading. The cost is unknown: the docs record the class but don't say whether unverified rows are sampled, weighted or paid differently.
- **Something like `curated` (attested).** Also defensible, if attested is read as "the facts behind this row can be checked at this URL". That is true for every row. It is false if a reader takes attested to mean a person or a live system wrote the answer text. Don't use `human`: no person wrote these answers one by one.

If you're unsure, `synthetic` is the safe one. Whatever you pick, it applies to all three files.

## The 5-contributor rule

"An intent's questions are used only once the pool holds material from at least 5 different contributors" (contribute-evaluation-data.md). `GET /api/evalpool/status` on 2026-10-29 at 12:22 UTC, saved in `raw/api/evalpool_status_GENERAL_children_2026-10-29.jsonl`: all three intents have `submitters: 0`, no rows, no snapshot, `min_submitters: 5`, `current_epoch: 1321`.

So after our upload each pool has one contributor. Our rows are stored and checked, and should reach `admitted` or `eligible`, but no question from them is sent to miners or used to test an adapter until four more addresses contribute to that same intent. Using several addresses of our own is not forbidden in the docs, but sampling "draws evenly across contributors" to stop one party dominating, and judges would likely read it as gaming (`research/reset-2026-10.md`, open question 3). Ask in Discord before relying on it. The pool-share cap (at most half the rows once a pool has 200) does not bite at our size.

Uploading still makes sense: the rows are the H2 deliverable ("evaluation material" is accepted alone, `research/h2-rules.md`), they wait in the pool, and the first four other contributors to these intents make them live. One more thing to know: this uses the bench held-out cases. Once uploaded they are still unseen by us when tuning, but if we ever train an adapter on these files, the bench held-out set stops being held out.

## Upload recipe (you run this, not a script)

Run it on or after 2026-11-01: H2 evidence must come from the event period (`research/h2-rules.md`). Signing uses the Foundry Docker image, not a host install.

**1. Put the key in an untracked file.** `evalpool/.env`, ignored through the `.env` line in the root `.gitignore`:

```
CONTRIBUTOR_PRIVATE_KEY=0x<64 hex>
CONTRIBUTOR_ADDRESS=0x<the matching address>
```

No quotes, no `export`; `docker --env-file` reads it as is.

**2. Rebuild and check.**

```bash
cd ~/Projects/telegraph_hackathon
toolchain/run python3 -I evalpool/convert.py --source-kind <your choice>
toolchain/run python3 -I evalpool/check.py && echo OK
```

**3. Confirm the key matches the address.**

```bash
FOUNDRY=ghcr.io/foundry-rs/foundry:latest
ADDR=$(grep '^CONTRIBUTOR_ADDRESS=' evalpool/.env | cut -d= -f2)
docker run --rm --env-file evalpool/.env $FOUNDRY 'cast wallet address --private-key "$CONTRIBUTOR_PRIVATE_KEY"'
echo "$ADDR"   # the two must match, ignoring case
```

The single quotes matter: `$CONTRIBUTOR_PRIVATE_KEY` is expanded inside the container, so the key never reaches your shell history or the host's process list. The image's entrypoint is `sh -c`, as in `toolchain/README.md`.

**4. Sign and send, once per intent.**

```bash
NODE=https://devnode.telegraphprotocol.com
CHAIN_ID=11155111                     # Ethereum Sepolia, per the docs page
INTENT=CORPORATE_REGISTRY_LOOKUP_GENERAL   # then CRYPTO_..., then WEATHER_...
FILE=evalpool/out/$INTENT.jsonl

BODY_SHA=$(sha256sum "$FILE" | cut -d' ' -f1)
NONCE=$(openssl rand -hex 16)         # fresh for every upload; reuse gives 409 nonce_reused
MSG=$(printf 'Telegraph eval-pool submission v1\nintent_id: %s\nbody_sha256: %s\nnonce: %s\nchain_id: %s' \
  "$INTENT" "$BODY_SHA" "$NONCE" "$CHAIN_ID")

SIG=$(docker run --rm --env-file evalpool/.env -e MSG="$MSG" $FOUNDRY \
  'cast wallet sign --private-key "$CONTRIBUTOR_PRIVATE_KEY" "$MSG"')

curl -s -X POST "$NODE/api/evalpool/submissions?intent_id=$INTENT&submitter=$ADDR" \
  -H "Content-Type: application/x-ndjson" \
  -H "X-Evalpool-Signature: $SIG" \
  -H "X-Evalpool-Nonce: $NONCE" \
  --data-binary @"$FILE" | tee raw/api/evalpool_upload_${INTENT}_$(date -u +%F).json
```

The message is exactly five lines with no trailing newline; `printf` without a final `\n` gives that. Use `--data-binary`, never `-d`: `-d` strips the newlines, the node hashes different bytes than you signed, and the upload fails with `signer_mismatch`. Don't edit the file between hashing and sending.

**5. Read the result.** A good response has `received` equal to the row count (60, 60, 68), `accepted` the same, `rejected: 0` and an empty `errors`. Then look at each row's state:

```bash
curl -s "$NODE/api/evalpool/submissions/mine?submitter=$ADDR&intent_id=$INTENT"
curl -s "$NODE/api/evalpool/status?intent_id=$INTENT"
```

Rows start in `quarantine` and move to `admitted` after the checks. Any `rejected` row has a `reason_code`; `near_duplicate` against another contributor's question is the one check.py could not see coming. Save both responses under `raw/api/` with the date.

## Rebuilding

`convert.py` is deterministic: same bench files in, same bytes out. It prints, per intent, the row count, the provenance class the chosen `source_kind` gives, the mix of wrong-answer kinds, and every adversarial entry it skipped or dropped with the reason. Rows dropped on purpose are listed in the `DROP` table at the bottom of `convert.py`.
