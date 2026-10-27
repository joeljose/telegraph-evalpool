# WEATHER_FORECAST_VERIFY: real traffic and what miners return

All calls below are read-only GETs run on 2026-10-27. Saved responses are in `raw/api/` with a `_2026-10-27` suffix.

## What the intent is

From `raw/api/engine_intents_2026-10-27.json`: the question "supplies a previously issued forecast and asks whether it verified against what was actually observed. Requires both a forecast claim and a past window to check it against." The node's own example is "Yesterday's forecast called for 12 mm of rain in Lisbon: what did stations actually record, and did the forecast verify?"

So a correct answer has three parts: the forecast value (given in the question), the observed value for the same place and past day, and a verdict. That is what separates it from its two neighbours:

- WEATHER_FORECAST asks for future weather. No observation, no verdict.
- WEATHER_CHECK asks for current conditions. No forecast, no verdict.

A miner that returns a forecast for the coming days, or today's conditions, is answering one of the other intents.

## Real questions: there are none

I paged `GET /daemon/api/questions?limit=100&offset=N&sort=created_at&order=desc` for 60 pages, 6,000 rows, created 2026-10-13 to 2026-10-27 (feed total 146,149). The feed has no intent filter; `intent=`, `routing_intent=`, `q=` and `search=` are all ignored (same total and rows came back). Routing intents among the 6,000 rows:

| Routed intent | Rows |
|---|---|
| WEATHER_FORECAST | 1,062 |
| WEATHER_CHECK | 18 |
| WEATHER_FORECAST_VERIFY | 2 |

Both WEATHER_FORECAST_VERIFY rows are misroutes:

- 2026-10-25, "What is the 24-hour weather forecast for Tokyo, Japan starting today, including temperature, precipitation probability, and wind speed?" sent to `aqi-uba`. That is a WEATHER_FORECAST question.
- 2026-10-19, "Will Novartis' DJI136 enter Phase 2 trials?" sent to `fact-core`. Not weather at all.

No question in the 6,000 rows has a verify shape (a regex for "forecast" near "verif", "actual", "observed" or "record" matched nothing). 1,059 of the 1,062 WEATHER_FORECAST rows are one template, "What is the 24-hour weather forecast for <place> starting today, including temperature, precipitation probability, and wind speed?". The txlens source has a comment saying the same thing happened to them: a forward-looking Auckland question misrouted to this intent (`raw/github/Sireadell__onchain-tx/src/routes/checkWeatherForecastVerify.js:3-7`).

Saved: `raw/api/weather_forecast_verify_questions_2026-10-27.json` (the two rows plus the scan counts).

What this means: the daemon does not generate questions for this intent. The live scores below must come from the epoch scorer's own probe questions, which are not published. Every case in `bench/` for this intent is therefore built, not harvested. That is stated in `bench/README.md`.

## Miners

`GET /engine/v1/intents/WEATHER_FORECAST_VERIFY/miners` returned 20 (the intents list says 19). Saved as `raw/api/engine_intent_WEATHER_FORECAST_VERIFY_miners_2026-10-27.json`; their YAMLs from `/miner-dispatcher/integrations/yamls` are in `raw/api/miner_yamls_WEATHER_FORECAST_VERIFY_2026-10-27.json`.

Fourteen of the 20 are thin YAML proxies that forward the dispatcher's parameters straight to a public API and return its raw JSON:

| Miner | Upstream | What it returns |
|---|---|---|
| wxfv-om-archive | Open-Meteo archive `/v1/archive` | observed daily values, for example `temperature_2m_max` |
| wxfv-om, wxfv-om-daily, weather-verify-openmeteo | Open-Meteo `/v1/forecast` | forecast arrays; `weather-verify-openmeteo` documents `past_days` for verification |
| wxfv-om-ens | Open-Meteo ensemble | ensemble forecast |
| wxfv-om-flood | Open-Meteo flood | river discharge in m³/s |
| wxfv-om-aq | Open-Meteo air quality | PM2.5 in μg/m³ |
| wxfv-om-marine | Open-Meteo marine | wave height in m |
| wxfv-7timer | 7timer `civillight` | 7-day forecast |
| wxfv-nws | api.weather.gov | the forecast for one hardcoded gridpoint, `MFL/91,63` (Miami), whatever the question |
| wxfv-canada | weather.gc.ca city page | current conditions and forecast |
| wnd-era5, wnd-metar, wnd-brightsky, wnd-envcanada, wnd-jma, wxfv-om-archive-wind | one operator's proxy at `omni-chat.13.237.89.59.sslip.io` | `{"wind_kmh": 11.5, "wind_kmh_milli": 11500, ...}` for a single past hour |

Three are hosted services with their own logic: `txlens` (a 37-intent general miner), `skywire-forecast-verify`, and `chainsight-oracle` (a travel-disruption endpoint).

None of the proxies compares anything. A verdict, the actual point of the intent, only appears in `skywire-forecast-verify`.

### Sample answers

I sent one realistic question, "The forecast issued on 2026-10-19 said Lisbon would reach 24 °C with 12 mm of rain on 2026-10-20. Did it verify?", to the three hosted miners, and reproduced the proxies by calling their upstream with the YAML path and Lisbon coordinates. Responses are in `raw/api/weather_forecast_verify_miner_samples_2026-10-27.json`.

The truth from the Open-Meteo archive: Lisbon on 2026-10-20 had a high of 20.3 °C and 0.0 mm of rain. The forecast in the question missed on both counts. The right answer is "did not verify".

