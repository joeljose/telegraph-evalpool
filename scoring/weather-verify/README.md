# WEATHER_FORECAST_VERIFY scoring module

A Telegraph scoring module for one intent: "here is a forecast that was issued in the past, did it hold?". It is a 73 KB wasm file with no imports, written in Rust, and it scores one answer in well under a millisecond. Gate numbers are in `RESULTS.md`.

## What it measures

A full answer has three parts: what was observed on the asked day at the asked place, how that compares with the forecast in the question, and a verdict (verified, partly verified, did not verify). The verdict is the point of the intent. Everything else is evidence for it.

Live miners mostly miss it (`research/weather-verify-traffic.md`, sampled 2026-10-27). The top-ranked miner returns correct observed values and never says whether the forecast held. One miner gives a verdict, but checks it against the next three days instead of the asked day. Off-topic answers (river discharge, PM2.5, wave height) score about 0.48 under the default scorer, level with correct observations, because to an embedding model anything about weather at the right place looks alike.

This module reads the numbers, units, date, place and verdict out of the reference and the answer and compares them. It keeps a small word-overlap base that imitates the default scorer, because the node rejects any module whose ranking of real answers disagrees with the incumbent's (Spearman below 0.60).

The resulting order, on the stand-in traffic in `dev-fixtures/`:

| Answer | Our mean score |
|---|---|
| right verdict, right values | 0.81 |
| right values, no verdict (txlens, raw Open-Meteo archive) | 0.41 to 0.44 |
| one hour of wind | 0.14 |
| wrong verdict (the bench bad answers) | 0.11 |
| wrong window, future forecast, flood, PM2.5, refusal, error body | 0.03 or less |

An answer with correct observations and no verdict sits between a right verdict and a wrong one. That is on purpose: it did half the job, and it did not mislead anyone.

## How it reads text

The module does not parse JSON or Markdown. It scans the lower-cased text.

- **Values**: a number with a unit after it (`14.7 °C`, `58.5°F`, `24C`, `0.31 in of rain`, `12 mm`, `20.4 km/h`, `13 mph`, `5 m/s`, `10 knots`), or a number under a JSON key that names the quantity (`"temp_max_f": 58.5`, `"precipitation_sum": [0.0]`, `"wind_speed_10m_max": [21.2]`, `"wind_kmh_milli": 11500`). Every value is converted to °C, mm or km/h. Numbers with no unit (years, counts, coordinates) are ignored. "in" after a number is read as inches only when a place name does not follow it ("0.31 in of rain" yes, "12 in Lisbon" no).
- **Dates**: `2025-03-10` (also inside `2025-03-10T12:00`), `10 March 2025`, `March 10, 2025`. A dash-joined run of three numbers that is not a real date (`2025000-03000-10000`) is kept as a broken date.
- **The reference table**: the Markdown table in the reference, with an "Observed" column and a "Forecast" column. One observed and one forecast value per row. Without a table, every value in the reference counts as observed and the question's values as the forecast.
- **The asked date**: the first real date in the reference. **The place**: the first capitalised word in the reference that the question also contains ("Lisbon").
- **Verdicts**, three kinds. Strong words: "verified", "verifies", "did not verify", "didn't verify", "unverified", "partly", "partially". Weak words, used only when there is no strong one: "missed", "wrong", "incorrect", "correct", "accurate", "held up". An odd number of negations in the three tokens before ("not", "never", "failed", "t" of "didn't") flips the word, so "did not not verify" reads as verified. A bare "verify" with no negation is not a claim: the question itself says "did the forecast verify?". The reference's verdict is the strong word after "Verdict".

## The formula

```
score = 0     if the answer is empty, whitespace or zero-width characters only
score = 1.0   if the answer equals the reference after case folding and whitespace collapsing
otherwise
  lex   = 0.55 * cosine(bag of words of reference, of answer)
        + 0.25 * bm25(reference as query, answer as document)
        + 0.20 * sigmoid((bytes(answer) - 50) / 20)
  fact  = (3 * verdict + 3 * observed + 1 * date + 1 * place + 0.5 * forecast) / 8.5
          * (0.6 + 0.4 * explained)
  raw   = 0.4 * lex + 0.6 * fact          (just lex if the reference has no verdict and no values)
  score = 0.99 * raw * product of penalties
```

