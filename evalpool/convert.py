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
import hashlib
import json
import random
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
    corp_vary(rows)
    return rows, notes


# The bench writes corporate answers in four fixed shapes, so 60 rows read as four
# templates over and over. A text detector flags that, and a reward model could learn
# the shapes. We parse each templated answer back into its facts and render both
# answers of a pair in the same one of nine shapes, with the same field order. Facts
# are copied as strings, never recomputed. Answers we cannot parse (real miner answers,
# other registers) stay verbatim.
CORP_STATUS = {("ACTIVE", "ISSUED"): "active, LEI issued", ("ACTIVE", "LAPSED"): "active entity with a lapsed LEI",
               ("INACTIVE", "RETIRED"): "inactive, LEI retired"}


def corp_parse(t):
    """Facts of a templated corporate answer, or None."""
    m = (re.match(r"Per GLEIF as of 2026-10-27: LEI ([A-Z0-9]{20}) belongs to (.+), jurisdiction (\S+), legal seat (.+)\. "
                  r"Local registration number (.+)\. Status: (.+)\.$", t))
    if m:
        lei, name, jur, city, num, st = m.groups()
        return dict(name=name, lei=lei, jur=jur, city=city, num=num, status=st, created=None, es=None, rs=None)
    m = re.match(r"The data shows that (.+) \(LEI ([A-Z0-9]{20})\) is registered in (\S+) with its legal address in (.+), "
                 r"under number (.+?)\. Its record status is (.+?)(?:, and the entity dates from (\d{4}-\d\d-\d\d))?\.$", t)
    if m:
        name, lei, jur, city, num, st, created = m.groups()
        return dict(name=name, lei=lei, jur=jur, city=city, num=num, status=st, created=created, es=None, rs=None)
    if not t.startswith("{"):
        return None
    d = json.loads(t)
    if "answer" in d and "company_number" in d:
        m = re.search(r" is (.+), LEI [A-Z0-9]{20}, company number", d["answer"])
        if not m or set(d) - {"answer", "entity_status", "lei_registration_status", "jurisdiction", "legal_name", "lei",
                              "company_number", "registered_city", "incorporated", "checked_at", "source"}:
            return None
        return dict(name=d["legal_name"], lei=d["lei"], jur=d["jurisdiction"], city=d["registered_city"],
                    num=d["company_number"], status=m.group(1), created=d.get("incorporated"),
                    es=d["entity_status"], rs=d["lei_registration_status"])
    if d.get("found") is True and "registered_as" in d:
        if set(d) - {"found", "query", "lei", "legal_name", "jurisdiction", "registered_address", "registration_authority",
                     "registered_as", "entity_status", "registration_status", "entity_created", "as_of", "source"}:
            return None
        es, rs = d["entity_status"], d["registration_status"]
        return dict(name=d["legal_name"], lei=d["lei"], jur=d["jurisdiction"], city=d["registered_address"],
                    num=d["registered_as"], status=CORP_STATUS.get((es, rs), f"{es.lower()}, LEI {rs.lower()}"),
                    created=d.get("entity_created"), es=es, rs=rs)
    return None


