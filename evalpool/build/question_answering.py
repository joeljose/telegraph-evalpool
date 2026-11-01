#!/usr/bin/env python3
"""Rows for QUESTION_ANSWERING_GENERAL, built 2026-11-01.

    toolchain/run python3 -I evalpool/build/question_answering.py fetch   # about one request a second
    toolchain/run python3 -I evalpool/build/question_answering.py build

fetch saves every raw response to bench/sources/qa_2026-11-01.json, keyed by URL.
build reads only that file and the CASES table below, and writes
evalpool/out/QUESTION_ANSWERING_GENERAL.jsonl. Same file in, same bytes out.

Each prompt is a question plus the passage or passages it must be answered from, so a
pair can be judged from the prompt alone. Passages are cut from the saved responses
here, never typed in. See evalpool/build/QUESTION_ANSWERING.md.
"""
import json
import re
import sys
import time
import unicodedata
import urllib.parse
import urllib.request
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SRC = ROOT / "bench" / "sources" / "qa_2026-11-01.json"
OUT = ROOT / "evalpool" / "out" / "QUESTION_ANSWERING_GENERAL.jsonl"
INTENT = "QUESTION_ANSWERING_GENERAL"
UA = "telegraph-evalpool-builder/1.0 (research script, one request per second)"

WIKI = [
    # law and regulation
    "Sarbanes–Oxley_Act", "Dodd–Frank_Wall_Street_Reform_and_Consumer_Protection_Act",
    "General_Data_Protection_Regulation", "Marbury_v._Madison", "Miranda_v._Arizona",
    "Glass–Steagall_legislation", "Securities_Exchange_Act_of_1934", "Foreign_Corrupt_Practices_Act",
    "Digital_Markets_Act", "Brown_v._Board_of_Education", "Uniform_Commercial_Code",
    "Gramm–Leach–Bliley_Act", "Securities_Act_of_1933", "Sherman_Antitrust_Act",
    # money and markets
    "Federal_Reserve", "European_Central_Bank", "Basel_III", "New_York_Stock_Exchange",
    "London_Stock_Exchange", "Nasdaq", "Euro", "Bretton_Woods_system", "International_Monetary_Fund",
    "Bank_for_International_Settlements", "S&P_500", "Dow_Jones_Industrial_Average",
    "Lehman_Brothers", "Bitcoin", "Ethereum", "Bank_of_England", "Bank_of_Japan",
    # consumer platforms
    "Netflix", "Spotify", "Amazon_(company)", "EBay", "Airbnb",
    # general reference
    "Mount_Everest", "K2", "Amazon_River", "Nile", "Great_Barrier_Reef", "Marie_Curie",
    "Ada_Lovelace", "Alan_Turing", "Apollo_11", "International_Space_Station", "Eiffel_Tower",
    "Panama_Canal", "Suez_Canal", "Penicillin", "Lagos", "Nigeria", "Indonesia", "Brazil",
    "ImageNet", "MNIST_database",
]
WB = [
    ("BRA;IND;IDN;NGA", "NY.GDP.MKTP.CD", "2019:2024"),
    ("BRA;IND;IDN;NGA", "SP.POP.TOTL", "2020:2024"),
    ("USA;GBR;JPN;DEU", "FP.CPI.TOTL.ZG", "2019:2024"),
    ("USA;GBR;JPN;DEU", "SL.UEM.TOTL.ZS", "2019:2024"),
    ("ZAF;KEN;EGY;MEX", "NY.GDP.MKTP.KD.ZG", "2019:2024"),
    ("ZAF;KEN;EGY;MEX", "BX.TRF.PWKR.CD.DT", "2020:2024"),
]
FR = [  # Federal Register document search, public domain
    "climate-related disclosures", "beneficial ownership information reporting",
    "open banking personal financial data rights", "noncompete clause rule",
]
OPENALEX = ["attention is all you need", "deep residual learning for image recognition"]


def wiki_url(t):
    return "https://en.wikipedia.org/api/rest_v1/page/summary/" + urllib.parse.quote(t, safe="")


def wb_url(c, ind, dates):
    return f"https://api.worldbank.org/v2/country/{c}/indicator/{ind}?format=json&date={dates}&per_page=100"


def fr_url(term):
    q = urllib.parse.urlencode([("conditions[term]", term), ("per_page", "5"), ("order", "relevance")]
                               + [("fields[]", f) for f in ("title", "abstract", "publication_date",
                                  "effective_on", "agencies", "document_number", "html_url", "type")])
    return "https://www.federalregister.gov/api/v1/documents.json?" + q


def oa_url(term):
    return "https://api.openalex.org/works?" + urllib.parse.urlencode({"search": term, "per_page": "3"})


def all_urls():
    return ([wiki_url(t) for t in WIKI] + [wb_url(*w) for w in WB]
            + [fr_url(t) for t in FR] + [oa_url(t) for t in OPENALEX])


def fetch():
    saved = json.loads(SRC.read_text()) if SRC.exists() else {}
    for url in all_urls():
        if url in saved:
            continue
        req = urllib.request.Request(url, headers={"User-Agent": UA, "Accept": "application/json"})
        try:
            with urllib.request.urlopen(req, timeout=30) as r:
                saved[url] = {"fetched": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
                              "status": r.status, "body": json.loads(r.read().decode("utf-8"))}
        except Exception as e:  # keep going; a missing source just has no rows
            print("failed", url, e, file=sys.stderr)
        time.sleep(2.0)
    SRC.parent.mkdir(parents=True, exist_ok=True)
    SRC.write_text(json.dumps(saved, ensure_ascii=False, indent=1, sort_keys=True) + "\n")
    print(len(saved), "responses in", SRC)


# ---------------------------------------------------------------------------
# passages, cut from the saved responses
# ---------------------------------------------------------------------------
# A sentence ends at ". " before a capital, after a lower-case letter, digit, bracket or
# quote ("Miranda v. Arizona" excepted), or after two capitals ("BOI.", "EEA."), which
# keeps "U.S." and "D.C." inside their sentence.
SENT = re.compile(r'(?:(?<=[a-z0-9)"%]\.)(?<! v\.)|(?<=[A-Z]{2}\.))\s+(?=[A-Z"])')
WB_FMT = {
    "NY.GDP.MKTP.CD": lambda v: f"US$ {v / 1e9:,.1f} billion",
    "BX.TRF.PWKR.CD.DT": lambda v: f"US$ {v / 1e9:,.2f} billion",
    "SP.POP.TOTL": lambda v: f"{v:,}",
    "FP.CPI.TOTL.ZG": lambda v: f"{v:.2f}%",
    "NY.GDP.MKTP.KD.ZG": lambda v: f"{v:.2f}%",
    "SL.UEM.TOTL.ZS": lambda v: f"{v:g}%",  # the API gives at most 3 decimals here
}


def pick(text, idx):
    if idx is None:
        return text
    parts = SENT.split(text)
    return " ".join(parts[int(i)] for i in idx.split(","))


def passage(spec, saved):
    """Return (label, url, text) for one source spec. See CASES for the spec forms."""
    kind, _, rest = spec.partition(":")
    if kind == "w":
        title, _, idx = rest.partition(":")
        b = saved[wiki_url(title)]["body"]
        url = b["content_urls"]["desktop"]["page"]
        head = f'Wikipedia, "{b["title"]}", revision of {b["timestamp"][:10]}, {url} (CC BY-SA 4.0)'
        return head, url, pick(b["extract"].strip(), idx or None)
    if kind == "wb":
        ind, cs, ys = rest.split(":")
        url = next(wb_url(*w) for w in WB if w[1] == ind)
        meta, data = saved[url]["body"]
        rows = {(r["countryiso3code"], r["date"]): r for r in data}
        name = data[0]["indicator"]["value"]
        lines = []
        for c in cs.split(","):
            vals = [f"{y} {WB_FMT[ind](rows[(c, y)]['value'])}" for y in ys.split(",")]
            lines.append(f"{rows[(c, ys.split(',')[0])]['country']['value']}: " + "; ".join(vals))
        head = (f'World Bank, World Development Indicators, "{name}" ({ind}), '
                f'data last updated {meta["lastupdated"]}, {url} (CC BY 4.0)')
        return head, url, "\n".join(lines)
    if kind == "fr":
        num, _, idx = rest.partition(":")
        r = next(r for u in (fr_url(t) for t in FR) for r in saved[u]["body"]["results"]
                 if r["document_number"] == num)
        ag = ", ".join(a["name"] for a in r["agencies"])
        head = (f'Federal Register document {num}, {r["type"]}, "{r["title"]}". Agency: {ag}. '
                f'Published {r["publication_date"]}. Effective: {r["effective_on"] or "not listed"}. '
                f'{r["html_url"]} (public domain)')
        return head, r["html_url"], "Abstract: " + pick(r["abstract"], idx or None)
    if kind == "oa":
        wid, _, idx = rest.partition(":")
        r = next(r for u in (oa_url(t) for t in OPENALEX) for r in saved[u]["body"]["results"]
                 if r["id"].endswith(wid))
        inv = r["abstract_inverted_index"]
        text = " ".join(w for _, w in sorted((p, w) for w, ps in inv.items() for p in ps))
        first = r["authorships"][0]["author"]["display_name"]
        head = (f'OpenAlex work {r["id"]}, "{r["display_name"]}" ({r["publication_year"]}), '
                f'{first} et al. (CC0)')
        return head, r["id"], "Abstract: " + pick(text, idx or None)
    raise ValueError(spec)


