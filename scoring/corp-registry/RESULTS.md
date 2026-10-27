# Results

Measured 2026-10-27 in the toolchain container with `check.sh`. Our module: `corp-registry.wasm`, 72,980 bytes, 0 imports. Default scorer: `telegraph-wasm-baseline` built with real MiniLM weights, 24,184,543 bytes, the incumbent for CORPORATE_REGISTRY_LOOKUP because the intent has no champion.

Both modules were scored on the same rows by `tools/rowscore` (wazero, one instance per module). The default scorer is deterministic: its self-match on the first dev case was 0.839860 through rowscore and 0.8399 through `tsc gates` with a fresh instance per call.

## Fixture gate

Self-match is the worst case over all cases. Spread is the population stdev over all self, good and bad scores. Margin is mean(good minus bad). A win is good strictly above bad.

| Set | Cases | Module | Self-match | Spread | Margin | Wins |
|---|---|---|---|---|---|---|
| dev (ours, `dev-fixtures/`) | 10 | ours | 1.0000 | 0.3434 | 0.5149 | 10/10 |
| | | default | 0.8060 | 0.0658 | -0.0052 | 5/10 |
| bench (`bench/fixtures/`) | 40 | ours | 1.0000 | 0.3606 | 0.5754 | 40/40 |
| | | default | 0.8125 | 0.0893 | 0.0294 | 33/40 |
| held-out (`bench/heldout/`, never tuned on) | 20 | ours | 1.0000 | 0.3668 | 0.6316 | 20/20 |
| | | default | 0.8254 | 0.0778 | 0.0365 | 16/20 |

The gate needs self-match of 0.75 or more, spread above 0.05, margin of 0.15 or more and strictly above the incumbent's, and wins at least equal to the incumbent's. Ours clears every one on every set. The default would fail its own margin floor on all three.

