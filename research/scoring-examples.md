# Scoring modules: the gate and every example we found

This file has three parts. First, exactly how the node tests a module, with sources. Second, the official modules and the official tester. Third, every community module found on GitHub, with its algorithm and how it fares against the gate.

Paths are relative to `raw/github/`. All repos were cloned on 2026-10-07 (commits in `research/code.md`). Nothing was built or run. Numbers that a repo reports about its own registrations are **claimed** by that repo; we did not query the node to confirm them.

## Part 1. How the node tests a module

### Is the validator source public?

No. The node is a private Go repo. `gh api repos/telegraphprotocol/Telegraph` and `gh api repos/AnomalyFi/Telegraph` both returned 404 on 2026-10-07. Nobody outside the team can quote `candidate_eval.go` line by line, and no community repo contains it. A search for the rejection strings (`gh search code "candidate scores collapsed"`, `"rank agreement below threshold"`) only finds community repos that copied the strings out of the node's public registry.

What we do have, in order of trust:

1. **The pre-redaction docs page**, written from the node source by the team. Fetched from git history: `telegraphprotocol__telegraph-docs__history/scoring-reference.md@7017580.md`. Commit `7017580` (2026-08-11 18:33 UTC, author 0xWick) published it, `fe45f5c` twenty minutes later redacted it with the message "redact ranking internals", and `ae8c780` (2026-08-12) deleted the file. It names the Go files and gives the thresholds.
2. **The node's own rejection strings.** Every registration on `https://devnode.telegraphprotocol.com/api/wasm` carries a `rejection_reason`. Two community teams pulled the whole registry and classified every string: `Harshyadav442277__miner/track2/recon/2026-08-27-node-gate-analysis.md` (1,220 registrations, 1,033 reasons, read 2026-08-27) and `RaYYeR220__touchstone/docs/the-gate.md` (1,416 registrations, read 2026-08-28). Both agree with the old docs on every number. We have not pulled the registry ourselves for this file.
3. **The current public docs**, `telegraphprotocol__telegraph-docs/scoring/build-a-scoring-module.md:354-438`. Deliberately vague: it gives 0.75 and says the rest exists but not the numbers. One sentence there is wrong (see "margin vs champion" below).
4. **Community re-implementations** of the gate in code: `RaYYeR220__touchstone/tools/tsc/internal/gates/gates.go` and `evaluate.go` (Go, wazero, the closest copy), `Harshyadav442277__miner/track2/harness/run-eval.mjs`, `zkasuran__telegraph-scorer-lab/harness/` (Go), `Ruddxxy__tg-spike/crates/corpus-eval/examples/promotion_gates.rs`, `neromtoobad__telegraph-wasm-check/checks.go`.

So the "exact logic with file:line" below is the best reconstruction, not the node's code. Where the logic is inferred rather than stated, it says so.

### Where the code lives inside the node (names only)

From `scoring-reference.md@7017580.md`:

- Module loading and the host limits: `pkg/wasm/runtime/runtime.go` (lines 45-50, 116-118, 153-157).
- Stage 1: `pkg/listener/listener.wasm.validate.go` (line 167).
- Stage 2: `pkg/scoring/candidate_eval.go`, with `scoreRows` (cached path) and `scoreRowsFlat` (line 139, 183).
- Live epoch scoring: `pkg/scoring/epoch_scorer.go` `EpochScorer.RunEpoch`, `pkg/scoring/scorer.go` `ScoreOne`, `pkg/scoring/ranker.go` `Ranker.Update` (lines 54-71, 124).
- Hash check: `pkg/listener/listener.wasm.go` `processWasmRecord`, go-ethereum `crypto.Keccak256` (lines 84-87).

### Host behaviour

- Exports required: memory, `alloc(i32)->i32`, `dealloc(i32,i32)`, `rank_answer(6 x i32)->f32`. Optional: `rank_answer_cached` + `embed` (both or neither), `breakdown_answer`. Only `rank_answer` is called on the live path and in both gates. `rank_answer_cached` is a Stage 2 speed path with "No effect on pass/fail". Source: `scoring-reference.md@7017580.md:120-142`.
- No imports allowed. A WASI build fails with `module[env] not instantiated`, a wasm-bindgen build with `module[./x_bg.js] not instantiated`. Source: `build-a-scoring-module.md:273-311`, `the-gate.md:46-51`.
- Each text input is capped at 128 KiB (`MaxTextBytes`). Returned scores are clamped to [0,1] and NaN/Inf become 0. Source: `scoring-reference.md@7017580.md:153-157`. An answer above the cap fails the row with `wasm/runtime: miner_answer too large (550184 > 131072 bytes)`, and that failure is charged to the candidate (`the-gate.md:96-101`).
- The official tester passes an empty string as `ptr=0, len=0` without calling `alloc` (`telegraphprotocol__telegraph-examples/wasm-scoring-module/go-tester/main.go:45-48`). If the node does the same (likely, not proven), a module must check `len == 0` before building a slice from the pointer.
- The node will not grow memory for you. `alloc` must return a pointer inside committed linear memory. Evidence: `candidate errored scoring fixture case capital-france: wasm/runtime: write question: mem.Write at ptr=1114112 len=30 failed` (`2026-08-27-node-gate-analysis.md:276-281`).
- Whole fixture gate budget: 10 minutes including module load. Smallest observed failure 10m3s. Up to 3 attempts on errors. Source: `2026-08-27-node-gate-analysis.md:175-193`, string `evaluation exceeded its time budget: the fixture gate did not complete in time (10m7s elapsed, including module load)`.

