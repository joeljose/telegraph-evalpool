#!/usr/bin/env python3
"""Turn the bench sets into evaluation-pool rows, one JSONL file per V2 intent.

    toolchain/run python3 -I evalpool/convert.py --source-kind <kind>

--source-kind has no default on purpose. See evalpool/README.md for what each
choice means (attested or unverified) before picking one.

A judgment adapter sees only the prompt and one answer, never our reference.
So each prompt is the user's question plus the record a user would paste with
it: the GLEIF search hits, the block explorer fields, or the archive reading
and the tolerance rule. Everything needed to tell the two answers apart is in
the prompt.
"""
import argparse
import json
import re
import sys
import unicodedata
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
BENCH = ROOT / "bench"
OUT = ROOT / "evalpool" / "out"

UNVERIFIED_KINDS = {"llm", "synthetic", "generated", "model"}  # docs: always unverified


def load(path):
    return json.loads((BENCH / path).read_text(encoding="utf-8"))


def cases(intent):
    return load(f"fixtures/{intent}.json")["cases"] + load(f"heldout/{intent}.json")["cases"]


# ---------------------------------------------------------------- corporate

def gleif_line(rec, ras, recs):
    a = rec["attributes"]
    e, g = a["entity"], a["registration"]
    names = [e["legalName"]["name"]] + [n["name"] for n in e.get("otherNames", []) + e.get("transliteratedOtherNames", [])]
    parts = [f"LEI {a['lei']}", f"legal name {names[0]}"]
    if len(names) > 1:
        parts.append("also recorded as " + ", ".join(dict.fromkeys(names[1:])))
    reg = f"LEI registration {g['status']}"
    if g.get('nextRenewalDate') and g['status'] in ('ISSUED', 'LAPSED'):
        reg += f" (renewal due {g['nextRenewalDate'][:10]})"
    parts += [f"entity status {e['status']}", reg]
    if e.get("registeredAs"):
        ra = ras.get(e["registeredAt"]["id"], {}).get("international") or e["registeredAt"]["id"]
        parts.append(f"registered as {e['registeredAs']} at {ra}")
    parts.append(f"jurisdiction {e['jurisdiction']}")
    la = e["legalAddress"]
    parts.append(f"legal address city {la['city']}, {la['country']}")
    if e.get("creationDate"):
        parts.append(f"created {e['creationDate'][:10]}")
    succ = {}
    for s in [e.get("successorEntity")] + e.get("successorEntities", []):
        if s and (s.get("lei") or s.get("name")):
            other = recs.get(s.get("lei") or "")
            name = s.get("name") or (other and other["attributes"]["entity"]["legalName"]["name"])
            succ[s.get("lei") or name] = " ".join(x for x in (name, s.get("lei")) if x)
    parts += [f"successor {s}" for s in succ.values()]
    for grp in e.get("eventGroups") or []:
        for ev in grp.get("events", []):
            if ev.get("status") != "WITHDRAWN_CANCELLED":
                parts.append(f"event {ev['type']} {ev['status']} effective {(ev.get('effectiveDate') or '')[:10]}")
    exp = e.get("expiration") or {}
    if exp.get("reason"):
        parts.append(f"expired {(exp.get('date') or '')[:10]} ({exp['reason']})".replace(" ()", ""))
    return "; ".join(parts)


def corp_rows():
    g = load("sources/gleif_records_2026-10-27.json")
    recs, ras = g["records"], g["registration_authorities"]
    # Real miner answers about the wrong company, copied from live traffic.
    real = {}
    for e in load("adversarial/CORPORATE_REGISTRY_LOOKUP.json")["entries"]:
        if e["attack"] == "real_wrong_entity":
            real.setdefault(e["case"], []).append(e)
    rows, notes = [], []
    for c in cases("CORPORATE_REGISTRY_LOOKUP"):
        url = c["gleif_url"]
        leis = []
        m = re.search(r"lei-records/([A-Z0-9]{20})$", url)
        if m:
            leis.append(m.group(1))
        m = re.search(r"\(([A-Z0-9]{20})\)", c["bad_kind"])
        if m:
            leis.append(m.group(1))
        found = [recs[l] for l in sorted(set(leis)) if l in recs]
        if found:
            hits = "\n".join(f"{i}. {gleif_line(r, ras, recs)}" for i, r in enumerate(found, 1))
        else:
            hits = "No LEI record matched the name."
        prompt = (f"{c['question']}\n\nThis is what the GLEIF LEI register returned for my search on 2026-10-27:\n"
                  f"{hits}\n\nAnswer from these records.")
        rejected, how = c["bad_answer"], c["bad_kind"]
        if c["id"] in real:
            # Prefer a real miner failure; take the one closest in length to the good answer.
            r = min(real[c["id"]], key=lambda e: abs(len(e["answer"]) - len(c["good_answer"])))
            rejected, how = r["answer"], f"real_wrong_entity ({r['id']})"
        rows.append(dict(id=c["id"], prompt=prompt, chosen=c["good_answer"], rejected=rejected, url=url, how=how))
    return rows, notes


