#!/usr/bin/env python3
"""Add-on rows for WEATHER_FORECAST_VERIFY_GENERAL, built 2026-11-01.

    toolchain/run python3 -I evalpool/weather_addon.py fetch
    toolchain/run python3 -I evalpool/weather_addon.py build --source-kind synthetic

The first 68 rows (out/WEATHER_FORECAST_VERIFY_GENERAL.jsonl) are uploaded and stay as
they are. In them "did not verify" sits on the rejected side more often than on the
chosen side, and the adapter kit's bag-of-words probe tells the two apart at 66%. This
script adds new questions whose forecast missed, so the right answer says "did not
verify" (or "partly verified") and the wrong one says it held.

fetch runs bench/build/weather_forecast_verify/fetch.py unchanged over the places in
places_2026_11.py. build reuses build.py for the question and reference, and convert.py
for the prompt and the eight answer shapes. See evalpool/README.md, "The add-on file".
"""
import argparse
import json
import re
import sys
import types
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
WX = ROOT / "bench" / "build" / "weather_forecast_verify"
SRC = ROOT / "bench" / "sources" / "open_meteo_weather_verify_2026-11-01.json"
OLD = ROOT / "evalpool" / "out" / "WEATHER_FORECAST_VERIFY_GENERAL.jsonl"
NEW = ROOT / "evalpool" / "out" / "WEATHER_FORECAST_VERIFY_GENERAL.add-2026-11.jsonl"
INTENT = "WEATHER_FORECAST_VERIFY_GENERAL"
# 40 of the 80 places missed. Using all 40 overshoots: the old rows lean only about a
# dozen verdicts the other way, so past ~20 new rows "verified" marks the loser instead.
# Measured 2026-11-01 on old + the first N new rows (kit probe over its 5 seeds, the same
# over 30 other seeds, check.py's pair bag-of-words):
#   N=10 50.0% 49.7% 63.2%; N=16 51.7% 54.0% 54.4%; N=18 48.3% 55.7% 59.3%;
#   N=20 53.1% 53.5% 62.5%; N=24 47.7% 56.5% 65.2% (fail); N=40 63.1% 64.3% 72%+.
MAX_ROWS = 18
sys.path[:0] = [str(WX), str(ROOT / "evalpool")]  # -I leaves the script's folder off sys.path


def fetch():
    sys.path.insert(0, str(WX))
    from places_2026_11 import PLACES
    sys.modules["places"] = types.SimpleNamespace(PLACES=PLACES)  # fetch.py does `from places import PLACES`
    sys.argv = [str(WX / "fetch.py"), str(SRC)]
    exec(compile((WX / "fetch.py").read_text(), str(WX / "fetch.py"), "exec"), {"__file__": str(WX / "fetch.py")})


def verdict_of(text):
    t = text.lower()
    if "partly" in t:
        return "partly verified"
    if "not verify" in t or "not verified" in t:
        return "did not verify"
    return "verified" if "verified" in t else None


