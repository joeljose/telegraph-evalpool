"""Check truth sources and build the upload files.

For each source in sources/<INTENT>/*.json:
  1. the node's documented refusal rules (auth none, public https host, an endpoint that
     lists the intent, endpoint keys from the closed set, under 32 KB and 32 endpoints);
  2. a live call for each sample question below, built the way the intent_mapping says,
     reading every mapped output path, and comparing the scored field to the expected value.
Then it writes out/<INTENT>.truth.jsonl, one {"label_kind":"truth_source","source":{...}} row
per source, ready for evalpool/upload.

Run: toolchain/run python3 -I evalpool/truth/check.py [INTENT ...]   (needs network)
"""
import json, pathlib, re, sys, urllib.parse, urllib.request

HERE = pathlib.Path(__file__).resolve().parent
ENDPOINT_KEYS = {"path", "external_path", "method", "description", "intents", "params",
                 "endpoint_base_url", "content_type", "multipart_fields", "param_map"}
TOP_KEYS = {"version", "kind", "id", "slug", "protocol", "name", "description", "base_url",
            "input_schema", "output_schema", "intent_mapping", "polling", "cache_ttl_sec",
            "rate_limit_per_sec", "circuit_threshold", "circuit_cooldown_seconds", "auth",
            "endpoints", "semantics", "docs", "on_chain", "limitations"}

# What the node's request builder would fill from each question. The expected value is
# what we read by hand on the source's website for the same thing.
# Lat/lon are what a reader of the place name would write; the node's extraction model fills them.
SAMPLES = {
    "CORPORATE_REGISTRY_LOOKUP_GENERAL": [
        ({"legal_name": "Tesla, Inc.", "country": "US", "page_size": 1, "lei": "54930043XZGB27CTOV49"}, "active", "ACTIVE"),
        ({"legal_name": "Northern Rock Limited", "country": "GB", "page_size": 1, "lei": "2138007SOIASKT5B1A91"}, "active", "INACTIVE"),
        ({"legal_name": "Equinor ASA", "country": "NO", "page_size": 1, "lei": "OW6OFBNCKXC4US5C7523"}, "active", "ACTIVE"),
    ],
    "LIQUIDITY_DEPTH_VERIFY_GENERAL": [
        # Uniswap v3 WETH/USDC 0.05% on Ethereum
        ({"network": "eth", "address": "0x88e6a0c2ddd26feeb64f039a2c41296fcb3f5640",
          "chainId": "ethereum", "pairAddress": "0x88e6a0c2ddd26feeb64f039a2c41296fcb3f5640"},
         "liquidity_usd", None),
        # Aerodrome WETH/USDC on Base
        ({"network": "base", "address": "0xcdac0d6c6c59727a65f871236188350531885c43",
          "chainId": "base", "pairAddress": "0xcdac0d6c6c59727a65f871236188350531885c43"},
         "liquidity_usd", None),
    ],
    "WEATHER_FORECAST_VERIFY_GENERAL": [
        ({"station": "EGLL", "network": "GB__ASOS", "date": "2026-10-20",
          "latitude": 51.51, "longitude": -0.13, "start_date": "2026-10-20", "end_date": "2026-10-20",
          "daily": "temperature_2m_max,temperature_2m_min,precipitation_sum", "timezone": "auto"},
         "temp_max_c", None),
        ({"station": "LGA", "network": "NY_ASOS", "date": "2026-10-15",
          "latitude": 40.71, "longitude": -74.01, "start_date": "2026-10-15", "end_date": "2026-10-15",
          "daily": "temperature_2m_max,temperature_2m_min,precipitation_sum", "timezone": "auto"},
         "temp_max_c", None),
    ],
}


