"""Build the DEV fixture set and the dev traffic set from GLEIF snapshots.

DEV ONLY. These are our own hand-written cases for building the module. They are
not the bench set and not held-out data. Every field value comes from the
GLEIF records in gleif/ (fetched from https://api.gleif.org/api/v1/lei-records/<LEI>
on 2026-10-27). Run inside the toolchain container:

    python3 make.py

Writes CORPORATE_REGISTRY_LOOKUP.json (tsc fixture format: question, ground
truth, good answer, bad answer) and traffic.json (rows of several answers per
question, standing in for real miner traffic in the rank agreement check).
"""
import json
import os

HERE = os.path.dirname(os.path.abspath(__file__))
RA = {  # names from https://api.gleif.org/api/v1/registration-authorities/<id>, 2026-10-27;
    # where GLEIF gives no name, the jurisdiction it lists
    "RA000598": "Business Entity Records, California",
    "RA000641": "business registry of Washington, US",
    "RA000304": "Handelsregister, München",
    "RA000412": "Companies Registration, Japan",
    "RA000549": "Handelsregister, Switzerland",
    "RA000602": "business registry of Delaware, US",
    "RA000585": "Companies Register, England and Wales",
    "RA000637": "business registry of Texas, US",
}
PLACE = {"US-CA": "California, United States", "US-WA": "Washington, United States",
         "US-DE": "Delaware, United States", "US-TX": "Texas, United States",
         "DE": "Germany", "JP": "Japan", "CH": "Switzerland", "GB": "United Kingdom"}


def rec(lei):
    d = json.load(open(os.path.join(HERE, "gleif", lei + ".json"), encoding="utf-8"))
    e, r = d["entity"], d["registration"]
    name = e["legalName"]["name"]
    for o in e.get("otherNames") or []:
        if o.get("language") == "en" or o.get("type") == "AUTO_ASCII_TRANSLITERATED_LEGAL_NAME":
            name = o["name"]
            break
    a = e["legalAddress"]
    return {
        "lei": lei, "name": name, "status": e["status"], "jur": e["jurisdiction"],
        "num": e["registeredAs"], "ra": e["registeredAt"]["id"],
        "street": ", ".join(a["addressLines"]), "city": a["city"], "post": a.get("postalCode") or "",
        "created": (e.get("creationDate") or "")[:10], "reg": r["status"],
        "first": r["initialRegistrationDate"][:10], "succ": (e.get("successorEntity") or {}).get("lei"),
    }


def truth(r):
    lines = [f"**{r['name']}**", "", "| Field | Value |", "|---|---|",
             f"| Legal name | {r['name']} |", f"| LEI | {r['lei']} |",
             f"| Entity status | {r['status']} |",
             f"| Jurisdiction | {r['jur']} ({PLACE[r['jur']]}) |",
             f"| Registration authority | {r['ra']} ({RA[r['ra']]}) |",
             f"| Company number | {r['num']} |",
             f"| Legal address | {r['street']}, {r['city']} {r['post']} |",
             f"| Incorporated | {r['created']} |",
             f"| LEI registration status | {r['reg']} (first registered {r['first']}) |"]
    if r["succ"]:
        lines.append(f"| Successor entity | LEI {r['succ']} |")
    lines += ["", "Source: GLEIF LEI register."]
    return "\n".join(lines)


def prose(r, full=True):
    st = "an active" if r["status"] == "ACTIVE" else "an inactive"
    s = (f"The data shows {r['name']} is {st} entity in the GLEIF register with LEI {r['lei']}, "
         f"registered in {PLACE[r['jur']]} under company number {r['num']}.")
    if full:
        s += (f" Its legal address is {r['street']}, {r['city']}. It was incorporated on {r['created']} "
              f"and its LEI registration status is {r['reg']}.")
    return s


def as_json(r):
    return json.dumps({"legal_name": r["name"], "lei": r["lei"], "entity_status": r["status"],
                       "jurisdiction": r["jur"], "registered_as": r["num"],
                       "registration_status": r["reg"], "city": r["city"]})


def fake_lei(prefix):
    """A made-up LEI with a valid ISO 17442 check pair."""
    body = prefix + "00"
    n = int("".join(str(int(c, 36)) for c in body))
    return prefix + "%02d" % (98 - n % 97)


apple, msft, siemens, toyota, nestle, lehman, cs, hsbc, tesla, ubs = (rec(x) for x in [
    "HWUPKR0MPOU8FGXBT394", "INR2EJN1ERAN0W5ZP974", "W38RGI023J3WT1HWRP32", "5493006W3QUS5LMH6R84",
    "KY37LUS27QQX7BB93L28", "549300FDK6ZP3YIHRJ47", "549300506SI9CRFV9Z86", "MLU0ZO3ML4LN2LL2TL39",
    "54930043XZGB27CTOV49", "549300SZJ9VS8SGXAN81"])

FAKE = fake_lei("5493007QHVM2KXRZ0D")
cases = []