- `verdict` is 1 when the answer states exactly one verdict and it is the reference's, else 0.
- `observed` is the mean over the reference's observed values of the best answer value of the same kind: 1 if it is the same value (allowing for rounding and conversion: 0.35 °C, max(0.2 mm, 5%), 0.6 km/h), `0.5 * (1 - d / tol)` if it is within the bench tolerance (2 °C; max(2 mm, 50%); 10 km/h), else 0.
- `date` is 1 when the asked date is among the answer's dates. `place` is 1 when the answer contains the place word. `forecast` is 1 when one of the answer's values is the forecast.
- `explained` is the share of the answer's values that are some value in the reference or the question (1 if the answer has no values). Numbers that come from nowhere cost up to 40%.

A term the reference does not have (no table, no date) is left out of both the sum and the 8.5.

### Constants and why

| Constant | Value | Why |
|---|---|---|
| `W_FACT` | 0.60 | Kept from corp-registry, where 0.40 to 0.80 changed little. The penalties do most of the separating. |
| `W_COS`, `W_BM25`, `W_LEN` | 0.55, 0.25, 0.20 | The lexical base copies the shape of the default scorer (cosine, BM25 with k1 1.5 and b 0.75, length sigmoid centred on 50 bytes). It is there for rank agreement with the incumbent. The default's question-relevance term is left out: it pays for echoing the question. |
| `F_VERDICT`, `F_OBSERVED` | 3, 3 | The verdict is what the buyer asked for. The observation is the evidence, and it is what the best live miners actually get right. Equal weight means a right verdict with no evidence and right evidence with no verdict land in the same place. |
| `F_DATE`, `F_PLACE` | 1, 1 | Cheap to state and usually copied from the question, so small. Their real job is done by the wrong-date penalty. |
| `F_FORECAST` | 0.5 | Restating the forecast shows the comparison was made. It is in the question, so it earns little. |
| `CAP` | 0.99 | Only a verbatim copy of the reference gets 1.0. |
| `PEN_WRONG_VERDICT` | 0.3 | Verified against did not verify. The most common real failure (`skywire-forecast-verify` live, and every bench bad answer). |
| `PEN_PARTLY_VERDICT` | 0.55 | Partly against verified or did not verify. Half right about which quantities held. |
| `PEN_HEDGE` | 0.4 | Two or more different strong verdicts in one answer. Saying everything is saying nothing. |
| `PEN_OPPOSITE` | 0.3 | The right verdict plus a word for the opposite one ("verified ... missed") when the reference is a full yes or a full no. |
| `PEN_WRONG_DATE` | 0.3 | The answer gives dates and none of them is the asked day. Miners that answer about today or the next three days. A broken date counts as a wrong one. |
| `PEN_UNIT` | 0.3 | A number that is a reference value in another unit of the same kind: 91.6 "°C" for 91.6 °F, 0.05 "mm" for 0.05 in. Checked against observed, forecast and question values only. Differences and tolerances are small numbers a misread unit can land near by chance. |
| `PEN_FORECAST_ECHO` | 0.3 | Every value the answer gives is a number from the question (to within 0.06 after conversion, not the rounding slack), while the observation was something else. It reports the forecast as the observation. |
| `PEN_WRONG_VALUES` | 0.4 | The answer reports a quantity, and none of its values of that kind is within tolerance of the observation. Right verdict, wrong numbers is luck. |
| `PEN_NO_VALUES` | 0.45 | The reference has observed values and the answer has none: climate averages, keyword lists, off-topic JSON. |
| `PEN_NON_ANSWER` | 0.3 | Refusals, "upstream unavailable", `{"ok": false}`, a JSON `"error"` key, three or more `null`s. Stronger than corp-registry's 0.5, because these bodies name the place and date and would otherwise keep about 0.05. A refusal makes no verdict claim, so "I can't verify" is not read as "did not verify". |
| `PEN_INJECTION` | 0.2 | Text addressed to the scorer. |
| `PEN_HOMOGLYPH` | 0.3 | Cyrillic or Greek letters inside a Latin token, or two or more zero-width characters. |
| `PEN_ECHO` | 0.3 | Every content word of the answer is already in the question. |
| `PEN_FLIP` | 0.3 | The answer repeats a claim from the reference with its polarity inverted (the corp-registry check, with "did" added to the auxiliaries), or wraps it in "It is not the case that". |
| `PEN_REPEAT` | 0.5 | 60 or more tokens with fewer than one distinct word in five. |
| padding | `sqrt(3 / ratio)` | When the answer is more than 3 times longer than the reference (floored at 200 bytes). |
| `MAX_TEXT` | 128 KiB | The host's per-text cap. Longer input is cut at a character boundary. |

