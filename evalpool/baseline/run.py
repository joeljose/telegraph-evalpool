#!/usr/bin/env python3
"""Baseline measurements for our five pool files.

    toolchain/mlrun python -I evalpool/baseline/run.py [--models MODEL ...]

For every file it reports:

1. The official adapter kit's dataset gate (tools/adapterkit, unmodified), the
   same check `train_adapter.py --check-data` runs.
2. Answer-only shortcuts: "pick the longer answer" and the cross-validated
   bag-of-words model from evalpool/shortcuts.py. These never see the prompt.
3. How the input fits the node: the node renders "### Task:\\n<prompt>\\n\\n### Answer:\\n<answer>"
   and scores at most 512 ModernBERT tokens. We count pairs where the render is
   longer than that, and pairs where the two truncated renders are identical,
   which no adapter can judge.
4. Zero-shot accuracy of public reward models: how often each one scores the
   chosen answer above the rejected one, with a 95% Wilson interval.

Writes evalpool/baseline/results.json (per-pair scores) and prints a summary.
Only public models are used; nothing here touches Telegraph's own adapter weights.
"""
import argparse
import json
import math
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
sys.path[:0] = [str(ROOT / "evalpool"), str(ROOT / "tools" / "adapterkit")]
from shortcuts import bow_accuracy  # noqa: E402
from float_runtime.train_adapter import Hyperparams, gate_dataset, read_pairs_jsonl, render  # noqa: E402

FILES = [
    "evalpool/live/TASK_EXECUTION_QUALITY_GENERAL.jsonl",
    "evalpool/live/CONTRACT_OBLIGATION_AUDIT_GENERAL.jsonl",
    "evalpool/out/CORPORATE_REGISTRY_LOOKUP_GENERAL.jsonl",
    "evalpool/out/CRYPTO_TRANSFER_VERIFY_GENERAL.jsonl",
    "evalpool/out/WEATHER_FORECAST_VERIFY_GENERAL.jsonl",
    "evalpool/out/QUESTION_ANSWERING_GENERAL.jsonl",
    "evalpool/out/LIQUIDITY_DEPTH_VERIFY_GENERAL.jsonl",
    "evalpool/out/DELIVERY_WINDOW_VERIFY_GENERAL.jsonl",
]
MODELS = ["Skywork/Skywork-Reward-V2-Qwen3-0.6B", "Skywork/Skywork-Reward-V2-Qwen3-1.7B"]
NODE_TOKENS = 512


def wilson(k, n, z=1.96):
    if n == 0:
        return (0.0, 0.0)
    p = k / n
    d = 1 + z * z / n
    c = (p + z * z / (2 * n)) / d
    h = z * math.sqrt(p * (1 - p) / n + z * z / (4 * n * n)) / d
    return (round(c - h, 3), round(c + h, 3))


def fit_report(pairs):
    from transformers import AutoTokenizer
    tok = AutoTokenizer.from_pretrained("answerdotai/ModernBERT-base")
    over, blind = 0, []
    for i, p in enumerate(pairs):
        c = tok(render(p["prompt"], p["chosen"]))["input_ids"]
        r = tok(render(p["prompt"], p["rejected"]))["input_ids"]
        if max(len(c), len(r)) > NODE_TOKENS:
            over += 1
        if c[:NODE_TOKENS] == r[:NODE_TOKENS]:
            blind.append(i)
    return {"over_512": over, "identical_after_truncation": blind}


def score_model(name, files_pairs):
    import torch
    from transformers import AutoModelForSequenceClassification, AutoTokenizer
    tok = AutoTokenizer.from_pretrained(name)
    model = AutoModelForSequenceClassification.from_pretrained(
        name, torch_dtype=torch.bfloat16, num_labels=1).to("cuda").eval()

    def score(prompt, answer):
        conv = [{"role": "user", "content": prompt}, {"role": "assistant", "content": answer}]
        ids = tok.apply_chat_template(conv, tokenize=True, return_tensors="pt").to("cuda")
        with torch.no_grad():
            return model(ids).logits[0][0].item()

    out = {}
    for f, pairs in files_pairs.items():
        out[f] = [[score(p["prompt"], p["chosen"]), score(p["prompt"], p["rejected"])] for p in pairs]
    del model
    torch.cuda.empty_cache()
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--models", nargs="*", default=MODELS)
    args = ap.parse_args()

    files_pairs = {f: read_pairs_jsonl(ROOT / f) for f in FILES}
    results = {"node_tokens": NODE_TOKENS, "models": args.models, "files": {}}
    for f, pairs in files_pairs.items():
        gate = gate_dataset(pairs, Hyperparams())
        longer = sum(1 for p in pairs if len(p["chosen"]) > len(p["rejected"]))
        ties = sum(1 for p in pairs if len(p["chosen"]) == len(p["rejected"]))
        results["files"][f] = {
            "pairs": len(pairs),
            "kit_gate": {"ok": gate["ok"], "failures": gate["failures"], **gate["metrics"]},
            "pick_longer": round((longer + 0.5 * ties) / len(pairs), 4),
            "bag_of_words_cv": round(bow_accuracy([(p["chosen"], p["rejected"]) for p in pairs]), 4),
            "fit": fit_report(pairs),
            "models": {},
        }
    for m in args.models:
        for f, scores in score_model(m, files_pairs).items():
            k = sum(1 for c, r in scores if c > r)
            n = len(scores)
            results["files"][f]["models"][m] = {
                "accuracy": round(k / n, 4), "wilson95": wilson(k, n),
                "wrong_pairs": [i + 1 for i, (c, r) in enumerate(scores) if c <= r],
                "scores": [[round(c, 4), round(r, 4)] for c, r in scores],
            }
    (HERE / "results.json").write_text(json.dumps(results, indent=1) + "\n")

    for f, r in results["files"].items():
        line = (f"{Path(f).stem:40} n={r['pairs']:3} gate={'PASS' if r['kit_gate']['ok'] else 'FAIL'} "
                f"longer={r['pick_longer']:.0%} bow={r['bag_of_words_cv']:.0%} "
                f">512={r['fit']['over_512']} blind={len(r['fit']['identical_after_truncation'])}")
        for m, s in r["models"].items():
            line += f" | {m.split('/')[-1]} {s['accuracy']:.0%} {s['wilson95']}"
        print(line)


if __name__ == "__main__":
    main()