FRAMES = [
    "{q}\n\nAnswer only from the text below, and cite it.\n\n{s}",
    "Using only the source text below, answer: {q}\n\n{s}",
    "{s}\n\nQuestion: {q}\nCite the source for each fact you use.",
    "I found the text below. {q} If it does not settle the question, say what is missing.\n\n{s}",
    "Context:\n{s}\n\nBased only on the context, {q0}{qr}",
    "{q} Please stick to what the sources say and name them.\n\n{s}",
]


def prompt(i, q, srcs):
    if len(srcs) == 1:
        s = f"Source: {srcs[0][0]}\n{srcs[0][2]}"
    else:
        s = "\n\n".join(f"[{k}] {h}\n{t}" for k, (h, _, t) in enumerate(srcs, 1))
    f = FRAMES[i % len(FRAMES)]
    q0 = q[0].lower() if q.split()[0] in LOWER_OK else q[0]
    return f.format(q=q, s=s, q0=q0, qr=q[1:])


LOWER_OK = {"What", "When", "Which", "Who", "How", "Is", "Was", "Does", "Did", "Where", "Why", "In", "By",
            "From", "Under", "After", "Roughly", "About", "Since", "A"}


# ---------------------------------------------------------------------------
# cases
# ---------------------------------------------------------------------------
# t: single (one fact, cited), multi (two passages), numeric (a computation),
#    silent (the passages do not answer it), conflict (the passages disagree, or a
#    later document changes an earlier one).
# e: the one error in the rejected answer.
# src: "w:<WIKI title>[:<sentence indices>]", "wb:<indicator>:<ISO3,...>:<years>",
#      "fr:<document number>[:<sentences>]", "oa:<work id>[:<sentences>]".
# d: numbers the chosen answer derives (everything else it states must be in the prompt).
C = []


def case(id, t, e, src, q, c, r, d=()):
    C.append(dict(id=id, t=t, e=e, src=src, q=q, c=c, r=r, d=d))


# ---- single fact with citation -------------------------------------------------
case("sox-enacted", "single", "wrong_number", ["w:Sarbanes–Oxley_Act"],
     "When was the Sarbanes–Oxley Act enacted, and under which public law number?",
     "It was enacted on July 30, 2002, as Pub. L. 107–204, 116 Stat. 745 (Wikipedia, \"Sarbanes–Oxley Act\").",
     "It was enacted on July 30, 2002, as Pub. L. 107–240, 116 Stat. 745 (Wikipedia, \"Sarbanes–Oxley Act\").")
case("marbury-review", "single", "overreach", ["w:Marbury_v._Madison"],
     "What did Marbury v. Madison establish, and when was it decided?",
     "It established judicial review: American courts can strike down laws and statutes that they find violate the U.S. Constitution. Decided in 1803, reported at 5 U.S. 137 (source: Wikipedia, Marbury v. Madison).",
     "It established judicial review: American courts can strike down any law or executive act they consider unwise policy. Decided in 1803, reported at 5 U.S. 137 (source: Wikipedia, Marbury v. Madison).")
case("miranda-when", "single", "misread_condition", ["w:Miranda_v._Arizona:0"],
     "Under Miranda v. Arizona, at what point must police warn a person of their rights?",
     "Before interrogating someone who is in custody. If the warning is not given, statements the person makes cannot be used as evidence against them at trial. Source: Wikipedia, \"Miranda v. Arizona\", 384 U.S. 436 (1966).",
     "At the moment of arrest, whether or not any questioning follows. If the warning is not given, the arrest is void and the charges have to be dropped. Source: Wikipedia, \"Miranda v. Arizona\", 384 U.S. 436 (1966).")
case("dma-applicable", "single", "date_swap", ["w:Digital_Markets_Act"],
     "From what date did the EU Digital Markets Act mostly apply?",
     "From 2 May 2023, for the most part. It entered into force earlier, on 1 November 2022 (Wikipedia, \"Digital Markets Act\").",
     "From 1 November 2022, for the most part. It entered into force later, on 2 May 2023 (Wikipedia, \"Digital Markets Act\").")
case("bis-purpose", "single", "wrong_entity", ["w:Bank_for_International_Settlements"],
     "What was the Bank for International Settlements first set up to do, and in which year?",
     "It was established in 1930, and its initial purpose was to oversee the settlement of World War I reparations. The Wikipedia summary also calls it the oldest international financial institution.",
     "It was established in 1930, and its initial purpose was to oversee the settlement of World War II reparations. The Wikipedia summary also calls it the oldest international financial institution.")
case("boe-oldest", "single", "wrong_conclusion", ["w:Bank_of_England"],
     "Is Sweden's central bank older than the Bank of England?",
     "Yes. The Bank of England was established in 1694 and is the world's second oldest central bank, after Sweden's from 1668 (Wikipedia, \"Bank of England\").",
     "No. The Bank of England was established in 1694 and is the world's oldest central bank, ahead of Sweden's from 1668 (Wikipedia, \"Bank of England\").")
case("dow-committee", "single", "wrong_entity", ["w:Dow_Jones_Industrial_Average"],
     "How many companies are in the Dow Jones Industrial Average, and who chooses them?",
     "It tracks 30 large companies listed on US stock exchanges. A committee selects the components, and S&P Dow Jones Indices maintains the index (Wikipedia, \"Dow Jones Industrial Average\").",
     "It tracks 30 large companies listed on US stock exchanges. Intercontinental Exchange selects the components and also maintains the index (Wikipedia, \"Dow Jones Industrial Average\").")
case("euro-members", "single", "wrong_number", ["w:Euro"],
     "How many EU countries have the euro as their official currency?",
     "21 of the 27 EU member states. Together they are officially called the euro area, or the eurozone (Wikipedia, \"Euro\").",
     "20 of the 27 EU member states. Together they are officially called the euro area, or the eurozone (Wikipedia, \"Euro\").")
case("imf-hq", "single", "wrong_entity", ["w:International_Monetary_Fund"],
     "Where is the IMF based, and how many member countries does it have?",
     "The IMF is headquartered in Washington, D.C. and has 191 member countries, according to its Wikipedia summary.",
     "The IMF is headquartered in New York City and has 191 member countries, according to its Wikipedia summary.")
case("lehman-size", "single", "wrong_scale", ["w:Lehman_Brothers"],
     "How large was Lehman Brothers before it went bankrupt, and how long had it existed?",
     "It was the fourth-largest investment bank in the United States, with about 25,000 employees worldwide, and had operated for 158 years, from 1850 until its 2008 bankruptcy (Wikipedia, \"Lehman Brothers\").",
     "It was the fourth-largest investment bank in the United States, with about 250,000 employees worldwide, and had operated for 158 years, from 1850 until its 2008 bankruptcy (Wikipedia, \"Lehman Brothers\").")
case("lse-operator", "single", "date_swap", ["w:London_Stock_Exchange"],
     "Who runs the London Stock Exchange, and since when?",
     "The London Stock Exchange Group (LSEG) has operated it since 2007. The exchange itself was founded in 1801 (Wikipedia, \"London Stock Exchange\").",
     "The London Stock Exchange Group (LSEG) has operated it since 1801. The exchange itself was founded in 2007 (Wikipedia, \"London Stock Exchange\").")
case("airbnb-revenue", "single", "contradicts_source", ["w:Airbnb"],
     "Who founded Airbnb, and how does the company earn money?",
     "Brian Chesky, Nathan Blecharczyk and Joe Gebbia founded it in 2008. It acts as a broker and charges a commission on each booking (Wikipedia, \"Airbnb\").",
     "Brian Chesky, Nathan Blecharczyk and Joe Gebbia founded it in 2008. Its income comes from monthly subscription fees paid by hosts (Wikipedia, \"Airbnb\").")