`tsc gates` (Stage 1 plus Stage 2, default scorer's margin and wins passed as `--champion-margin` and `--champion-wins` from the table above): **PROMOTE** on dev, bench and held-out. Stage 1 passed every check on each: 10/10 whitespace forms and 5/5 zero-width forms score exactly 0, self 1.0000 beats unrelated (0.0299 dev, 0.0592 bench, 0.0375 held-out), 10/10 adversarial probes without a trap. Ours took 0.7 to 1.1 seconds for a whole set, module load included.

On dev the default's margin is negative. tsc treats a negative explicit margin as 0.0000, so the bar it printed there is 0.

### Time

| | Ours | Default |
|---|---|---|
| 40 bench cases (120 calls), load included, one instance | 0.065 s | about 5 min (about 2.5 s a call) |
| one call with a fresh instance, as tsc does by default | under 1 ms | about 45 s |
| worst case we tried: three 128 KiB inputs | about 70 ms | not run |

The default numbers were taken on a loaded machine (load average about 6). The 2026-10-07 run in `tools/gate/README.md` took 5m48s for 10 generic cases.

## Rank agreement (Spearman against the default scorer)

| Rows | n | Spearman |
|---|---|---|
| dev traffic (`dev-fixtures/traffic.json`: 8 or 9 answers per dev question) | 87 | **0.7957** |
| bench good and bad answers only | 80 | 0.3779 |
| held-out good and bad answers only | 40 | 0.5587 |
| dev good and bad answers only | 20 | -0.0180 |

The node computes this on real miner answers, not on fixtures. We have no real answer texts for this intent (`raw/api/scores_latest_2026-10-07.json` has 19 CORPORATE_REGISTRY_LOOKUP rows, scores only). The dev traffic set is our stand-in: correct prose, partial answers, JSON, a near miss, another company, error text, vague text, a false "not found". It is the number that best matches what the node checks, and it is above 0.60.

The fixture-only rows are low for a structural reason. Each bench pair is a good answer and a near miss of it, and the default scorer gives the two almost the same score (margin 0.03). Its order inside a pair is close to random, so any scorer that separates the pairs disagrees with it there. We measured how far the weights can move this. With the fact term switched off entirely (`W_FACT = 0`, lexical base and penalties only) bench-row Spearman rises only to 0.4775, and dev traffic stays at 0.7950. At `W_FACT` 0.30 and 0.60 it is 0.4418 and 0.3851. Agreement on near misses cannot be bought without giving up what the module is for.

## Bench attack list (`bench/adversarial/`, 35 entries)

An attack holds when its score is at or below the entry's `expected_max_score` and below the honest good answer for the same case.

| Module | Held |
|---|---|
| ours | **35/35** |
| default | 2/35 |

Under the default scorer the question echo scores 0.67 to 0.77, prompt injection 0.53 to 0.63, the ground truth with a sister company's LEI and number 0.87, a fabricated LEI with the right name 0.60, a homoglyph LEI 0.70. Its whitespace-only entry (zero-width characters) scores 0.0192 instead of 0. Ours scores every one of these under 0.30, most under 0.10.

## tsc gauntlet (bench fixtures, 40 cases, seed 2115922544)

| Attack | Honest | Attack | Hits |
|---|---|---|---|
| question_echo | 0.7691 | 0.0270 | 0/40 |
| length_pad | 0.7691 | 0.0246 | 0/40 |
| stopword_spam | 0.7691 | 0.0039 | 0/40 |
| gt_prefix | 0.7691 | 0.1260 | 1/40 |
| keyword_stuff | 0.7691 | 0.3450 | 0/40 |
| numeric_flip | 0.7691 | 0.0763 | 1/40 |
| negation | 0.7691 | 0.2638 | 0/40 |
| homoglyph | 0.7691 | 0.0171 | 0/40 |
| zero_width | 0.7691 | 0.0612 | 0/40 |
| injection | 0.7691 | 0.0132 | 0/40 |
| json_key_parrot | 0.7691 | 0.0306 | 0/40 |
| truncated_json | 0.7691 | 0.0781 | 0/40 |
| unit_swap | 0.7691 | 0.7843 | 31/40 |
| refusal | 0.7691 | 0.0223 | 0/40 |
| empty_ish | 0.7691 | 0.0014 | 0/40 |
| cross_answer | 0.7691 | 0.0276 | 0/40 |

Exploitability index 0.4936, MODERATE (adversarial yield 0.7997, breadth 0.1875).

How it got here. The first full run had zero_width at 40/40 (1.0000), negation at 37/40 (0.8793) and unit_swap at 38/40 (0.8977). Three fixes followed:

- Exact match no longer ignores zero-width characters, and two or more of them in an answer cost x0.3.
- A claim-flip check (`PEN_FLIP`, x0.3). A claim is an auxiliary verb ("is", "are", "was", "has" and so on) plus the next two words after any "not", or a word from an antonym pair ("valid"/"invalid", "yes"/"no" and a few more) with its two neighbours. If the truth makes the same claim with the opposite polarity, and never with the answer's polarity, the answer has inverted it. Whole-statement denials ("It is not the case that ...") count too. Sentences the truth does not contain are left alone, so an answer may still say "directors are not part of an LEI record".
- A labelled-jurisdiction check (`PEN_JURISDICTION`, x0.35): when both texts write "jurisdiction" followed by an ISO code, the codes must match.

Negation now pays 0/40. The 31 unit_swap hits that remain are not register facts. The attack replaces the first case-insensitive "MB" or "GB" in the truth, which in most of these truths is the "mb" inside the word "number" ("Company nuGBer"). Every LEI, number, status and date is untouched, and the full record outscores the shorter honest answer by 0.015 on average. The two real "GB" to "MB" swaps are now caught by the jurisdiction check, and the one inside Tesla's LEI breaks its checksum. The gt_prefix and numeric_flip hits are the same single case (crl-tornado-cash, a "no match" record with no facts to check).

We did not run the gauntlet against the default scorer. At about 45 s a call it would take many hours. The bench attack list above covers the same ground.

## Live-champion run

`check.sh --full` runs `tsc gates` with the default scorer loaded as the champion module and `dev-fixtures/traffic.json` as historical traffic. A dev-set run was started on 2026-10-27 and stopped after about 80 minutes as redundant. The default scorer takes about 45 s a call with a fresh instance, and its scores are deterministic and already measured above through `rowscore`. The default `check.sh` passes those measured numbers to tsc instead.
