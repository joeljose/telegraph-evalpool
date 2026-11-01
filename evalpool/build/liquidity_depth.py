#!/usr/bin/env python3
"""Evaluation-pool rows for LIQUIDITY_DEPTH_VERIFY_GENERAL, from real order book snapshots.

    toolchain/run python3 -I evalpool/build/liquidity_depth.py fetch   # about 50 requests, one a second
    toolchain/run python3 -I evalpool/build/liquidity_depth.py build   # deterministic, no network

fetch saves two rounds of public order books, five minutes apart, to
bench/sources/liquidity_2026-11-01.json. build reads only that file and writes
evalpool/out/LIQUIDITY_DEPTH_VERIFY_GENERAL.jsonl. Every figure is computed with
decimal.Decimal from the price and size strings the venue returned.

Each prompt pastes the top levels of one book (two for a venue comparison) and asks
one question. The better answer is the right figure with its method. The worse one
uses the same wording with one realistic error (see ERRORS).
"""
import difflib
import hashlib
import json
import random
import re
import sys
import time
import unicodedata
import urllib.request
from datetime import datetime, timezone
from decimal import ROUND_HALF_UP, Decimal, getcontext
from pathlib import Path

getcontext().prec = 50
ROOT = Path(__file__).resolve().parents[2]
SRC = ROOT / "bench/sources/liquidity_2026-11-01.json"
OUT = ROOT / "evalpool/out/LIQUIDITY_DEPTH_VERIFY_GENERAL.jsonl"
INTENT = "LIQUIDITY_DEPTH_VERIFY_GENERAL"
KEEP = 50          # levels per side kept from books that return the whole ladder
ROUNDS, GAP = 2, 300

# (venue, pair label, url). Pair labels are BASE/QUOTE.
BOOKS = [
    ("Kraken", "BTC/USD", "https://api.kraken.com/0/public/Depth?pair=XBTUSD&count=25"),
    ("Kraken", "ETH/USD", "https://api.kraken.com/0/public/Depth?pair=ETHUSD&count=25"),
    ("Kraken", "SOL/USD", "https://api.kraken.com/0/public/Depth?pair=SOLUSD&count=25"),
    ("Kraken", "USDC/USD", "https://api.kraken.com/0/public/Depth?pair=USDCUSD&count=25"),
    ("Kraken", "USDT/USD", "https://api.kraken.com/0/public/Depth?pair=USDTUSD&count=25"),
    ("Kraken", "EUR/USD", "https://api.kraken.com/0/public/Depth?pair=ZEURZUSD&count=25"),
    ("Kraken", "USDC/EUR", "https://api.kraken.com/0/public/Depth?pair=USDCEUR&count=25"),
    ("Kraken", "USDT/EUR", "https://api.kraken.com/0/public/Depth?pair=USDTEUR&count=25"),
    ("Kraken", "BTC/EUR", "https://api.kraken.com/0/public/Depth?pair=XBTEUR&count=25"),
    ("Coinbase Exchange", "BTC/USD", "https://api.exchange.coinbase.com/products/BTC-USD/book?level=2"),
    ("Coinbase Exchange", "ETH/USD", "https://api.exchange.coinbase.com/products/ETH-USD/book?level=2"),
    ("Coinbase Exchange", "SOL/USD", "https://api.exchange.coinbase.com/products/SOL-USD/book?level=2"),
    ("Coinbase Exchange", "USDT/USD", "https://api.exchange.coinbase.com/products/USDT-USD/book?level=2"),
    ("Coinbase Exchange", "USDT/EUR", "https://api.exchange.coinbase.com/products/USDT-EUR/book?level=2"),
    ("Coinbase Exchange", "BTC/EUR", "https://api.exchange.coinbase.com/products/BTC-EUR/book?level=2"),
    ("Bitstamp", "BTC/USD", "https://www.bitstamp.net/api/v2/order_book/btcusd/"),
    ("Bitstamp", "ETH/USD", "https://www.bitstamp.net/api/v2/order_book/ethusd/"),
    ("Bitstamp", "USDC/USD", "https://www.bitstamp.net/api/v2/order_book/usdcusd/"),
    ("Bitstamp", "USDT/USD", "https://www.bitstamp.net/api/v2/order_book/usdtusd/"),
    ("Bitstamp", "EUR/USD", "https://www.bitstamp.net/api/v2/order_book/eurusd/"),
    ("Bitstamp", "BTC/EUR", "https://www.bitstamp.net/api/v2/order_book/btceur/"),
    ("Gemini", "BTC/USD", "https://api.gemini.com/v1/book/btcusd?limit_bids=25&limit_asks=25"),
    ("Gemini", "ETH/USD", "https://api.gemini.com/v1/book/ethusd?limit_bids=25&limit_asks=25"),
    ("Gemini", "SOL/USD", "https://api.gemini.com/v1/book/solusd?limit_bids=25&limit_asks=25"),
    ("Gemini", "USDT/USD", "https://api.gemini.com/v1/book/usdtusd?limit_bids=25&limit_asks=25"),
]