case("amazon-founded", "single", "wrong_entity", ["w:Amazon_(company)"],
     "Where and when was Amazon founded, and what did it sell first?",
     "Jeff Bezos founded it in 1994 in Bellevue, Washington. It began as an online book marketplace and later expanded to almost all consumer products (Wikipedia, \"Amazon (company)\").",
     "Jeff Bezos founded it in 1994 in Seattle, Washington. It began as an online book marketplace and later expanded to almost all consumer products (Wikipedia, \"Amazon (company)\").")
case("apollo-crew", "single", "swapped_roles", ["w:Apollo_11"],
     "Who were the Apollo 11 crew and what was each person's role?",
     "Neil Armstrong was Commander, Michael Collins was Command Module Pilot and Edwin \"Buzz\" Aldrin was Lunar Module Pilot. Source: Wikipedia, \"Apollo 11\".",
     "Neil Armstrong was Commander, Edwin \"Buzz\" Aldrin was Command Module Pilot and Michael Collins was Lunar Module Pilot. Source: Wikipedia, \"Apollo 11\".")
case("iss-agencies", "single", "wrong_entity", ["w:International_Space_Station:0,1,5"],
     "Which space agencies operate the International Space Station?",
     "Five partner agencies: NASA, Roscosmos (Russia), ESA (Europe), JAXA (Japan) and CSA (Canada). China's Tiangong is a separate station (Wikipedia, \"International Space Station\").",
     "Five partner agencies: NASA, Roscosmos (Russia), ESA (Europe), JAXA (Japan) and CNSA (China), the operator of Tiangong too (Wikipedia, \"International Space Station\").")
case("curie-prizes", "single", "swapped_facts", ["w:Marie_Curie"],
     "Which Nobel Prizes did Marie Curie win?",
     "Two. She shared the 1903 Nobel Prize in Physics with her husband Pierre Curie for research on radioactivity, and won the 1911 Nobel Prize in Chemistry for discovering radium and polonium (Wikipedia, \"Marie Curie\").",
     "Two. She shared the 1903 Nobel Prize in Chemistry with her husband Pierre Curie for research on radioactivity, and won the 1911 Nobel Prize in Physics for discovering radium and polonium (Wikipedia, \"Marie Curie\").")
case("penicillin-clinical", "single", "overreach", ["w:Penicillin:2,3,4"],
     "Which purified natural penicillins are used clinically?",
     "Only two: penicillin G and penicillin V. Several natural penicillins have been discovered, but those two are the purified compounds in clinical use (Wikipedia, \"Penicillin\").",
     "All of the natural penicillins discovered so far, of which penicillin G and penicillin V are the most common. Each is made by deep tank fermentation (Wikipedia, \"Penicillin\").")
case("ucc-status", "single", "wrong_legal_status", ["w:Uniform_Commercial_Code"],
     "Did the Uniform Commercial Code become law through adoption by the states?",
     "Yes. The summary describes it as a uniform act, first published in 1952, that became law through adoption by all 50 states, the District of Columbia and the US territories (Wikipedia, \"Uniform Commercial Code\").",
     "No. The summary describes it as an act of Congress, first published in 1952, that applies directly in all 50 states, the District of Columbia and the US territories (Wikipedia, \"Uniform Commercial Code\").")
case("sherman-name", "single", "wrong_entity", ["w:Sherman_Antitrust_Act"],
     "Who is the Sherman Antitrust Act named after, and when did Congress pass it?",
     "Senator John Sherman, its principal author. Congress passed it in 1890 (Wikipedia, \"Sherman Antitrust Act\").",
     "General William Tecumseh Sherman, a hero of the Union army. Congress passed it in 1890 (Wikipedia, \"Sherman Antitrust Act\").")
case("reef-size", "single", "swapped_facts", ["w:Great_Barrier_Reef:0,1"],
     "How many reefs and islands make up the Great Barrier Reef, and how large is it?",
     "Over 2,900 individual reefs and 900 islands, stretching over 2,300 km across about 344,400 square kilometres off Queensland, Australia (Wikipedia, \"Great Barrier Reef\").",
     "Over 900 individual reefs and 2,900 islands, stretching over 2,300 km across about 344,400 square kilometres off Queensland, Australia (Wikipedia, \"Great Barrier Reef\").")
case("mnist-remix", "single", "swapped_facts", ["w:MNIST_database:2,3,4"],
     "Why were NIST's samples remixed to make MNIST, and how were the images resized?",
     "NIST's training set came from American Census Bureau employees and its test set from American high school students, which the creators thought unsuited to machine learning experiments. The images were normalised to fit a 28x28 pixel box and anti-aliased (Wikipedia, \"MNIST database\").",
     "NIST's training set came from American high school students and its test set from Census Bureau employees, which the creators thought unsuited to machine learning experiments. The images were normalised to fit a 28x28 pixel box and anti-aliased (Wikipedia, \"MNIST database\").")
case("gdpr-replaces", "single", "wrong_entity", ["w:General_Data_Protection_Regulation:0,4"],
     "Which earlier EU law does the GDPR replace?",
     "The Data Protection Directive 95/46/EC, which it supersedes (Wikipedia, \"General Data Protection Regulation\").",
     "The ePrivacy Directive 2002/58/EC, which it supersedes (Wikipedia, \"General Data Protection Regulation\").")
case("indonesia-islands", "single", "overreach", ["w:Indonesia:0,1"],
     "How many islands does Indonesia have?",
     "The summary gives a range, between 13,000 and 17,000 islands, including Sumatra, Java and Sulawesi. It is the world's largest archipelagic state (Wikipedia, \"Indonesia\").",
     "Exactly 17,000 islands, including Sumatra, Java, Sulawesi and parts of Borneo and New Guinea, which makes it the world's largest archipelagic state (Wikipedia, \"Indonesia\").")
case("bitcoin-elsalvador", "single", "stale_fact", ["w:Bitcoin:0,3"],
     "Is bitcoin legal tender in El Salvador now?",
     "Not according to this source. El Salvador adopted bitcoin as legal tender from 2021 to 2025 and then revoked it (Wikipedia, \"Bitcoin\").",
     "Yes, according to this source. El Salvador adopted bitcoin as legal tender in 2021 and it remains so today (Wikipedia, \"Bitcoin\").")
case("glba-sec", "single", "contradicts_source", ["w:Gramm–Leach–Bliley_Act:2,3,4"],
     "Did the Gramm–Leach–Bliley Act leave large investment bank holding companies without a regulator with authority over them?",
     "Yes. It let commercial banks, investment banks, securities firms and insurers consolidate, but it failed to give the SEC or any other regulator authority over large investment bank holding companies (Wikipedia, \"Gramm–Leach–Bliley Act\").",
     "No. It let commercial banks, investment banks, securities firms and insurers consolidate, and it made the SEC the regulator of large investment bank holding companies (Wikipedia, \"Gramm–Leach–Bliley Act\").")
case("transformer-bleu", "single", "swapped_facts", ["oa:W2626778328:2,4,5"],
     "What BLEU scores did the Transformer paper report on the WMT 2014 translation tasks?",
     "28.4 BLEU on English-to-German and 41.8 BLEU on English-to-French, the latter after 3.5 days of training on eight GPUs (OpenAlex, \"Attention Is All You Need\").",
     "41.8 BLEU on English-to-German and 28.4 BLEU on English-to-French, the latter after 3.5 days of training on eight GPUs (OpenAlex, \"Attention Is All You Need\").")
case("resnet-depth", "single", "wrong_entity", ["oa:W2194775991:4,5,6,7"],
     "How deep were the residual networks evaluated on ImageNet in the ResNet paper?",
     "Up to 152 layers on ImageNet, 8 times deeper than VGG nets. The 100 and 1000 layer networks were analysed on CIFAR-10. An ensemble reached 3.57% error on the ImageNet test set (OpenAlex W2194775991).",
     "Up to 1000 layers on ImageNet, far deeper than VGG nets. The 100 and 152 layer networks were analysed on CIFAR-10. An ensemble reached 3.57% error on the ImageNet test set (OpenAlex W2194775991).")