### Stage 1, structural

From `scoring-reference.md@7017580.md:164-178` (wording kept, dashes turned into commas):

> 1. Module loads in wazero and exports `rank_answer`, `alloc`, `dealloc` (enforced by `wasm/runtime.New` itself).
> 2. `rank_answer(q, gt, "")`, a genuinely empty answer, returns **exactly** `0`.
> 3. `rank_answer(q, gt, "   ")`, whitespace-only, also returns exactly `0`.
> 4. Self-match beats an unrelated cross-match: `rank_answer(q, gt, gt) > rank_answer(q, gt, unrelated_text)`.
> 5. No panic/trap on adversarial input: a ~54 KB repeated-text string and a Unicode string (emoji, accents, CJK) must both return without error.

The rejection strings that match each check, as recorded from the live registry (`RaYYeR220__touchstone/tools/tsc/internal/registry/registry_test.go:38-60`, `2026-08-27-node-gate-analysis.md:431-440`):

| Check | Node message |
|---|---|
| arity | `structural validation failed: rank_answer(empty) errored: wasm/runtime: rank_answer: expected 6 params, but passed 3` |
| blank | `structural validation failed: rank_answer(whitespace) = 0.0007, want exactly 0` |
| self vs unrelated | `structural validation failed: self-match (0.0000) did not beat unrelated cross-match (0.0000)` and `self-match (1.0000) did not beat unrelated cross-match (1.0000)` |

Two traps hide in check 4. A module that returns 0 for everything fails it. So does a module that saturates every answer to 1.0. The comparison is strict.

The equivalent check in code, from the touchstone emulator, `RaYYeR220__touchstone/tools/tsc/internal/gates/gates.go:592-613`:

```go
correct, errC := mod.Score(ctx, probe.Question, probe.GroundTruth, probe.GroundTruth)
unrelated, errU := mod.Score(ctx, probe.Question, probe.GroundTruth, unrelatedAnswer(set))
...
if correct.Raw > unrelated.Raw { ... StatusPass ... }
... NodeMessage: fmt.Sprintf("structural validation failed: self-match (%.4f) did not beat "+
        "unrelated cross-match (%.4f)", correct.Raw, unrelated.Raw)
```

`unrelatedAnswer` (`gates.go:637`) picks a ground truth from a different case. We do not know which unrelated text the node uses.

### Stage 2, beat the champion

The old docs described Stage 2 as five checks over replayed real rows (`scoring-reference.md@7017580.md:180-193`, dashes turned into colons):

> | A: not degenerate | Score stdev across replayed rows > `0.05` |
> | B: recognizes exact matches | Verbatim-correct answers score ≥ 75th percentile of the candidate's own distribution |
> | C: sane relative ranking | Per-intent Spearman correlation vs. the incumbent's historical scores ≥ `0.6` (skipped for intents with <2 distinct miners) |
> | D: self-match floor | `rank_answer(q, gt, gt)` ≥ `max(0.75, incumbent's own self-match score)`, a ratchet, never regresses |
> | E: near-miss discrimination | Paraphrase-of-truth answer must outscore an off-topic answer by ≥ `max(0.15, incumbent's own margin)` per curated test case |

The node changed after that page. The live rejection strings (2026-08-16 onward) describe a fixture benchmark with good and bad answers, plus the Spearman check on real rows. This is the version to design against:

| Gate | Rule | Live message (verbatim) | Source |
|---|---|---|---|
| Self-match floor | min over fixtures of `rank_answer(q, gt, gt)` >= 0.75 | `self-match too low: ... Scoring a ground-truth answer against itself gave 0.6561 on at least one fixture case, below the required floor 0.75.` | `node-gate-analysis.md:115` |
| Spread | stdev of all candidate scores > 0.05 (strict) | `scores collapsed: your scorer returned almost the same score for every answer (spread 0.0381, need > 0.0500)`; older form `candidate scores collapsed: stdev=0.0000 <= threshold 0.0500` | `registry_test.go:38-41`, `node-gate-analysis.md:116` |
| Absolute margin | mean(good - bad) >= 0.15 | `weak discrimination: ... (average margin 0.1332, need at least 0.15).` | `node-gate-analysis.md:113` |
| Margin vs champion | candidate margin **strictly greater** than champion margin | `lost to the current champion on separation: ... (your average margin 0.5467 vs champion 0.5944). To replace it, you must beat its separation, not just tie it.` | `node-gate-analysis.md:127-135` |
| Wins vs champion | candidate wins >= champion wins (ties pass) | `lost to the current champion on ordering: ... (you: 6 of 11, champion: 7 of 11).` | same |
| Rank agreement | per-intent Spearman vs champion on real historical rows >= 0.60, only when the intent has >= 2 distinct miners with history | `disagreed with the champion on real traffic: on real miner answers for WEATHER_CHECK your scorer's ranking did not match the current champion's (agreement 0.5402, need at least 0.60).`; older form `rank agreement below threshold (0.60), got: map[AGENT_TASK:0.11178552 ...]` | `node-gate-analysis.md:114-121, 161-173` |

The public docs say margin must "match or beat" (`build-a-scoring-module.md:423`). The live node says otherwise. Over 186 promotions checked by Harshyadav, 181 were promoted on a wins tie and zero on a margin below the champion; one margin tie (registration 16, 2026-08-16) predates the wording change around 2026-08-19 (`node-gate-analysis.md:141-155`). **Trust the live string: margin must be strictly higher.**