def corp_render(f, v, key):
    """Facts in shape v (0..8). key (the case id) fixes JSON field order, the same on both sides."""
    st, cr = f["status"], f["created"]
    es = f["es"] or ("INACTIVE" if st.startswith("inactive") else "ACTIVE" if st.startswith("active") else None)
    rs = f["rs"] or ("ISSUED" if "LEI issued" in st else "LAPSED" if "lapsed" in st else None)
    if v in (0, 1):
        d = {"legal_name": f["name"], "lei": f["lei"], "jurisdiction": f["jur"],
             ("registered_city" if v == 0 else "registered_address"): f["city"],
             ("company_number" if v == 0 else "registered_as"): f["num"]}
        if es:
            d["entity_status"] = es
        if rs:
            d["lei_registration_status" if v == 0 else "registration_status"] = rs
        if CORP_STATUS.get((es, rs)) != st:
            d["status_detail"] = st
        if cr:
            d["incorporated" if v == 0 else "entity_created"] = cr
        d = {k: d[k] for k in sorted(d, key=lambda k: seeded(key + k).random())}
        extra = seeded(key).random() < 0.5
        if v == 0:
            d = {"answer": f"{f['name']} is {st}, LEI {f['lei']}, company number {f['num']}, jurisdiction {f['jur']}.", **d}
            if extra:
                d["checked_at"] = "2026-10-27T09:00:00Z"
        else:
            d = {"found": True, **d}
            if extra:
                d["as_of"] = "2026-10-27"
        return json.dumps(d, ensure_ascii=False)
    c = f" Created {cr}." if cr else ""
    if v == 2:
        return (f"Per GLEIF as of 2026-10-27: LEI {f['lei']} belongs to {f['name']}, jurisdiction {f['jur']}, legal seat "
                f"{f['city']}. Local registration number {f['num']}. Status: {st}.{c}")
    if v == 3:
        return (f"The data shows that {f['name']} (LEI {f['lei']}) is registered in {f['jur']} with its legal address in "
                f"{f['city']}, under number {f['num']}. Its record status is {st}"
                + (f", and the entity dates from {cr}." if cr else "."))
    if v == 4:
        return (f"{f['name']} holds LEI {f['lei']}. GLEIF puts it in {f['jur']}, legal address {f['city']}, local number "
                f"{f['num']}. Status: {st}.{c}")
    if v == 5:
        lines = [f"- Legal name: {f['name']}", f"- LEI: {f['lei']}", f"- Jurisdiction: {f['jur']}",
                 f"- Legal address: {f['city']}", f"- Registration number: {f['num']}", f"- Status: {st}"]
        return "\n".join(lines + ([f"- Created: {cr}"] if cr else []))
    if v == 6:
        return "; ".join([f"lei={f['lei']}", f"name={f['name']}", f"jurisdiction={f['jur']}", f"city={f['city']}",
                          f"number={f['num']}", f"status={st}"] + ([f"created={cr}"] if cr else []))
    if v == 7:
        return (f"Register hit for {f['lei']}: {f['name']}, number {f['num']}, legal address {f['city']} ({f['jur']}). "
                f"It is {st}" + (f"; created {cr}." if cr else "."))
    if v == 8:
        return (f"Checked GLEIF on 2026-10-27. {f['name']} ({f['jur']}) has LEI {f['lei']} and company number {f['num']}, "
                f"with its legal address in {f['city']}. Record: {st}." + (f" Entity created {cr}." if cr else ""))
    raise ValueError(v)


def seeded(key):
    return random.Random(int(hashlib.sha256(key.encode()).hexdigest()[:16], 16))


def corp_vary(rows):
    for i, r in enumerate(rows):
        v = i % 9
        for side in ("chosen", "rejected"):
            f = corp_parse(r[side])
            if f:
                out = corp_render(f, v, r["id"])
                for k in ("name", "lei", "jur", "city", "num") + (("status",) if v != 1 else ()):
                    assert f[k] in out, (r["id"], side, k)
                r[side] = out
        assert r["chosen"] != r["rejected"], r["id"]


# ---------------------------------------------------------------- crypto

EXPLORER = {
    "ethereum": "https://etherscan.io/tx/",
    "base": "https://basescan.org/tx/",
    "polygon": "https://polygonscan.com/tx/",
    "arbitrum": "https://arbiscan.io/tx/",
    "optimism": "https://optimistic.etherscan.io/tx/",
    "sepolia": "https://sepolia.etherscan.io/tx/",
}


PENDING_SUMMARY = (
    "Still waiting for a block: no receipt yet and 0 confirmations.",
    "Broadcast but unconfirmed; it is sitting in the mempool.",
    "Not mined so far, so there is no block number and no fee charged.",
)
PENDING_SENTENCE = (
    "It is still pending. On {chain}, {frm} is sending to {to}, but the transaction {h} has no receipt "
    "and 0 confirmations, so nothing has moved yet.",
    "The data shows that transaction {h} on {chain} is still pending. It was sent by {frm} to {to} and "
    "is waiting in the mempool with 0 confirmations and no block.",
    "Not yet. The transaction {h} on {chain} from {frm} to {to} has not been included in a block; it "
    "shows 0 confirmations and no receipt.",
)


def pending_claim(good, facts, h, i):
    """The bench's 'pending' wrong answer, rendered in the chosen answer's format.

    The bench has one JSON template for it, so six rejected answers shared the sentence
    "The transaction is in the mempool and has not been mined yet." and a judge could
    learn that sentence instead of reading the receipt. The claim stays the same: no
    block, no receipt, 0 confirmations. Only format and wording follow the chosen side.
    """
    f = {m.group(1): m.group(2) for m in (re.match(r"- ([^:]+): (.*)", l) for l in facts) if m}
    chain, chain_id = re.match(r"(.+?) \(chain id (\d+)\)", f["Chain"]).groups()
    key = chain.split()[0].lower()
    frm, to = f["From"], (f.get("To") or f.get("To (contract)"))
    if good.lstrip().startswith("{"):
        return json.dumps({"intent": "CRYPTO_TRANSFER_VERIFY", "hash": h, "chain": key, "chain_id": int(chain_id),
                           "status": "pending", "from": frm, "to": to, "block_number": None,
                           "confirmations": 0, "summary": PENDING_SUMMARY[i % 3]})
    if good.startswith("block="):
        return "\n".join(["block=none", "status=pending", "confirmations=0", f"to={to}", f"from={frm}",
                          f"chain={chain.split()[0]}", f"tx={h}"])
    return PENDING_SENTENCE[i % 3].format(chain=chain.split(" mainnet")[0], frm=frm, to=to, h=h)