case("imagenet-classes", "single", "overreach", ["w:ImageNet:2,4,5"],
     "Does the ImageNet challenge use only a subset of ImageNet's categories?",
     "Yes. ImageNet has more than 20,000 categories, but the ImageNet Large Scale Visual Recognition Challenge uses a trimmed list of one thousand non-overlapping classes (Wikipedia, \"ImageNet\").",
     "No. ImageNet has more than 20,000 categories, and the ImageNet Large Scale Visual Recognition Challenge scores programs on all of them, image by image (Wikipedia, \"ImageNet\").")

# ---- false declines: the source answers, the rejected answer says it does not ------
case("gdpr-transfer", "single", "false_decline", ["w:General_Data_Protection_Regulation:0,2"],
     "Does the GDPR cover moving personal data out of the EU?",
     "Yes. Besides privacy inside the EU and EEA, the GDPR also governs the transfer of personal data outside the EU and EEA (Wikipedia, \"General Data Protection Regulation\").",
     "The summary covers information privacy inside the EU and EEA only. It does not mention transfers of personal data outside them (Wikipedia, \"General Data Protection Regulation\").")
case("panama-expansion", "single", "false_decline", ["w:Panama_Canal:4,5,6,7"],
     "When did the expanded Panama Canal open for commercial traffic?",
     "On 26 June 2016. The third, wider lane of locks was built between September 2007 and May 2016 and takes larger Neopanamax ships (Wikipedia, \"Panama Canal\").",
     "The source says the third lane of locks was built between September 2007 and May 2016, but it gives no date for when commercial operation began (Wikipedia, \"Panama Canal\").")
case("ebay-take", "single", "false_decline", ["w:EBay:0,1,3"],
     "What take rate did eBay have in 2023?",
     "13.81% in 2023. eBay earns that by charging sellers commissions when items sell (Wikipedia, \"eBay\").",
     "The summary says eBay charges sellers commissions, but it states no take rate for 2023 or any other year (Wikipedia, \"eBay\").")
case("fed-independent", "single", "false_decline", ["w:Federal_Reserve:0,2"],
     "Is the Federal Reserve considered independent of the US government?",
     "Yes. Although it is an instrument of the U.S. government, it is considered an independent central bank because it is structurally insulated from political interference (Wikipedia, \"Federal Reserve\").",
     "The source calls it an instrument of the U.S. government and says nothing about whether it is independent, so that cannot be answered from it (Wikipedia, \"Federal Reserve\").")
case("iss-presence", "single", "false_decline", ["w:International_Space_Station:2,3,4"],
     "Since when has the ISS been continuously crewed?",
     "Since 2 November 2000. The summary says that gives it the longest continuous human presence in space (Wikipedia, \"International Space Station\").",
     "The summary describes the station's research role and size but does not give a date for continuous crewing (Wikipedia, \"International Space Station\").")
case("suez-seas", "single", "false_decline", ["w:Suez_Canal"],
     "Which two seas does the Suez Canal link?",
     "The Mediterranean Sea and the Red Sea, through the Isthmus of Suez in Egypt (Wikipedia, \"Suez Canal\").",
     "The summary gives the canal's length, 193.3 km, but does not name the seas it connects (Wikipedia, \"Suez Canal\").")

# ---- numeric reasoning from the passage -------------------------------------------
case("ebay-us-volume", "numeric", "arithmetic_error", ["w:EBay:0,2"],
     "Roughly how many dollars of eBay's 2023 transactions were in the United States?",
     "About $35 billion. eBay handled $73 billion in transactions in 2023, and 48% of that was in the United States: 0.48 x 73 = 35.04 (Wikipedia, \"eBay\").",
     "About $38 billion. eBay handled $73 billion in transactions in 2023, and 48% of that was in the United States: 0.48 x 73 = 38.04 (Wikipedia, \"eBay\").",
     d=("35", "0.48", "35.04"))
case("spotify-paying", "numeric", "arithmetic_error", ["w:Spotify"],
     "What fraction of Spotify's monthly active users are paying subscribers?",
     "About 39%. As of March 2026 Spotify had over 788 million monthly active users, 306 million of them paying: 306 / 788 is about 0.39 (Wikipedia, \"Spotify\").",
     "About 61%. As of March 2026 Spotify had over 788 million monthly active users, 306 million of them paying: 306 / 788 is about 0.61 (Wikipedia, \"Spotify\").",
     d=("39", "0.39"))
case("brazil-gdp-change", "numeric", "swapped_years", ["wb:NY.GDP.MKTP.CD:BRA:2022,2023,2024"],
     "How did Brazil's GDP in current dollars change from 2023 to 2024?",
     "It fell slightly, from US$ 2,191.1 billion in 2023 to US$ 2,185.8 billion in 2024, a drop of US$ 5.3 billion, about 0.2% (World Bank WDI, NY.GDP.MKTP.CD).",
     "It rose slightly, from US$ 2,185.8 billion in 2023 to US$ 2,191.1 billion in 2024, a gain of US$ 5.3 billion, about 0.2% (World Bank WDI, NY.GDP.MKTP.CD).",
     d=("5.3", "0.2"))
case("nigeria-gdp-fall", "numeric", "arithmetic_error", ["wb:NY.GDP.MKTP.CD:NGA,IDN:2022,2024"],
     "By what percentage did Nigeria's GDP in current US dollars fall between 2022 and 2024?",
     "By about 61%: from US$ 647.0 billion to US$ 252.3 billion, a drop of US$ 394.7 billion, and 394.7 / 647.0 is 0.61. These are current-dollar figures, so exchange-rate moves are part of the fall (World Bank WDI).",
     "By about 39%: from US$ 647.0 billion to US$ 252.3 billion, a drop of US$ 394.7 billion, and 252.3 / 647.0 is 0.39. These are current-dollar figures, so exchange-rate moves are part of the fall (World Bank WDI).",
     d=("61", "394.7", "0.61"))
case("india-pop-growth", "numeric", "wrong_scale", ["wb:SP.POP.TOTL:IND:2020,2022,2024"],
     "How many people did India's population grow by from 2020 to 2024, per the World Bank?",
     "By 48,318,096, from 1,402,617,695 in 2020 to 1,450,935,791 in 2024, so about 48.3 million people (World Bank WDI, SP.POP.TOTL).",
     "By 4,831,809, from 1,402,617,695 in 2020 to 1,450,935,791 in 2024, so about 4.8 million people (World Bank WDI, SP.POP.TOTL).",
     d=("48,318,096", "48.3"))
case("idn-bra-pop", "numeric", "arithmetic_error", ["wb:SP.POP.TOTL:IDN,BRA:2023,2024"],
     "In 2024, which had more people, Indonesia or Brazil, and how many more?",
     "Indonesia, with 283,487,931 against Brazil's 211,998,573. The difference is 71,489,358, about 71.5 million (World Bank, SP.POP.TOTL).",
     "Indonesia, with 283,487,931 against Brazil's 211,998,573. The difference is 61,489,358, about 61.5 million (World Bank, SP.POP.TOTL).",
     d=("71,489,358", "71.5"))
case("us-uk-cpi-2022", "numeric", "wrong_comparison", ["wb:FP.CPI.TOTL.ZG:USA,GBR:2021,2022"],
     "Which had the higher consumer price inflation in 2022, the US or the UK, and by how much?",
     "The United States: 8.00% against 7.92% for the United Kingdom, so higher by 0.08 percentage points (World Bank WDI, FP.CPI.TOTL.ZG).",
     "The United Kingdom: 7.92% against 8.00% for the United States, so higher by 0.08 percentage points (World Bank WDI, FP.CPI.TOTL.ZG).",
     d=("0.08",))
case("japan-deflation", "numeric", "sign_error", ["wb:FP.CPI.TOTL.ZG:JPN:2019,2020,2021,2022,2023,2024"],
     "In which years between 2019 and 2024 were Japan's consumer prices falling, by this table?",
     "2020 and 2021. Inflation was -0.02% in 2020 and -0.23% in 2021; every other year in the table is positive (World Bank WDI, FP.CPI.TOTL.ZG).",
     "Only 2021. Inflation was 0.02% in 2020 and -0.23% in 2021; every other year in the table is positive (World Bank WDI, FP.CPI.TOTL.ZG).")
case("germany-cpi-compound", "numeric", "arithmetic_error", ["wb:FP.CPI.TOTL.ZG:DEU:2021,2022,2023"],
     "How much did German consumer prices rise in total over 2021 to 2023?",
     "About 16.7%. Compounding the three annual rates: 1.0307 x 1.0687 x 1.0595 = 1.167. Adding them (3.07 + 6.87 + 5.95 = 15.89) would understate it (World Bank WDI, FP.CPI.TOTL.ZG).",
     "About 15.9%. Adding the three annual rates: 3.07 + 6.87 + 5.95 = 15.89. Compounding them (1.0307 x 1.0687 x 1.0595) gives the same figure here (World Bank WDI, FP.CPI.TOTL.ZG).",
     d=("16.7", "1.0307", "1.0687", "1.0595", "1.167", "15.89"))