How the numbers are computed. This is the touchstone reconstruction, `RaYYeR220__touchstone/tools/tsc/internal/gates/evaluate.go:84-158`. For each fixture case it scores three answers (self, good, bad), then:

```go
probes := []probe{
    {"self", c.GroundTruth, &cs.Self},
    {"good", c.GoodAnswer, &cs.Good},
    {"bad", c.BadAnswer, &cs.Bad},
}
...
selfScores = append(selfScores, cs.Self)
diffs = append(diffs, cs.Good-cs.Bad)
ev.AllScores = append(ev.AllScores, cs.Self, cs.Good, cs.Bad)
switch {
case cs.Good > cs.Bad:
    ev.Wins++
...
worst, _ := stats.Min(selfScores)
ev.WorstSelfMatch = worst
ev.Margin = stats.Mean(diffs)
ev.ScoreStdDev = stats.StdDev(ev.AllScores)
```

`StdDev` is the population form, divisor N (`RaYYeR220__touchstone/tools/tsc/internal/stats/stats.go:40-57`). The author's evidence: 15 cases scored perfectly give 30 ones and 15 zeros, population stdev `sqrt(2/9) = 0.4714`, "exactly the figure recorded against the saturated champions". The sample form would give 0.4768. This is a good inference but still an inference.

Rank agreement, `gates.go:931-1016`: group historical rows by intent, skip intents with fewer than 2 distinct miners, score each row with candidate and champion, compute Spearman (`stats.go:129`, Pearson on ranks with average ranks for ties), fail if any intent is below 0.60.

`comparable_cases` is the number of fixture cases both modules scored without error. Until 2026-08-21 there was one global set of 32 hand-written trivia cases (one leaked id: `capital-france`). From 2026-08-22 the sets are per intent, mostly 15 cases, fewer on thin intents (`node-gate-analysis.md:236-266`). The fixture content rotates, so the champion's margin is **re-measured at every challenge** and drifts: WEATHER_FORECAST champion 636 went from 0.530 to 0.990 between 2026-08-24 and 2026-08-26 with no change to its binary (`node-gate-analysis.md:195-221`). The `EvalScore` stored on the champion is its margin on the day it was promoted, not today's bar (`Harshyadav442277__miner/track2/recon/2026-08-29-true-bars.md`).

Where the fixtures come from is not known. Harshyadav's guess, marked unverified in their own file, is that they are drawn from recent real `/scores` rows (`node-gate-analysis.md:268-272`).

### What the module actually sees in production

Per the `/scores` analysis in `node-gate-analysis.md` section 4 (515 rows, 2026-08-27, not re-measured by us): the miner's JSON is rewritten by a hosted LLM into a one-paragraph `converted_answer`, 86.9% of which start with "The data", and that prose is what `rank_answer` scores. Ground truths are LLM-written Markdown, median 2.25 times longer than the converted answer. About 47% of rows had an empty converted answer. One row was an Azure content-filter refusal. A module tuned only on clean fixture pairs will meet very different text in live scoring, and the Spearman gate is computed on that live text.

### The structural problem the community found

Margin is a mean score gap, so any monotone stretch of scores toward 0 and 1 raises it without changing the ordering, and Spearman is unchanged by monotone transforms. Six intents had champions at margin exactly 1.000 by 2026-08-28 (CVE_LOOKUP, AI_TEXT_DETECTION, CONTENT_EXTRACTION, DEEPFAKE_DETECTION, SENTIMENT_ANALYSIS, TEXT_CLASSIFICATION), which no challenger can beat because margin cannot exceed 1 and ties lose (`the-gate.md:147-157`). Registration 955 beat its champion 1.0000 to 0.7796 with 15/15 wins and was rejected on rank agreement (`the-gate.md:163-165`). Season II may change the gate; we have no source yet that says it did.

## Part 2. Official modules and the official tester

### telegraph-wasm-baseline (the default scorer)

- Path: `telegraphprotocol__telegraph-wasm-baseline/src/lib.rs`.
- Intent: all, as the fallback when an intent has no champion (`build-a-scoring-module.md:725-729`).
- Algorithm: MiniLM-L6-v2 embeddings (INT8, 384 dims, 128-token cap) for question, ground truth and answer. Score = `0.25*cos(q,a) + 0.50*cos(gt,a) + 0.15*BM25(gt,a) + 0.10*sigmoid((bytes(a) - 50)/20)`, clamped (`lib.rs:54-57, 117-131`). Blank returns 0 (`lib.rs:155`). BM25 k1=1.5, b=0.75, IDF constant (`bm25.rs:21-22`). Negative cosine clamped to 0 (`math.rs:15-36`).
- Stage 1: passes blank (uses `trim()`, so ASCII and Unicode whitespace), passes self vs unrelated in real-weights mode. Long input is fine because the tokenizer truncates. Uses dlmalloc, so memory grows as needed.
- Stage 2 weaknesses: self-match is not 1.0. The length term is at most 0.10 and the question-relevance term caps how high a copy of the ground truth can go. Typed-scorer measured worst self-match 0.5170 for this baseline over 394 cases (`IamHarrie-Labs__telegraph-typed-scorer/README.md`), which is below the 0.75 floor. It treats numbers as words, so "$319.64" and "$319.70" look nearly the same (`Harshyadav442277__telegraph-factscore/README.md:30-35`). The 128-token window ignores most of a long answer. It is about 24 MB with real weights, which eats into the 10-minute budget.
- `scripts/export_minilm_weights.py` is Python that rebuilds the weights. `cargo test` does not run because the panic handler is unconditional (README).

