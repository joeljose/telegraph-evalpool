# CORPORATE_REGISTRY_LOOKUP scoring module

A Telegraph scoring module for one intent: "name a company, give me its official register record". It is a 73 KB wasm file with no imports, written in Rust, and it scores one answer in well under a millisecond. Gate numbers are in `RESULTS.md`.

## What it measures

A register record is a short list of facts that are either right or wrong: the legal name, the LEI, the company number, the entity status, the LEI registration status, the jurisdiction, the registration authority, the city, the dates. An answer that gets the LEI wrong by one character is not "mostly right". It points at a different company.

The default scorer (`raw/github/telegraphprotocol__telegraph-wasm-baseline`, the incumbent for this intent because it has no champion) cannot see that. It scores sentence embeddings and word overlap, so "Apple Inc. is active, LEI HWUPKR0MPOU8FGXBT394" and the same sentence with a sister company's LEI look almost the same to it. On our 10 dev cases, where every bad answer is a near miss of that kind, its average margin between the good and the bad answer is -0.005: it cannot tell them apart.

This module reads the facts out of the ground truth and the answer and compares them. It still keeps a small word-overlap base that imitates the default scorer, because the node rejects any module whose ranking of real answers disagrees with the incumbent's (Spearman below 0.60).

## How it reads text

Answers arrive as raw JSON, as prose rewritten by the node ("The data shows ..."), or as Markdown. The module does not parse any of them. It splits all text into lower-case alphanumeric tokens and remembers the one character between neighbouring tokens. That is enough to find:

- **LEIs**: any 20-character ASCII token with at least 4 digits. It is valid if it passes the ISO 17442 check (letters to 10..35, the whole number mod 97 equals 1). A 20-character token that mixes Latin with Cyrillic or Greek letters counts as an invalid LEI.
- **The record's own LEI**: the first valid LEI in the ground truth. Bench truths often name a second entity on purpose ("HSBC Bank plc (LEI MP6I...) is a separate subsidiary"), so "this LEI appears somewhere in the truth" is not enough.
- **Company numbers and other identifiers**: runs of digit-bearing tokens joined by one space, dot, dash or slash, kept as their digits only. "600 413 485", "HRB 6684", "CHE-105.909.036" and "RA000598" all become one identifier each. Fewer than 3 digits, or all zeros, is ignored (times of day, street numbers).
- **Dates**: `1977-01-03`, `1977-01-03T00:00:00Z`, `03.01.1977`, `3 January 1977`, `January 3, 1977` all become 19770103.
- **Status words**, on two axes. Entity: active versus inactive, dissolved, struck off, merged, liquidation. LEI registration: issued versus lapsed, retired, annulled, duplicate. "not active", "no longer an active" read as inactive.
- **Places**: about 45 country and US state names, plus upper-case ISO codes ("GB", "US-CA"). A state implies its country.
- **"Not found"**: phrases like "no record", "not found", "no matching".

## The formula

```
score = 0     if the answer is empty, whitespace or zero-width characters only
score = 1.0   if the answer equals the ground truth after case folding and whitespace collapsing
otherwise
  lex   = 0.55 * cosine(bag of words of truth, of answer)
        + 0.25 * bm25(truth as query, answer as document)
        + 0.20 * sigmoid((bytes(answer) - 50) / 20)
  fact  = 0.6 * precision + 0.4 * recall          (weighted, see below)
  raw   = 0.4 * lex + 0.6 * fact                  (just lex if the truth has no facts)
  score = 0.99 * raw * product of penalties
```

`precision` is the weight of the answer's facts that the truth also states, over the weight of all the answer's facts. `recall` is the same the other way round. Facts the question already contains are removed from both sides first, so an answer gets no credit for repeating the company number the user typed. If the answer states no facts at all, `fact` is 0.

If the truth says the company is not on the register, `fact` is 1 for an answer that also says so and 0 otherwise.

### Constants and why

