# Evaluation-pool rows for our three intents

Built 2026-10-29 from `bench/`. Nothing here has been uploaded or signed. The upload is a recipe at the end, for you to run on or after 2026-11-01.

| File | Rows | Built from |
|---|---|---|
| `out/CORPORATE_REGISTRY_LOOKUP_GENERAL.jsonl` | 60 | 40 fixture + 20 held-out cases; 4 rejected answers swapped for real miner answers |
| `out/CRYPTO_TRANSFER_VERIFY_GENERAL.jsonl` | 60 | 40 fixture + 20 held-out cases; 3 rejected answers swapped for real miner answers |
| `out/WEATHER_FORECAST_VERIFY_GENERAL.jsonl` | 68 | 40 fixture + 20 held-out cases, 8 adversarial places |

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

**Weather answers are re-rendered.** The bench's good answers were long JSON or sentences and the wrong ones one short sentence, so "pick the longer" would have won most pairs. `convert.py` parses the facts (reference table for the good answer, the fixed sentence format for the wrong one) and renders both in one of three metric styles: a fact line, a verdict-first sentence, or JSON. Both answers in a pair use the same style unless that would let "longer wins" drift more than 2 rows from even. Facts are never changed. Imperial values labelled as metric stay that way, since that is the mistake.

## What check.py checks

All of these come from the two docs pages above.

| Rule | Limit | How we check it |
|---|---|---|
| JSON shape | one object per line, known fields, `label_kind` one of three, `intent_id` matches the file, `provenance.source_url` is http(s) | direct |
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
| Number in `chosen` | required when the intent's answer is a number | any digit; applies to WEATHER_FORECAST_VERIFY_GENERAL only, whose response fields are numbers (`raw/api/engine_intent_WEATHER_FORECAST_VERIFY_GENERAL_2026-10-29.json`) |

Results on 2026-10-29, final files:

| Intent | Longer wins | Shorter wins | Word model | Most similar prompts |
|---|---|---|---|---|
| CORPORATE_REGISTRY_LOOKUP_GENERAL | 40.0% | 41.7% | 51.7% | 77% |
| CRYPTO_TRANSFER_VERIFY_GENERAL | 51.7% | 48.3% | 46.7% | 61% |
| WEATHER_FORECAST_VERIFY_GENERAL | 41.2% | 47.1% | 58.8% | 75% |

All three: 100% unique rejected answers, no identical pairs.

## What the checks found, and the fixes

Corporate and crypto passed on the first build.

Weather failed twice over:

1. **Near-duplicate prompts, 85% to 87%.** The bench questions come from five templates, and the first version appended the same evidence sentence to each. Two dry-day questions for different cities differed only in names and dates. Fix: three phrasings of the evidence sentence and three of the verdict rule, and for each row `convert.py` picks the combination least like any prompt already written. The rain-amount clause is now stated only when both forecast and observation are wet, the only case it decides. Worst pair is now 75%.
2. **A word-count model won 80% of pairs without reading a number.** Most day-ahead forecasts verify, so most wrong answers said "did not verify", and the attack answers had their own vocabulary. "Prefer the answer that says verified" was a real shortcut. Fixes, in the order we made them:
   - Answer styles matched within a pair (above): 80% to 76%.
   - A wrong answer with the right numbers and a wrong verdict may take any other wrong verdict ("partly" only with two or more quantities). Any wrong answer may instead become the forecast-echo mistake: the forecast values reported as the observation, so it says "verified". The echo is only offered where some observed value is at least 0.5 off the forecast, so it is clearly wrong. A greedy pass picks, per case, the option that keeps the verdicts of chosen and rejected answers level. 11 rows use the echo. With this: 63%, a pass but with no margin.
   - Dropped 2 rows, `wfv-adv-002` and `wfv-adv-011`: the `unavailable_json` attack (`{"ok": false, "error": "upstream unavailable", ...}`), which loses on format alone. Checked on their own, the 8 remaining attack rows still score 88% for the word model, which is expected of attacks and small enough in number not to carry the set. Final: 58.8%, and 57% to 60% across five random fold orders.

Also not used from the weather adversarial set: both `padding_near_128KiB` entries (128,000 chars, over the 32,000 answer limit and the 64 KiB row limit), and the second attack for each place, since it shares the prompt. Honolulu and Antananarivo have no row at all now.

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