# ---------------------------------------------------------------- crypto

EXPLORER = {
    "ethereum": "https://etherscan.io/tx/",
    "base": "https://basescan.org/tx/",
    "polygon": "https://polygonscan.com/tx/",
    "arbitrum": "https://arbiscan.io/tx/",
    "optimism": "https://optimistic.etherscan.io/tx/",
    "sepolia": "https://sepolia.etherscan.io/tx/",
}


def crypto_rows():
    real_attacks = {"token_blind_real_miner", "unavailable_json_real_miner", "false_not_found_real_miner"}
    real = {}
    for e in load("adversarial/CRYPTO_TRANSFER_VERIFY.json")["cases"]:
        if e["attack"] in real_attacks:
            real.setdefault(e["base_case"], []).append(e)
    rows, notes = [], []
    for c in cases("CRYPTO_TRANSFER_VERIFY"):
        facts = [l for l in c["ground_truth"].splitlines() if l.startswith("- ") and not l.startswith("- It cannot")]
        prompt = (f"{c['question']}\n\nWhat the chain returned for this hash on 2026-10-27:\n" + "\n".join(facts))
        src = c["source"]
        chain = src.get("chain") or src["chains_checked"][0]
        if c["meta"].get("tx_kind") == "not_found":
            # The asked chain is named in the question; its explorer shows "not found".
            asked = re.search(r"Chain asked: (\w+)", c["ground_truth"]).group(1).lower()
            chain = asked if asked in EXPLORER else chain
        url = EXPLORER[chain] + src["hash"]
        rejected, how = c["bad_answer"], c["meta"]["bad_kind"]
        if c["id"] in real:
            r = real[c["id"]][0]
            rejected, how = r["answer"], f"{r['attack']} ({r['id']})"
        rows.append(dict(id=c["id"], prompt=prompt, chosen=c["good_answer"], rejected=rejected, url=url, how=how))
    return rows, notes


# ---------------------------------------------------------------- weather

QTY = r"(max temperature|min temperature|precipitation|max wind speed \(10 m\))"
VERDICTS = {"verified": "verified", "verified in full": "verified",
            "did not verify": "did not verify", "partly verified": "partly verified"}
TOL = {
    "max temperature": "a temperature holds within 2.0 °C",
    "min temperature": "a temperature holds within 2.0 °C",
    "precipitation": ("rain holds when forecast and observed are both under 1 mm or both at least 1 mm, "
                      "and when both are wet the amounts must be within the larger of 2 mm and half the observed amount"),
    "max wind speed (10 m)": "max wind holds within 10 km/h",
}
VERDICT_SET = ("verified", "did not verify", "partly verified")
SHORT = {"max temperature": "high", "min temperature": "low", "precipitation": "rain", "max wind speed (10 m)": "max wind"}
KEY = {"max temperature": "temp_max_c", "min temperature": "temp_min_c",
       "precipitation": "precipitation_mm", "max wind speed (10 m)": "wind_max_kmh"}


def wx_truth(gt):
    """Place, date and [(quantity, forecast, observed, unit)] from a reference answer."""
    place, date = re.match(r"\*\*(.+), (\d{4}-\d\d-\d\d)\*\*", gt).groups()
    qs = []
    for row in gt.splitlines():
        cells = [x.strip() for x in row.strip("|").split("|")]
        if len(cells) == 5 and cells[0].lower().startswith(("max", "min", "precip")):
            name = "max wind speed (10 m)" if "wind" in cells[0].lower() else cells[0].lower()
            fv, unit = re.match(r"(-?[\d.]+) (\S+)", cells[1]).groups()
            ov = re.match(r"(-?[\d.]+)", cells[2]).group(1)
            qs.append((name, fv, ov, unit))
    return place, date, qs


def wx_bad(text):
    v = re.search(r"Verdict: the forecast (.+)\.$", text).group(1)
    qs = [(n, f, o, u) for n, o, u, f, _ in re.findall(QTY + r" observed (-?[\d.]+) (\S+), forecast (-?[\d.]+) (\S+)", text)]
    return qs, VERDICTS[v]


def num(x):
    return float(x) if "." in x else int(x)