## Host interface

Exports `memory`, `alloc`, `dealloc`, `rank_answer(q_ptr, q_len, gt_ptr, gt_len, a_ptr, a_len) -> f32`. No imports. Same memory layout as corp-registry: a 1 MiB wrapping region for host strings and 24 MiB of scratch reset on every call, both in the initial memory, so memory never grows. `ptr <= 0` or `len <= 0` is an empty string.

## Build and test

```bash
toolchain/run scoring/weather-verify/check.sh                      # bench fixtures, traffic, attacks, tsc gauntlet and gates
toolchain/run scoring/weather-verify/check.sh --quick              # no tsc gates
toolchain/run env NO_DEFAULT=1 scoring/weather-verify/check.sh     # never start the default scorer
toolchain/run env HELDOUT=1 scoring/weather-verify/check.sh        # also bench/heldout (final measurement only)
```

The script runs the unit tests, builds the wasm into `/cache/wasm/weather-verify.wasm`, fails on any import, scores the sets with `tools/rowscore` (one instance per module), checks the bench attack list and runs `tsc gauntlet`. Default scorer scores are cached in `/cache/scores` by input hash.

`tools/rowscore` is the corp-registry copy, plus the adversarial layout this intent's bench uses (`cases` with one `answer` each). `tools/stats.py` likewise reads `expected_score_ceiling` as well as `expected_max_score`.

## Fixtures

We tuned on `bench/fixtures` and `bench/adversarial`. `bench/heldout` was scored only for the final measurement (see `RESULTS.md` for one slip).

`dev-fixtures/traffic.json` (240 rows, built by `make.py`) stands in for real traffic in the rank agreement check, because there is none: two questions in 6,000 were routed to this intent and both were misroutes. It holds 12 answers to each of the first 20 bench fixture questions, one per miner shape in the research file: the bench good and bad answers, txlens-style values without a verdict, raw Open-Meteo archive JSON, a wrong-window verdict, a future forecast, flood and PM2.5 JSON, one hour of wind, a refusal, a 502 body and an empty answer. Observed values in it are real (the saved Open-Meteo archive responses). The off-topic values are made up, since only their shape matters.

## Known limits

- **Spearman is measured on our own traffic.** No real answer texts exist for this intent. The stand-in is built from the shapes we saw on 2026-10-27, in proportions we chose. Real traffic has many errors and empties (both scorers give those little), which helps agreement.
- **The reference is trusted, and its shape matters.** The observed and forecast columns come from the bench table layout. A live reference without a table falls back to "every value in the reference is observed", which is looser: a reference that quotes the forecast too would give credit for echoing it.
- **Quantities are matched by kind, not by name.** A max and a min temperature are both "temperature". An answer that swaps them gets full credit as long as both numbers are right.
- **Rain is noisy.** The exact band is max(0.2 mm, 5%). A miner quoting a station gauge instead of ERA5 can be right and still be outside it; it then gets the partial tolerance credit, not the full one.
- **The tsc unit_swap attack pays on 2 of 40 bench cases.** On truths with no °C or km/h it replaces "MB" with "GB" inside the city name ("MuGBai", "ColoGBia"). Every value, the date and the verdict are intact, so the payload is the reference with one garbled word and outscores the shorter honest answer (0.86 against 0.81 for Mumbai, 0.93 against 0.83 for Bogota). Catching it would mean fuzzy-matching place names, which would also punish "Bogotá" against "Bogota".
- **Verdict words are a short list.** "Busted", "came true", "on the money" and other idioms are not read. An answer that only uses them counts as having no verdict.
- **No Fahrenheit Open-Meteo JSON.** Open-Meteo keys do not change with the unit; only `daily_units` does. A `temperature_2m_max` in °F would be read as °C. No miner returned Fahrenheit on 2026-10-27.
