import json, os, sys, time, urllib.request, datetime
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from places import PLACES
UA = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36"
def get(url):
    for t in range(3):
        try:
            with urllib.request.urlopen(urllib.request.Request(url, headers={"User-Agent": UA}), timeout=60) as r:
                return json.load(r)
        except Exception as e:
            print("retry", url, e); time.sleep(5)
    raise SystemExit("failed " + url)
out = {}
for p in PLACES:
    d = datetime.date.fromisoformat(p["date"])
    a, b = (d - datetime.timedelta(days=1)).isoformat(), (d + datetime.timedelta(days=1)).isoformat()
    arch = f"https://archive-api.open-meteo.com/v1/archive?latitude={p['lat']}&longitude={p['lon']}&start_date={a}&end_date={b}&daily=temperature_2m_max,temperature_2m_min,precipitation_sum,wind_speed_10m_max&timezone=auto"
    prev = f"https://previous-runs-api.open-meteo.com/v1/forecast?latitude={p['lat']}&longitude={p['lon']}&start_date={p['date']}&end_date={p['date']}&hourly=temperature_2m_previous_day1,precipitation_previous_day1,wind_speed_10m_previous_day1&timezone=auto"
    out[p["name"]] = {"place": p, "archive_url": arch, "archive": get(arch), "prev_url": prev, "prev": get(prev)}
    time.sleep(1.0)
    print(p["name"], flush=True)
json.dump(out, open(sys.argv[1], "w"), indent=1)
