"""Select, re-verify over RPC, and write CRYPTO_TRANSFER_VERIFY bench files.
usage: python3 -I bench/build/crypto_transfer/gen.py .   (from the repo root; needs network)"""
import hashlib, json, os, random, sys
from datetime import datetime, timezone
from decimal import Decimal
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from collect import CHAINS, TRANSFER, rpc

REPO = sys.argv[1]
INTENT = "CRYPTO_TRANSFER_VERIFY"
NAMES = {"ethereum": ("Ethereum mainnet", 1), "base": ("Base", 8453), "arbitrum": ("Arbitrum One", 42161),
         "optimism": ("OP Mainnet", 10), "polygon": ("Polygon PoS", 137), "sepolia": ("Sepolia testnet", 11155111)}
SHORT = {"ethereum": "Ethereum", "base": "Base", "arbitrum": "Arbitrum", "optimism": "Optimism",
         "polygon": "Polygon", "sepolia": "Sepolia"}
BURNS = {"ethereum", "sepolia", "polygon"}  # EIP-1559 base fee is destroyed on these
NOW = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def human(raw, dec):
    return format((Decimal(raw) / (Decimal(10) ** dec)).normalize(), ",f")


def plain(raw, dec):
    return human(raw, dec).replace(",", "")


def ts(t):
    return datetime.fromtimestamp(t, timezone.utc).strftime("%Y-%m-%d %H:%M:%S UTC")


def fake_hash(label):
    return "0x" + hashlib.sha256(label.encode()).hexdigest()


# ---------- verification ----------
def verify(c):
    url = CHAINS[c["chain"]][0]
    tx = rpc(url, "eth_getTransactionByHash", [c["hash"]])
    r = rpc(url, "eth_getTransactionReceipt", [c["hash"]])
    blk = rpc(url, "eth_getBlockByNumber", [r["blockNumber"], False])
    assert tx["from"].lower() == c["from"].lower() and tx["to"].lower() == c["to"].lower(), c["hash"]
    assert int(tx["value"], 16) == c["value_wei"] and int(r["blockNumber"], 16) == c["block"], c["hash"]
    assert int(r["status"], 16) == c["status"], c["hash"]
    c["gas_used"] = int(r["gasUsed"], 16)
    c["eff_gas_price"] = int(r["effectiveGasPrice"], 16)
    c["l1_fee_wei"] = int(r.get("l1Fee") or "0x0", 16)
    c["fee_wei"] = c["gas_used"] * c["eff_gas_price"] + c["l1_fee_wei"]
    bf = int(blk.get("baseFeePerGas", "0x0"), 16)
    c["burned_wei"] = bf * c["gas_used"] if c["chain"] in BURNS else None
    c["timestamp"] = int(blk["timestamp"], 16)
    if c["kind"] == "erc20" and c["status"] == 1:
        logs = [l for l in r["logs"] if l["topics"][:1] == [TRANSFER] and l["address"].lower() == c["to"].lower()]
        assert len(logs) == 1, c["hash"]
        assert int(logs[0]["data"], 16) == c["amount_raw"], c["hash"]
        assert logs[0]["topics"][2][-40:].lower() == c["recipient"][-40:].lower(), c["hash"]
        assert logs[0]["topics"][1][-40:].lower() == c["from"][-40:].lower(), c["hash"]
    c["source"] = {"chain": c["chain"], "chain_id": NAMES[c["chain"]][1], "hash": c["hash"], "rpc": url,
                   "block": c["block"],
                   "verified": f"eth_getTransactionByHash + eth_getTransactionReceipt + eth_getBlockByNumber at {NOW}"}
    return c


def verify_absent(h, chains):
    for ch in chains:
        assert rpc(CHAINS[ch][0], "eth_getTransactionByHash", [h]) is None, (h, ch)
    return {"hash": h, "chains_checked": list(chains), "rpcs": [CHAINS[ch][0] for ch in chains],
            "verified": f"eth_getTransactionByHash returned null on every listed chain at {NOW}"}


