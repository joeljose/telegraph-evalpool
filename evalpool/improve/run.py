#!/usr/bin/env python3
"""Improvement test: does training Telegraph's adapter on our pairs teach it to judge?

    toolchain/mlrun python -I evalpool/improve/run.py [--folds 5] [--epochs 3]

Uses the official adapter kit (tools/adapterkit, unmodified): ModernBERT-base, plain
LoRA, a one-logit reward head, the node's "### Task / ### Answer" render and its
512-token limit. All pool files are pooled and split into K folds, stratified by
intent. For each fold the adapter is trained on the other folds (10% of those held
out for early stopping) and scored on the fold it never saw. Before training, the
same untrained model (base weights, fresh head) is scored on that fold too, so the
gain is measured on identical pairs.

Writes evalpool/improve/results.json (per-pair reward differences) and prints a
per-intent table. Adapters are written under /cache/runs, outside the repo.
"""
import argparse
import json
import math
import random
import sys
from collections import defaultdict
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
sys.path.insert(0, str(ROOT / "tools" / "adapterkit"))
from float_runtime.train_adapter import (  # noqa: E402
    DEFAULT_BASE, Hyperparams, PairCollator, _reward, build_model, pick_device,
    read_pairs_jsonl, split_pairs, train)

FILES = sorted((ROOT / "evalpool" / "live").glob("*.jsonl")) + sorted((ROOT / "evalpool" / "out").glob("*.jsonl"))


def intent_of(path):
    return path.name.split(".")[0]


def wilson(k, n, z=1.96):
    if n == 0:
        return (0.0, 0.0)
    p, d = k / n, 1 + z * z / n
    c = (p + z * z / (2 * n)) / d
    h = z * math.sqrt(p * (1 - p) / n + z * z / (4 * n * n)) / d
    return (round(c - h, 3), round(c + h, 3))


def diffs(model, tok, pairs, hp):
    """Reward(chosen) minus reward(rejected) for each pair, in order."""
    import torch
    from torch.utils.data import DataLoader
    device = next(model.parameters()).device
    model.eval()
    out = []
    loader = DataLoader(pairs, batch_size=hp.eval_batch, shuffle=False, collate_fn=PairCollator(tok, hp.max_length))
    with torch.no_grad():
        for b in loader:
            rc = _reward(model, b["chosen_input_ids"].to(device), b["chosen_attention_mask"].to(device))
            rr = _reward(model, b["rejected_input_ids"].to(device), b["rejected_attention_mask"].to(device))
            out += (rc - rr).float().cpu().tolist()
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--folds", type=int, default=5)
    ap.add_argument("--epochs", type=int, default=3)
    ap.add_argument("--seed", type=int, default=42)
    ap.add_argument("--lr", type=float, default=1e-4)
    ap.add_argument("--grad-accum", type=int, default=16)
    ap.add_argument("--rank", type=int, default=8)
    ap.add_argument("--patience", type=int, default=1)
    ap.add_argument("--intents", default="", help="comma-separated intents to use; default all")
    ap.add_argument("--tag", default="", help="results-<tag>.json instead of results.json")
    args = ap.parse_args()

    rows = []  # (intent, file, line, pair)
    keep = set(filter(None, args.intents.split(",")))
    for f in FILES:
        if keep and intent_of(f) not in keep:
            continue
        for n, p in enumerate(read_pairs_jsonl(f), 1):
            rows.append((intent_of(f), f.name, n, p))
    by_intent = defaultdict(list)
    for i, r in enumerate(rows):
        by_intent[r[0]].append(i)
    fold_of = {}
    rng = random.Random(args.seed)
    for idx in by_intent.values():
        idx = idx[:]
        rng.shuffle(idx)
        for k, i in enumerate(idx):
            fold_of[i] = k % args.folds

    hp = Hyperparams(epochs=args.epochs, seed=args.seed, lr=args.lr, grad_accum=args.grad_accum,
                     lora_rank=args.rank, es_patience=args.patience)
    import torch
    scores = {"before": [None] * len(rows), "after": [None] * len(rows)}
    for k in range(args.folds):
        test_idx = [i for i in range(len(rows)) if fold_of[i] == k]
        train_all = [rows[i][3] for i in range(len(rows)) if fold_of[i] != k]
        tr, val = split_pairs(train_all, 0.10, args.seed)
        test = [rows[i][3] for i in test_idx]
        print(f"fold {k}: train {len(tr)}, val {len(val)}, test {len(test)}", flush=True)

        model, tok = build_model(DEFAULT_BASE, hp)
        model.to(pick_device()[0])
        for i, d in zip(test_idx, diffs(model, tok, test, hp)):
            scores["before"][i] = d
        del model
        torch.cuda.empty_cache()

        model, tok, _ = train(DEFAULT_BASE, tr, val, Path(f"/cache/runs/improve{args.tag}/fold{k}/adapter"), hp)
        for i, d in zip(test_idx, diffs(model, tok, test, hp)):
            scores["after"][i] = d
        del model
        torch.cuda.empty_cache()

    table = {}
    for intent, idx in sorted(by_intent.items()) + [("ALL", list(range(len(rows))))]:
        t = {"pairs": len(idx)}
        for stage in ("before", "after"):
            kk = sum(1 for i in idx if scores[stage][i] > 0)
            t[stage] = {"accuracy": round(kk / len(idx), 4), "wilson95": wilson(kk, len(idx))}
        table[intent] = t
    out = {
        "kit": "tools/adapterkit (telegraph-wasm-baseline 1ed063e)", "base_model": DEFAULT_BASE,
        "folds": args.folds, "seed": args.seed, "hyperparameters": vars(hp),
        "per_intent": table,
        "rows": [{"intent": r[0], "file": r[1], "line": r[2], "fold": fold_of[i],
                  "before": round(scores["before"][i], 4), "after": round(scores["after"][i], 4)}
                 for i, r in enumerate(rows)],
    }
    (HERE / (f"results-{args.tag}.json" if args.tag else "results.json")).write_text(json.dumps(out, indent=1) + "\n")
    for intent, t in table.items():
        print(f"{intent:34} n={t['pairs']:3}  untrained {t['before']['accuracy']:.0%} {t['before']['wilson95']}"
              f"  trained {t['after']['accuracy']:.0%} {t['after']['wilson95']}")


if __name__ == "__main__":
    main()