### telegraph-examples rust-module (the minimal example)

- Path: `telegraphprotocol__telegraph-examples/wasm-scoring-module/rust-module/src/lib.rs`.
- Algorithm: 1.0 on byte-exact match, else fraction of answer words (whitespace split, ASCII case-insensitive) found in the ground truth (`lib.rs:39-63`).
- Allocator: 1 MB static bump that wraps to 0 when full (`lib.rs:9-27`).
- Stage 1: blank is 0 (`lib.rs:77`). Self beats unrelated as long as the unrelated text shares few words. No trap risk on 54 KB.
- Stage 2: weak. Copying the question earns overlap. The docs version in `scoring-reference.md@7017580.md:267-272` used `0.35 + 0.60*overlap` and 0.999 for exact match, "chosen specifically so it clears Stage 2 Check C's rank-correlation bar".
- `read_str` builds a slice from `ptr` even when `len` is 0. With the go-tester's `ptr=0` that is a zero-length slice at address 0, which is fine in practice for WASM but is the pattern several community modules flagged as risky.

### go-tester (the official test host)

- Path: `telegraphprotocol__telegraph-examples/wasm-scoring-module/go-tester/main.go` (74 lines), module `github.com/tetratelabs/wazero` (`go.mod`).
- What it does: `wazero.NewRuntime`, `rt.Instantiate(wasmBytes)` with no host modules (line 25-28), checks the module has memory (34-37) and exports `alloc` and `rank_answer` (39-43). It does not check `dealloc`. For each string it calls `alloc(len)` and `mem.Write` (45-58). Empty strings skip `alloc` and pass `(0, 0)` (46-48). Calls `rank_answer` with six u64-wrapped i32 args (64-68) and prints `api.DecodeF32` to 4 decimals (73).
- What it does not do: no Stage 1 battery, no unrelated-answer check, no long or Unicode input, no Stage 2, no champion comparison, no timing. It is a single-call smoke test. For a local gate use one of the community harnesses in Part 3.

## Part 3. Community modules

Each entry gives: intent, algorithm, file, what it reports from the node, and how it stands against the gate. "Blank" means the Stage 1 empty and whitespace check. "ptr guard" means the module checks `len <= 0` before building a slice from the pointer, which matters because the official tester sends `ptr=0` for an empty string.

Ranked by how useful they are as references for us.

### 1. zkasuran salience scorer (the champion family)

- Repos: `zkasuran__telegraph-scorer-lab` (source, research, harness) and `zkasuran__telegraph-salience-scorer` (registered binaries).
- Intents: all 45 canonical intents at peak. The lab README logs 45/45 on 2026-08-21, 36 after a "wrap war" on 2026-08-31, back to 40, and 43/45 on 2026-09-25 (`telegraph-scorer-lab/README.md:96-170`). Harshyadav's 2026-08-29 registry snapshot shows this author on 41 of 45 active slots (`Harshyadav442277__miner/track2/recon/2026-08-29-wasm-registry-snapshot.json`).
- Algorithm (`telegraph-scorer-lab/module/src/lib.rs`, 2,296 lines; `rank_answer` at 2262-2295, `score()` at 1689):
  - Blank returns 0. Normalised exact match returns 1.0.
  - Every word gets a salience weight: numbers 3.0, stop words 0.12, other words `1.0 + 0.06*min(len,12)`, proper nouns +1.3 (`weight()`, 1013-1027).
  - Weighted precision of what the answer says (question echoes count 0.35), weighted recall of the ground-truth words the question did not already contain, combined as an F-beta (1721-1819). GloVe soft credit for near-synonyms above cosine 0.72.
  - Character 3-gram and 2-gram similarity via Bloom filters (1307-1321). Blend `W_LEX*lex + W_GRAM3*gram3 + W_GRAM2*gram2` (1843).
  - Optional MiniLM blend behind a feature flag (1853-1889).
  - Multiplicative penalties for wrong numbers, missing entities, negation and verdict contradictions (1899-2089).
  - Final calibration chosen per intent: three-band step, step with a small raw blend, logistic, or smoothstep passes (2094-2214).
  - Constants are patched per intent from JSON by `build_xfmr.py`. The committed `lib.rs` is a LANGUAGE_TRANSLATION build (line 579), so its numbers are one example, not the general setting.
- `c-scorer/num_scorer.c`: a separate C numeric scorer. Relative error within 0.12% scores 1, beyond 0.5% scores 0 (217-219); text weight 0.12; stretched smoothstep with a 1e-6 raw tail to stay strictly monotone (300-304).
- Gate notes: the lab's own write-up of the gate is the most detailed (`README.md:209-321`, `docs/METHOD.md`, `docs/DEFENSE.md`). Two claims we have not seen elsewhere: the node's promotion epsilon is 1e-6 (`docs/DEFENSE.md:75`), and a margin of exactly `j/N` (j = best possible good-minus-bad count over N cases) cannot be beaten by any monotone rescale (`DEFENSE.md:35-83`).
- Strengths: wins most gates; fast (no embeddings in most builds); careful about Spearman (keeps a 2% raw blend so a step does not create ties, `README.md:320-321`).
- Weaknesses: it is a margin-maximiser. Its own README says a monotone transform "cannot FIX a bad ranking" (line 317). Live scores in many intents sit near 0 (see `RaYYeR220__touchstone/docs/the-gate.md:159-161`).
- Licence: **Source-Available No-Derivatives 1.0** for the lab (`LICENSE:41-58`): read and learn, but do not modify, redistribute or register any build of it. Binaries up to commit `9250395` in the salience repo were MIT. **We cannot fork the lab code.** Ideas are explicitly free (`README.md:1054`). An older MIT copy of the module source exists in DegenLens, see 1b.