# ---------------------------------------------------------------------------
# fetch
# ---------------------------------------------------------------------------
def fetch():
    snaps = []
    for rnd in range(1, ROUNDS + 1):
        if rnd > 1:
            time.sleep(GAP)
        for venue, pair, url in BOOKS:
            req = urllib.request.Request(url, headers={"User-Agent": "liquidity-snapshot/1.0",
                                                       "Accept": "application/json"})
            at = datetime.now(timezone.utc)
            try:
                body = urllib.request.urlopen(req, timeout=30).read()
            except Exception as e:  # keep going; a missing book just has no rows
                print(f"round {rnd} {venue} {pair}: {e}", file=sys.stderr)
                time.sleep(1.1)
                continue
            data = json.loads(body)
            book = data["result"][next(iter(data["result"]))] if venue == "Kraken" else data
            full = {s: len(book[s]) for s in ("bids", "asks")}
            for s in ("bids", "asks"):
                book[s] = book[s][:KEEP]
            snaps.append({"round": rnd, "venue": venue, "pair": pair, "url": url,
                          "fetched_at": at.strftime("%Y-%m-%dT%H:%M:%S.%fZ"),
                          "response_bytes": len(body), "response_sha256": hashlib.sha256(body).hexdigest(),
                          "levels_in_response": full, "levels_kept": min(KEEP, max(full.values())),
                          "response": data})
            print(f"round {rnd} {venue:17} {pair:8} {len(body):>8} bytes  bids {full['bids']} asks {full['asks']}")
            time.sleep(1.1)
    SRC.write_text(json.dumps({"note": "Public order books, no key. Books longer than "
                                       f"{KEEP} levels a side are cut to the best {KEEP}; byte count and "
                                       "sha256 are of the full response.",
                               "snapshots": snaps}, indent=1) + "\n", encoding="utf-8")
    print(f"wrote {SRC} ({len(snaps)} books)")


# ---------------------------------------------------------------------------
# books and arithmetic
# ---------------------------------------------------------------------------
D = Decimal
TEN4 = D(10000)


def levels(snap, side):
    r = snap["response"]
    rows = r["result"][next(iter(r["result"]))][side] if snap["venue"] == "Kraken" else r[side]
    out = [(x["price"], x["amount"]) if isinstance(x, dict) else (x[0], x[1]) for x in rows]
    return [(D(p), D(q)) for p, q in out if D(q) > 0]


def dp_of(d):
    """Decimals a value needs once trailing zeros are dropped."""
    t = format(d.normalize(), "f")
    return len(t.split(".")[1]) if "." in t else 0


def show(d):
    """A price or size as the venue sent it, trailing zeros dropped."""
    t = format(d, "f")
    return t.rstrip("0").rstrip(".") if "." in t else t


def q(d, dp):
    return format(d.quantize(D(1).scaleb(-dp), rounding=ROUND_HALF_UP), "f")


class Book:
    def __init__(self, snap):
        self.snap = snap
        self.venue, self.pair, self.url, self.round = snap["venue"], snap["pair"], snap["url"], snap["round"]
        self.base, self.quote = self.pair.split("/")
        self.bids, self.asks = levels(snap, "bids"), levels(snap, "asks")
        self.bids.sort(key=lambda x: -x[0])
        self.asks.sort(key=lambda x: x[0])
        self.time = snap["fetched_at"][:19].replace("T", " ")
        self.bb, self.ba = self.bids[0][0], self.asks[0][0]
        self.mid = (self.bb + self.ba) / 2
        top = self.bids[:8] + self.asks[:8]
        self.pdp = max(dp_of(p) for p, _ in top)
        self.sdp = min(8, max(dp_of(s) for _, s in top))
        self.near_one = D("0.5") < self.mid < D(2)

    def side(self, name):
        return self.bids if name == "bid" else self.asks

    def best(self, name):
        return self.side(name)[0][0]


def walk(lv, size):
    """Take size base units from the levels in order. None if the levels run out."""
    left, fills = size, []
    for p, s in lv:
        t = min(left, s)
        fills.append((p, t))
        left -= t
        if left == 0:
            return fills
    return None


def walk_quote(lv, spend):
    left, fills = spend, []
    for p, s in lv:
        t = min(left / p, s)
        fills.append((p, t))
        left -= t * p
        if left <= 0:
            return fills
    return None


def rounded(lv, dp):
    return [(p.quantize(D(1).scaleb(-dp), rounding=ROUND_HALF_UP), s) for p, s in lv]


def nice(x, lo, hi):
    """A round number in (lo, hi]: two significant figures, then three, else x itself."""
    for sig in (1, 2, 3):
        e = x.adjusted() - sig + 1
        v = x.quantize(D(1).scaleb(e), rounding=ROUND_HALF_UP)
        if lo < v <= hi and v > 0:
            return v.normalize() if v == v.to_integral() else v
    return x


# ---------------------------------------------------------------------------
# solvers: one per question type. Each returns a dict of display strings, so the
# right answer and every wrong one go through the same renderer.
# `m` is the error being simulated (None for the right answer).
# ---------------------------------------------------------------------------
def bps_fields(f, raw_bps, m):
    b = raw_bps
    if m and m[0] == "bps_vs_percent":
        b = b / 100 if m[1] == "low" else b * 100
    f["bps"] = q(b, 2)
    f["pct"] = q(D(f["bps"]) / 100, 4)
    f["_head"] = D(f["bps"])