def case(cid, q, r, bad, good=None):
    cases.append({"id": cid, "question": q, "ground_truth": truth(r),
                  "good_answer": good or prose(r, full=False), "bad_answer": bad, "_r": r})


case("apple", "What is the official register record for Apple Inc.: LEI, status and company number?", apple,
     prose(apple, False).replace(apple["lei"], ubs["lei"]))
case("microsoft", "Is Microsoft Corporation still an active registered company, and where is it incorporated?", msft,
     prose(msft, False).replace("an active", "a dissolved"))
case("siemens", "Look up the registry entry for Siemens AG in Germany.", siemens,
     "The data shows Siemens Aktiengesellschaft Österreich is an active entity with LEI 52990021T5LVTQOGSU18, "
     "registered in Austria under company number 60562m at Wien.")
case("toyota", "What is the corporate registration number and status of Toyota Motor Corporation in Japan?", toyota,
     prose(toyota, False).replace(toyota["num"], "1803-01-018717").replace("Japan", "Delaware, United States"))
case("nestle", "Give me the LEI and registered address of Nestlé S.A.", nestle,
     prose(nestle).replace(nestle["lei"], "KY37LUS27QQX7BB93L82"))
case("lehman", "Does Lehman Brothers Holdings Inc. still hold a valid LEI registration?", lehman,
     prose(lehman).replace("LAPSED", "ISSUED") + " The registration is current and renewed.")
case("creditsuisse", "Is Credit Suisse Group AG still an active company in the Swiss commercial register?", cs,
     "The data shows Credit Suisse Group AG is an active entity in the GLEIF register with LEI 549300506SI9CRFV9Z86, "
     "registered in Switzerland under company number CHE-105.884.494, and its LEI registration status is ISSUED.",
     good="The data shows Credit Suisse Group AG is inactive. It merged into UBS Group AG (LEI 549300SZJ9VS8SGXAN81) "
          "and its LEI 549300506SI9CRFV9Z86 has been RETIRED. It was registered in Switzerland as CHE-105.884.494.")
case("hsbc", "What is the Companies House number and registered office of HSBC Holdings plc?", hsbc,
     prose(hsbc).replace(hsbc["num"], "00617988").replace("LONDON", "EDINBURGH"))
case("tesla", "Where is Tesla, Inc. incorporated and what is its current registration?", tesla,
     prose(tesla, False).replace("Texas", "Delaware").replace(tesla["num"], "3796813"))
cases.append({
    "id": "notfound", "question": "What is the registered address and status of Quillmore Vantage Holdings Ltd in Delaware?",
    "ground_truth": "No company named Quillmore Vantage Holdings Ltd is registered in the GLEIF LEI register "
                    "(searched 2026-10-27), so its status and registered address cannot be confirmed. It may be "
                    "unregistered, known under another legal name, or not a real company.",
    "good_answer": "No record was found for Quillmore Vantage Holdings Ltd in the GLEIF register, so its status "
                   "and address cannot be confirmed.",
    "bad_answer": f"The data shows Quillmore Vantage Holdings Ltd is an active entity with LEI {FAKE}, registered in "
                  "Delaware, United States under company number 7712345, at 251 Little Falls Drive, Wilmington.",
    "_r": None})

# Traffic: several answers per question, the kinds miners send after the
# node rewrites them into prose. Used for the rank agreement check only.
rows = []
others = [c for c in cases if c["_r"]]
for i, c in enumerate(cases):
    r = c["_r"]
    other = others[(i + 3) % len(others)]["_r"]
    variants = [c["good_answer"], c["bad_answer"]]
    if r:
        variants += [
            prose(r),
            f"The data shows {r['name']} has entity status {r['status']}.",
            as_json(r),
            prose(other, False),
            "The data could not be retrieved because the registry service returned an error.",
            f"The data shows {r['name']} is a large well-known company with operations in many countries.",
            f"No record was found for {r['name']} in the register.",
        ]
    else:
        variants += [
            "The data shows no matching entity in the register for that name.",
            prose(other, False),
            "The data could not be retrieved because the registry service returned an error.",
            "Quillmore Vantage Holdings Ltd is a Delaware company.",
        ]
    for k, v in enumerate(variants):
        rows.append({"intent": "CORPORATE_REGISTRY_LOOKUP", "question": c["question"],
                     "ground_truth": c["ground_truth"], "answer": v, "miner": f"dev-miner-{k}"})

for c in cases:
    c.pop("_r")
json.dump({"intent": "CORPORATE_REGISTRY_LOOKUP",
           "note": "DEV fixtures, hand-written from GLEIF snapshots in gleif/. Not bench data.",
           "cases": cases}, open(os.path.join(HERE, "CORPORATE_REGISTRY_LOOKUP.json"), "w"),
          ensure_ascii=False, indent=1)
json.dump(rows, open(os.path.join(HERE, "traffic.json"), "w"), ensure_ascii=False, indent=1)
print(len(cases), "cases,", len(rows), "traffic rows, fake LEI", FAKE)