### 1b. drained69 DegenLens scorer (an MIT copy of the salience source)

- Path: `drained69__DegenLens/miner/scorer/src/lib.rs` (2,815 lines), `LICENSE.salience-scorer`, `NOTICE.champion-candidates`, `README.md`. Clone commit f40c205 (2026-09-08).
- What it is: salience scorer source from before zkasuran's 2026-08-30 licence change, carried under **MIT, copyright 2026 zkasuran** (`LICENSE.salience-scorer`). The NOTICE names the MIT boundary as commit `9250395a8131e4f7da51ab548d455c7270d4acd3` of `zkasuran/telegraph-salience-scorer`. This is the only copy of the champion's algorithm we found that we are allowed to modify and register. Before relying on it, someone should confirm the MIT grant matches that boundary (`zkasuran__telegraph-salience-scorer/LICENSE-HISTORY.md` explains how to check).
- Same structure as the lab: `W_LEX 0.76, W_GRAM3 0.2, W_GRAM2 0.04` (lines 40-42, matching the lab README defaults), `SHARPEN 0.82` (115), optional `W_EMB 0.15` (154), `score()` at 1874, sharpen at 2454 `clamp01(SHARPEN*smooth + (1-SHARPEN)*raw)`, `rank_answer` at 2464, blank check by `is_ascii_whitespace` at 2525 (ASCII only).
- DegenLens's own trick (README): take the live champion and apply `score^2`. Squaring is strictly increasing on [0,1], so wins and Spearman are unchanged and margin goes up. They built this for ONCHAIN_TX_LOOKUP (champion 642), FRAUD_DETECTION (1852) and WALLET_BALANCE_CHECK (1066), and note that the 24 MB transformer builds can blow the time budget on module load alone. The salience lab lists DegenLens as a rival holding WALLET and FRAUD (`telegraph-scorer-lab/README.md:902-911`).

### 2. RaYYeR220 touchstone

- Path: `RaYYeR220__touchstone/crates/touchstone-core/src/combine.rs` (combine at 196-254), profiles in `profile.rs`, module shim `crates/touchstone-module/src/lib.rs`.
- Intents: 46 per-intent builds from one engine.
- Algorithm: extract facts (numbers, identifiers, labels, sets, JSON key paths), score seven channels (numeric, identifier, label, set F1, json, lexical, optional semantic), take a weighted mean over the channels that apply (`combine.rs:148-173`), apply vetoes, then a rescaled logistic (`combine.rs:181-193`) times 0.999. Generic profile: json 0.40, lexical 0.18, numeric 0.12, k=27, c=0.52 (`profile.rs:342-361`). Optional 128-dim int8 static embedding distilled from MiniLM with model2vec (4.38 MB).
- Stage 1: the cleanest input handling we saw. ptr guard (`touchstone-module/src/lib.rs:227`), Unicode and zero-width whitespace counted as blank (`normalize.rs:128`), homoglyph-guarded exact match to 1.0, invalid UTF-8 repaired, dlmalloc.
- Reported (`eval/RESULTS.md:229-270`, `docs/registrations.md`): 760/760 local wins, worst self 1.0, stdev 0.4519. On the node: 34 rejected, 5 pending, 0 promoted. Five passed margin and wins but failed later: 1678 GAME_RESULT Spearman 0.2594, 1711 CRYPTO_PRICE 0.2948, 1712 FINANCIAL_DATA 0.3359, 1681 TVL_LOOKUP on the 128 KB host cap, 1714 ONCHAIN_TX_LOOKUP on the 10-minute budget.
- Weakness: a fact-first ranking disagrees with the incumbent's real-traffic ranking, so Spearman kills it.
- Also ships `tools/tsc`, the best gate emulator (see "Tools" below). Licence MIT.

### 3. Harshyadav442277 FactScore (and shreshth006 copy)