def solve_spread(bk, p, m):
    bb, ba, dp = bk.bb, bk.ba, bk.pdp
    if m and m[0] == "rounding":
        dp = max(0, bk.pdp - 2)
        bb, ba = (x.quantize(D(1).scaleb(-dp), rounding=ROUND_HALF_UP) for x in (bb, ba))
    mid = (bb + ba) / 2
    lo = mid if m and m[0] == "mid_vs_best" else bb
    sp = ba - lo
    if m and m[0] == "factor_of_ten":
        sp = sp * 10 if m[1] == "high" else sp / 10
    f = {"abs": q(sp, bk.pdp + 1), "mid": q(mid, bk.pdp + 1),
         "bb": q(lo, bk.pdp + 1) if m and m[0] == "mid_vs_best" else show(lo), "ba": show(ba)}
    bps_fields(f, sp / mid * TEN4, m)
    return f


def band_levels(bk, side, x_frac, ref):
    lv = bk.side(side)
    if side == "bid":
        bound = ref * (1 - x_frac)
        return bound, [l for l in lv if l[0] >= bound]
    bound = ref * (1 + x_frac)
    return bound, [l for l in lv if l[0] <= bound]


def solve_depth(bk, p, m):
    side, x_frac = p["side"], p["x_frac"]
    k = m[0] if m else None
    if k == "wrong_side":
        side = "ask" if side == "bid" else "bid"
    if k == "bps_vs_percent":
        x_frac = x_frac * 100 if p["unit"] == "bps" else x_frac / 100
    ref = bk.mid
    if k == "mid_vs_best":
        ref = bk.best(side)
    if k == "rounding":
        ref = ref.quantize(D(1).scaleb(-max(0, bk.pdp - 2)), rounding=ROUND_HALF_UP)
    bound, inc = band_levels(bk, side, x_frac, ref)
    if k == "top_level_only":
        inc = inc[:1]
    if not inc:
        return None
    base = sum(s for _, s in inc)
    quote = sum(px * s for px, s in inc)
    if k == "factor_of_ten":
        f10 = D(10) if m[1] == "high" else D("0.1")
        base, quote = base * f10, quote * f10
    f = {"base": q(base, bk.sdp + (1 if k == "factor_of_ten" else 0)), "quote": q(quote, 2), "n": str(len(inc)),
         "first": show(inc[0][0]), "last": show(inc[-1][0]), "mid": q(bk.mid, bk.pdp + 1),
         "bound": q(bound, bk.pdp + 2), "_head": base, "b_unit": bk.base, "q_unit": bk.quote}
    if k == "base_vs_quote":
        f["base"], f["quote"] = f["quote"], f["base"]
        f["_head"] = D(f["base"])
    return f


def fill_fields(bk, fills, size_base, side, ref_name, m, spend=None):
    k = m[0] if m else None
    cost = sum(px * s for px, s in fills)
    got = sum(s for _, s in fills)
    if k == "base_vs_quote":            # multiplied by the price where it should divide
        got = sum(px * px * s for px, s in fills)
    if k == "factor_of_ten" and spend is None:
        cost = cost * 10 if m[1] == "high" else cost / 10
    if k == "factor_of_ten" and spend is not None:
        got = got * 10 if m[1] == "high" else got / 10
    avg = (spend / got) if spend is not None else (sum(px * s for px, s in fills) / size_base)
    rn = ref_name
    if k == "mid_vs_best":
        rn = "mid" if ref_name != "mid" else ("best ask" if side == "ask" else "best bid")
    ref = bk.mid if rn == "mid" else bk.best(side)
    raw = (avg - ref) / ref * TEN4 if side == "ask" else (ref - avg) / ref * TEN4
    f = {"n": str(len(fills)), "first": show(fills[0][0]), "last": show(fills[-1][0]),
         "avg": q(avg, bk.pdp + 2), "cost": q(cost, 2), "got": q(got, bk.sdp + 1 if k == "factor_of_ten" else bk.sdp),
         "ref": q(ref, bk.pdp + 1) if rn == "mid" else show(ref), "refname": rn}
    bps_fields(f, abs(raw), m)
    return f


def side_levels(bk, side, m):
    k = m[0] if m else None
    if k == "wrong_side":
        side = "ask" if side == "bid" else "bid"
    lv = bk.side(side)
    if k == "rounding":
        lv = rounded(lv, max(0, bk.pdp - 2))
    if k == "top_level_only":
        lv = [(lv[0][0], D(10) ** 30)]
    return side, lv


def solve_walk(bk, p, m):
    side, lv = side_levels(bk, p["side"], m)
    fills = walk(lv, p["size"])
    if fills is None:
        return None
    return fill_fields(bk, fills, p["size"], side, p["ref"], m)


def solve_spend(bk, p, m):
    side, lv = side_levels(bk, "ask", m)
    fills = walk_quote(lv, p["spend"])
    if fills is None:
        return None
    return fill_fields(bk, fills, None, side, p["ref"], m, spend=p["spend"])