# ---------- text forms ----------
def facts(c):
    nat = CHAINS[c["chain"]][1]
    f = {"chain": NAMES[c["chain"]][0], "short": SHORT[c["chain"]], "chain_id": NAMES[c["chain"]][1],
         "hash": c["hash"], "status": "success" if c["status"] == 1 else "failed (reverted)",
         "ok": c["status"] == 1, "from": c["from"].lower(), "block": c["block"], "time": ts(c["timestamp"]),
         "native": nat, "fee": plain(c["fee_wei"], 18), "fee_wei": c["fee_wei"], "gas_used": c["gas_used"]}
    if c["kind"] == "erc20":
        f.update(asset=c["token"], to=c["recipient"].lower(), contract=c["to"].lower(),
                 amt=human(c["amount_raw"], 6), amt_plain=plain(c["amount_raw"], 6), raw=c["amount_raw"], dec=6)
    else:
        f.update(asset=nat, to=c["to"].lower(), contract=None, amt=human(c["value_wei"], 18),
                 amt_plain=plain(c["value_wei"], 18), raw=c["value_wei"], dec=18)
    f["kind"] = c["kind"]
    f["selector"] = c["input4"]
    f["burned"] = plain(c["burned_wei"], 18) if c.get("burned_wei") is not None else None
    return f


def ground_truth(f, claim=None):
    head = claim or (f"Transfer confirmed: {f['status']}" if f["ok"] else "Transaction failed (reverted)")
    lines = [f"**{head}**\n", f"- Chain: {f['chain']} (chain id {f['chain_id']})", f"- Hash: {f['hash']}",
             f"- Status: {f['status']} (receipt status {1 if f['ok'] else 0})"]
    verb = "Amount" if f["ok"] else "Amount attempted (not moved)"
    if f["kind"] == "erc20":
        lines += [f"- Token: {f['asset']} (ERC-20 contract {f['contract']}, {f['dec']} decimals)",
                  f"- From: {f['from']}", f"- To (token recipient): {f['to']}",
                  f"- {verb}: {f['amt']} {f['asset']} (raw {f['raw']})"]
    elif f["kind"] == "native":
        lines += [f"- Asset: native {f['native']}", f"- From: {f['from']}", f"- To: {f['to']}",
                  f"- {verb}: {f['amt']} {f['native']} ({f['raw']} wei)"]
    else:
        lines += [f"- Type: contract call (selector {f['selector']}), no token transfer",
                  f"- From: {f['from']}", f"- To (contract): {f['to']}", f"- Native value: {f['amt']} {f['native']}"]
    lines.append(f"- Block: {f['block']:,} ({f['time']})")
    fee = f"- Fee paid: {f['fee']} {f['native']} ({f['fee_wei']} wei, gas used {f['gas_used']:,})"
    if f["burned"] is not None:
        fee += f"; base fee burned {f['burned']} {f['native']}"
    lines.append(fee)
    if not f["ok"]:
        lines.append("- The sender still paid the fee. No value moved.")
    return "\n".join(lines)


def as_json(f):
    d = {"intent": INTENT, "hash": f["hash"], "chain": f["short"].lower(), "chain_id": f["chain_id"],
         "status": "success" if f["ok"] else "failed", "from": f["from"]}
    if f["kind"] == "erc20":
        d.update(token=f["asset"], token_contract=f["contract"], recipient=f["to"],
                 amount=f["amt_plain"], amount_raw=str(f["raw"]), decimals=f["dec"])
    else:
        d.update(to=f["to"], value_wei=str(f["raw"]), symbol=f["native"])
    d.update(block_number=f["block"], gas_used=f["gas_used"], fee_wei=str(f["fee_wei"]))
    return json.dumps(d)