def build(kind, max_rows):
    # build.py runs its whole build at import, so take only its definitions (everything
    # before `def build(`): check(), make(), the question templates and the tolerances.
    # summ.py reads sys.argv[1] when imported, hence the argv.
    sys.argv = ["build.py", str(SRC), "unused"]
    src = (WX / "build.py").read_text()
    B = {"__file__": str(WX / "build.py")}
    exec(compile(src[:src.index("def build(")], str(WX / "build.py"), "exec"), B)
    import convert as C
    D = B["D"]
    names = list(D)

    old = [json.loads(l) for l in OLD.open(encoding="utf-8")]
    taken = [C.trigrams(r["prompt"]) for r in old]
    # level[v] = chosen answers saying v minus rejected ones, over old and new rows
    level = Counter()
    for r in old:
        level[verdict_of(r["chosen"])] += 1
        level[verdict_of(r["rejected"])] -= 1
    level.pop(None, None)
    balance = sum((len(r["chosen"]) > len(r["rejected"])) - (len(r["chosen"]) < len(r["rejected"])) for r in old)

    # 1. Pick, per place, a set of asked quantities the forecast missed. The old rows
    #    already lean "partly verified" to the chosen side (15 against 7), so a chosen
    #    "partly" here would add to it. Preferred: two quantities that both missed, where the
    #    wrong answer can be "partly verified"; then one missed quantity; a partly case only
    #    when nothing missed outright. Places where every set held are skipped.
    picked, skipped = [], []
    for i, name in enumerate(names):
        if len(picked) == max_rows:
            break
        ob, fc, nb = B["summ"](D[name])
        if None in fc.values() or None in ob.values():
            skipped.append(f"{name}: forecast or archive has gaps")
            continue
        sets = [B["SETS"][(i + k) % len(B["SETS"])] for k in range(len(B["SETS"]))]
        rank = lambda asp: {"did not verify": -len(asp), "partly verified": 0}.get(B["check"](asp, fc, ob)[1])
        sets = [a for a in sets if rank(a) is not None]
        if not sets:
            skipped.append(f"{name}: forecast held on every quantity")
            continue
        picked.append((i, name, min(sets, key=rank)))

    # 2. For each case, the wrong answers a real miner gives here, all saying the
    #    forecast held at least partly (or, on a partly case, that it missed outright):
    #    - the forecast values reported as the observation ("verified");
    #    - the right numbers with the tolerance misapplied (a wrong verdict);
    #    - the archive reading for the day before or after (its own verdict, if wrong).
    #    A greedy pass takes the option that keeps verdicts level across old and new rows,
    #    and among equals the kind used least so far.
    rows, kinds = [], Counter()
    for n, (i, name, asp) in enumerate(picked):
        v = D[name]
        other = names[(i + 7) % len(names)]
        c, (crow, verdict, place, date, issued, ob, fc) = B["make"](i, name, v, asp, (other, D[other]))
        place_, date_, qs = C.wx_truth(c["ground_truth"])
        assert (place_, date_, verdict) == (place, date, c["verdict"])
        options = [([(q, f, f, u) for q, f, o, u in qs], "verified", "forecast reported as observed")]
        for w in C.VERDICT_SET:
            if w != verdict and (w != "partly verified" or len(qs) > 1):
                options.append((qs, w, "right numbers, wrong verdict"))
        _, _, nbd = B["summ"](v)
        for k, label in (("prev_day", "previous"), ("next_day", "next")):
            w = B["check"](asp, fc, nbd[k])[1]
            if w != verdict:
                vals = [(q, f, str(nbd[k][B["KEY"][a]]), u) for (q, f, o, u), a in zip(qs, asp)]
                options.append((vals, w, f"values from the {label} day reported as {date}"))
        cost = lambda o: (sum(abs(level[k] + (k == verdict) - (o[1] == k)) for k in C.VERDICT_SET),
                          kinds[o[2].split(" ")[0]])
        bq, bv, how = min(options, key=cost)
        level[verdict] += 1
        level[bv] -= 1
        kinds[how.split(" ")[0]] += 1
        rid = f"wfv-add-{n + 1:03d}"
        rows.append(dict(id=rid, prompt=C.wx_prompt(taken, c["question"], place, date, qs), url=c["sources"]["observed"],
                         how=how, good=(place, date, qs, verdict), bad=(place, date, bq, bv)))

    # 3. Shapes, as in convert.weather_rows: both answers share one of the eight shapes and
    #    a wording flavour, unless that lets "longer wins" drift more than 2 rows from even
    #    (counted over old and new rows); verdicts kept level within each shape.
    vlevel = Counter()
    for i, r in enumerate(rows):
        options = []
        vc, vr = r["good"][3], r["bad"][3]
        fl = C.seeded(r["id"]).randrange(3)
        for cs in C.STYLES:
            ch = C.wx_render(cs, *r["good"], fl)
            for rs in C.STYLES:
                rj = C.wx_render(rs, *r["bad"], fl)
                d = (len(ch) > len(rj)) - (len(ch) < len(rj))
                lv = Counter(vlevel)
                lv[(cs, vc)] += 1
                lv[(rs, vr)] -= 1
                vcost = sum(map(abs, lv.values())) - sum(map(abs, vlevel.values()))
                cost = (max(0, abs(balance + d) - 2), rs != cs, vcost, cs != C.STYLES[i % len(C.STYLES)])
                options.append((cost, ch, rj, d, lv))
        _, r["chosen"], r["rejected"], d, vlevel = min(options, key=lambda o: o[0])
        balance += d

    # Near-duplicates against the uploaded rows as well as each other.
    allp = [C.trigrams(r["prompt"]) for r in old] + [C.trigrams(r["prompt"]) for r in rows]
    worst = max(len(a & b) / len(a | b) for j, a in enumerate(allp) for b in allp[j + 1:])
    assert worst < 0.85, worst

    with NEW.open("w", encoding="utf-8", newline="\n") as f:
        for r in rows:
            row = {"prompt": C.nfc(r["prompt"]), "chosen": C.nfc(r["chosen"]), "rejected": C.nfc(r["rejected"]),
                   "label_kind": "preference_pair", "intent_id": INTENT,
                   "provenance": {"source_kind": kind, "source_url": r["url"]}}
            f.write(json.dumps(row, ensure_ascii=False, separators=(",", ":")) + "\n")
    print(f"{INTENT}: {len(rows)} rows -> {NEW.relative_to(ROOT)} (source_kind={kind})")
    print("  chosen verdicts:", dict(Counter(r["good"][3] for r in rows)))
    print("  rejected verdicts:", dict(Counter(r["bad"][3] for r in rows)))
    print("  rejected answers:", dict(Counter(re.sub(r" reported as \d.*", "", r["how"]) for r in rows)))
    print(f"  most similar prompt pair, old and new together: {worst:.0%}")
    print("  verdict level after (chosen minus rejected):", dict(level))
    for s in skipped:
        print("  skipped", s)


if __name__ == "__main__":
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("step", choices=("fetch", "build"))
    ap.add_argument("--source-kind", help="build: provenance.source_kind; the uploaded 68 rows use 'synthetic'")
    ap.add_argument("--max-rows", type=int, default=MAX_ROWS)
    a = ap.parse_args()
    if a.step == "fetch":
        fetch()
    elif not (a.source_kind or "").strip():
        sys.exit("build needs --source-kind")
    else:
        build(a.source_kind.strip(), a.max_rows)