def solve_fill(bk, p, m):
    slip = m and m[0] == "factor_of_ten"     # here the decimal slip lands in the slippage figure
    f = solve_walk(bk, p, None if slip else m)
    if f is None:
        return None
    if slip:
        bps_fields(f, D(f["bps"]) * (10 if m[1] == "high" else D("0.1")), None)
    f["limit"] = show(p["limit"])
    f["ok"] = D(f["bps"]) <= p["limit"]
    return f


def solve_venue(bks, p, m):
    k = m[0] if m else None
    dp = max(b.pdp for b in bks) + 2          # one precision for both venues, so a swap shows nothing
    res = []
    for bk in bks:
        _, lv = side_levels(bk, p["side"], m if k != "other_venue" else None)
        fills = walk(lv, p["size"])
        if fills is None:
            return None
        res.append(sum(px * s for px, s in fills))
    if k == "other_venue":            # each venue's figures quoted under the other's name
        res = res[::-1]
    first_wins = res[0] < res[1] if p["side"] == "ask" else res[0] > res[1]
    return {"win": bks[0].venue if first_wins else bks[1].venue, "lose": bks[1].venue if first_wins else bks[0].venue,
            "avg0": q(res[0] / p["size"], dp), "avg1": q(res[1] / p["size"], dp), "diff": q(abs(res[0] - res[1]), 2),
            "_head": first_wins}


SOLVE = {"spread": solve_spread, "depth": solve_depth, "walk": solve_walk, "spend": solve_spend,
         "fill": solve_fill, "venue": solve_venue}
# ---------------------------------------------------------------------------
# answers: three shapes per question type, the same shape on both sides of a pair
# ---------------------------------------------------------------------------
def answer(t, f, p, bk, style):
    B, Q = bk.base, bk.quote
    f = dict(f)
    if t in ("walk", "fill", "venue"):
        f["size"] = show(p["size"])
        f["Verbing"] = "Buying" if p["side"] == "ask" else "Selling"
        f["verb"] = "buy" if p["side"] == "ask" else "sell"
        f["sidew"] = p["side"]
    if t == "spend":
        f["spend"] = show(p["spend"])
    if t == "depth":
        f["X"] = p["xs"]
        f["side"], f["Side"] = p["side"], p["side"].capitalize()
    if t == "fill":
        f["Verdict"] = "Within the limit" if f["ok"] else "Over the limit"
        f["verdict"] = f["Verdict"].lower()
    if t == "venue":
        f["v0"], f["v1"] = p["venues"]
    T = TEMPLATES[t][style]
    return T.format(B=B, Q=Q, **f)


TEMPLATES = {
    "spread": [
        "The spread is {abs} {Q}, which is {bps} bps ({pct}%) of the {mid} mid. Method: best ask {ba} minus best bid {bb}, divided by the mid.",
        "Spread {abs} {Q}, equal to {bps} bps ({pct}%). Best ask {ba} less best bid {bb}, taken over the mid of {mid}.",
        "spread: {abs} {Q}\nspread_bps: {bps} ({pct}%)\nmid: {mid}\nmethod: best ask {ba} minus best bid {bb}, over the mid",
    ],
    "depth": [
        "{Side} depth within {X} of the {mid} mid: {base} {b_unit} across {n} levels, worth {quote} {q_unit}. Method: added the {side} sizes from {first} to {last}; the band edge is {bound}.",
        "{base} {b_unit} ({quote} {q_unit}) sits on the {side} side within {X} of mid. That covers {n} levels, {first} through {last}, with mid {mid} and band edge {bound}.",
        "side: {side}\nband: {X} from mid {mid}, edge {bound}\nlevels: {n} ({first} to {last})\ndepth: {base} {b_unit}\nnotional: {quote} {q_unit}",
    ],
    "walk": [
        "{Verbing} {size} {B} fills across {n} {sidew} levels, {first} to {last}. Average price {avg} {Q}, total {cost} {Q}, slippage {bps} bps ({pct}%) against the {refname} of {ref}. Method: sum of price times size at each level, divided by {size}.",
        "Average fill {avg} {Q} for {size} {B}, {cost} {Q} in total. Slippage versus the {refname} ({ref}) is {bps} bps, or {pct}%. The order takes {n} {sidew} levels from {first} to {last}.",
        "levels_used: {n} ({first} to {last})\naverage_price: {avg} {Q}\ntotal: {cost} {Q}\nreference: {refname} {ref}\nslippage: {bps} bps ({pct}%)",
    ],
    "spend": [
        "{spend} {Q} buys {got} {B} across {n} ask levels ({first} to {last}), an average of {avg} {Q}. Slippage against the {refname} of {ref}: {bps} bps ({pct}%). Method: at each level the {Q} left divided by the price, capped at the level size.",
        "You receive {got} {B} for {spend} {Q}. Average price {avg}, slippage {bps} bps ({pct}%) versus the {refname} {ref}, using {n} ask levels from {first} to {last}.",
        "received: {got} {B}\naverage_price: {avg} {Q}\nlevels_used: {n} ({first} to {last})\nreference: {refname} {ref}\nslippage: {bps} bps ({pct}%)",
    ],
    "fill": [
        "{Verdict}. A {size} {B} market {verb} averages {avg} {Q}, {bps} bps ({pct}%) from the {refname} of {ref}, against a cap of {limit} bps. Method: walked {n} {sidew} levels, {first} to {last}.",
        "Slippage comes to {bps} bps ({pct}%) versus the {refname} {ref}: average {avg} over {n} {sidew} levels ({first} to {last}). Cap {limit} bps, so the answer is {verdict}.",
        "verdict: {verdict}\nslippage: {bps} bps ({pct}%)\nlimit: {limit} bps\naverage_price: {avg} {Q}\nreference: {refname} {ref}\nlevels_used: {n} ({first} to {last})",
    ],
    "venue": [
        "{win} is deeper for this order. {Verbing} {size} {B} averages {avg0} {Q} on {v0} and {avg1} {Q} on {v1}, a gap of {diff} {Q} in favour of {win}. Method: walked each book's {sidew}s for the full size.",
        "Route it to {win}. Average fill {avg0} on {v0} against {avg1} on {v1} for {size} {B}; over the whole order {win} beats {lose} by {diff} {Q}.",
        "better venue: {win}\naverage on {v0}: {avg0} {Q}\naverage on {v1}: {avg1} {Q}\ndifference: {diff} {Q}\nmethod: walked the {sidew}s of both books for {size} {B}",
    ],
}