# The bench writes crypto answers in a few fixed shapes too. Without touching a fact we
# vary what is free to vary, the same way on both sides of a pair: JSON field order (and
# whether the "intent" echo is there), the separator between key=value lines, and the
# opening words of the sentence shapes.
CRYPTO_OPENERS = (
    ("The data shows that transaction ", "The receipt shows that transaction ", "On chain, transaction ",
     "Looked up: transaction "),
    ("Yes, it went through. On ", "Yes, it landed. On ", "Yes, confirmed. On ", "Yes, it went through. On "),
    ("No. The transaction ", "No. Transaction ", "No, it failed. The transaction ", "No. The transaction "),
)


def crypto_vary(r):
    key = r["id"]
    drop_intent = seeded(key).random() < 0.5
    for side in ("chosen", "rejected"):
        t = r[side]
        if t.startswith("{"):
            d = json.loads(t)
            if drop_intent:
                d.pop("intent", None)
            t = json.dumps({k: d[k] for k in sorted(d, key=lambda k: seeded(key + k).random())}, ensure_ascii=False)
        else:
            # Picked from a hash of the answer text, not the row number: the bench alternates
            # which side gets which shape by row, so a row-based pick would mark the side.
            pick = seeded(t)
            t = re.sub(r"\n(?=\w+=)", ("\n", " | ", "; ")[pick.randrange(3)], t)
            for group in CRYPTO_OPENERS:
                if t.startswith(group[0]):
                    t = group[pick.randrange(len(group))] + t[len(group[0]):]
        r[side] = t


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
        if how == "pending":
            rejected = pending_claim(c["good_answer"], facts, src["hash"], sum(r["how"] == "pending" for r in rows))
        if c["id"] in real:
            r = real[c["id"]][0]
            rejected, how = r["answer"], f"{r['attack']} ({r['id']})"
        rows.append(dict(id=c["id"], prompt=prompt, chosen=c["good_answer"], rejected=rejected, url=url, how=how))
    for r in rows:
        crypto_vary(r)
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


MONTHS = ("January", "February", "March", "April", "May", "June", "July", "August", "September", "October",
          "November", "December")
LONG = ({}, {"max temperature": "daily high", "min temperature": "daily low", "precipitation": "rainfall",
             "max wind speed (10 m)": "peak wind at 10 m"},
        {"max temperature": "maximum temperature", "min temperature": "minimum temperature",
         "precipitation": "total precipitation", "max wind speed (10 m)": "max 10 m wind"})
SHORTS = (SHORT, {"max temperature": "top temperature", "min temperature": "overnight low", "precipitation": "rain total",
                  "max wind speed (10 m)": "strongest wind"},
          {"max temperature": "maximum", "min temperature": "minimum", "precipitation": "precipitation",
           "max wind speed (10 m)": "wind peak"})


def wx_flavour(flavour, date, qs):
    """Free wording choices for the text shapes, picked per pair so both answers share them:
    date as ISO or '10 March 2025', quantity names, and unit labels (°C or C, km/h or kph).
    Values never change, and a unit label stays metric even on the imperial-as-metric mistake."""
    if flavour == 1:
        y, m, d = date.split("-")
        date = f"{int(d)} {MONTHS[int(m) - 1]} {y}"
    named = [(LONG[flavour].get(n, n), f, o, {"°C": "C", "km/h": "kph"}.get(u, u) if flavour == 2 else u) for n, f, o, u in qs]
    return date, named, {LONG[flavour].get(n, n): SHORTS[flavour][n] for n in SHORT}