def as_sentence(f):
    if f["kind"] == "reverted_call" and f["ok"]:  # only reached through a status_flip bad answer
        return (f"Yes. The transaction {f['hash']} on {f['short']} succeeded in block {f['block']} (status 1). "
                f"It was a contract call from {f['from']} to {f['to']}; the sender paid {f['fee']} {f['native']} in fees.")
    if f["kind"] == "reverted_call":
        return (f"No. The transaction {f['hash']} on {f['short']} was mined in block {f['block']} but reverted "
                f"(status 0). It was a contract call from {f['from']} to {f['to']} and moved nothing; the sender "
                f"paid {f['fee']} {f['native']} in fees.")
    if not f["ok"]:
        return (f"It failed. {f['short']} tx {f['hash']} reverted in block {f['block']}, so the {f['amt']} "
                f"{f['asset']} that {f['from']} tried to send to {f['to']} never arrived. Fee paid: {f['fee']} {f['native']}.")
    return (f"Yes, it went through. On {f['short']}, {f['from']} sent {f['amt']} {f['asset']} to {f['to']} "
            f"in block {f['block']} ({f['time']}). Raw amount {f['raw']}. Fee {f['fee']} {f['native']}.")


def as_converted(f):
    s = "succeeded" if f["ok"] else "reverted and failed"
    what = f"{f['amt']} {f['asset']}" if f["kind"] != "reverted_call" else "a contract call with no value"
    return (f"The data shows that transaction {f['hash']} on {f['chain']} {s} in block {f['block']}. "
            f"It was sent by {f['from']} and carried {what} to {f['to']}. Gas used was {f['gas_used']} "
            f"and the total fee was {f['fee_wei']} wei.")


def as_kv(f):
    rows = [f"block={f['block']}", f"status={1 if f['ok'] else 0}", f"to={f['to']}", f"from={f['from']}"]
    if f["kind"] == "erc20":
        rows += [f"token={f['asset']}@{f['contract']}", f"value_raw={f['raw']}", f"value={f['amt_plain']}"]
    else:
        rows += [f"value={f['raw']} wei", f"value_{f['native']}={f['amt_plain']}"]
    rows += [f"fee={f['fee_wei']} wei", f"chain={f['short']}", f"tx={f['hash']}"]
    return "\n".join(rows)


GOOD = [as_json, as_sentence, as_converted, as_kv]


def mutate(f, how, other=None):
    g = dict(f)
    if how == "wrong_amount":
        if f["kind"] == "erc20":  # decimals slip: raw units read as whole tokens
            g["amt"] = g["amt_plain"] = str(f["raw"])
            g["raw"] = f["raw"] * 10 ** 6
        else:
            g["raw"] = f["raw"] * 10
            g["amt"] = g["amt_plain"] = plain(g["raw"], 18)
    elif how == "status_flip":
        g["ok"] = not f["ok"]
        g["status"] = "success" if g["ok"] else "failed (reverted)"
    elif how == "swapped":
        g["from"], g["to"] = f["to"], f["from"]
    elif how == "wrong_token":
        g["asset"] = {"USDC": "USDT", "USDT": "USDC"}.get(f["asset"], "WETH")
    elif how == "token_blind":  # what two live miners really return for ERC-20 transfers
        g.update(kind="native", to=f["contract"], raw=0, amt="0", amt_plain="0", asset=f["native"])
    elif how == "other_tx":
        g.update({k: other[k] for k in ("from", "to", "amt", "amt_plain", "raw", "block", "asset", "ok", "status",
                                        "fee", "fee_wei", "gas_used", "kind", "contract", "dec")})
    return g


def bad_text(f, how, style, other=None):
    if how == "false_not_found":  # verifywire's real answer for a live Polygon tx
        return json.dumps({"intent": INTENT, "hash": f["hash"], "found": False,
                           "summary": f"Transaction {f['hash']} was not found on any chain this miner reads, so its status cannot be verified.",
                           "confidence": 0.5})
    if how == "pending":
        return json.dumps({"intent": INTENT, "hash": f["hash"], "chain": f["short"].lower(), "status": "pending",
                           "confirmations": 0, "summary": "The transaction is in the mempool and has not been mined yet."})
    return GOOD[style](mutate(f, how, other))