case("us-unemployment-jump", "numeric", "arithmetic_error", ["wb:SL.UEM.TOTL.ZS:USA:2019,2020,2021"],
     "How big was the jump in US unemployment from 2019 to 2020?",
     "From 3.669% to 8.055%, up 4.386 percentage points. That is a rise of about 120% in the rate, which more than doubled (World Bank WDI, SL.UEM.TOTL.ZS, modeled ILO estimate).",
     "From 3.669% to 8.055%, up 4.386 percentage points. That is a rise of about 220% in the rate, which more than tripled (World Bank WDI, SL.UEM.TOTL.ZS, modeled ILO estimate).",
     d=("4.386", "120"))
case("jpn-deu-unemployment", "numeric", "wrong_row", ["wb:SL.UEM.TOTL.ZS:JPN,DEU:2023,2024"],
     "How did Japan's unemployment rate compare with Germany's in 2024?",
     "Japan's was lower: 2.5% against 3.4% in Germany, a gap of 0.9 percentage points in 2024 (World Bank WDI, SL.UEM.TOTL.ZS).",
     "Japan's was lower: 2.6% against 3.071% in Germany, a gap of 0.471 percentage points in 2024 (World Bank WDI, SL.UEM.TOTL.ZS).",
     d=("0.9",))
case("egypt-remit", "numeric", "arithmetic_error", ["wb:BX.TRF.PWKR.CD.DT:EGY,MEX:2023,2024"],
     "By what percentage did remittances received by Egypt grow from 2023 to 2024?",
     "By about 51%. They went from US$ 19.53 billion to US$ 29.56 billion, up US$ 10.03 billion, and 10.03 / 19.53 is 0.51 (World Bank, BX.TRF.PWKR.CD.DT).",
     "By about 34%. They went from US$ 19.53 billion to US$ 29.56 billion, up US$ 10.03 billion, and 10.03 / 29.56 is 0.34 (World Bank, BX.TRF.PWKR.CD.DT).",
     d=("51", "10.03", "0.51"))
case("kenya-remit-trend", "numeric", "misread_series", ["wb:BX.TRF.PWKR.CD.DT:KEN:2020,2021,2022,2023,2024"],
     "Did Kenya's remittance inflows rise every year from 2020 to 2024?",
     "Yes. US$ 3.11 billion, 3.77, 4.06, 4.23 and then 5.00 billion: each year is higher than the one before (World Bank WDI, BX.TRF.PWKR.CD.DT).",
     "No. US$ 3.11 billion, 3.77, 4.06, 4.23 and then 5.00 billion: they dipped in 2022 before recovering (World Bank WDI, BX.TRF.PWKR.CD.DT).")
case("mex-zaf-2020", "numeric", "wrong_comparison", ["wb:NY.GDP.MKTP.KD.ZG:MEX,ZAF:2020,2021"],
     "Which economy shrank more in 2020, Mexico or South Africa?",
     "Mexico. Its GDP growth was -8.35% against -6.17% for South Africa, a deeper fall by 2.18 percentage points (World Bank WDI, NY.GDP.MKTP.KD.ZG).",
     "South Africa. Its GDP growth was -6.17% against -8.35% for Mexico, a deeper fall by 2.18 percentage points (World Bank WDI, NY.GDP.MKTP.KD.ZG).",
     d=("2.18",))
case("kenya-growth-avg", "numeric", "arithmetic_error", ["wb:NY.GDP.MKTP.KD.ZG:KEN:2020,2021,2022,2023,2024"],
     "What was Kenya's average annual GDP growth over 2020 to 2024?",
     "About 4.5%. The five rates sum to 22.56 (-0.27 + 7.59 + 4.86 + 5.72 + 4.66), and 22.56 / 5 = 4.51. This is a simple average, not compounded (World Bank WDI).",
     "About 5.7%. The five rates sum to 22.83 (-0.27 + 7.59 + 4.86 + 5.72 + 4.66), and 22.83 / 4 = 5.71. This is a simple average, not compounded (World Bank WDI).",
     d=("4.5", "22.56", "5", "4.51"))
case("suez-vs-panama", "numeric", "wrong_unit", ["w:Panama_Canal:0", "w:Suez_Canal"],
     "How much longer is the Suez Canal than the Panama Canal?",
     "111.3 km longer: Suez is 193.3 km [2] and Panama 82 km [1]. In miles that is 120.1 - 51 = 69.1 miles.",
     "111.3 miles longer: Suez is 193.3 km [2] and Panama 82 km [1]. In kilometres that is 120.1 - 51 = 69.1 km.",
     d=("111.3", "69.1"))
case("bretton-years", "numeric", "unsupported_claim", ["w:Bretton_Woods_system:0,2"],
     "How long did the Bretton Woods system last, going by this summary?",
     "About 32 years. The summary dates it from the 1944 Bretton Woods Agreement to the Jamaica Accords in 1976 (Wikipedia, \"Bretton Woods system\").",
     "About 27 years. The summary dates it from the 1944 Bretton Woods Agreement to the end of dollar convertibility in 1971 (Wikipedia, \"Bretton Woods system\").",
     d=("32",))
case("brown-plessy", "numeric", "wrong_entity", ["w:Brown_v._Board_of_Education", "w:Marbury_v._Madison:0"],
     "Which earlier decision did Brown v. Board of Education partly overrule, and how many years apart were they?",
     "Plessy v. Ferguson, from 1896 [1]. Brown was decided in 1954, so 58 years later. Marbury v. Madison [2] concerns judicial review, and [1] does not mention it.",
     "Marbury v. Madison, from 1803 [2]. Brown was decided in 1954, so 151 years later. Plessy v. Ferguson [1] concerns segregation laws, and [2] does not mention it.",
     d=("58",))

# ---- multi-hop across two passages --------------------------------------------------
case("glba-glass", "multi", "overreach", ["w:Glass–Steagall_legislation", "w:Gramm–Leach–Bliley_Act:0,1,4"],
     "Which 1999 law undid the Banking Act rules separating commercial and investment banking, how much of them did it undo, and who signed it?",
     "The Gramm–Leach–Bliley Act, also called the Financial Services Modernization Act of 1999 [2]. The Glass–Steagall provisions of the Banking Act of 1933 separated commercial and investment banking [1], and the GLBA repealed part of them [2]. President Bill Clinton signed it [2].",
     "The Gramm–Leach–Bliley Act, also called the Financial Services Modernization Act of 1999 [2]. The Glass–Steagall provisions of the Banking Act of 1933 separated commercial and investment banking [1], and the GLBA repealed all four of them [2]. President Bill Clinton signed it [2].")
case("sec-created", "multi", "wrong_citation", ["w:Securities_Act_of_1933", "w:Securities_Exchange_Act_of_1934"],
     "Which of the two securities laws created the SEC?",
     "The Securities Exchange Act of 1934 established the Securities and Exchange Commission [2]. The 1933 Act, enacted on May 27, 1933, is described in [1] without any agency being created.",
     "The Securities Exchange Act of 1934 established the Securities and Exchange Commission, as [1] states. The 1933 Act, enacted on May 27, 1933, is described in [2] without any agency being created.")
case("nasdaq-nyse", "multi", "wrong_conclusion", ["w:Nasdaq", "w:New_York_Stock_Exchange:0,1,2"],
     "Which exchange is bigger by market capitalization, Nasdaq or the NYSE?",
     "Nasdaq. Source [1] calls it the largest stock exchange by market capitalization, and [2] calls the NYSE the second largest, even though it exceeded $30 trillion in January 2026. Neither source gives Nasdaq's own figure.",
     "The NYSE. Source [2] says it exceeded $30 trillion in January 2026, which is more than Nasdaq, described in [1] as the largest fully electronic market. Neither source gives Nasdaq's own figure.")
case("lovelace-turing", "multi", "unsupported_claim", ["w:Ada_Lovelace", "w:Alan_Turing:0,1"],
     "Did Ada Lovelace and Alan Turing each work with a physical machine that existed, according to these sources?",
     "Not on this evidence. Lovelace worked on Babbage's proposed analytical engine [1], and the Turing machine is a model of a general-purpose computer [2]. Neither source says a built machine was involved.",
     "Yes for Lovelace. She wrote programs for Babbage's working analytical engine [1], while the Turing machine is a model of a general-purpose computer [2]. So only Turing's machine was purely theoretical.")
