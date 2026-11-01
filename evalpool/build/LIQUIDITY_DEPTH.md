# LIQUIDITY_DEPTH_VERIFY_GENERAL rows

80 preference pairs in `evalpool/out/LIQUIDITY_DEPTH_VERIFY_GENERAL.jsonl`, built 2026-11-01 from real public order books. Nothing has been uploaded or signed.

The intent (bounty #85): "Query names a market, pair or pool and asks for order book depth, bid-ask spread, or the slippage a stated trade size would incur at a point in time." On 2026-11-01 the pool held 56 rows from one other contributor.

```bash
toolchain/run python3 -I evalpool/build/liquidity_depth.py fetch   # 50 requests, about one a second, plus a 5 minute gap
toolchain/run python3 -I evalpool/build/liquidity_depth.py build   # reads only the saved file, about 3.5 minutes
```

`build` is deterministic: two runs on 2026-11-01 wrote the same bytes.

## Where the books came from

`fetch` took two rounds of the same 25 books, five minutes apart. Round 1 ran from 07:37:52 to 07:38:36 UTC, round 2 from 07:43:38 to 07:44:21 UTC. All endpoints are public and need no key. Raw responses are in `bench/sources/liquidity_2026-11-01.json`, each with its URL, our fetch time (UTC, to the microsecond), the response size and its sha256.

| Venue | Endpoint | Pairs |
|---|---|---|
| Kraken | `https://api.kraken.com/0/public/Depth?pair=<PAIR>&count=25` | BTC/USD, ETH/USD, SOL/USD, USDC/USD, USDT/USD, EUR/USD, USDC/EUR, USDT/EUR, BTC/EUR |
| Coinbase Exchange | `https://api.exchange.coinbase.com/products/<ID>/book?level=2` | BTC/USD, ETH/USD, SOL/USD, USDT/USD, USDT/EUR, BTC/EUR |
| Bitstamp | `https://www.bitstamp.net/api/v2/order_book/<pair>/` | BTC/USD, ETH/USD, USDC/USD, USDT/USD, EUR/USD, BTC/EUR |
| Gemini | `https://api.gemini.com/v1/book/<pair>?limit_bids=25&limit_asks=25` | BTC/USD, ETH/USD, SOL/USD, USDT/USD |

Coinbase and Bitstamp send the whole ladder (Coinbase BTC/USD was 1,059,567 bytes, 18,801 bids and 21,669 asks). The saved file keeps the best 50 levels a side of those books, 22 of the 50. The byte count and sha256 are of the full response, so a refetch can't be compared byte for byte, but the levels we use are all there. Coinbase has no EURC-USD book (404) and no separate USDC book, so USDC comes from Kraken and Bitstamp only.

The time in each prompt is our fetch time to the second. Kraken stamps each level, Bitstamp and Gemini stamp the response, but those clocks differ, so we use one clock for all.

## What a row looks like

The prompt pastes the best 5 to 8 levels a side of one book (venue, pair, UTC time) and asks one question. Venue comparisons paste one side of two books instead. Four layouts for the levels (asks then bids, a price ladder, CSV, one line a side), four headers, 4 or 5 wordings per question, an optional one-line context ("Treasury desk question.", "For an index rebalance:", ...), and the question before or after the book. For each row the builder tries 24 of these combinations and keeps the one least like any prompt already written.

Prices and sizes are the venue's strings with trailing zeros dropped. Every answer is computed with `decimal.Decimal` from those strings and rounded half up only when printed.

| Question | Rows | What the right answer gives |
|---|---|---|
| Spread | 12 | best ask minus best bid, in quote units and in bps of the mid (bps and % both stated) |
| Depth within a band | 18 | sum of one side's sizes priced within X bps or X% of the mid, in base units and as quote notional, with level count and band edge |
| Walk the book for a base size | 18 | levels used, average fill, total, slippage in bps against the mid or the best price on that side, as the question asks |
| Spend a quote amount | 8 | base received, average price, slippage |
| Fill within a slippage limit | 14 | within or over the limit, with the slippage, average and levels; 7 within, 7 over |
| Which venue is deeper | 10 | the venue with the better average fill for the stated size, both averages and the total gap |

Every answer can be worked out from the pasted levels alone. A walk or fill never needs the last level shown, and a depth band always ends before the last level shown, so nothing past the excerpt could change the figure. Band widths were also picked so no level sits within a tenth of the band width of the edge.

Both answers of a pair use the same one of three shapes (two sentence forms with a one-line method, or `key: value` lines), so format says nothing. "Deeper" in the venue questions means the better average fill for that size, as the question says.

The rows carry `"source_kind": "api"` and the exact URL fetched. Venue rows have two books and name the first one's URL, since `source_url` takes one. The facts come from those URLs; the answer text, right and wrong, was written by the builder. `evalpool/README.md` ("Provenance: your choice") covers that trade.

## The wrong answers

Each worse answer uses the same wording as the better one with one error, and states the figures it got, so the error can be found by redoing the arithmetic against the book. The builder picks the least-used error that applies to the row, so the kinds stay level. For fill and venue rows it keeps to errors that flip the verdict when one exists.

| Error | Rows | What it does |
|---|---|---|
| `mid_vs_best` | 9 | measures from the best price where the question says mid, or the other way round; for a spread, ask minus mid (half the spread) |
| `bps_vs_percent` | 9 | the percent figure reported as bps (100 times too small), the reverse, or for a depth band X bps read as X% (or X% as X bps) |
| `base_vs_quote` | 9 | depth in base and notional in quote swapped; for spends, quote multiplied by the price where it should be divided. Only on pairs priced between 0.5 and 2 (stablecoins, EUR/USD, USDT/EUR), where the mix-up isn't absurd |
| `wrong_side` | 9 | walks or sums the bids for a buy, the asks for a sell |
| `top_level_only` | 9 | the whole size filled at the best price, or depth counted from the first level only |
| `factor_of_ten` | 9 | a decimal slip in one figure: the total for walks, the received size for spends, the slippage for fills, the spread or depth itself |
| `rounding` | 9 | prices rounded two decimals coarser before computing (BTC to whole dollars, 0.99885 to 0.999) |
| `other_venue` | 8 | the same question answered from another venue's book for the pair at the same time; in venue rows, the two venues' figures swapped |
| `stale_snapshot` | 9 | the same question answered from the round 1 book, five minutes older, of the same venue and pair (only on round 2 prompts) |

Direction against the right answer, on the headline figure (bps for spreads and walks, base size for depth and spends; verdict for fill and venue rows):

| Error | Too high | Too low | Verdict flipped | Headline same, another figure wrong |
|---|---|---|---|---|
| `mid_vs_best` | 3 | 3 | 2 | 1 |
| `bps_vs_percent` | 2 | 2 | 5 | 0 |
| `base_vs_quote` | 4 | 5 | 0 | 0 |
| `wrong_side` | 1 | 2 | 5 | 1 |
| `top_level_only` | 0 | 8 | 1 | 0 |
| `factor_of_ten` | 3 | 1 | 3 | 2 |
| `rounding` | 4 | 2 | 2 | 1 |
| `other_venue` | 0 | 1 | 6 | 1 |
| `stale_snapshot` | 5 | 3 | 0 | 1 |
| All | 22 | 27 | 24 | 7 |

`top_level_only` always comes out low, since it ignores the levels that cost more. All 24 fill and venue rows have a flipped verdict. In the 7 "headline same" rows the error sits in a figure next to the headline, such as the total of a walk.

Mix: Kraken 29 rows, Coinbase Exchange 20, Bitstamp 18, Gemini 13. ETH/USD 14, BTC/USD 12, USDT/USD 11, SOL/USD 9, EUR/USD 8, USDT/EUR 8, BTC/EUR 6, USDC/EUR 6, USDC/USD 6. Round 2 books 57 rows, round 1 23.

## Check results, 2026-11-01

`toolchain/run python3 -I evalpool/check.py evalpool/out/LIQUIDITY_DEPTH_VERIFY_GENERAL.jsonl`: **pass**. check.py has no list of known intents (only the numeric-answer rule is per intent), so it runs on this file unchanged.

| Check | Result | Limit |
|---|---|---|
| Rows, pairs | 80, 80 | |
| Unique rejected | 100% | at least 80% |
| Top rejected share | 1.2% | at most 2% |
| Longer wins / shorter wins | 35.0% / 28.7% (28 longer, 23 shorter, 29 ties) | at most 65% each |
| Word-count model | 60.6% | at most 65% |
| Shortcut features: words, chars, sentences, hedges, negations, numbers | 54.4%, 53.1%, 50.0%, 50.0%, 50.0%, 50.0% | at most 65% |
| Pair bag-of-words | 61.0% | at most 65% |
| One-sided stock phrases | 0 | |
| Pairs whose lengths differ by more than 15% | 0 of 80 | |
| Most similar prompts, trigram Jaccard | 57% | under 85% |

The kit gate (`gate_dataset` in `tools/adapterkit/float_runtime/train_adapter.py`, default `Hyperparams()`, run in `toolchain/mlrun`): **pass**, no failures.

| Metric | Value | Limit |
|---|---|---|
| unique_rejected_frac | 1.0 | at least 0.80 |
| top_rejected_share | 0.0125 | at most 0.02 |
| length_shortcut_acc | 0.5312 | at most 0.65 |
| eval_negative_leak | 0.0 | at most 0.10 |
| surface_probe_acc | 0.525 | at most 0.65 |
| mean_len_chosen / mean_len_rejected | 164.7 / 164.4 chars | |

Node fit: every render `### Task:\n<prompt>\n\n### Answer:\n<answer>`, both sides, counted with the `answerdotai/ModernBERT-base` tokenizer: longest 347 tokens, mean 283.5, none over 512.

Prompt similarity, `difflib.SequenceMatcher(autojunk=False).ratio()` on NFC, whitespace-collapsed, lower-cased text: worst pair within the file 60.1% (rows 58 and 80, Kraken USDC/EUR fill checks from two rounds). Against the 497 prompts in `evalpool/out` and `evalpool/live` on 2026-11-01: worst 27.8%.

**Recomputed by hand.** A separate script, sharing no code with the builder, took 20 random rows (two draws of 10, seeds 7 and 11). It reads the question parameters from the prompt text, finds the book in the raw file by venue, pair and time, redoes the arithmetic with `fractions.Fraction`, and checks every figure against the chosen answer at the precision printed. 20 of 20 match: walk 8, depth 4, fill 4, spend 2, spread 2, venue 2 (rows 7, 8, 10, 13, 20, 24, 25, 42, 47, 51, 58, 60, 61, 65, 66, 69, 72, 74, 76, 80). Its first run flagged row 25, because the script mistook a venue row for a single-book walk. The row was right; the script was fixed.

## What we did not do

- **No DEX pools.** Live miners also use GeckoTerminal and Dexscreener. A pool's depth comes from its curve, not a list of levels, so it needs its own question type. These rows are all exchange order books.
- **The other contributor's 56 rows.** The node checks near-duplicates against them; we can't see them.
- **Real users rarely paste the book.** Like our other files, the prompt carries the evidence, so these questions are easier than live traffic. Ranking-half prompts also hand miners the book.
- **Thin and odd books stay as they are.** The Coinbase BTC/EUR best bid in round 2 was 0.00000016 BTC. Real books look like that.
- **The kit gate saw this file alone.** We have no public reward model baseline on this file yet (see `evalpool/baseline/RESULTS.md` for the other files).

## Human review (2026-11-01)

Joel Jose reviewed every row in this file before upload. The provenance label says so: `source_kind` ends in `-human-reviewed` (`api-human-reviewed` where the facts come from a fetched public source, `synthetic-human-reviewed` for invented scenarios). The node only forces `unverified` for the exact kinds `llm`, `synthetic`, `generated` and `model`, so rows with an http(s) `source_url` are classed `attested`; that means the source is public, not that a third party checked the answers.
