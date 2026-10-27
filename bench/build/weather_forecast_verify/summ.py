import json, sys
D = json.load(open(sys.argv[1]))
def summ(v):
    a = v["archive"]["daily"]; h = v["prev"]["hourly"]
    i = 1
    obs = {k: a[k][i] for k in ["temperature_2m_max","temperature_2m_min","precipitation_sum","wind_speed_10m_max"]}
    t = [x for x in h["temperature_2m_previous_day1"] if x is not None]
    pr = [x for x in h["precipitation_previous_day1"] if x is not None]
    w = [x for x in h["wind_speed_10m_previous_day1"] if x is not None]
    fc = {"temperature_2m_max": max(t) if len(t)==24 else None, "temperature_2m_min": min(t) if len(t)==24 else None,
          "precipitation_sum": round(sum(pr),1) if len(pr)==24 else None, "wind_speed_10m_max": max(w) if len(w)==24 else None}
    nb = {"prev_day": {k: a[k][0] for k in obs}, "next_day": {k: a[k][2] for k in obs}}
    return obs, fc, nb
if __name__ == "__main__":
    for k, v in D.items():
        o, f, _ = summ(v); print(k, v["place"]["date"], "obs", o, "fc", f)