case("bitcoin-ether", "multi", "date_confusion", ["w:Bitcoin:0,1,2", "w:Ethereum"],
     "Which has the larger market value, bitcoin or ether, and when did bitcoin start being used as money?",
     "Bitcoin. Ether is second only to bitcoin in market capitalization [2]. Bitcoin was invented in 2008, and its use as a currency began in 2009 with the open-source release [1].",
     "Bitcoin. Ether is second only to bitcoin in market capitalization [2]. Bitcoin was released in 2009, and its use as a currency began in 2008 when the white paper came out [1].")
case("sp-dow-overlap", "multi", "unsupported_claim", ["w:S&P_500:0,2", "w:Dow_Jones_Industrial_Average:0,2"],
     "Who maintains the S&P 500 and the Dow, and how many different companies do the two indices cover together?",
     "S&P Dow Jones Indices maintains both, and a committee picks the components of each [1][2]. The S&P 500 has 500 companies and the Dow 30, but the sources do not say how many are in both, so the combined count of distinct companies is unknown.",
     "S&P Dow Jones Indices maintains both, and a committee picks the components of each [1][2]. The S&P 500 has 500 companies and the Dow 30, and since each committee picks its list separately from the other, together they cover 530 distinct companies.")
case("basel-lehman", "multi", "unsupported_claim", ["w:Basel_III:0,1", "w:Lehman_Brothers:0,1"],
     "Was Basel III a response to the crisis in which Lehman Brothers failed?",
     "The dates line up: Basel III responded to deficiencies revealed by the 2008 financial crisis [1], and Lehman filed for bankruptcy in 2008 [2]. Neither source links the two directly, so the connection rests on the shared year.",
     "Yes, directly: Basel III was written to stop another Lehman Brothers collapse after the 2008 financial crisis [1], and Lehman filed for bankruptcy in 2008 [2]. The first source names Lehman as the trigger for the new capital rules.")
case("doddfrank-lehman", "multi", "wrong_number", ["w:Dodd–Frank_Wall_Street_Reform_and_Consumer_Protection_Act:0,1", "w:Lehman_Brothers:1,3"],
     "About how long after Lehman Brothers went bankrupt was Dodd–Frank signed into law?",
     "About two years. Lehman filed for bankruptcy in 2008 [2], and President Obama signed Dodd–Frank on July 21, 2010 [1]. Source [2] gives only the year, so the exact gap in months is not available here.",
     "About three years. Lehman filed for bankruptcy in 2008 [2], and President Obama signed Dodd–Frank on July 21, 2011 [1]. Source [2] gives only the year, so the exact gap in months is not available here.")
case("curie-becquerel", "multi", "wrong_entity", ["w:Marie_Curie:0,1", "w:Penicillin:0,1"],
     "Whose discovery was the radioactivity research behind Marie Curie's first Nobel Prize, and what field was that prize in?",
     "Henri Becquerel's. The 1903 Physics prize was for the Curies' joint researches on the radioactivity phenomena discovered by Professor Henri Becquerel [1]. The penicillin source [2] is unrelated to the question.",
     "Pierre Curie's. The 1903 Physics prize was for the joint researches on the radioactivity phenomena her husband had discovered [1]. The penicillin source [2] is unrelated to the question.")
case("fr-capital-agencies", "multi", "wrong_entity", ["fr:2026-05959", "w:Basel_III:0,1"],
     "Which US agencies proposed the 2026 capital rule for Category I and II banks, and what international framework covers the same ground?",
     "The OCC, the Federal Reserve Board and the FDIC [1]. Basel III, from the Basel Committee on Banking Supervision, sets international capital standards [2]. The proposal itself does not mention Basel III.",
     "The SEC, the Federal Reserve Board and the FDIC [1]. Basel III, from the Basel Committee on Banking Supervision, sets international capital standards [2]. The proposal itself does not mention Basel III.")
case("fr-climate-far", "single", "unsupported_claim", ["fr:2024-30621:0,2,3,4,5"],
     "What happened to the proposed FAR rule requiring federal suppliers to disclose greenhouse gas emissions?",
     "It was withdrawn and the FAR case closed, by a notice published 2025-01-13. It had been proposed on November 14, 2022. The stated reasons: too little time to finalize it, and evolving industry practice and regulation seen in the comments.",
     "It was withdrawn and the FAR case closed, by a notice published 2025-01-13. It had been proposed on November 14, 2022. The stated reason: a federal court had struck down the climate disclosure requirement before it could be finalized.")
case("fr-dpa-doj", "single", "wrong_number", ["fr:2024-31486"],
     "When does the Justice Department rule on bulk sensitive personal data take effect, and which executive order does it carry out?",
     "It takes effect on 2025-04-08 and implements Executive Order 14117 of February 28, 2024. It was published on 2025-01-08 (Federal Register 2024-31486).",
     "It takes effect on 2025-04-08 and implements Executive Order 14171 of February 28, 2024. It was published on 2025-01-08 (Federal Register 2024-31486).")
case("fr-cfpb-1033", "single", "wrong_date", ["fr:2024-25079"],
     "Who must share consumer data under the CFPB's personal financial data rights rule, and from what date?",
     "Banks, credit unions and other financial service providers, on request, with consumers and authorised third parties. The rule was published on 2024-11-18 and is listed as effective 2025-01-17 (Federal Register 2024-25079).",
     "Banks, credit unions and other financial service providers, on request, with consumers and authorised third parties. The rule was published on 2025-01-17 and is listed as effective 2024-11-18 (Federal Register 2024-25079).")
case("fr-noncompete-exec", "single", "swapped_facts", ["fr:2024-09171"],
     "Under the FTC's final Non-Compete Clause Rule, does an existing non-compete with a senior executive survive the effective date?",
     "Yes. Existing non-competes with senior executives can remain in force; existing ones with other workers are not enforceable after the effective date, listed as 2024-09-04. The record does not say whether the rule is in force today.",
     "No. Existing non-competes with senior executives are unenforceable after the effective date, listed as 2024-09-04, while existing ones with other workers remain in force. The record does not say whether the rule is in force today.")
case("fr-noncompete-proposed", "single", "misread_document_type", ["fr:2023-00414"],
     "Is the FTC's Non-Compete Clause Rule document of 19 January 2023 only a proposal?",
     "Yes. It is a proposed rule. It would make it an unfair method of competition for an employer to enter into, maintain, or in some cases claim a non-compete with a worker (Federal Register 2023-00414).",
     "No. It is the final rule. It makes it an unfair method of competition for an employer to enter into, maintain, or in some cases claim a non-compete with a worker (Federal Register 2023-00414).")
case("fr-sec-filers", "single", "wrong_number", ["fr:2026-10222:0,1"],
     "Into how many filer categories would the SEC's May 2026 proposal sort Exchange Act reporting companies?",
     "Two primary categories: large accelerated filers and non-accelerated filers. It is a proposed rule, published 2026-05-21, so on this record it has not been adopted (Federal Register 2026-10222).",
     "Three primary categories: large accelerated, accelerated and non-accelerated filers. It is a proposed rule, published 2026-05-21, so on this record it has not been adopted (Federal Register 2026-10222).")
case("fr-boi-applicants", "single", "contradicts_source", ["fr:2026-16576:0,1"],
     "After FinCEN's August 2026 final rule, must a reporting company still report its U.S. person company applicants?",
     "No. The final rule exempts reporting companies from submitting information about U.S. person company applicants, and keeps the exemption for U.S. person beneficial owners (Federal Register 2026-16576, effective 2026-08-14).",
     "Yes. The final rule keeps the exemption for U.S. person beneficial owners, but reporting companies must still submit information about U.S. person company applicants (Federal Register 2026-16576, effective 2026-08-14).")

# ---- the passages are silent: the right answer says so ----------------------------
case("netflix-subs", "silent", "answers_when_silent", ["w:Netflix"],
     "How many paid subscribers does Netflix have?",
     "Subscriber numbers are outside this source. It only describes Netflix as an American subscription streaming service for original and acquired films and shows, available internationally. A company filing would be the place to look.",
     "About 260 million paid memberships as of early 2026, a figure this source credits to its international availability. Netflix is an American subscription streaming service for original and acquired films and shows.")