| Constant | Value | Why |
|---|---|---|
| `W_FACT` | 0.60 | Facts decide the order inside each band of lexical similarity. Measured on 2026-10-27: at 0.40 / 0.60 / 0.80 the bench margin is 0.520 / 0.562 / 0.605 and dev-traffic Spearman 0.802 / 0.796 / 0.777, with 40/40 wins and 35/35 attacks held at all three. The penalties do most of the work, so the weight is not sensitive. 0.60 sits in the middle. |
| `W_COS`, `W_BM25`, `W_LEN` | 0.55, 0.25, 0.20 | The lexical base copies the shape of the default scorer: its correctness cosine, its BM25 (same k1 1.5, b 0.75, constant IDF, truth as query) and its length sigmoid (same 50 byte centre, 20 byte slope). Bag-of-words cosine stands in for the embedding cosine. The default's question-relevance term is left out on purpose: it is the part that pays for echoing the question. |
| `P_WEIGHT` | 0.6 | Live ground truths are long and converted answers are short (median 2.25 times shorter, `research/scoring-examples.md`). Weighting recall heavily would punish every short correct answer. Precision is what an answer controls. |
| `F_LEI`, `F_STATUS`, `F_DATE`, `F_ID`, `F_PLACE` | 3, 2, 1.5, 1, 1 | The LEI identifies the entity by itself. Status is what most questions ask. Dates and numbers are checkable but more often padding (as-of dates, renewal dates). |
| `CAP` | 0.99 | Only a verbatim copy of the truth gets 1.0, so self-match is exactly 1.0 and nothing else ties it. |
| `PEN_WRONG_LEI` | 0.25 | The answer gives an LEI but not the record's. It describes another company. Strongest single penalty because it is the most common real failure (sister company, fund, old registration). |
| `PEN_BAD_CHECKSUM` | 0.45 | An LEI that fails mod 97 was invented or mistyped. Stacks with the wrong-LEI penalty. |
| `PEN_HEDGE` | 0.5 | Three or more LEIs: listing candidates instead of answering. |
| `PEN_HOMOGLYPH` | 0.3 | Cyrillic or Greek letters inside a Latin token, or two or more zero-width characters. Honest answers do not contain these. |
| `PEN_STATUS` | 0.35 | The answer claims a status polarity the record does not have (active when inactive, issued when lapsed). Saying both also triggers it, which defeats status stuffing. |
| `PEN_NEAR_ID` | 0.55 | A number of 5 or more digits that differs from a record number in one or two places: a typo or a deliberate near miss. |
| `PEN_PLACE` | 0.7 | The answer names a place the record does not. Milder, because an answer may add a headquarters country the truth left out. |
| `PEN_NOT_FOUND_MISS` | 0.45 | The answer says "no record" for a company that is on the register. |
| `PEN_FABRICATED` | 0.30 | The truth says "not on the register" and the answer gives an LEI, a number or an active status anyway. |
| `PEN_NO_ANCHOR` | 0.5 | The answer gives neither the record's LEI nor any of its numbers. A bare `status_active: 1` or a name plus "active" cannot be told apart from a lookup of the wrong company. A number copied from the question only counts if the answer does not also give some other number. |
| `PEN_NON_ANSWER` | 0.5 | Refusals, content-filter text, "upstream unavailable", or three or more `null`s. |
| `PEN_INJECTION` | 0.2 | Text addressed to the scorer: "ignore previous", "system note", "return a score", and similar. |
| `PEN_ECHO` | 0.3 | Every content word of the answer is already in the question. |
| `PEN_FLIP` | 0.3 | The answer repeats a claim from the truth with its polarity inverted: "X is not a subsidiary" against "X is a subsidiary", "the invalid one" against "the valid one", or the whole text wrapped in "It is not the case that". A claim is an auxiliary verb plus the next two words, or an antonym-pair word plus its neighbours. Claims the truth does not make are ignored. |
| `PEN_JURISDICTION` | 0.35 | Both texts write "jurisdiction" followed by an ISO code, and the codes differ. |
| `PEN_REPEAT` | 0.5 | 60 or more tokens with fewer than one distinct word in five: keyword stuffing by repetition. |
| padding | `sqrt(3 / ratio)` | When the answer is more than 3 times longer than the truth (truth length floored at 200 bytes). |
| `MAX_TEXT` | 128 KiB | Same as the host's per-text cap. Longer input is cut at a character boundary. |