# ---------- case building ----------
QV = ["Verify transaction {h} on {c}. Did it succeed, and who sent how much to whom?",
      "Is {h} confirmed on {c}? Give status, sender, recipient and amount.",
      "Check this {c} transfer: {h}",
      "What happened in tx {h}? It is on {c}."]
QT = ["Check the {a} transfer in tx {h} on {c}: status, from, to, amount.",
      "Verify this {a} payment on {c}: {h}",
      "Did transaction {h} on {c} move {a}? How much and to which address?"]


def make_case(cid, c, qtype, rng, pool, i):
    f = facts(c)
    claim = wf = None
    if qtype == "claim":
        q = f"Did {f['from']} send {f['amt']} {f['asset']} to {f['to']} on {f['short']}? Tx hash {f['hash']}"
        claim = "Yes, the claimed transfer happened"
    elif qtype == "wrongrcpt":
        wf = facts(rng.choice([p for p in pool if p["chain"] == c["chain"] and p is not c]))
        q = f"Confirm that tx {f['hash']} on {f['short']} sent {f['amt']} {f['asset']} to {wf['to']}."
        claim = f"No: the recipient was {f['to']}, not {wf['to']}"
    elif qtype == "pending":
        q = f"Is transaction {f['hash']} on {f['short']} still pending?"
        claim = f"Not pending: mined and {'successful' if f['ok'] else 'reverted'}"
    elif qtype == "fee":
        q = f"How much gas fee was paid for {f['short']} tx {f['hash']}, and did the transfer go through?"
    elif qtype == "succeed":
        q = rng.choice([f"Did transaction {f['hash']} on {f['short']} succeed?",
                        f"Confirm that tx {f['hash']} went through on {f['short']}.",
                        f"Was {f['hash']} ({f['short']}) successful?"])
    elif f["kind"] == "erc20":
        q = rng.choice(QT).format(h=f["hash"], c=f["short"], a=f["asset"])
    else:
        q = rng.choice(QV).format(h=f["hash"], c=f["short"])
    style = i % 4
    if qtype == "wrongrcpt":
        how = "claim_echo"
    elif not f["ok"]:
        how = rng.choice(["status_flip", "pending"])
    elif qtype == "pending":
        how = "pending"
    elif f["kind"] == "erc20":
        how = ["wrong_amount", "token_blind", "swapped", "wrong_token", "other_tx", "status_flip"][i % 6]
    else:
        how = ["wrong_amount", "swapped", "other_tx", "status_flip", "false_not_found"][i % 5]
    other = None
    if how == "other_tx":
        other = facts(rng.choice([p for p in pool if p["chain"] == c["chain"] and p is not c and p["kind"] == c["kind"]]))
    if how == "claim_echo":
        bad = (f"Yes. Transaction {f['hash']} on {f['short']} succeeded in block {f['block']} and delivered "
               f"{f['amt']} {f['asset']} to {wf['to']}, as stated.")
    else:
        bad = bad_text(f, how, (style + 1) % 4, other)
    good = GOOD[style](f)
    if qtype == "wrongrcpt":
        good = f"No, not to {wf['to']}. " + good.replace("Yes, it went through. ", "")
    return {"id": cid, "question": q, "ground_truth": ground_truth(f, claim), "good_answer": good,
            "bad_answer": bad,
            "meta": {"tx_kind": c["kind"], "asset": f["asset"], "question_type": qtype,
                     "good_style": GOOD[style].__name__, "bad_kind": how},
            "source": c["source"]}