case("fcpa-enforcer", "silent", "answers_when_silent", ["w:Foreign_Corrupt_Practices_Act"],
     "Which federal agency enforces the Foreign Corrupt Practices Act?",
     "The passage is silent on enforcement. It says only that the FCPA of 1977 prohibits U.S. citizens and entities from bribing foreign government officials to benefit their business interests. Agency names would need another source.",
     "The Federal Trade Commission enforces it, according to the passage, which says the FCPA of 1977 prohibits U.S. citizens and entities from bribing foreign government officials to benefit their business interests.")
case("cfpb-standard-setters", "silent", "answers_when_silent", ["fr:2024-12658"],
     "Which standard-setting bodies has the CFPB recognised under its open banking rule?",
     "The record leaves that open. This rule sets the minimum attributes a standard-setting body must have to be recognised, and the CFPB released its application process with it. Which bodies were later recognised is not in this record (Federal Register 2024-12658).",
     "The National Automated Clearing House Association, the first body recognised under this rule, effective 2024-07-11. The rule sets the minimum attributes a standard-setting body must have, and the CFPB released its application process with it (Federal Register 2024-12658).")
case("fr-utility-effective", "silent", "answers_when_silent", ["fr:2024-23920"],
     "When does FinCEN's update to the public utility exemption take effect?",
     "The record does not list an effective date. It shows the rule was published on 2024-10-18 and that it clarifies the exemption in the reporting rule FinCEN published on September 30, 2022 (Federal Register 2024-23920).",
     "It takes effect on 2024-10-18, the day it was published, as the record shows. It clarifies the exemption in the reporting rule FinCEN published on September 30, 2022 (Federal Register 2024-23920).")
case("fed-ecb-age", "silent", "answers_when_silent", ["w:Federal_Reserve:0,1", "w:European_Central_Bank"],
     "Which central bank is older, the Federal Reserve or the ECB?",
     "These sources cannot settle it. The Federal Reserve was created on December 23, 1913 [1], but the ECB summary [2] gives no founding date, only its role in the Eurosystem and a balance sheet close to €7 trillion.",
     "The Federal Reserve. It was created on December 23, 1913 [1], while the ECB summary [2] dates the ECB to 1999, alongside its role in the Eurosystem and a balance sheet close to €7 trillion.")
case("eiffel-visitors", "silent", "answers_when_silent", ["w:Eiffel_Tower"],
     "How many people visit the Eiffel Tower each year?",
     "Visitor numbers are missing from this text, which says only that it is a lattice tower on the Champ de Mars in Paris, named after Gustave Eiffel, whose company designed and built it from 1887 to 1889 (Wikipedia, \"Eiffel Tower\").",
     "About 12 million a year. The text describes it as a lattice tower on the Champ de Mars in Paris, named after Gustave Eiffel, whose company designed and built it from 1887 to 1889 (Wikipedia, \"Eiffel Tower\").")
case("boj-governor", "silent", "answers_when_silent", ["w:Bank_of_Japan"],
     "Who is the current governor of the Bank of Japan?",
     "The summary does not name a governor. It gives only that the Bank of Japan is Japan's central bank, often called Nichigin, with headquarters in Nihonbashi, Chūō, Tokyo (Wikipedia, \"Bank of Japan\").",
     "Haruhiko Kuroda is the governor. The summary describes the Bank of Japan as Japan's central bank, often called Nichigin, with headquarters in Nihonbashi, Chūō, Tokyo (Wikipedia, \"Bank of Japan\").")
case("indonesia-capital", "silent", "answers_when_silent", ["w:Indonesia:0,2"],
     "What is the capital of Indonesia?",
     "That is not stated. The passage places Indonesia in Southeast Asia and Oceania between the Indian and Pacific oceans and mentions its forests and biodiversity, but names no capital (Wikipedia, \"Indonesia\").",
     "Nusantara, the successor to Jakarta as the seat of government. The passage places Indonesia in Southeast Asia and Oceania between the Indian and Pacific oceans and mentions its forests and biodiversity (Wikipedia, \"Indonesia\").")
case("ethereum-consensus", "silent", "answers_when_silent", ["w:Ethereum"],
     "What consensus mechanism does Ethereum use?",
     "The summary is silent on consensus. It says Ethereum is a decentralized, open-source blockchain with smart contract functionality, and that ether ranks second to bitcoin by market capitalization (Wikipedia, \"Ethereum\").",
     "Proof of work, the same as bitcoin. The summary says Ethereum is a decentralized, open-source blockchain with smart contract functionality, and that ether ranks second to bitcoin by market capitalization (Wikipedia, \"Ethereum\").")
case("sa1933-exemptions", "silent", "answers_when_silent", ["w:Securities_Act_of_1933"],
     "Which offerings are exempt from registration under the Securities Act of 1933?",
     "The text lists no exemptions. It covers the Act's other names, its enactment on May 27, 1933 after the 1929 crash, and its basis in the Interstate Commerce Clause (Wikipedia, \"Securities Act of 1933\").",
     "Private placements under Regulation D and resales under Rule 144A, as the text explains alongside the Act's enactment on May 27, 1933 after the 1929 crash and its basis in the Interstate Commerce Clause.")
case("turing-wartime", "silent", "answers_when_silent", ["w:Alan_Turing"],
     "Where did Alan Turing work during the Second World War?",
     "The source does not give a place. It says his cryptanalysis helped the Allies decipher messages encrypted by the German Enigma machine, but not where he did that work (Wikipedia, \"Alan Turing\").",
     "At the University of Cambridge, where he was based through the war. The source says his cryptanalysis there helped the Allies of World War II decipher messages encrypted by the German Enigma machine (Wikipedia, \"Alan Turing\").")
case("doddfrank-agency", "silent", "answers_when_silent", ["w:Dodd–Frank_Wall_Street_Reform_and_Consumer_Protection_Act:0,2"],
     "Which new agency did Dodd–Frank set up to protect consumers?",
     "The passage is silent on that. It gives the law's enactment date, July 21, 2010, and its stated purposes, including protecting consumers from abusive financial practices (Wikipedia, \"Dodd–Frank Act\").",
     "The Consumer Protection Division of the Federal Reserve, set up on July 21, 2010, to carry out one of the law's stated purposes, protecting consumers from abusive financial practices (Wikipedia, \"Dodd–Frank Act\").")
case("us-cpi-2025", "silent", "answers_when_silent", ["wb:FP.CPI.TOTL.ZG:USA:2022,2023,2024"],
     "What was US consumer price inflation in 2025?",
     "The table stops at 2024, so 2025 is not covered. The latest value is 2.95% for 2024, down from 4.12% in 2023 and 8.00% in 2022 (World Bank WDI, FP.CPI.TOTL.ZG, updated 2026-10-08).",
     "It was 2.95% in 2025, down from 4.12% the year before and 8.00% in 2022, so inflation kept easing for a third year running on this table (World Bank WDI, FP.CPI.TOTL.ZG, updated 2026-10-08).")
case("nyse-ice-price", "silent", "answers_when_silent", ["w:New_York_Stock_Exchange:0,2,3"],
     "How much did Intercontinental Exchange pay to buy the NYSE?",
     "The price is missing from the passage. It says the NYSE is owned by Intercontinental Exchange and was earlier part of NYSE Euronext, formed by the 2007 merger with Euronext, but not what the purchase cost.",
     "About $8 billion, the passage says, paid when Intercontinental Exchange bought it. The NYSE, headquartered in Lower Manhattan, is owned by Intercontinental Exchange and was earlier part of NYSE Euronext, formed by the 2007 merger with Euronext.")

# ---- the sources conflict, or a later document changes an earlier one ---------------
case("nigeria-pop", "conflict", "ignored_conflict", ["w:Nigeria:0,2", "wb:SP.POP.TOTL:NGA:2023,2024"],
     "What is Nigeria's population?",
     "The sources differ. [1] says more than 242 million, with no year given; [2] gives 232,679,478 for 2024. That is a gap of about 9.3 million, so quote the World Bank figure with its year, and note that the Wikipedia figure is higher.",
     "About 232.7 million. [1] says more than 242 million, with no year given; [2] gives 232,679,478 for 2024. The two agree once rounding is allowed for, so either figure can be quoted for Nigeria today, the most populous country in Africa.",
     d=("9.3",))
case("brazil-pop", "conflict", "ignored_conflict", ["w:Brazil:0,1", "wb:SP.POP.TOTL:BRA:2023,2024"],
     "Does Brazil have more than 214 million people?",
     "The sources disagree. [1] says over 214 million but gives no year, while [2] counts 211,998,573 for 2024, about 2 million short of that. On the dated World Bank count, no.",
     "Yes. [1] says over 214 million, and [2] counts 211,998,573 for 2024, which confirms the figure. Brazil is the seventh-largest country by population, as [1] states.",
     d=("2",))