def wx_render(style, place, date, qs, verdict, flavour=0):
    city = place.split(",")[0]
    if style not in ("json", "nested", "csv"):
        date, qs, SHORT = wx_flavour(flavour, date, qs)
    else:
        SHORT = {n: n for n in KEY}
    if style == "line":
        fmt = ("{n} observed {o} {u}, forecast {f} {u}", "{n} {o} {u} measured, {f} {u} forecast",
               "{n} was {o} {u} (forecast {f} {u})")[flavour]
        body = "; ".join(fmt.format(n=n, f=f, o=o, u=u) for n, f, o, u in qs)
        end = ("Verdict: the forecast {v}.", "That means the forecast {v}.", "Call it: the forecast {v}.")[flavour]
        return f"{place} on {date}: {body}. " + end.format(v=verdict)
    if style == "lead":
        lead = {"verified": "It verified", "did not verify": "It did not verify",
                "partly verified": "It partly verified"}[verdict]
        fmt = ("the {s} came in at {o} {u} against a forecast of {f} {u}", "the {s} was {o} {u} where {f} {u} was forecast",
               "the archive has the {s} at {o} {u}, and the forecast had {f} {u}")[flavour]
        body = ", and ".join(fmt.format(s=SHORT[n], f=f, o=o, u=u) for n, f, o, u in qs)
        where = ("In {c} on {d}", "For {c}, {d}", "{c}, {d}")[flavour].format(c=city, d=date)
        return f"{lead}. {where}: {body}." if flavour else f"{lead}. {where}, {body}."
    if style == "json":
        d = {"location": city, "date": date}
        for n, f, o, u in qs:
            d[KEY[n] + "_observed"] = num(o)
            d[KEY[n] + "_forecast"] = num(f)
        d["verdict"] = verdict
        return json.dumps(d, ensure_ascii=False)
    if style == "nested":
        return json.dumps({"place": place, "date": date,
                           "forecast": {KEY[n]: num(f) for n, f, o, u in qs},
                           "observed": {KEY[n]: num(o) for n, f, o, u in qs}, "result": verdict}, ensure_ascii=False)
    if style == "list":
        fmt = ("- {n}: forecast {f} {u}, archive {o} {u}", "* {n} | {f} {u} forecast | {o} {u} actual",
               "- {n}, forecast {f} {u}, recorded {o} {u}")[flavour]
        body = "\n".join(fmt.format(n=n, f=f, o=o, u=u) for n, f, o, u in qs)
        return f"{city}, {date}\n{body}\n" + ("Result", "Net", "Overall")[flavour] + f": the forecast {verdict}."
    if style == "obs":
        fmt = ("{s} {o} {u} (the forecast said {f})", "{s} {o} {u} against {f} predicted", "{s} {o} {u} versus {f} expected")[flavour]
        body = ", ".join(fmt.format(s=SHORT[n], f=f, o=o, u=u) for n, f, o, u in qs)
        head = ("Archive values for {c} on {d}", "What {c} actually got on {d}", "ERA5 for {c}, {d}")[flavour]
        return head.format(c=city, d=date) + f": {body}. So the forecast {verdict}."
    if style == "pair":
        body = "; ".join(f"{SHORT[n]} {f} forecast, {o} observed ({u})" for n, f, o, u in qs)
        return f"{date}, {place}. {body[0].upper() + body[1:]}. Outcome: the forecast {verdict}."
    if style == "csv":
        body = "\n".join(f"{KEY[n]},{f},{o}" for n, f, o, u in qs)
        return f"quantity,forecast,observed\n{body}\nverdict: the forecast {verdict} ({city}, {date})"
    raise ValueError(style)


# Eight shapes, so the 68 rows do not read as three templates. Both answers of a pair
# share a shape unless that would let "longer wins" drift (see weather_rows).
STYLES = ("line", "lead", "json", "nested", "list", "obs", "pair", "csv")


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
    # Verdicts are also kept level within each shape: otherwise "this shape, saying did
    # not verify" can mark the loser even when the totals are even. vlevel[(shape, verdict)]
    # is chosen answers minus rejected ones.
    balance, vlevel = 0, Counter()
    for i, r in enumerate(rows):
        options = []
        # An attack answer is kept verbatim, so its chosen side keeps to the first three
        # shapes, whose words (observed, forecast, verdict) the attacks also use. A newer
        # shape there would put its words on the chosen side only.
        mine = STYLES if "bad" in r else STYLES[:3]
        vc, vr = r["good"][3], r["bad"][3] if "bad" in r else None
        for cs in mine:
            fl = seeded(r["id"]).randrange(3)
            ch = wx_render(cs, *r["good"], fl)
            for rs in (STYLES if "bad" in r else (None,)):
                rj = wx_render(rs, *r["bad"], fl) if rs else r["rejected"]
                d = (len(ch) > len(rj)) - (len(ch) < len(rj))
                lv = Counter(vlevel)
                lv[(cs, vc)] += 1
                if rs:
                    lv[(rs, vr)] -= 1
                vcost = sum(map(abs, lv.values())) - sum(map(abs, vlevel.values()))
                cost = (max(0, abs(balance + d) - 2), rs is not None and rs != cs, vcost, cs != mine[i % len(mine)])
                options.append((cost, ch, rj, d, lv))
        _, r["chosen"], r["rejected"], d, vlevel = min(options, key=lambda o: o[0])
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