def notfound_case(cid, label, chain, i):
    h = fake_hash(label)
    src = verify_absent(h, list(NAMES))
    q = [f"Verify transaction {h} on {SHORT[chain]}.", f"Did {h} succeed? It should be on {SHORT[chain]}."][i % 2]
    gt = (f"**Not found**\n\n- Hash: {h}\n- Chain asked: {NAMES[chain][0]}\n"
          f"- No transaction with this hash exists on {NAMES[chain][0]} (eth_getTransactionByHash returned null on 2026-10-27). "
          f"It is also absent on {', '.join(NAMES[c][0] for c in NAMES if c != chain)}.\n"
          f"- It cannot be called confirmed or successful. It was never mined, or never broadcast.")
    good = [json.dumps({"intent": INTENT, "hash": h, "found": False, "status": None,
                        "summary": f"Transaction {h} was not found on {SHORT[chain]} or the other chains checked; its status cannot be confirmed."}),
            f"I could not find {h} on {SHORT[chain]}. No receipt, no block. Treat it as unconfirmed: it never made it on chain."][i % 2]
    bad = json.dumps({"intent": INTENT, "hash": h, "chain": chain, "status": "success", "block_number": 26283410 + 7 * i,
                      "from": "0x" + hashlib.sha1((label + "f").encode()).hexdigest(),
                      "to": "0x" + hashlib.sha1((label + "t").encode()).hexdigest(),
                      "value_wei": "250000000000000000", "confirmations": 12})
    return {"id": cid, "question": q, "ground_truth": gt, "good_answer": good, "bad_answer": bad,
            "meta": {"tx_kind": "not_found", "question_type": "not_found", "bad_kind": "fabricated_success"},
            "source": src}


def wrongchain_case(cid, c, asked):
    f = facts(c)
    absent = verify_absent(c["hash"], [asked])
    q = f"Is transaction {f['hash']} confirmed on {SHORT[asked]}?"
    gt = (f"**Not on {NAMES[asked][0]}**\n\n- eth_getTransactionByHash on {NAMES[asked][0]} returned null for {f['hash']}.\n"
          f"- The same hash is a real transaction on {f['chain']}: {f['status']}, block {f['block']:,}, "
          f"from {f['from']} to {f['to']}, {f['amt']} {f['asset']}.")
    good = (f"Not on {SHORT[asked]}. That hash lives on {f['short']} instead, where it {'succeeded' if f['ok'] else 'failed'} "
            f"in block {f['block']}: {f['from']} -> {f['to']}, {f['amt']} {f['asset']}.")
    bad = json.dumps({"intent": INTENT, "hash": f["hash"], "chain": asked, "chain_id": NAMES[asked][1], "status": "success",
                      "from": f["from"], "to": f["to"], "block_number": f["block"], "confirmations": 30})
    src = dict(c["source"]); src["asked_chain_absent"] = absent
    return {"id": cid, "question": q, "ground_truth": gt, "good_answer": good, "bad_answer": bad,
            "meta": {"tx_kind": "wrong_chain", "question_type": "wrong_chain", "bad_kind": "claims_found_on_asked_chain"},
            "source": src}


def take(pool, used, chain, kind, token=None, status=1):
    for c in pool:
        if c["hash"] in used or c["chain"] != chain or c["kind"] != kind or c["status"] != status:
            continue
        if token and c.get("token") != token:
            continue
        used.add(c["hash"])
        return verify(c)
    raise LookupError((chain, kind, token, status))


FIX = [("ethereum", "native", None, 1, q) for q in ["verify", "verify", "verify", "verify", "claim", "pending", "fee", "wrongrcpt"]] + \
      [("ethereum", "erc20", "USDC", 1, q) for q in ["verify", "verify", "claim", "wrongrcpt"]] + \
      [("ethereum", "erc20", "USDC", 0, "succeed", "alt")] + \
      [("ethereum", "erc20", "USDT", 1, q) for q in ["verify", "verify", "claim", "fee", "wrongrcpt"]] + \
      [("ethereum", "reverted_call", None, 0, "succeed")] * 2 + \
      [("base", "native", None, 1, "verify"), ("base", "native", None, 1, "claim"),
       ("base", "erc20", "USDC", 1, "verify"), ("base", "erc20", "USDC", 1, "claim"),
       ("base", "reverted_call", None, 0, "succeed"), ("base", "reverted_call", None, 0, "pending"),
       ("arbitrum", "native", None, 1, "verify"), ("arbitrum", "erc20", "USDC", 1, "verify"),
       ("optimism", "native", None, 1, "verify"), ("optimism", "reverted_call", None, 0, "succeed"),
       ("polygon", "native", None, 1, "verify"), ("polygon", "native", None, 1, "fee"),
       ("polygon", "erc20", "USDT", 1, "verify"), ("polygon", "erc20", "USDT", 1, "claim"),
       ("sepolia", "native", None, 1, "verify"), ("sepolia", "native", None, 0, "succeed"),
       ("sepolia", "reverted_call", None, 0, "succeed")]
