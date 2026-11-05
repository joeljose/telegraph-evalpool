# Truth sources

On 2026-11-03 Telegraph changed three of our intents to **deterministic** (one right answer, scored by a comparator module) and one to **hybrid** (a checkable part plus a judgment part). For those, evaluation material is a **truth source**: a miner-format description of a free, no-key, public API that answers the intent's question. Each epoch the node calls up to 3 sources per question and takes the median as the reference value. Docs: `raw/docs-2026-11-01/scoring/contribute-evaluation-data.md`, "Truth sources".

| Intent | Source | Scored field | Why this one |
|---|---|---|---|
| CORPORATE_REGISTRY_LOOKUP_GENERAL | GLEIF LEI records (`api.gleif.org`) | `active` from `entity.status` | The global legal-entity register, CC0, covers every jurisdiction with an LEI |
| CORPORATE_REGISTRY_LOOKUP_GENERAL | GLEIF LEI record by identifier (`api.gleif.org`) | `active` from `entity.status` | Same register, for questions that give the company as an LEI. The LEI must match `^[A-Z0-9]{18}[0-9]{2}$`, so the node never sends a name to it |
| LIQUIDITY_DEPTH_VERIFY_GENERAL | GeckoTerminal pool (`api.geckoterminal.com`) | `liquidity_usd` from `reserve_in_usd` | Pool reserve by network and address |
| LIQUIDITY_DEPTH_VERIFY_GENERAL | DEX Screener pair (`api.dexscreener.com`) | `liquidity_usd` from `liquidity.usd` | A second, separately run indexer, so the median is not one company's number |
| WEATHER_FORECAST_VERIFY_GENERAL | Open-Meteo archive (ERA5 reanalysis) | `temp_max_c` | Recorded daily high for a past date; lags about 5 days |
| WEATHER_FORECAST_VERIFY_GENERAL | Open-Meteo historical forecast | `temp_max_c` | Covers up to yesterday, where ERA5 has no data yet |
| WEATHER_FORECAST_VERIFY_GENERAL | Iowa Environmental Mesonet daily station summaries (`mesonet.agron.iastate.edu`) | `temp_max_c` from `max_tmpf`, Fahrenheit converted by the node | Measured at airport stations, so independent of the Open-Meteo model data |

Files are JSON (valid YAML too; the node accepts either). Each has an `intent_mapping`, so the node reads values by path and converts units in code, not with a model.

## Check and upload

```bash
toolchain/run python3 -I evalpool/truth/check.py [INTENT]   # rules + live call per sample, writes out/INTENT.truth.jsonl
evalpool/upload evalpool/truth/out/INTENT.truth.jsonl        # dry run; add --send to upload
```

The check applies the node's documented refusal rules (auth none, public https host, an endpoint listing the intent, closed endpoint keys, size limits) and calls each API with sample questions, reading every mapped path. Measured 2026-11-05: all 7 pass. The two liquidity sources agree within 0.3% on both sample pools; the two weather sources within 1.6 °C.

## Known limits

- **Weather needs coordinates.** Open-Meteo takes latitude and longitude, and the intent gives a place name. The node's extraction model has to fill them from the `how` text. If it cannot, the call is not made and the source simply does not count that epoch; it never produces a wrong value.
- **The station source reads airports.** The node's model has to pick the airport code and network for a place, and an airport can differ from the city centre. A wrong network returns an empty list, so the source is not used for that question. Compared with the Open-Meteo archive on 8 cities and 2 dates (2026-10-15, 2026-10-20), the daily high was within 2.0 °C. On LGA, ORD and LAX it matched NOAA ACIS station data exactly. It maps high and low only, because precipitation is empty outside the US and in inches. It is not uploaded yet.
- **GLEIF name match is fuzzy.** We filter by legal name and country and take the first record. A loose name ("Siemens AG" in DE) can return a sibling entity first. The scored field is only active or not, so a sibling usually gives the same answer, but not always. Questions that give an LEI go to the second GLEIF source, which reads that exact record.
- **GeckoTerminal's free tier is about 30 calls a minute.** Our checker hit a 429 on a rerun. The node calls a few sources per question, so this should not matter in use; `rate_limit_per_sec: 1` is set.
- **Crypto is not covered.** The node reports `CRYPTO_TRANSFER_VERIFY_GENERAL` has no response format yet ("the intent has no response format"), so there is no field for a truth source to fill. Revisit when it has one.
- Not tested against the node itself: the node checks a source only after upload.