# ---------------------------------------------------------------------------
# prompts
# ---------------------------------------------------------------------------
HEADERS = [
    "{venue} {pair} order book, snapshot {time} UTC, best {n} levels each side.",
    "Snapshot of the {venue} {pair} book at {time} UTC ({n} levels per side):",
    "What {venue} returned for {pair} at {time} UTC, top {n} bids and asks:",
    "{pair} on {venue}, book pulled {time} UTC. Best {n} levels:",
]
SIDE_HEADERS = [
    "{venue} {pair}, {time} UTC, best {n} {side}s:",
    "{side}s on {venue} ({pair}) at {time} UTC, top {n}:",
    "{venue} book for {pair} pulled {time} UTC, {n} best {side} levels:",
]
CONTEXT = ["", "", "", "Treasury desk question. ", "For an index rebalance: ", "Market-making check. ",
           "Asset manager here. ", "Stablecoin ops question. ", "Execution review: ", "Quick check for a DeFi hedge. "]

QUESTIONS = {
    "spread": [
        "What is the bid-ask spread in {Q} and in basis points of the mid?",
        "How wide is the spread on this book, absolute and in bps?",
        "Give me the spread as a price difference and as bps of mid.",
        "Work out the quoted spread in {Q} and the same figure in bps relative to the mid price.",
        "Is the top of book tight? State the spread in {Q} and bps of the midpoint.",
    ],
    "depth": [
        "How much {B} is resting on the {side} side within {X} of the mid?",
        "What is the {side} depth inside {X} of mid, in {B} and in {Q}?",
        "Sum the {side} liquidity within {X} of the mid price. How many {B} is that, and what is it worth in {Q}?",
        "I need the depth within {X} of mid on the {side} side only, base and notional.",
        "Measure {side}-side depth out to {X} from the midpoint.",
    ],
    "walk": [
        "If I market {verb} {size} {B} into this book, what average price do I get and what is the slippage versus the {ref}?",
        "Estimate the fill for a {size} {B} market {verb}: average price, total {Q}, and slippage in bps against the {ref}.",
        "A client wants to {verb} {size} {B} now. Walk the book: average fill and slippage from the {ref}?",
        "What would a {size} {B} market {verb} average here, and how many bps of slippage is that relative to the {ref}?",
        "Price impact check: {verb} {size} {B} at market. Give the average price, the total and the slippage versus the {ref}.",
    ],
    "spend": [
        "How much {B} does {spend} {Q} buy at market on this book, and what is the slippage against the {ref}?",
        "I want to spend {spend} {Q} on {B} with a market order. Size received, average price, slippage vs the {ref}?",
        "Walk the asks for a {spend} {Q} market buy. What quantity fills, at what average price, and how far from the {ref} in bps?",
        "Convert {spend} {Q} into {B} at market here. How many {B} do I end up with and what is the slippage relative to the {ref}?",
    ],
    "fill": [
        "Can a market {verb} of {size} {B} fill with at most {limit} bps of slippage against the {ref}?",
        "My limit is {limit} bps slippage from the {ref}. Does a {size} {B} {verb} stay inside it?",
        "Check whether {size} {B} can be {verbed} at market within {limit} bps of the {ref}.",
        "Risk caps slippage at {limit} bps versus the {ref}. Is a {size} {B} market {verb} inside that on this book?",
    ],
    "venue": [
        "Which venue is deeper for a {size} {B} market {verb}, {v0} or {v1}? Compare average fill prices.",
        "Where should I route a {verb} of {size} {B}: {v0} or {v1}? Use the books below.",
        "Compare {v0} and {v1} for a {size} {B} market {verb}. Which gives the better average price, and by how much in total?",
        "Same {B} order, two venues. For a {size} {B} {verb} at market, is {v0} or {v1} the deeper book?",
    ],
}