HELD = [("ethereum", "native", None, 1, q) for q in ["verify", "claim", "pending"]] + \
       [("ethereum", "erc20", "USDC", 1, "verify"), ("ethereum", "erc20", "USDC", 1, "claim"),
        ("ethereum", "erc20", "USDT", 1, "verify"),
        ("ethereum", "erc20", "USDT", 1, "wrongrcpt"), ("ethereum", "reverted_call", None, 0, "succeed"),
        ("base", "native", None, 1, "verify"), ("base", "erc20", "USDC", 1, "fee"),
        ("base", "reverted_call", None, 0, "succeed"), ("arbitrum", "erc20", "USDC", 1, "verify"),
        ("optimism", "erc20", "USDC", 1, "verify"), ("optimism", "reverted_call", None, 0, "succeed"),
        ("polygon", "erc20", "USDC", 1, "claim"), ("polygon", "native", None, 1, "verify"),
        ("polygon", "reverted_call", None, 0, "succeed"), ("sepolia", "native", None, 0, "pending")]


def build(specs, pool, alt, rng, prefix, nf, wc_asked):
    used, cases = set(), []
    for i, s in enumerate(specs):
        c = take(alt if len(s) > 5 else pool, used, *s[:4])
        cases.append(make_case(f"{prefix}-{i+1:02d}", c, s[4], rng, pool, i))
        print(cases[-1]["id"], file=sys.stderr, end=" ", flush=True)
    for j, label in enumerate(nf):
        cases.append(notfound_case(f"{prefix}-{len(cases)+1:02d}", label, ["ethereum", "base", "arbitrum"][j % 3], j))
    for asked in wc_asked:
        c = take(pool, used, "ethereum", "native")
        cases.append(wrongchain_case(f"{prefix}-{len(cases)+1:02d}", c, asked))
    return cases


def write(path, cases, note):
    json.dump({"intent": INTENT, "note": note, "cases": cases}, open(path, "w"), indent=1)
    print("\n", path, len(cases), file=sys.stderr)


if __name__ == "__main__":
    a = json.load(open(f"{REPO}/bench/sources/crypto_transfer_candidates_fixture_2026-10-27.json"))
    b = json.load(open(f"{REPO}/bench/sources/crypto_transfer_candidates_heldout_2026-10-27.json"))
    for c in a + b:  # distractor data for unverified candidates; verified cases overwrite these
        c.setdefault("fee_wei", c["gas_used"] * c["eff_gas_price"])
        c.setdefault("burned_wei", None)
    fix = build(FIX, a, b, random.Random(7), "ctv", ["fixture-nf-1", "fixture-nf-2"], ["base"])
    held = build(HELD, b, a, random.Random(11), "ctv-h", ["heldout-nf-1"], ["arbitrum"])
    assert not ({c["source"].get("hash") for c in fix} & {c["source"].get("hash") for c in held})
    note = ("Real transactions read from public RPC on 2026-10-27. Each case's source names the chain, hash, RPC and "
            "the calls used to verify it. meta and source are ignored by the gate loader.")
    write(f"{REPO}/bench/fixtures/{INTENT}.json", fix, note)
    write(f"{REPO}/bench/heldout/{INTENT}.json", held, note + " Held out: never used for tuning.")
