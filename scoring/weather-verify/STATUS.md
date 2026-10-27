# Status (paused 2026-10-27)

Work stopped at a checkpoint on request. Nothing here is measured yet.

## Done

- Crate skeleton copied from `scoring/corp-registry/`: `Cargo.toml` (package `weather-verify`), `src/lib.rs` (same host ABI: `memory`, `alloc`, `dealloc`, `rank_answer`, no imports), `tools/rowscore/` (unchanged copy).
- `src/score.rs` is a **placeholder**: 0 for a blank answer, 1.0 for an exact copy of the truth, 0 for everything else. It exists only so the crate builds. Do not gate or register it.
- Build checked on 2026-10-27 in the toolchain container with `CARGO_TARGET_DIR=/cache/target-weather`: `weather_verify.wasm` is 5,638 bytes, 0 imports; `cargo test` runs (0 tests).
- Read: the template README, RESULTS, `check.sh`, `score.rs`, `stats.py`; `research/weather-verify-traffic.md`; the weather section of `bench/README.md`; `research/scoring-examples.md` Part 1; `tools/gate/README.md`; the tsc attack generators (`tools/gate/tsc/internal/attacks/`); `bench/fixtures/` and `bench/adversarial/` for this intent. `bench/heldout/` was not opened.

## Measured

Nothing. The default scorer has **not** been run on `bench/fixtures/WEATHER_FORECAST_VERIFY.json`. When this session started, four other default-scorer jobs (`bench/.tmp_corp/run_A..D.sh`) were running, so starting a fifth would have broken the one-at-a-time rule. They had finished by the time of the pause. The `bench/README.md` weather section is unchanged.

## Left

1. Write `src/score.rs`. Planned design, following the template's method:
   - Keep from corp-registry unchanged: `Doc` tokenizer, lexical base (0.55 cosine, 0.25 BM25, 0.20 length sigmoid), `same_text`, blank check, injection, non-answer, homoglyph/zero-width, echo, repeat, padding, `flips_a_claim` and the denial frames. Add `("verified","unverified")`, `("held","missed")`, `("within","outside")` to the antonyms and `did` to the auxiliaries, so the tsc negation attack ("Verdict: unverified", "did not not verify") is caught.
   - Number scanner on the raw lower-cased text: value plus unit after it (°C/°F, mm/in/cm, km/h/mph/m/s/knots), or the unit from a JSON key (`temp_max_f`, `precipitation_mm_observed`, `wind_kmh_milli`, Open-Meteo `temperature_2m_max` arrays). Dates and times skipped. Everything converted to °C, mm, km/h.
   - Truth: the target date (first date in the truth), the place (first capitalised truth word also in the question), per-quantity forecast and observed from the Markdown table (primary-unit cells, forecast column first), the verdict from the words after "Verdict".
   - Fact score: verdict 3, observed values 3 (exact within 0.35 °C / max(0.3 mm, 5%) / 0.6 km/h gives 1; within the bench tolerance gives up to 0.5), date 1, place 1, forecast 0.5; times a precision factor 0.6 + 0.4 x (share of the answer's values the truth or question explains). `score = 0.99 x (0.4 lex + 0.6 fact) x penalties`.
   - Penalties: wrong verdict 0.3 (0.55 when only partly versus full); both "verified" and "did not verify" 0.4; an opposite verdict word anywhere when the truth is verified or not verified 0.3; dates given but none is the asked day 0.3; unit mislabel (a °C number that is the truth's °F value, or the reverse, same for mm/in and km/h/mph) 0.3; every value the answer gives is the forecast from the question while the truth's observation differs 0.3; no values at all 0.45.
2. `README.md`, `RESULTS.md`, `check.sh` (adapt the template: adversarial file uses `cases` with `answer` and `expected_score_ceiling`, so `stats.py` and `rowscore` need that form), unit tests, `tools/stats.py`.
3. `dev-fixtures/make.py` and `traffic.json`: a Spearman stand-in built from the bench fixture questions with miner-shaped answers (txlens values without a verdict, raw Open-Meteo archive JSON, skywire wrong-window verdict, flood/PM2.5 JSON, refusal, 502 error body, empty, the bench good answer).
4. Measure the default scorer once (nothing else heavy running), save the JSON, add the numbers under a dated note in the weather section of `bench/README.md`.
5. Gates for our module on fixtures and held-out with the default's margin and wins, bench adversarial list, `tsc gauntlet`. Record in `RESULTS.md`.

## Resume

Check nothing else is running (`docker ps`), then the default-scorer measurement, which does not depend on our scorer:

```bash
toolchain/run bash -c '[ -x /cache/bin/tsc ] || (cd tools/gate/tsc && go build -o /cache/bin/tsc .); \
  /cache/bin/tsc compare /cache/target-weather/wasm32-unknown-unknown/release/weather_verify.wasm \
  /cache/wasm/baseline.wasm --intent WEATHER_FORECAST_VERIFY \
  --fixtures bench/fixtures/WEATHER_FORECAST_VERIFY.json --reuse-instance --timeout 300s --json \
  > /cache/scores/weather-compare-fixtures.json'
```

Side B of that JSON is the default scorer (per-case self, good, bad plus margin and wins). Side A is the placeholder and means nothing. Then go to step 1.