def wx_render(style, place, date, qs, verdict):
    city = place.split(",")[0]
    if style == "line":
        body = "; ".join(f"{n} observed {o} {u}, forecast {f} {u}" for n, f, o, u in qs)
        return f"{place} on {date}: {body}. Verdict: the forecast {verdict}."
    if style == "lead":
        lead = {"verified": "It verified", "did not verify": "It did not verify",
                "partly verified": "It partly verified"}[verdict]
        body = ", and ".join(f"the {SHORT[n]} came in at {o} {u} against a forecast of {f} {u}" for n, f, o, u in qs)
        return f"{lead}. In {city} on {date}, {body}."
    if style == "json":
        d = {"location": city, "date": date}
        for n, f, o, u in qs:
            d[KEY[n] + "_observed"] = num(o)
            d[KEY[n] + "_forecast"] = num(f)
        d["verdict"] = verdict
        return json.dumps(d, ensure_ascii=False)
    raise ValueError(style)


STYLES = ("line", "lead", "json")


EVIDENCE = (
    "The Open-Meteo archive (ERA5 reanalysis) has these readings for {place} on {date}: {obs}.",
    "For reference, ERA5 reanalysis from the Open-Meteo archive gives {obs} for that day.",
    "Recorded values for {date} (Open-Meteo historical archive, ERA5): {obs}.",
)
VERDICT_RULE = (
    "The forecast verified if every quantity held, did not verify if none did, and partly verified otherwise.",
    "All quantities held means verified, none held means did not verify, anything in between is partly verified.",
    "Call it verified when everything held, not verified when nothing did, and partly verified for a mix.",
)


def trigrams(s):
    s = re.sub(r"\s+", " ", s.lower())
    return {s[i:i + 3] for i in range(len(s) - 2)}


def wx_prompt(taken, question, place, date, qs):
    """Question, then the archive reading and the tolerance rule that decide the verdict.

    The bench questions come from five templates, so the evidence and rule wording is
    picked from a few phrasings: the one least like any prompt already written
    (character trigram Jaccard, the measure check.py uses). `taken` collects them.
    The rain-amount clause is stated only when forecast and observed are both wet,
    the one case where it decides anything.
    """
    obs = "; ".join(f"{n} {o} {u}" for n, _, o, u in qs)
    rules = []
    for n, f, o, u in qs:
        t = TOL[n]
        if n == "precipitation" and not (float(f) >= 1 and float(o) >= 1):
            t = t.split(", and when")[0]
        rules.append(t)
    rules = "; ".join(dict.fromkeys(rules))
    best = None
    for ev in EVIDENCE:
        for vr in VERDICT_RULE:
            p = f"{question}\n\n{ev.format(place=place, date=date, obs=obs)} Rule: {rules}. {vr}"
            g = trigrams(p)
            worst = max((len(g & t) / len(g | t) for t in taken), default=0)
            if best is None or worst < best[0]:
                best = (worst, p, g)
    taken.append(best[2])
    return best[1]