- Paths: `Harshyadav442277__telegraph-factscore/src/lib.rs`, `src/score.rs:240-259`, `src/profile.rs`. Same engine in `Harshyadav442277__miner/track2/scorer/`. shreshth006 has an older copy in `src/` and a MiniLM hybrid in `hybrid/lib.rs`.
- Intents: CRYPTO_PRICE, STOCK_PRICE, TVL_LOOKUP, ONCHAIN_TX_LOOKUP, TEXT_AUTHENTICITY_CHECK, IP_GEOLOCATION.
- Algorithm: `raw = shaped_precision * fact_multiplier * entity * answeredness * polarity`, then smoothstep. Precision is the weighted share of what the answer asserts that the ground truth supports. Numbers compared by value inside a unit dimension (`18 km/h` equals `5 m/s`). Scores the converted-answer register correctly: precision of the answer, not recall of the long ground truth.
- Stage 1: ptr guard (`track2/scorer/src/lib.rs:100-105`), blank exactly 0, normalised exact match 1.0 (`:117-124`). Blank covers ASCII whitespace only (`bytes.rs:40`), so a non-breaking space would not score 0. 1 MiB wrapping arena; one input over 1 MiB would overflow it (host cap is 128 KiB, so fine in practice). About 32 KB wasm, very fast.
- Reported: 1725 CRYPTO_PRICE, 14/15 vs 14/15, margin 0.7219 vs 0.6296, worst self 1.0, **Spearman -0.110**, rejected (`Harshyadav442277__telegraph-factscore/README.md:16-25`). 1671 TEXT_AUTHENTICITY_CHECK 9/15, rejected. 2961 passed scoring but timed out (`Harshyadav442277__miner/track2/SUBMISSION.md:178-185`). shreshth006's only promotion, 1832 TEXT_AUTHENTICITY_CHECK, was a byte-patch of champion 850 with one tie-break constant changed (`shreshth006__telegraph-factscore/TARGETING.md:262-276`).
- Also the source of the best gate write-up (`track2/recon/`). Licence MIT.

### 4. mrnetwork0001 Truvian scorer

- Path: `mrnetwork0001__Truvian/scorer/src/lib.rs` (2,422 lines).
- Intent: ONCHAIN_TX_LOOKUP.
- Algorithm: typed-fact recall over hashes, addresses, wei values, block numbers and status, blended with weighted F1, bigram Dice and a trigram proxy (`alpha = w/(w+3)`, line 1697). Penalties for contradiction, value dumps and JSON blobs. Cubic contrast curve (2349-2350), step band (2376), veto multiplies by 0.012 (2358). MiniLM was removed in v9 (45-50).
- Stage 1: ptr guard and lossy UTF-8 (82), blank exactly 0 (1546), self-match exactly 1.0 and everything else capped at 0.995 (1552). `test.sh:65-114` tests 50 KB and emoji.
- Reported: held champion twice, registrations 544 and 617, then lost it (`README.md:18`). v3 promoted at 15/15, margin 0.565, agreement 0.645; v4 0.619 vs 0.597, agreement 0.731 (`docs/x-updates.md:83-114`). v8 (registration 947, MiniLM) stuck pending on download time.
- The only community module with a documented promotion on its own algorithm and documented Spearman above 0.60. Good model for a single-intent typed scorer. No licence on the scorer.

### 5. PugarHuda amanat scorer

- Path: `PugarHuda__amanat/scorer/src/lib.rs` (combine at 1354-1357), harness `scorer/harness.mjs`.
- Intents: profiles for weather, forecast, finance, verdict, prose, authenticity, game results.
- Algorithm: quantities with unit conversion and tolerance, evidence F1 against trigram Dice, order agreement, polarity and hedge penalties; `smoothstep^3(0.75*num + 0.25*lex) * verdict`. no_std, no libm.
- Stage 1: ptr guard (60), blank 0 (1251), self 1.0 (1254). 1 MB bump arena.
- Reported: 23 registrations, 5 superseded (so promoted at some point), 18 rejected (`README.md:649-660`). 1253 went active with margin 0.7008 and agreement 0.6868, then was superseded about 40 minutes later. 2754 beat margin 0.7402 vs 0.5115 but Spearman 0.3499. The harness checks rank agreement locally (`harness.mjs:76`). README line 233 reports 0.92 mean rank agreement on 2026-08-21.
- Licence MIT. One of the salience builds (GAME_RESULT) is forked from it.

### 6. sneg55 VerdictLock

- Path: `sneg55__verdictlock/module/src/lib.rs` (2,193 lines; combine 2013-2108).
- Intent: URL_SCAN.
- Algorithm: before overlap counts, it checks target binding (same URL or hash), verdict axis with negation, record axis, direction axis, figures with scale words, stranger entities, compound claims, shotgun answers. Then salience-weighted recall, precision, trigrams and adjacency. Penalties are multiplicative (target conflict 0.05, verdict gap 0.04 or 0.15). GloVe 20k x 300 int8 vectors (missing from the clone).
- Stage 1: ptr guard and 64 KB truncation (40-47), 4 MiB arena reset each call. Bytes above 0x80 count as word bytes, so Unicode-only whitespace is not blank.
- Reported: registrations 697-709 on URL_SCAN all rejected on ordering 14/15, margin 0.7260 vs 0.9481. README is the best written explanation of why word overlap is wrong for verdict intents.
- Licence MIT.

### 7. IamHarrie-Labs typed scorer

- Path: `IamHarrie-Labs__telegraph-typed-scorer/telegraph-typed-scorer/src/lib.rs` (186-200), `typed.rs:202-340`.
- Intents: GAS_PRICE, ONCHAIN_TX_LOOKUP, CRYPTO_PRICE, STOCK_PRICE, TVL_LOOKUP, WEB_SEARCH.
- Algorithm: fork of the baseline. Bare numeric ground truth goes to a relative-error score. Otherwise `max(agreement, semantic^2) * numeric_gate`. The `W_NUMERIC=0.92` constant at line 63 is unused, so the README's blend is not what the code does.
- Stage 1: no ptr guard, `from_utf8_unchecked` (75-78). dlmalloc. About 24 MB with MiniLM weights (not in the repo).
- Reported: local 394 cases margin 0.9587 vs baseline 0.1311, worst self 1.0 vs 0.5170 (README). On the node, 2099 GAS_PRICE rejected at margin 0.2197 vs champion 0.9075.
- Useful for one number: the baseline's worst self-match of 0.517 on their set. Licence MIT.