def excerpt(bk, n, fmt):
    bids, asks = bk.bids[:n], bk.asks[:n]
    B, Q = bk.base, bk.quote
    if fmt == 0:
        return (f"Asks (price {Q}, size {B}):\n" + "\n".join(f"{show(p)}  {show(s)}" for p, s in asks)
                + f"\nBids (price {Q}, size {B}):\n" + "\n".join(f"{show(p)}  {show(s)}" for p, s in bids))
    if fmt == 1:
        return (f"price {Q} | size {B} | side\n" + "\n".join(f"{show(p)} | {show(s)} | ask" for p, s in asks[::-1])
                + "\n" + "\n".join(f"{show(p)} | {show(s)} | bid" for p, s in bids))
    if fmt == 2:
        return (f"side,price_{Q.lower()},size_{B.lower()}\n" + "\n".join(f"bid,{show(p)},{show(s)}" for p, s in bids)
                + "\n" + "\n".join(f"ask,{show(p)},{show(s)}" for p, s in asks))
    return (f"Bids ({Q} x {B}): " + ", ".join(f"{show(p)} x {show(s)}" for p, s in bids)
            + f"\nAsks ({Q} x {B}): " + ", ".join(f"{show(p)} x {show(s)}" for p, s in asks))


def side_excerpt(bk, side, n, h, fmt):
    lv = bk.side(side)[:n]
    head = SIDE_HEADERS[h].format(venue=bk.venue, pair=bk.pair, time=bk.time, n=n, side=side)
    head = head[0].upper() + head[1:]
    if fmt % 2 == 0:
        body = "\n".join(f"{show(p)}  {show(s)}" for p, s in lv)
        return f"{head}\n(price {bk.quote}, size {bk.base})\n{body}"
    return f"{head} " + ", ".join(f"{show(p)} x {show(s)}" for p, s in lv)


def prompt_variants(t, p, bks, n):
    """Every wording of one question, as (prompt text) strings."""
    bk = bks[0]
    fill = dict(B=bk.base, Q=bk.quote, side=p.get("side"), X=p.get("xs"),
                size=show(p["size"]) if "size" in p else None, spend=show(p["spend"]) if "spend" in p else None,
                limit=show(p["limit"]) if "limit" in p else None, ref=p.get("ref"))
    if t in ("walk", "fill", "venue"):
        fill["verb"] = "buy" if p["side"] == "ask" else "sell"
        fill["verbed"] = "bought" if p["side"] == "ask" else "sold"
    if t == "venue":
        fill["v0"], fill["v1"] = p["venues"]
    out = []
    for qi, qt in enumerate(QUESTIONS[t]):
        question = qt.format(**fill)
        for ci, ctx in enumerate(CONTEXT):
            for h in range(len(HEADERS) if t != "venue" else len(SIDE_HEADERS)):
                for fmt in range(4):
                    if t == "venue":
                        ex = "\n\n".join(side_excerpt(b, p["side"], n, (h + i) % len(SIDE_HEADERS), fmt) for i, b in enumerate(bks))
                    else:
                        ex = HEADERS[h].format(venue=bk.venue, pair=bk.pair, time=bk.time, n=n) + "\n" + excerpt(bk, n, fmt)
                    q_first = (qi + ci + h + fmt) % 2 == 0
                    out.append(f"{ctx}{question}\n\n{ex}" if q_first else f"{ex}\n\n{ctx}{question}")
    return out


def snorm(s):
    return re.sub(r"\s+", " ", unicodedata.normalize("NFC", s)).strip().lower()


def similarity(a, b):
    return difflib.SequenceMatcher(None, a, b, autojunk=False).ratio()


# ---------------------------------------------------------------------------
# errors
# ---------------------------------------------------------------------------
ERRORS = {
    "spread": ["mid_vs_best", "bps_vs_percent", "factor_of_ten", "rounding", "other_venue", "stale_snapshot"],
    "depth": ["wrong_side", "top_level_only", "mid_vs_best", "bps_vs_percent", "base_vs_quote", "factor_of_ten",
              "rounding", "other_venue", "stale_snapshot"],
    "walk": ["wrong_side", "top_level_only", "mid_vs_best", "bps_vs_percent", "factor_of_ten", "rounding",
             "other_venue", "stale_snapshot"],
    "spend": ["wrong_side", "top_level_only", "mid_vs_best", "bps_vs_percent", "base_vs_quote", "factor_of_ten",
              "rounding", "other_venue", "stale_snapshot"],
    "fill": ["wrong_side", "top_level_only", "mid_vs_best", "bps_vs_percent", "factor_of_ten", "rounding",
             "other_venue", "stale_snapshot"],
    "venue": ["other_venue", "top_level_only", "wrong_side", "rounding", "stale_snapshot"],
}
DIRECTED = {"bps_vs_percent", "factor_of_ten"}
COUNTS = {"spread": 12, "depth": 18, "walk": 18, "spend": 8, "fill": 14, "venue": 10}


def solve(t, bks, p, m):
    return SOLVE[t](bks if t == "venue" else bks[0], p, m)


def wrong(t, kind, d, p, bks, idx, rng):
    bk = bks[0]
    if kind == "stale_snapshot":
        if bk.round == 1:
            return None
        old = [idx.get((1, b.venue, b.pair)) for b in bks]
        return None if None in old else solve(t, old, p, None)
    if kind == "other_venue" and t != "venue":
        others = sorted(v for (r, v, pr) in idx if r == bk.round and pr == bk.pair and v != bk.venue)
        if not others:
            return None
        return solve(t, [idx[(bk.round, rng.choice(others), bk.pair)]], p, None)
    if kind == "base_vs_quote" and not bk.near_one:
        return None
    return solve(t, bks, p, (kind, d))


