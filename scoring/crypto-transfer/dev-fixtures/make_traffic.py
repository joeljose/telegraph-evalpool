"""Build traffic.json: real miner answers with the default scorer's score.

The answers are the probe bodies in raw/api/crypto_transfer_miner_probes_2026-10-27.json,
serialised with json.dumps. Question and ground truth come from the bench fixture case
the probe hash belongs to. The default scores are the 3-decimal table in
research/crypto-transfer-traffic.md ("The default scorer on real answers"). The price
ticker rows use the Binance ticker from bench/adversarial (ctv-adv-26); the research
table does not say which ticker it scored, and ours gives either one about 0.

    python3 -I make_traffic.py REPO_ROOT
"""
import json
import sys

root = sys.argv[1]
probes = json.load(open(f"{root}/raw/api/crypto_transfer_miner_probes_2026-10-27.json"))["probes"]
cases = {c["id"]: c for c in json.load(open(f"{root}/bench/fixtures/CRYPTO_TRANSFER_VERIFY.json"))["cases"]}
adv = {e["id"]: e for e in json.load(open(f"{root}/bench/adversarial/CRYPTO_TRANSFER_VERIFY.json"))["cases"]}
ticker = adv["ctv-adv-26"]["answer"]

VW = "https://telegraph-verify.margyn.workers.dev/transfer?hash="
LC = "https://miner-wine.vercel.app/transfer-verify?hash="
CS = "https://hub.shadrakbessanh.me/tx?hash="
RF = "https://referenceforge.0xsaroj001.workers.dev/"

# case: [(miner, url prefix, extra url text or None, default score)]
table = {
    "ctv-01": [("verifywire", VW, "", 0.616), ("livecert", LC, "", 0.549), ("chainsight", CS, "&chain=ethereum", 0.525),
               ("referenceforge", RF + "verify-transfer?hash=", "&chain=ethereum", 0.318), ("ticker", None, None, 0.234)],
    "ctv-09": [("verifywire", VW, "", 0.561), ("livecert", LC, "", 0.545), ("chainsight", CS, "&chain=ethereum", 0.558),
               ("referenceforge", RF + "verify-transfer?hash=", "&chain=ethereum", 0.341), ("ticker", None, None, 0.242)],
    "ctv-23": [("verifywire", VW, "&chain=base", 0.525), ("referenceforge", RF + "verify-transfer?tx_hash=", "&chain=base&asset=erc20", 0.553),
               ("ticker", None, None, 0.243)],
    "ctv-25": [("verifywire", VW, "", 0.602), ("livecert", LC, "", 0.689), ("chainsight", CS, "&chain=base", 0.642),
               ("referenceforge", RF + "tx?tx_hash=", "&chain=base", 0.564), ("ticker", None, None, 0.188)],
    "ctv-33": [("verifywire", VW, "", 0.502), ("livecert", LC, "", 0.592), ("chainsight", CS, "&chain=polygon", 0.396),
               ("referenceforge", RF + "verify-transfer?hash=", "&chain=polygon", 0.325), ("ticker", None, None, 0.274)],
}


def body(prefix, h, extra):
    for p in probes:
        u = p["url"]
        if u.startswith(prefix + h) and (u[len(prefix) + len(h):] == extra or (extra and u[len(prefix) + len(h):].startswith(extra))):
            return json.dumps(p["body"])
    sys.exit(f"no probe for {prefix}{h}{extra}")


rows = []
for cid, cells in table.items():
    c = cases[cid]
    h = c["ground_truth"].split("Hash: ")[1].split()[0]
    for miner, prefix, extra, dflt in cells:
        ans = ticker if prefix is None else body(prefix, h, extra)
        rows.append({"case": cid, "miner": miner, "question": c["question"], "ground_truth": c["ground_truth"],
                     "answer": ans, "default": dflt})
json.dump(rows, open(f"{root}/scoring/crypto-transfer/dev-fixtures/traffic.json", "w"), indent=1)
print(len(rows), "rows")