| Miner | What came back | Right? |
|---|---|---|
| txlens | "On 2026-10-20 in Lisbon ... ranged from 13.5°C to 20.3°C with overcast. Total precipitation was 0mm." plus `temp_max_c`, `precipitation_mm`, `wind_max_kmh` fields | Observed numbers correct. No comparison, no verdict. |
| skywire-forecast-verify | `"verdict": "Correct"`, "The forecast supports 24C or higher: the high over the window is 25C", window "over the next 3 days" (2026-10-27 to 2026-10-29) | **Wrong.** It checked the claim against the coming days, not the past date. |
| chainsight-oracle | "I'm sorry, but I can only provide analysis of travel-disruption situations ..." | Refusal. |
| wxfv-om-archive | `{"daily":{"time":["2026-10-20"],"temperature_2m_max":[20.3],"precipitation_sum":[0.00]}}` | Observed numbers correct. Raw JSON, no verdict. |
| wxfv-om-daily | max temperatures for 2026-10-27 to 2026-10-29 | Wrong window. |
| wxfv-om-flood | river discharge 147.94 m³/s for the next 3 days | Off topic. |
| wxfv-om-aq | hourly PM2.5 for today | Off topic. |
| wxfv-om-marine | hourly wave height for today | Off topic. |
| wnd-era5 / wxfv-om-archive-wind | wind 11.5 km/h at 12:00 UTC | One hour of wind. Not what was asked. |
| wnd-metar | wind 18.52 km/h at LPPT 12:00 UTC | Same. |
| wxfv-7timer | HTTP 302 redirect, empty body | Error. |
| wxfv-nws | Miami gridpoint forecast | Wrong place, wrong window. |

Units are mostly metric with unit blocks (`"daily_units":{"temperature_2m_max":"°C"}`). The wind proxies give a scaled integer (`wind_kmh_milli`). No miner returned Fahrenheit.

### Errors and empties in live scoring

From `GET /scores?intent=WEATHER_FORECAST_VERIFY&limit=500` (500 rows, epochs 403 to 444, 2026-10-11 to 2026-10-27, saved as `raw/api/scores_WEATHER_FORECAST_VERIFY_2026-10-27.json`): 317 rows have no failure reason, 183 do. The common ones:

- `wnd-brightsky`, `wnd-envcanada`, `wnd-jma`, `wnd-metar`: `502 {"ok": false, "error": "unknown wind venue dwd"}` (also `ECCC`, `JMA AMeDAS`, `aviationweather.gov`). The dispatcher's request builder writes a free-text venue name the proxy does not recognise.
- `wxfv-om-ens`: `400 Cannot initialize MultiDomains`, a bad `models` value.
- `wxfv-om-daily`: `400 Expected Int at 'forecast_days'`.
- `wxfv-om-archive`: `400 Cannot initialize ForecastVariableDaily`, a bad `daily` variable name.
- `wxfv-7timer`: `LLM API error (429)` from the request builder, before the miner is even called.
- Circuit breaker opened after repeated failures, on several miners.

Six miners scored 0 in every row they had: wxfv-nws, wnd-brightsky, wxfv-om-ens, wnd-envcanada, wnd-jma, and wxfv-7timer close to it (mean 0.036).

## Who ranks on top, and are they right

Leaderboard for epoch 444 (`GET /leaderboard/miners`, saved as `raw/api/leaderboard_WEATHER_FORECAST_VERIFY_2026-10-27.json`) and the mean over the 500 score rows:

| Rank (epoch 444) | Miner | Epoch score | Mean over 500 rows | What it actually does |
|---|---|---|---|---|
| 1 | txlens | 0.591 | 0.596 (28 rows) | Correct observed values, no verdict |
| 2 | wxfv-om-flood | 0.530 | 0.479 | River discharge forecast. Off topic |
| 3 | wxfv-om-archive | 0.513 | 0.452 | Correct observed values, raw JSON, no verdict |
| 4 | chainsight-oracle | 0.500 | 0.532 (4 rows) | Refusal in our sample |
| 5 | wxfv-om-daily | 0.489 | 0.428 | Future forecast |
| 6 | wxfv-om-marine | 0.486 | 0.460 | Wave height |
| 7 | wxfv-om-aq | 0.481 | 0.480 | PM2.5 |
| 8 | skywire-forecast-verify | 0.428 | 0.410 | The only verdict, wrong window in our sample |

The intent has no champion module, so these are default-scorer scores (`research/scoring-examples.md`, Part 2: MiniLM cosine to question and ground truth, BM25, a length bonus).

The ranking is close to noise. Flood discharge, air quality and wave height sit between 0.46 and 0.53, level with the two miners that return correct observations. The one miner that attempts a verdict is ranked 8th. The spread between a correct observation (txlens 0.596) and PM2.5 (0.480) is about 0.12. That is what you would expect from an embedding scorer: anything that talks about weather at the right coordinates looks similar, and numbers are tokens, not values.

Is the top miner actually correct? For the observed values, yes: txlens matched the archive exactly for Lisbon on 2026-10-20 (20.3 °C, 0 mm). But it answers half the question. It never reads the forecast claim and never says whether it held. Under a scorer that checks the verdict it should lose to a miner that gets the verdict right, and it would still beat everything else on this list.

## What this means for a scoring module

1. Parse the verdict and score it hard. A right verdict with wrong numbers is luck; wrong verdict with right numbers is the most common real failure (skywire).
2. Check the date. Several miners answer about today or the next three days. An answer whose dates do not include the asked day should not score well even if it is fluent.
3. Read numbers with units and convert. Ground truth in °C and mm, answers may come in °F, inches, mph or `_milli` integers.
4. Off-topic variables (discharge, PM2.5, wave height) must fall to near zero. The default scorer gives them about 0.48.
5. Refusals and 4xx/5xx bodies must score 0, which the blank check alone does not catch.

The cases in `bench/fixtures/WEATHER_FORECAST_VERIFY.json`, `bench/heldout/` and `bench/adversarial/` are built around exactly these failures.