# ---------------------------------------------------------------------------
# question parameters
# ---------------------------------------------------------------------------
BPS = [1, 2, 3, 5, 8, 10, 15, 20, 25, 30, 40, 50, 75, 100, 150, 200, 300, 500]
PCT = ["0.01", "0.02", "0.05", "0.1", "0.15", "0.2", "0.25", "0.3", "0.5", "1", "2", "3"]


def depth_params(bk, n, rng):
    side = rng.choice(["bid", "ask"])
    units = ["bps", "pct"] if rng.random() < 0.5 else ["pct", "bps"]
    for unit in units:
        opts = []
        for x in (BPS if unit == "bps" else PCT):
            frac = D(x) / (TEN4 if unit == "bps" else 100)
            bound, inc = band_levels(bk, side, frac, bk.mid)
            k = len([l for l in inc if l in bk.side(side)[:n]])
            gap = abs(bound - bk.mid)
            clear = all(abs(px - bound) > gap / 10 for px, _ in bk.side(side)[:n])
            if 2 <= k <= n - 1 and len(inc) == k and clear:
                opts.append((x, frac))
        if opts:
            x, frac = rng.choice(opts)
            return {"side": side, "x_frac": frac, "unit": unit, "xs": f"{x} bps" if unit == "bps" else f"{x}%"}
    return None


def size_for(lv, n, rng, quote=False):
    amt = [px * s if quote else s for px, s in lv[:n]]
    cum = [sum(amt[:i + 1]) for i in range(len(amt))]
    k = rng.randint(2, min(4, n - 1))
    lo, hi = cum[k - 2], cum[k - 1]
    return nice(lo + D(str(rng.uniform(0.3, 0.9))) * (hi - lo), lo, hi)


def ref_name(rng, side):
    return "mid" if rng.random() < 0.5 else ("best ask" if side == "ask" else "best bid")


def params(t, bks, n, rng, want_ok):
    bk = bks[0]
    if t == "spread":
        return {} if bk.ba > bk.bb else None
    if t == "depth":
        return depth_params(bk, n, rng)
    if t == "spend":
        return {"spend": size_for(bk.asks, n, rng, quote=True), "ref": ref_name(rng, "ask")}
    side = rng.choice(["bid", "ask"])
    if t in ("walk", "fill"):
        p = {"side": side, "size": size_for(bk.side(side), n, rng), "ref": ref_name(rng, side)}
        if t == "fill":
            s = D(solve_walk(bk, p, None)["bps"])
            if s <= 0:
                return None
            x, lo, hi = (s * D("1.6"), s * D("1.25"), s * D("2.5")) if want_ok else (s * D("0.55"), s * D("0.3"), s * D("0.8"))
            p["limit"] = nice(x, lo, hi)
        return p
    # venue: a size both books can fill from the levels shown
    cums = [sum(s for _, s in b.side(side)[:n - 1]) for b in bks]
    tops = [b.side(side)[0][1] for b in bks]
    hi, lo = min(cums), min(max(tops), min(cums) / 2)
    return {"side": side, "size": nice((lo + hi) / 2, lo, hi), "venues": [b.venue for b in bks]}


def fits(t, f, p, bks, n):
    """The right answer must come from the levels in the excerpt alone."""
    if f is None:
        return False
    if t in ("walk", "fill", "spend"):
        return int(f["n"]) <= n - 1
    if t == "venue":
        return all(int(solve_walk(b, {"size": p["size"], "side": p["side"], "ref": "mid"}, None)["n"]) <= n - 1
                   for b in bks)
    return True


# ---------------------------------------------------------------------------
# build
# ---------------------------------------------------------------------------
def existing_prompts():
    out = []
    for path in sorted((ROOT / "evalpool/out").glob("*.jsonl")) + sorted((ROOT / "evalpool/live").glob("*.jsonl")):
        if path.name.startswith(INTENT):
            continue
        out += [snorm(json.loads(l)["prompt"]) for l in path.read_text(encoding="utf-8").splitlines() if l.strip()]
    return out