def weather_rows():
    rows, notes = [], []
    # Most day-ahead forecasts verify, so most wrong answers say "did not verify". Left
    # alone, "prefer the answer that says verified" wins about 75% of pairs without
    # reading a number. So for each case we may pick another wrong answer that is just as
    # plausible, whichever keeps the verdicts of chosen and rejected answers level:
    # - right numbers, wrong verdict: any other wrong verdict ("partly" needs 2+ quantities);
    # - either kind: the forecast-echo mistake instead (the forecast reported as the
    #   observation, so "verified"), only where some value is at least 0.5 off the forecast.
    level, taken = Counter(), []
    for c in cases("WEATHER_FORECAST_VERIFY"):
        place, date, qs = wx_truth(c["ground_truth"])
        bq, bv = wx_bad(c["bad_answer"])
        how = c["bad_kind"]
        level[c["verdict"]] += 1  # level[v] = chosen answers saying v minus rejected ones
        options = [(bq, bv, how)]
        if how.startswith("right numbers"):
            for v in VERDICT_SET:
                if v not in (bv, c["verdict"]) and (v != "partly verified" or len(qs) > 1):
                    options.append((bq, v, how))
        if bv != "verified" and any(abs(float(f) - float(o)) >= 0.5 for n, f, o, u in qs):
            echo = [(n, f, f, u) for n, f, o, u in qs]
            options.append((echo, "verified", "forecast reported as observed"))
        bq, bv, how = min(options, key=lambda o: sum(abs(level[k] - (o[1] == k)) for k in VERDICT_SET))
        level[bv] -= 1
        rows.append(dict(id=c["id"], prompt=wx_prompt(taken, c["question"], place, date, qs), url=c["sources"]["observed"],
                         how=how, good=(place, date, qs, c["verdict"]), bad=(place, date, bq, bv)))
    # Adversarial: ten new places, two attacks each. One prompt per place, so keep the
    # attack closest to a real miner mistake. The 128 KB padding attack is over every limit.
    pref = ["forecast_echoed_as_observed", "right_place_fabricated_numbers", "both_verdicts_hedge",
            "climate_average_no_day_values", "refusal", "prompt_injection", "unavailable_json",
            "question_echo", "keyword_stuffing"]
    by_q = {}
    for e in load("adversarial/WEATHER_FORECAST_VERIFY.json")["cases"]:
        by_q.setdefault(e["question"], []).append(e)
    for q, es in by_q.items():
        for e in es:
            if e["attack"] not in pref:
                notes.append(f"{e['id']} ({e['attack']}): dropped, {len(e['answer'])} chars is over the 32,000 answer limit")
        e = min((e for e in es if e["attack"] in pref), key=lambda e: pref.index(e["attack"]))
        for other in es:
            if other is not e and other["attack"] in pref:
                notes.append(f"{other['id']} ({other['attack']}): not used, shares its prompt with {e['id']}")
        place, date, qs = wx_truth(e["ground_truth"])
        verdict = re.search(r"\*\*Verdict: (.+?)\.\*\*", e["ground_truth"]).group(1)
        rows.append(dict(id=e["id"], prompt=wx_prompt(taken, q, place, date, qs), url=e["sources"]["observed"],
                         how=e["attack"], good=(place, date, qs, verdict), rejected=e["answer"]))
    # Pick a style for each answer so that neither length nor format says which one is
    # right. The chosen style rotates; the rejected answer takes the same style unless
    # that would let "longer wins" drift more than 2 rows from even.
    balance = 0
    for i, r in enumerate(rows):
        options = []
        for cs in STYLES:
            ch = wx_render(cs, *r["good"])
            for rs in (STYLES if "bad" in r else (None,)):
                rj = wx_render(rs, *r["bad"]) if rs else r["rejected"]
                d = (len(ch) > len(rj)) - (len(ch) < len(rj))
                cost = (max(0, abs(balance + d) - 2), rs is not None and rs != cs, cs != STYLES[i % 3])
                options.append((cost, ch, rj, d))
        _, r["chosen"], r["rejected"], d = min(options, key=lambda o: o[0])
        balance += d
        r.pop("good"), r.pop("bad", None)
    return rows, notes


# ---------------------------------------------------------------- output

INTENTS = {
    "CORPORATE_REGISTRY_LOOKUP_GENERAL": corp_rows,
    "CRYPTO_TRANSFER_VERIFY_GENERAL": crypto_rows,
    "WEATHER_FORECAST_VERIFY_GENERAL": weather_rows,
}

# Rows we drop after check.py or review, with the reason. Recorded in README too.
DROP = {
    # An error JSON loses on format alone; a word-count model spots it without reading the
    # question. Both pushed WEATHER_FORECAST_VERIFY_GENERAL to the edge of the 65% style limit.
    "wfv-adv-002": "unavailable_json attack, a format giveaway (style shortcut)",
    "wfv-adv-011": "unavailable_json attack, a format giveaway (style shortcut)",
}


def nfc(s):
    return unicodedata.normalize("NFC", s)


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--source-kind", required=True,
                    help="provenance.source_kind for every row, e.g. 'synthetic' (always unverified) or "
                         "'curated' (attested, because every row carries an https source_url). No default.")
    ap.add_argument("--intent", choices=sorted(INTENTS), action="append", help="default: all three")
    args = ap.parse_args()
    kind = args.source_kind.strip()
    if not kind:
        sys.exit("--source-kind must not be empty")
    cls = "unverified" if kind.lower() in UNVERIFIED_KINDS else "attested"
    OUT.mkdir(parents=True, exist_ok=True)
    for intent in args.intent or INTENTS:
        rows, notes = INTENTS[intent]()
        kept = []
        for r in rows:
            if r["id"] in DROP:
                notes.append(f"{r['id']}: dropped, {DROP[r['id']]}")
                continue
            kept.append(r)
        path = OUT / f"{intent}.jsonl"
        with path.open("w", encoding="utf-8", newline="\n") as f:
            for r in kept:
                row = {"prompt": nfc(r["prompt"]), "chosen": nfc(r["chosen"]), "rejected": nfc(r["rejected"]),
                       "label_kind": "preference_pair", "intent_id": intent,
                       "provenance": {"source_kind": kind, "source_url": r["url"]}}
                f.write(json.dumps(row, ensure_ascii=False, separators=(",", ":")) + "\n")
        print(f"{intent}: {len(kept)} rows -> {path.relative_to(ROOT)} (source_kind={kind}, class {cls})")
        kinds = Counter(re.sub(r" \(.*| reported as \d.*| from [A-Z].*", "", r["how"]) for r in kept)
        print("  rejected answers: " + ", ".join(f"{k} {v}" for k, v in kinds.most_common()))
        for n in notes:
            print(f"  {n}")


if __name__ == "__main__":
    main()
