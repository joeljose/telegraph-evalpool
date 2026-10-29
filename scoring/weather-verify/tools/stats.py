"""Gate numbers from rowscore output.

    python3 stats.py fixtures OURS.txt DEFAULT.txt   # self, spread, margin, wins
    python3 stats.py traffic OURS.txt DEFAULT.txt    # Spearman, ties averaged
    python3 stats.py adv ADV.txt ADV.json [FIX_OURS.txt FIX.json]   # attack ceilings
    python3 stats.py champ DEFAULT.txt                # "--champion-margin M --champion-wins W" for tsc

Fixture score files hold self, good, bad per case, as rowscore prints them.
"""
import statistics
import sys


def read(p):
    return [float(x) for x in open(p) if x.strip()]


def ranks(v):
    order = sorted(range(len(v)), key=lambda i: v[i])
    r = [0.0] * len(v)
    i = 0
    while i < len(v):
        j = i
        while j + 1 < len(v) and v[order[j + 1]] == v[order[i]]:
            j += 1
        for k in range(i, j + 1):
            r[order[k]] = (i + j) / 2 + 1
        i = j + 1
    return r


def spearman(a, b):
    ra, rb = ranks(a), ranks(b)
    ma, mb = statistics.mean(ra), statistics.mean(rb)
    num = sum((x - ma) * (y - mb) for x, y in zip(ra, rb))
    den = (sum((x - ma) ** 2 for x in ra) * sum((y - mb) ** 2 for y in rb)) ** 0.5
    return num / den if den else 0.0


def fixture(s):
    t = [s[i:i + 3] for i in range(0, len(s), 3)]
    return {"self_min": min(x[0] for x in t), "spread": statistics.pstdev(s),
            "margin": statistics.mean(x[1] - x[2] for x in t),
            "wins": sum(x[1] > x[2] for x in t), "cases": len(t)}


def adversarial(scores, adv_path, fix_scores=None, fix_path=None):
    # Two layouts: corp-registry style (entries, expected_max_score, case) and
    # the weather one (cases with one answer each, expected_score_ceiling).
    import json
    d = json.load(open(adv_path))
    entries = d.get("entries") or d["cases"]
    good = {}
    if fix_path:
        cases = json.load(open(fix_path))["cases"]
        good = {c["id"]: fix_scores[3 * i + 1] for i, c in enumerate(cases)}
    fails = 0
    for e, s in zip(entries, scores):
        cap = e.get("expected_max_score", e.get("expected_score_ceiling"))
        over = s > cap + 1e-9
        above_good = e.get("case") in good and s >= good[e["case"]]
        fails += over or above_good
        flag = "FAIL" if over or above_good else "ok"
        print(f"{flag:4} {s:.4f} max {cap:.2f}  {e['id']} {e.get('attack', '')}")
    print(f"{len(entries) - fails}/{len(entries)} attacks held")


if sys.argv[1] == "champ":
    f = fixture(read(sys.argv[2]))
    print(f"--champion-margin {f['margin']:.6f} --champion-wins {f['wins']}")
    sys.exit()
if sys.argv[1] == "adv":
    if len(sys.argv) > 4:
        adversarial(read(sys.argv[2]), sys.argv[3], read(sys.argv[4]), sys.argv[5])
    else:
        adversarial(read(sys.argv[2]), sys.argv[3])
    sys.exit()
mode, ours, dflt = sys.argv[1], read(sys.argv[2]), read(sys.argv[3])
if mode == "fixtures":
    for name, s in (("ours", ours), ("default", dflt)):
        f = fixture(s)
        print(f"{name:8} self_min {f['self_min']:.4f}  spread {f['spread']:.4f}  "
              f"margin {f['margin']:.4f}  wins {f['wins']}/{f['cases']}")
else:
    print(f"spearman {spearman(ours, dflt):.4f} over {len(ours)} rows")
