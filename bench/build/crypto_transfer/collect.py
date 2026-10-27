"""Collect real transfer candidates from public RPCs. Read-only JSON-RPC.
usage: python3 -I collect.py OUT.json DEPTH  (DEPTH = blocks behind head)
The 2026-10-27 pools were collected with publicnode endpoints for every chain; Arbitrum, Optimism, Base
and Polygon were later switched to the URLs below because publicnode refuses older lookups without a token."""
import json, sys, time, urllib.request

UA = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36"
CHAINS = {
    "ethereum": ("https://ethereum-rpc.publicnode.com", "ETH", {
        "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48": ("USDC", 6),
        "0xdac17f958d2ee523a2206206994597c13d831ec7": ("USDT", 6)}),
    "base": ("https://mainnet.base.org", "ETH", {
        "0x833589fcd6edb6e08f4c7c32d4f71b54bda02913": ("USDC", 6),
        "0xfde4c96c8593536e31f229ea8f37b2ada2699bb2": ("USDT", 6)}),
    "arbitrum": ("https://arb1.arbitrum.io/rpc", "ETH", {
        "0xaf88d065e77c8cc2239327c5edb3a432268e5831": ("USDC", 6),
        "0xfd086bc7cd5c481dcc9c85ebe478a1c0b69fcbb9": ("USDT", 6)}),
    "optimism": ("https://mainnet.optimism.io", "ETH", {
        "0x0b2c639c533813f4aa9d7837caf62653d097ff85": ("USDC", 6),
        "0x94b008aa00579c1307b0ef2c499ad98a8ce58e58": ("USDT", 6)}),
    "polygon": ("https://polygon.drpc.org", "POL", {
        "0x3c499c542cef5e3811e1192ce70d8cc03d5c3359": ("USDC", 6),
        "0xc2132d05d31c914a87c6611c10748aeb04b58e8f": ("USDT", 6)}),
    "sepolia": ("https://ethereum-sepolia-rpc.publicnode.com", "SepoliaETH", {}),
    "base-sepolia": ("https://sepolia.base.org", "SepoliaETH", {}),
}
TRANSFER = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"


def rpc(url, method, params):
    body = json.dumps({"jsonrpc": "2.0", "id": 1, "method": method, "params": params}).encode()
    req = urllib.request.Request(url, body, {"Content-Type": "application/json", "User-Agent": UA})
    for attempt in range(4):
        try:
            with urllib.request.urlopen(req, timeout=60) as r:
                out = json.load(r)
            time.sleep(1.0)  # polite
            if "error" in out:
                raise RuntimeError(out["error"])
            return out["result"]
        except Exception as e:
            err = e
            print("rpc retry", url, method, e, file=sys.stderr)
            time.sleep(10 * (attempt + 1))
    raise err


def collect(name, depth, nblocks=2):
    url, native, tokens = CHAINS[name]
    head = int(rpc(url, "eth_blockNumber", []), 16)
    out = []
    for n in range(head - depth, head - depth + nblocks):
        blk = rpc(url, "eth_getBlockByNumber", [hex(n), True])
        rcpts = {r["transactionHash"]: r for r in rpc(url, "eth_getBlockReceipts", [hex(n)])}
        for tx in blk["transactions"]:
            r = rcpts.get(tx["hash"])
            if not r or not tx.get("to"):
                continue
            to = tx["to"].lower()
            c = {"chain": name, "rpc": url, "hash": tx["hash"], "block": n,
                 "timestamp": int(blk["timestamp"], 16), "status": int(r["status"], 16),
                 "from": tx["from"], "to": tx["to"], "value_wei": int(tx["value"], 16),
                 "native": native, "gas_used": int(r["gasUsed"], 16),
                 "eff_gas_price": int(r.get("effectiveGasPrice", "0x0"), 16),
                 "input4": tx["input"][:10]}
            if tx["input"] == "0x" and c["value_wei"] > 0:
                c["kind"] = "native"
            elif to in tokens and tx["input"].startswith("0xa9059cbb"):
                c["kind"] = "erc20"
                c["token"], c["decimals"] = tokens[to]
                c["token_contract"] = tx["to"]
                c["recipient"] = "0x" + tx["input"][34:74]
                c["amount_raw"] = int(tx["input"][74:138], 16)
                logs = [l for l in r["logs"] if l["topics"] and l["topics"][0] == TRANSFER and l["address"].lower() == to]
                c["log_count"] = len(logs)
            elif c["status"] == 0:
                c["kind"] = "reverted_call"
            else:
                continue
            out.append(c)
    return out


if __name__ == "__main__":
    depth = int(sys.argv[2])
    res = []
    for name in CHAINS:
        try:
            got = collect(name, depth)
        except Exception as e:
            print(name, "FAILED", e, file=sys.stderr)
            continue
        print(name, len(got), {k: sum(1 for g in got if g["kind"] == k) for k in ("native", "erc20", "reverted_call")},
              "reverted", sum(1 for g in got if g["status"] == 0), file=sys.stderr)
        res += got
    json.dump(res, open(sys.argv[1], "w"), indent=1)
