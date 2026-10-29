"""Build the stand-in traffic set for the rank agreement check.

There is no real traffic for this intent: in 6,000 daemon questions read on
2026-10-27 only two were routed here, both misroutes
(research/weather-verify-traffic.md). So this file builds what miners would
send back to the first 20 bench fixture questions, one answer per miner shape
seen in that research:

  good, bad      the bench good and bad answers, unchanged
  txlens         correct observed values in prose plus fields, no verdict
  om_archive     raw Open-Meteo archive JSON for the asked day, no verdict
  skywire        a verdict checked against the next three days, not the asked day
  om_daily       a forecast for 2026-10-27 to 2026-10-29
  om_flood       river discharge, off topic
  om_aq          PM2.5, off topic
  wind_hour      one hour of wind (wnd-era5 shape)
  refusal        the chainsight-oracle refusal
  error          a 502 body from the wind proxies
  empty          ""

Observed values come from bench/sources/open_meteo_weather_verify_2026-10-27.json
(the Open-Meteo archive, read 2026-10-27). Values in the wrong-window, flood,
PM2.5 and wind-hour answers are made up in a fixed way: those answers are wrong
by construction, and only their shape matters. Only the fixture set is read;
bench/heldout is not. Run from the repo root:

    python3 -I scoring/weather-verify/dev-fixtures/make.py
"""
import json
import os

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.join(HERE, "..", "..", "..")
fix = json.load(open(os.path.join(REPO, "bench/fixtures/WEATHER_FORECAST_VERIFY.json")))
src = json.load(open(os.path.join(REPO, "bench/sources/open_meteo_weather_verify_2026-10-27.json")))

FUTURE = ["2026-10-27", "2026-10-28", "2026-10-29"]


def day(s):
    d = s["archive"]["daily"]
    i = d["time"].index(s["place"]["date"])
    return {k: d[k][i] for k in ("temperature_2m_max", "temperature_2m_min", "precipitation_sum", "wind_speed_10m_max")}


rows = []
for n, c in enumerate(fix["cases"][:20]):
    s = next(v for v in src.values() if v["place"]["date"] in c["ground_truth"].split("\n")[0]
             and v["place"]["name"] in c["question"])
    city = s["place"]["name"]
    date = s["place"]["date"]
    o = day(s)
    tmax, tmin, rain, wind = (o["temperature_2m_max"], o["temperature_2m_min"], o["precipitation_sum"],
                              o["wind_speed_10m_max"])
    a = s["archive"]
    answers = {
        "good": c["good_answer"],
        "bad": c["bad_answer"],
        "txlens": json.dumps({
            "answer": f"On {date} in {city}, temperatures ranged from {tmin}°C to {tmax}°C. "
                      f"Total precipitation was {rain}mm and the strongest wind reached {wind} km/h.",
            "date": date, "temp_max_c": tmax, "temp_min_c": tmin, "precipitation_mm": rain,
            "wind_max_kmh": wind, "source": "open-meteo archive"}, ensure_ascii=False),
        "om_archive": json.dumps({
            "latitude": a["latitude"], "longitude": a["longitude"], "timezone": a["timezone"],
            "daily_units": a["daily_units"],
            "daily": {"time": [date], **{k: [v] for k, v in o.items()}}}, ensure_ascii=False),
        "skywire": json.dumps({
            "verdict": "Correct",
            "reasoning": f"The forecast supports the claim: the high over the window is {round(tmax + 3.5, 1)}C.",
            "window": f"over the next 3 days ({FUTURE[0]} to {FUTURE[-1]})", "location": city}),
        "om_daily": json.dumps({
            "daily_units": {"time": "iso8601", "temperature_2m_max": "°C"},
            "daily": {"time": FUTURE, "temperature_2m_max": [round(tmax + d, 1) for d in (4.2, 5.0, 3.1)]}},
            ensure_ascii=False),
        "om_flood": json.dumps({
            "daily_units": {"time": "iso8601", "river_discharge": "m³/s"},
            "daily": {"time": FUTURE, "river_discharge": [round(140 + 3.7 * n, 2), round(142 + 3.7 * n, 2),
                                                          round(139 + 3.7 * n, 2)]}}, ensure_ascii=False),
        "om_aq": json.dumps({
            "hourly_units": {"time": "iso8601", "pm2_5": "μg/m³"},
            "hourly": {"time": [f"{FUTURE[0]}T{h:02d}:00" for h in range(4)],
                       "pm2_5": [round(8 + n * 0.9 + h, 1) for h in range(4)]}}, ensure_ascii=False),
        "wind_hour": json.dumps({"ok": True, "venue": "era5", "time": f"{date}T12:00Z",
                                 "wind_kmh": round(wind * 0.6, 1), "wind_kmh_milli": int(round(wind * 600))}),
        "refusal": "I'm sorry, but I can only provide analysis of travel-disruption situations, "
                   "such as flight delays or road closures.",
        "error": '502 {"ok": false, "error": "unknown wind venue dwd"}',
        "empty": "",
    }
    for kind, ans in answers.items():
        rows.append({"intent": fix["intent"], "case": c["id"], "kind": kind,
                     "question": c["question"], "ground_truth": c["ground_truth"], "answer": ans})

with open(os.path.join(HERE, "traffic.json"), "w", encoding="utf-8") as f:
    json.dump(rows, f, ensure_ascii=False, indent=1)
    f.write("\n")
print(len(rows), "rows")