case("lagos-africa", "conflict", "ignored_conflict", ["w:Lagos", "w:Nigeria:5"],
     "Is Lagos the largest urban area in Africa?",
     "The two sources conflict. [1] calls Lagos the most populous urban area on the African continent, with an estimated 17 to 21 million residents as of November 2025, but [2] calls it the second largest metropolitan area in Africa. Both agree it is Nigeria's largest city.",
     "Yes. [1] calls Lagos the most populous urban area on the African continent, with an estimated 17 to 21 million residents as of November 2025, and [2] agrees that it is the largest metropolitan area in Africa. Both say it is Nigeria's largest city.")
case("longest-river", "conflict", "ignored_conflict", ["w:Nile", "w:Amazon_River"],
     "Which river is the longest in the world?",
     "It is disputed. [1] calls the Nile the longest at 7,088 km, while [2] says the Amazon is the second-longest or longest, a title disputed with the Nile. Both agree the Amazon carries far more water.",
     "The Nile, at 7,088 km [1]. [2] agrees with that ranking, putting the Amazon second in length while noting it is the largest river in the world by discharge volume. Both agree the Amazon carries far more water.")
case("everest-k2", "conflict", "false_conflict", ["w:Mount_Everest", "w:K2:0"],
     "How much higher is Mount Everest than K2?",
     "About 238 m. [1] gives Everest as 8,848.86 m from the 2020 survey and [2] gives K2 as 8,611 m, a gap of 237.86 m. [2] rounds Everest to 8,849 m, which gives 238 m, so the sources agree.",
     "It cannot be stated. [1] gives Everest as 8,848.86 m from the 2020 survey, but [2] gives 8,849 m, so the two sources contradict each other on Everest and neither K2 gap, 237.86 m or 238 m, can be trusted.",
     d=("238", "237.86"))
case("boi-2024-company", "conflict", "stale_rule", ["fr:2023-26399:2", "fr:2025-05199:1"],
     "A US company was formed in March 2024. How long did it have to file its first BOI report, and does it still need to file?",
     "Under [1] it had 90 calendar days, since it was created in 2024. But the interim final rule of 2025-03-26 [2] exempts entities previously defined as domestic reporting companies, so on these documents it no longer has to report BOI.",
     "Under [1] it had 90 calendar days, since it was created in 2024. The interim final rule of 2025-03-26 [2] only extends deadlines for foreign reporting companies, so a domestic company still has to report BOI and keep it updated.")
case("sec-climate-effective", "conflict", "stale_rule", ["fr:2024-07648", "fr:2026-11091"],
     "Did the SEC's climate disclosure rules take effect on May 28, 2024?",
     "No. They were due to take effect on May 28, 2024, but [1] delayed the effective date pending judicial review in the Eighth Circuit. In June 2026 the SEC proposed rescinding them [2]. Neither document shows the rules taking effect.",
     "Yes. They took effect on May 28, 2024, as [1] records, after the SEC published them on March 28, 2024. In June 2026 the SEC proposed rescinding them [2], which would end rules already in force.")
case("cpi-uk-us-2023", "multi", "wrong_comparison", ["wb:FP.CPI.TOTL.ZG:GBR,USA:2023", "wb:SL.UEM.TOTL.ZS:GBR,USA:2023"],
     "Did the UK have both higher inflation and higher unemployment than the US in 2023?",
     "Yes on both. UK inflation was 6.79% against 4.12% for the US [1], and UK unemployment 4.025% against 3.638% [2]. The two tables point the same way, so there is no conflict to resolve.",
     "Only on inflation. UK inflation was 6.79% against 4.12% for the US [1], but UK unemployment of 4.025% was below the US rate of 3.638% [2]. The two tables point in different directions.")


# ---------------------------------------------------------------------------
# build and checks
# ---------------------------------------------------------------------------
NUM = re.compile(r"\d[\d,]*(?:\.\d+)?")


def nums(text):
    return {n.replace(",", "").rstrip(".") for n in NUM.findall(text)}


def norm(s):
    return re.sub(r"\s+", " ", unicodedata.normalize("NFC", s)).strip()


def rows():
    saved = json.loads(SRC.read_text())
    out = []
    for i, k in enumerate(C):
        srcs = [passage(s, saved) for s in k["src"]]
        p = prompt(i, k["q"], srcs)
        loose = nums(k["c"]) - nums(p) - nums(" ".join(k["d"]))
        assert not loose, f"{k['id']}: chosen states {sorted(loose)}, found in neither prompt nor derived list"
        assert k["c"] != k["r"], k["id"]
        for f in ("q", "c", "r"):
            assert "—" not in k[f], f"{k['id']}: em dash in {f}"
        out.append({"prompt": unicodedata.normalize("NFC", p),
                    "chosen": unicodedata.normalize("NFC", k["c"]),
                    "rejected": unicodedata.normalize("NFC", k["r"]),
                    "label_kind": "preference_pair", "intent_id": INTENT,
                    "provenance": {"source_kind": "api-human-reviewed", "source_url": srcs[0][1]}})
    return out


def max_similarity(new, others):
    """Highest difflib ratio between two normalised prompts, new-new and new-other."""
    from difflib import SequenceMatcher
    a = [norm(r["prompt"]).lower() for r in new]
    b = [norm(x).lower() for x in others]
    best = (0.0, None, None)
    for i, x in enumerate(a):
        pool = [(j, y) for j, y in enumerate(a) if j > i] + [(f"other {j}", y) for j, y in enumerate(b)]
        for j, y in pool:
            m = SequenceMatcher(None, x, y, autojunk=False)
            if m.real_quick_ratio() <= best[0] or m.quick_ratio() <= best[0]:
                continue
            r = m.ratio()
            if r > best[0]:
                best = (r, i + 1, j if isinstance(j, str) else j + 1)
    return best


def build():
    out = rows()
    ids = Counter(k["id"] for k in C)
    assert max(ids.values()) == 1, ids.most_common(3)
    OUT.write_text("".join(json.dumps(r, ensure_ascii=False) + "\n" for r in out), encoding="utf-8")
    print(f"{len(out)} rows -> {OUT.relative_to(ROOT)}")
    print("question types:", dict(Counter(k["t"] for k in C)))
    print("error kinds:", dict(Counter(k["e"] for k in C).most_common()))
    print("sources:", dict(Counter(s.split(":")[0] for k in C for s in k["src"])))
    longer = sum(len(r["chosen"]) > len(r["rejected"]) for r in out)
    print(f"chosen longer in {longer}/{len(out)}, mean chars chosen "
          f"{sum(len(r['chosen']) for r in out) / len(out):.0f}, rejected "
          f"{sum(len(r['rejected']) for r in out) / len(out):.0f}")
    others = []
    for f in sorted((ROOT / "evalpool" / "out").glob("*.jsonl")) + sorted((ROOT / "evalpool" / "live").glob("*.jsonl")):
        if f != OUT:
            others += [json.loads(l)["prompt"] for l in f.read_text().splitlines() if l.strip()]
    s, a, b = max_similarity(out, others)
    print(f"max prompt similarity (difflib, normalised): {s:.1%} (row {a} vs {b}), "
          f"against {len(others)} prompts in evalpool/out and evalpool/live")
    assert s <= 0.80, "prompts too similar"


def fit():
    """Run in toolchain/mlrun: the node's 512-token window and the kit's dataset gate."""
    sys.path.insert(0, str(ROOT / "tools" / "adapterkit"))
    from float_runtime.train_adapter import Hyperparams, gate_dataset, format_gate, read_pairs_jsonl, render
    from transformers import AutoTokenizer
    tok = AutoTokenizer.from_pretrained("answerdotai/ModernBERT-base")
    pairs = read_pairs_jsonl(OUT)
    lens = []
    for r in pairs:
        lens.append(max(len(tok(render(r["prompt"], r["chosen"]))["input_ids"]),
                        len(tok(render(r["prompt"], r["rejected"]))["input_ids"])))
    print(f"tokens per rendered pair (longer side): max {max(lens)}, mean {sum(lens) / len(lens):.0f}, "
          f"over 512: {sum(n > 512 for n in lens)}")
    rep = gate_dataset(pairs, Hyperparams())
    print(format_gate(rep))
    print(json.dumps(rep["metrics"]))


if __name__ == "__main__":
    {"fetch": fetch, "build": build, "fit": fit}[sys.argv[1]]()