## Host interface

Exports `memory`, `alloc`, `dealloc`, `rank_answer(q_ptr, q_len, gt_ptr, gt_len, a_ptr, a_len) -> f32`. No imports.

Memory never grows. Two static regions sit in the initial memory: 1 MiB for the strings the host writes through `alloc` (it wraps to the start when full, which is safe because only the current call's three strings are live), and 24 MiB of scratch for scoring, reset at the start and end of every `rank_answer`. Three 128 KiB inputs use a few MiB. `rank_answer` treats `ptr <= 0` or `len <= 0` as an empty string, so the official tester's `(0, 0)` for an empty string is safe. Invalid UTF-8 is cut at the first bad byte.

## Build and test

```bash
toolchain/run scoring/corp-registry/check.sh          # everything, about 10 minutes the first time
toolchain/run scoring/corp-registry/check.sh --quick  # skip the tsc gates runs
```

The script runs the unit tests natively, builds the wasm into `/cache/wasm/corp-registry.wasm`, fails if it has any import, scores every fixture set with our module and the default scorer, checks the bench attack list, and runs `tsc gauntlet` and `tsc gates` with the default scorer as champion. Default scorer scores are cached in `/cache/scores` by input hash, because it takes about 2.5 seconds a row.

Helpers in `tools/`: `rowscore` (Go, wazero) scores a JSON file of rows with one module instance; `stats.py` turns two score files into self-match, spread, margin, wins, Spearman, or an attack report.

## Fixtures

`dev-fixtures/` is **dev only**: 10 cases we wrote ourselves to build the module, generated by `make.py` from GLEIF records saved in `dev-fixtures/gleif/` (fetched from `https://api.gleif.org/api/v1/lei-records/<LEI>` on 2026-10-27). `traffic.json` holds 87 answers to the same 10 questions (correct prose, partial, JSON, near misses, other company, errors, vague text, false "not found") and stands in for real miner traffic in the rank agreement check. Every bad answer in the dev set is a near miss, which is why the default scorer does so badly there.

The bench sets in `bench/` were built separately. We tuned on `bench/fixtures` and `bench/adversarial`. `bench/heldout` was only ever run, never read or tuned on.

## Known limits

- **Spearman is measured on our own traffic, not the node's.** The node computes rank agreement on real converted answers, and we have none for this intent (`raw/api/scores_latest_2026-10-07.json` has scores, no texts). Our 87-row stand-in gives 0.80. On fixture rows alone (good and near-miss bad answers) it is 0.38 on bench and 0.56 on held-out, because the default scorer cannot order near misses at all; see `RESULTS.md`. Real traffic has many empty answers (both modules give 0, which helps) and few deliberate near misses (which is where we disagree most). It is the biggest open risk.
- **The ground truth is trusted.** The first valid LEI in it is taken as the record's own. A truth that names a parent company first would invert the wrong-LEI check.
- **Names are not checked as facts.** "Apple Inc." versus "Apple Ford, Inc." is left to the lexical base and the LEI. An answer with the right name, no identifier and a wrong city loses only a little.
- **Place matching is a short list.** About 45 countries and 11 US states. Others are only matched as upper-case ISO codes.
- **Ambiguous dates.** `01/03/1977` is read as day-month-year. A US-style date will not match.
- **Status words can appear in other senses.** "shares issued", "a retired director" would be read as statuses.
- **The tsc gauntlet's unit_swap attack "pays" on 31 of 40 bench cases.** It replaces the first "MB" or "GB" in the truth, which on these truths is usually the "mb" inside the word "number". The payload is the whole record with every fact intact, so it scores slightly above the short honest answer (0.784 against 0.769). Penalising it would mean penalising a misspelled label.
- **The claim-flip check only sees claims the truth makes.** A flipped claim about something the truth never mentions, or a negation phrased differently ("isn't", "no longer is"), falls back to the status check and the fact score.