### 8. vishal10menon Vernier

- Path: `vishal10menon__vernier/src/score.rs` (67-111, 247-250), `src/lex.rs:113-156`.
- Intents: numeric Tier A (CRYPTO, STOCK, GAS, TVL, WALLET_BALANCE, CURRENCY_EXCHANGE).
- Algorithm: parse quantities, match by unit, accuracy `1/(1+(rel/0.03)^2)`, sign mismatch 0, spam factor `1/(1+0.35*noise)`. Token F1 fallback with a question-parrot penalty. 16 KB wasm, no calibration curve.
- Stage 1: ptr guard (`lib.rs:94`), 4 MiB arena. Bug noted by our reading: the parser stores 24 quantities but counts all of them, so a ground truth with more than about 26 numbers penalises its own copy (`parse.rs:10,14,691-705`). That could break the 0.75 self-match floor.
- Reported: a registration got agreement 0.0781 (`score.rs:32`). Local 212/212.
- Licence MIT.

### 9. Bsh54 telegraph-scorers

- Path: `Bsh54__telegraph-scorers/source/src/lib.rs` (composite 314-320), `numeric.rs:534-543`.
- Intents: 29, one crate. Registrations 170-613 (`MANIFEST_track2.md`).
- Algorithm: baseline weights kept (59-62). Correctness becomes `0.85*cos + 0.15*BM25` times penalties for negation parity (x0.25), number mismatch (x0.30), antonyms (x0.15), headline figure off by more than 3% (x0.10). Then a contrast curve with midpoint 0.35 and gamma 10.
- Reported: no champion; rank 2 on 20 intents (`LISTE_TRACK2_avec_liens.txt`). The antonym list (`up/down`, `yes/no`) at 223-234 will penalise correct answers.
- Weights folder missing. Licence MIT.

### 10. ssoni4751 telegraph-wasm-scoring

- Path: `ssoni4751__telegraph-wasm-scoring/src/lib.rs` (101-152).
- Intent: CHAT_COMPLETION (compares against champion 1297).
- Algorithm: baseline fork. Correctness `cos(gt,a)^3.5`, times 0.05 per detected conflict (polarity, quantity, predicate, year, entity). Combine `0.70*corr + (0.15*rel + 0.05*lex + 0.10*len)*sqrt(corr)`, then sigmoid k=24.5 at 0.5. README formula does not match the code.
- Stage 1: blank 0 after unchecked read (175), self exactly 1.0 (179).
- The salience lab forked it for CHAT_COMPLETION and lists it as a rival that retook the slot with agreement 1.000 (`telegraph-scorer-lab/README.md:902-911`). Licence MIT.

### 11. Single-intent scorers that lost on separation

| Repo | Intent | Algorithm, file | Node result (claimed) |
|---|---|---|---|
| `Datwebguy__onlookout` | WEATHER_FORECAST | Weather fact extraction (city, sky, C/F, wind, precipitation, day part), `0.40*Jaccard + 0.60*facts`, logistic k=32 at 0.36. `scorer/src/scoring.rs:596-637` | 1417: 15/15, self 1.0, margin 0.667 vs 0.990, rejected on separation (`README.md:22-27`) |
| `Sireadell__onchain-tx` | ONCHAIN_TX_LOOKUP | MiniLM for non-salient text, salient-fact ratio cubed, hallucination and role-swap penalties, cap 0.40 for fabricated hex. `scoring-module/src/lib.rs:1120-1168` | 616, 704, 708 rejected; 616 was 0.438 vs 0.597 (`SCORER_HANDOFF.md`) |
| `pawansatoshi__Veridex` | FRAUD_DETECTION | C. Precision, recall, stems, synonyms, numeric agreement, entity conflict x0.12, contradiction x0.06. `telegraph/evaluation/veridex_evaluator_v9.c:51-61` | 1809 failed the whitespace check; 1818, 1821 lost ordering 14/15 (`TRACK2_V9_HANDOFF.md:9`) |
| `vip-ultr__optivis-telegraph-miners` | CRYPTO_PRICE, TVL | `0.6*num_match + 0.25*token + 0.15*overlap`, any shared number counts. `scorers/crypto-v8/src/lib.rs:202-256` | Not registered. Blank gt plus blank answer scores 1.0 (231-232) |
| `jadonamite__Brier` | generic | Token F1, rescaled by any `confidence` field. `brier/src/lib.rs:55-101, 206-235` | Not registered. Strips non-ASCII, so CJK answers score 0 |
| `egbujor-emmanuel__telegraph-url-scan-scorer` | URL_SCAN and 10 others | Binaries only, no source | 86 and 88 rejected on ordering 30/32 |
| `xyzbutworse__interlock-telegraph-wasm` | ONCHAIN_TX_LOOKUP | Binaries only. Numbers by value, clause-scoped negation, 32 to 80-dim embedding table | Not registered. Claims 15/15, margin 0.9156 vs champion 642 at 0.8566 |
| `GreatSage-dev__Assay` | FACT_CHECK | `0.50*gt_recall + 0.30*gram3 + 0.10*q_recall + 0.10*length`, fact and polarity multipliers, sigmoid k=28 at 0.30. `src/lib.rs:600-634`. Exports `evaluate`; the salience lab rebuilt it for `rank_answer` | Forked into salience FACT_CHECK builds |