def rules(src, intent):
    errs = []
    for k, v in src.get("input_schema", {}).get("properties", {}).items():
        if "pattern" in v and re.fullmatch(v["pattern"], "Tesla, Inc."):
            errs.append(f"pattern for {k} admits a company name")
    raw = json.dumps(src)
    if len(raw.encode()) > 32 * 1024: errs.append("over 32 KB")
    if set(src) - TOP_KEYS: errs.append(f"unknown top-level keys {set(src) - TOP_KEYS}")
    for k in ("version", "kind", "id", "slug", "name", "base_url"):
        if k not in src: errs.append(f"{k} is required")
    if src.get("auth", {}).get("type") != "none" or set(src.get("auth", {})) - {"type"}:
        errs.append("auth must be exactly {type: none}")
    u = urllib.parse.urlparse(src.get("base_url", ""))
    if u.scheme != "https" or not u.hostname or "@" in u.netloc or u.hostname in ("localhost",) \
            or u.hostname.endswith((".local", ".internal")):
        errs.append("base_url must be public https")
    eps = src.get("endpoints", [])
    if not eps or len(eps) > 32: errs.append("1 to 32 endpoints")
    for e in eps:
        if set(e) - ENDPOINT_KEYS: errs.append(f"endpoint keys not allowed: {set(e) - ENDPOINT_KEYS}")
        for k in ("path", "external_path", "method", "description"):
            if k not in e: errs.append(f"endpoint {k} is required")
        if "://" in e.get("external_path", ""): errs.append("external_path must be a path")
    if not any(intent in e.get("intents", []) or "*" in e.get("intents", []) for e in eps):
        errs.append("no endpoint lists the intent")
    if intent not in src.get("semantics", {}).get("supported_intents", []):
        errs.append("semantics.supported_intents must list the intent")
    m = src.get("intent_mapping", {}).get(intent)
    if not m: errs.append("no intent_mapping for the intent")
    elif m["endpoint"] not in {e["path"] for e in eps}: errs.append("intent_mapping endpoint not declared")
    return errs


def build_url(src, ep, values):
    path = ep["external_path"]
    query = {}
    params = ep.get("params", {})
    rename = ep.get("param_map", {})
    for where in ("path", "query"):
        for grp in params.get(where, {}).values():
            for p in grp:
                if p["name"] not in values: continue
                v = values[p["name"]]
                if where == "path": path = path.replace("{" + p["name"] + "}", urllib.parse.quote(str(v)))
                else: query[rename.get(p["name"], p["name"])] = v
    url = (ep.get("endpoint_base_url") or src["base_url"]).rstrip("/") + path
    return url + ("?" + urllib.parse.urlencode(query) if query else "")


def get_path(doc, path):
    for part in path.split("."):
        doc = doc[int(part)] if isinstance(doc, list) else doc[part]
    return doc


def live(src, intent):
    m = src["intent_mapping"][intent]
    ep = next(e for e in src["endpoints"] if e["path"] == m["endpoint"])
    names = {p["name"] for g in ep.get("params", {}).values() for grp in g.values() for p in grp}
    out, ok = [], True
    pats = {k: v["pattern"] for k, v in src.get("input_schema", {}).get("properties", {}).items() if "pattern" in v}
    if not SAMPLES.get(intent):  # a pass with nothing called would mean nothing
        return False, [f"    FAIL no sample questions for {intent}: add two or three with known answers to SAMPLES in this file"]
    for values, field, expected in SAMPLES[intent]:
        bad = [k for k, pat in pats.items() if k in values and not re.fullmatch(pat, str(values[k]))]
        if bad:  # the node drops or refuses a value that fails its pattern
            ok = False; out.append(f"    FAIL pattern rejects sample {bad}"); continue
        url = build_url(src, ep, {k: v for k, v in values.items() if k in names})
        try:
            req = urllib.request.Request(url, headers={"User-Agent": "evalpool-truth-check"})
            with urllib.request.urlopen(req, timeout=20) as r:
                body = r.read()
            if len(body) > 1 << 20: raise ValueError("answer over 1 MB")
            doc = json.loads(body)
            got = {f: get_path(doc, spec["path"]) for f, spec in m["output"].items()}
            val = got[field]
            if expected is not None and str(val) != expected: raise ValueError(f"expected {expected}, got {val}")
            if expected is None: float(val)  # numeric field must parse
            out.append(f"    ok   {field}={val}  {url}")
        except Exception as e:  # report and keep going
            ok = False
            out.append(f"    FAIL {e!r}  {url}")
    return ok, out


def main():
    bad = 0
    (HERE / "out").mkdir(exist_ok=True)
    only = sys.argv[1:]  # optional: intents to check; default all
    for d in sorted((HERE / "sources").iterdir()):
        intent, rows = d.name, []
        if only and intent not in only: continue
        for f in sorted(d.glob("*.json")):
            src = json.loads(f.read_text())
            errs = rules(src, intent)
            ok, lines = (False, []) if errs else live(src, intent)
            print(f"{intent} {f.name}: {'pass' if ok else 'FAIL'}")
            for e in errs: print("    rule:", e)
            print("\n".join(lines))
            if ok: rows.append({"label_kind": "truth_source", "source": src})
            else: bad += 1
        (HERE / "out" / f"{intent}.truth.jsonl").write_text(
            "".join(json.dumps(r, separators=(",", ":"), ensure_ascii=False) + "\n" for r in rows))
        print(f"== {intent}: {len(rows)} sources written")
    sys.exit(1 if bad else 0)


if __name__ == "__main__":
    main()