def build():
    rng = random.Random(20261101)
    books = [Book(s) for s in json.loads(SRC.read_text(encoding="utf-8"))["snapshots"]]
    idx = {(b.round, b.venue, b.pair): b for b in books}
    cycles = {r: [b for b in books if b.round == r] for r in (1, 2)}
    for r in cycles:
        rng.shuffle(cycles[r])
    pos = {1: 0, 2: 0}
    types = [t for t, c in COUNTS.items() for _ in range(c)]
    rng.shuffle(types)
    used, dirs, ok_bal, rows, meta, prompts = {}, {}, [0, 0], [], [], []
    seen_q = set()
    for t in types:
        for attempt in range(200):
            r = 2 if rng.random() < 0.7 else 1
            bk = cycles[r][pos[r] % len(cycles[r])]
            pos[r] += 1
            bks = [bk]
            if t == "venue":
                others = sorted(v for (rr, v, pr) in idx if rr == r and pr == bk.pair and v != bk.venue)
                if not others:
                    continue
                bks.append(idx[(r, rng.choice(others), bk.pair)])
            n = rng.choice([5, 6, 6, 6, 7, 8]) if t != "venue" else rng.choice([5, 6, 7])
            want_ok = ok_bal[0] <= ok_bal[1]
            p = params(t, bks, n, rng, want_ok)
            if p is None:
                continue
            good = solve(t, bks, p, None)
            if not fits(t, good, p, bks, n):
                continue
            key = (t, bk.round, bk.venue, bk.pair, json.dumps({k: str(v) for k, v in p.items()}))
            if key in seen_q:
                continue
            style = len(rows) % 3
            chosen = answer(t, good, p, bks[0], style)
            cands = []
            for kind in ERRORS[t]:
                for d in (["high", "low"] if kind in DIRECTED and t != "depth" else [None]):
                    bad = wrong(t, kind, d, p, bks, idx, random.Random(len(rows)))
                    if bad is None:
                        continue
                    rej = answer(t, bad, p, bks[0], style)
                    if snorm(rej) == snorm(chosen):
                        continue
                    flip = (bad["ok"] != good["ok"]) if t == "fill" else (bad["_head"] != good["_head"]) if t == "venue" else None
                    cands.append((kind, d, bad, rej, flip))
            if t in ("fill", "venue") and any(c[4] for c in cands):
                cands = [c for c in cands if c[4]]
            if not cands:
                continue
            low = min(used.get(c[0], 0) for c in cands)
            pick = [c for c in cands if used.get(c[0], 0) == low]
            dl = min(dirs.get((c[0], c[1]), 0) for c in pick)
            pick = [c for c in pick if dirs.get((c[0], c[1]), 0) == dl]
            kind, d, bad, rej, flip = rng.choice(pick)
            break
        else:
            sys.exit(f"could not place a {t} question")
        seen_q.add(key)
        used[kind] = used.get(kind, 0) + 1
        dirs[(kind, d)] = dirs.get((kind, d), 0) + 1
        if t == "fill":
            ok_bal[0 if good["ok"] else 1] += 1
        variants = rng.sample(prompt_variants(t, p, bks, n), 24)
        best, best_s = None, 2.0
        for v in variants:
            nv, worst = snorm(v), 0.0
            for o in prompts:
                m_ = difflib.SequenceMatcher(None, nv, o, autojunk=False)
                if m_.real_quick_ratio() > worst and m_.quick_ratio() > worst:
                    worst = max(worst, m_.ratio())
                if worst >= best_s:
                    break
            if worst < best_s:
                best, best_s = v, worst
        prompts.append(snorm(best))
        if t in ("fill", "venue"):
            how = "verdict flipped" if flip else "verdict same, figures wrong"
        else:
            how = "too high" if bad["_head"] > good["_head"] else "too low" if bad["_head"] < good["_head"] else "headline same"
        meta.append({"type": t, "error": kind, "direction": how, "venue": bk.venue, "pair": bk.pair,
                     "round": bk.round, "levels": n, "style": style})
        rows.append({"prompt": best, "chosen": chosen, "rejected": rej, "label_kind": "preference_pair",
                     "intent_id": INTENT, "provenance": {"source_kind": "api-human-reviewed", "source_url": bks[0].url}})
    with OUT.open("w", encoding="utf-8", newline="\n") as fh:
        for row in rows:
            row = {k: unicodedata.normalize("NFC", v) if isinstance(v, str) else v for k, v in row.items()}
            fh.write(json.dumps(row, ensure_ascii=False) + "\n")
    report(rows, meta, prompts)


def report(rows, meta, prompts):
    from collections import Counter
    print(f"wrote {OUT} ({len(rows)} rows)")
    for name in ("type", "error", "venue", "pair", "round", "levels", "style"):
        print(f"{name}: " + ", ".join(f"{k} {v}" for k, v in sorted(Counter(str(m[name]) for m in meta).items())))
    print("error and direction:")
    for (e, h), c in sorted(Counter((m["error"], m["direction"]) for m in meta).items()):
        print(f"  {e:16} {h:28} {c}")
    ok = Counter(("within" if "within the limit" in r["chosen"].lower() else "over")
                 for r, m in zip(rows, meta) if m["type"] == "fill")
    print("fill verdicts in chosen:", dict(ok))
    worst = (0.0, 0, 0)
    for i in range(len(prompts)):
        for j in range(i + 1, len(prompts)):
            s = similarity(prompts[i], prompts[j])
            if s > worst[0]:
                worst = (s, i + 1, j + 1)
    print(f"max prompt similarity within file (difflib, autojunk off): {worst[0]:.1%} rows {worst[1]} and {worst[2]}")
    ext = existing_prompts()
    w2 = (0.0, 0)
    for i, a in enumerate(prompts):
        for b in ext:
            m_ = difflib.SequenceMatcher(None, a, b, autojunk=False)
            if m_.real_quick_ratio() > w2[0] and m_.quick_ratio() > w2[0]:
                w2 = max(w2, (m_.ratio(), i + 1))
    print(f"max similarity against {len(ext)} prompts in evalpool/out and evalpool/live: {w2[0]:.1%} (row {w2[1]})")


if __name__ == "__main__":
    {"fetch": fetch, "build": build}[sys.argv[1]]()