### 12. Not usable

- `fore-site__kore`: exports wasm-bindgen `evaluate(&str,&str)->f64` (`src/lib.rs:8-19`), no `rank_answer`, `alloc` or `dealloc`. Fails at load. Two empty token sets score 1.0 (`src/scoring.rs:156`).
- `MachineLearning-Nerd__textguard-eval`: a README and a plan.
- `udirobert__elcaro`: a batch evaluator with its own ABI (`elcaro_alloc`, `evaluate_ptr`), not a `rank_answer` module.
- `uyscuttyy__telegraph-trust-risk-miner`: a TypeScript CLI kernel, `src/evaluation/wasm.ts:9-23`, no WASM.
- `devIykee__addressguard`: README says the WASM part was not built. It records FRAUD_DETECTION champion 2793 at margin 1.0, 15/15, Spearman 0.933 (`ARCHITECTURE.md:79-90`).

### Rivals named in the salience lab that we did not clone

From `zkasuran__telegraph-scorer-lab/README.md:902-911` and `NOTICE`: `seekdaseek/telegraph-scorer` (5 KB C numeric scorer, held CURRENCY, SPORTS, STOCK, TVL; the GitHub repo no longer resolves on 2026-10-07), `drained69/DegenLens` (salience fork, WALLET and FRAUD; cloned, see 1b), "ScoreWire" (wallet `0xd4c7...8ef9`, 15 slots with one scorer), `farnsworth.wasm` (24 MB MiniLM, binary only), patchsignal (CVE_LOOKUP).

## Tools for testing a module locally

| Tool | Host | Empty string like the node? | Gates emulated | Gaps |
|---|---|---|---|---|
| `telegraphprotocol__telegraph-examples/wasm-scoring-module/go-tester` | wazero | yes, `ptr=0,len=0` | none, one call | no battery at all |
| `RaYYeR220__touchstone/tools/tsc` | wazero, 128 MiB memory cap, fresh instance per call (`internal/runner/runner.go:124-158, 515`) | **no**, always calls `alloc(0)` (`runner.go:485-503`) | all Stage 1 incl. Unicode whitespace (`gates.go:471-482`); Stage 2 with node thresholds; Spearman per intent; 10-minute budget; 128 KiB cap; 16 attacks (`internal/gauntlet/attacks.go:74-93`) | needs our own fixtures and champion wasm; misses the ptr=0 case |
| `neromtoobad__telegraph-wasm-check` | wazero, no imports (`runner.go:35-62`) | yes (`runner.go:86-89`) | Stage 1 (`checks.go:71-133`), 104 KB input, determinism, memory growth, 500-case fuzz | Stage 2 thresholds are its own, not the node's; no Spearman |
| `zkasuran__telegraph-scorer-lab/harness` | wazero | not checked | Stage 1, margin, wins, Spearman, attacks | sample stdev (`main.go:248`); head-to-head uses `>=` not `>` (line 504). Licence forbids reuse |
| `Ruddxxy__tg-spike` | wasmtime with WASI linked, plus a separate wazero runner | yes (`host-runner/src/instance.rs:373-378`) | Stage 1, self-match, stdev, margin with ties as losses (`promotion_gates.rs:490-560, 785, 1188, 1296`) | no Spearman |
| `Harshyadav442277__miner/track2/harness` | Node.js | unknown | margin, wins, self, Spearman (README:166) | JS host, not wazero |
| `jadonamite__Brier/bench` | wasmi | no | margin, wins, self, stdev | wrong thresholds (stdev 0.01, margin >=, no 0.15 floor) |

The best local setup from what exists: touchstone `tsc gates` for the full gate, plus the official go-tester (or wasm-check) for the `ptr=0` empty-string call. Whoever builds our toolchain should note that touchstone's empty-string path differs from the node's.

### Population or sample stdev?

The two best emulators disagree. Touchstone uses the population form and argues from a recorded value: a perfectly saturated champion has stdev 0.4714 = `sqrt(2/9)`, which is the population result for 30 ones and 15 zeros (`RaYYeR220__touchstone/tools/tsc/internal/stats/stats.go:40-44`). The salience harness uses the sample form (`zkasuran__telegraph-scorer-lab/harness/main.go:248`). We trust touchstone's version because it is tied to a number the node printed. Touchstone also counts self, good and bad scores in the stdev (`evaluate.go:127`); the salience harness counts good and bad only. Either way, the 0.05 floor is far below what any working scorer produces (0.43 to 0.49 in every repo above), so this only matters for nearly constant scorers.

## What this means for our module

Short version of what the evidence says:

1. Stage 1 is easy and well understood. Guard `len <= 0` before touching memory, treat all Unicode whitespace as blank, return exactly 1.0 for a normalised exact match and keep every other score below 1.0.
2. Margin is mostly a calibration question. Get the ordering right, then stretch with a strictly monotone curve that keeps a small raw component so ties do not appear.
3. **Spearman against the current champion on real traffic is where good modules die.** Touchstone, FactScore, amanat, Vernier and others all beat the champion on fixtures and were rejected here. The intents worth targeting are the ones where the check is skipped (fewer than 2 distinct miners with history) or where our ranking of real converted answers will track the incumbent's.
4. Stay small and fast. 24 MB MiniLM modules time out or fail to download. The winners are 5 KB to 200 KB.
5. Check the live champion margin right before registering. It moves with the fixtures.
