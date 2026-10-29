#!/usr/bin/env python3
"""Check evaluation-pool JSONL files before upload.

Usage: toolchain/run python3 evalpool/live/check.py [file.jsonl ...]
With no arguments it checks every *.jsonl next to this script.

The checks copy the node limits in raw/docs-2026-10-29/scoring/contribute-evaluation-data.md
and the data checks in raw/docs-2026-10-29/scoring/train-a-scoring-adapter.md.

Normalisation (as the node does it): Unicode NFC, then every run of whitespace
collapsed to one space, then strip. Lengths are counted in characters after that.

Near-duplicate method: lowercase the normalised prompt, take the set of all
overlapping 3-character substrings, and compare every pair of prompts in the
file with Jaccard similarity |A & B| / |A | B|. A pair at 0.85 or above fails.
The node does not publish its own similarity measure, so this is our stand-in.

Surface-style check: a multinomial naive Bayes over lowercase word counts,
trained on answers only (never the prompt), 5-fold cross-validated, averaged
over 5 seeded fold orders. It is our stand-in for the "simple word-count model"
in the adapter doc. Gate: it labels a single held-out answer as better or
worse correctly at most 65% of the time. We also print the stricter pairwise
figure (does the model score chosen above rejected in the same pair) as a
warning only.

Pair-level shortcut test (the gate on pairs): evalpool/shortcuts.py, shared
with evalpool/check.py. Six answer-only features and a cross-validated
bag-of-words logistic regression each try to pick chosen over rejected; every
one must stay at or below 65%. It also fails on any phrase that repeats in 6 or
more pairs and only ever on one side. Its docstring has the method.
"""
import collections
import json
import math
import random
import re
import sys
import unicodedata
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))  # -I leaves script folders off sys.path
from shortcuts import shortcut_report  # noqa: E402

PROMPT_LEN = (16, 16000)
ANSWER_LEN = (8, 32000)
ROW_MAX_BYTES = 64 * 1024
NEAR_DUP = 0.85
UNIQUE_REJECTED_MIN = 0.80
TOP_REJECTED_MAX = 0.02
LONGER_WINS = (0.35, 0.65)
SURFACE_MAX = 0.65


def norm(s):
    return re.sub(r"\s+", " ", unicodedata.normalize("NFC", s)).strip()


def bad_controls(s):
    return [hex(ord(ch)) for ch in s if unicodedata.category(ch) == "Cc" and ch not in "\t\n\r"]


def trigrams(s):
    s = s.lower()
    return {s[i:i + 3] for i in range(len(s) - 2)}


def jaccard(a, b):
    return len(a & b) / len(a | b) if a or b else 1.0


def words(s):
    return re.findall(r"[a-z0-9']+", s.lower())


def _nb(train):
    good, bad = collections.Counter(), collections.Counter()
    for c, r in train:
        good.update(words(c))
        bad.update(words(r))
    vocab = len(set(good) | set(bad)) + 1
    ng, nb = sum(good.values()), sum(bad.values())
    return lambda text: sum(math.log((good[w] + 1) / (ng + vocab)) - math.log((bad[w] + 1) / (nb + vocab))
                            for w in words(text))


def surface_accuracy(pairs, folds=5, orders=5):
    """Answer-only word model, cross-validated. Returns (single-answer accuracy, pairwise accuracy)."""
    single, pairwise = [], []
    for seed in range(orders):
        ps = pairs[:]
        random.Random(seed).shuffle(ps)
        s_hit = p_hit = 0
        for k in range(folds):
            score = _nb([p for i, p in enumerate(ps) if i % folds != k])
            for c, r in (p for i, p in enumerate(ps) if i % folds == k):
                sc, sr = score(c), score(r)
                s_hit += (sc > 0) + (sr <= 0)
                p_hit += sc > sr
        single.append(s_hit / (2 * len(ps)))
        pairwise.append(p_hit / len(ps))
    return sum(single) / orders, sum(pairwise) / orders


def check(path):
    errors, rows = [], []
    raw = path.read_bytes()
    try:
        text = raw.decode("utf-8")
    except UnicodeDecodeError as e:
        return [f"invalid UTF-8: {e}"], {}
    for n, line in enumerate(text.splitlines(), 1):
        if not line.strip():
            continue
        if len(line.encode()) >= ROW_MAX_BYTES:
            errors.append(f"row {n}: raw line is {len(line.encode())} bytes")
        try:
            row = json.loads(line)
        except json.JSONDecodeError as e:
            errors.append(f"row {n}: invalid JSON: {e}")
            continue
        if row.get("label_kind") != "preference_pair":
            errors.append(f"row {n}: label_kind is {row.get('label_kind')!r}")
        fields = {}
        for key, (lo, hi) in (("prompt", PROMPT_LEN), ("chosen", ANSWER_LEN), ("rejected", ANSWER_LEN)):
            v = row.get(key)
            if not isinstance(v, str):
                errors.append(f"row {n}: {key} missing or not a string")
                v = ""
            if bad_controls(v):
                errors.append(f"row {n}: {key} has control chars {bad_controls(v)[:5]}")
            fields[key] = norm(v)
            if not lo <= len(fields[key]) <= hi:
                errors.append(f"row {n}: {key} length {len(fields[key])} outside {lo}..{hi}")
        normed = dict(row, **fields)
        size = len(json.dumps(normed, ensure_ascii=False).encode())
        if size >= ROW_MAX_BYTES:
            errors.append(f"row {n}: normalised row is {size} bytes")
        if fields["chosen"] == fields["rejected"]:
            errors.append(f"row {n}: chosen equals rejected")
        prov = row.get("provenance") or {}
        if not isinstance(prov, dict) or "source_kind" not in prov:
            errors.append(f"row {n}: provenance.source_kind missing")
        rows.append((n, fields))

    if not rows:
        return errors + ["no rows"], {}

    seen = {}
    for n, f in rows:
        if f["prompt"] in seen:
            errors.append(f"row {n}: same normalised prompt as row {seen[f['prompt']]}")
        seen.setdefault(f["prompt"], n)

    grams = [(n, trigrams(f["prompt"])) for n, f in rows]
    worst = (0.0, None, None)
    for i in range(len(grams)):
        for j in range(i + 1, len(grams)):
            s = jaccard(grams[i][1], grams[j][1])
            if s > worst[0]:
                worst = (s, grams[i][0], grams[j][0])
            if s >= NEAR_DUP:
                errors.append(f"rows {grams[i][0]} and {grams[j][0]}: prompt trigram Jaccard {s:.3f}")

    total = len(rows)
    rej = collections.Counter(f["rejected"] for _, f in rows)
    unique_share = len(rej) / total
    top_share = rej.most_common(1)[0][1] / total
    if unique_share < UNIQUE_REJECTED_MIN:
        errors.append(f"unique rejected {unique_share:.0%} is under {UNIQUE_REJECTED_MIN:.0%}")
    # ponytail: the 2% rule cannot pass under 50 rows (one row is already 2%), so it only counts repeats.
    if rej.most_common(1)[0][1] > max(1, int(TOP_REJECTED_MAX * total)):
        errors.append(f"one rejected answer appears in {top_share:.1%} of rows")

    longer = sum(len(f["chosen"]) > len(f["rejected"]) for _, f in rows)
    ties = sum(len(f["chosen"]) == len(f["rejected"]) for _, f in rows)
    longer_share = longer / total
    if not LONGER_WINS[0] <= longer_share <= LONGER_WINS[1]:
        errors.append(f"longer answer is chosen in {longer_share:.0%} of rows")

    surface, surface_pairs = surface_accuracy([(f["chosen"], f["rejected"]) for _, f in rows])
    if surface > SURFACE_MAX:
        errors.append(f"answer-only word model labels single answers right {surface:.1%} of the time")

    short_stats, short_errors = shortcut_report([(f["chosen"], f["rejected"]) for _, f in rows])
    errors += short_errors

    stats = {
        "rows": total,
        "max_prompt_trigram_jaccard": f"{worst[0]:.3f} (rows {worst[1]} and {worst[2]})",
        "unique_rejected": f"{unique_share:.0%}",
        "chosen_is_longer": f"{longer}/{total} = {longer_share:.0%} (ties {ties})",
        "answer_only_word_model_single": f"{surface:.1%} (gate {SURFACE_MAX:.0%})",
        "answer_only_word_model_pairwise": f"{surface_pairs:.1%} (naive Bayes, warning only)",
        "prompt_chars": f"{min(len(f['prompt']) for _, f in rows)}..{max(len(f['prompt']) for _, f in rows)}",
        "answer_chars": f"{min(min(len(f['chosen']), len(f['rejected'])) for _, f in rows)}.."
                        f"{max(max(len(f['chosen']), len(f['rejected'])) for _, f in rows)}",
    }
    stats.update(short_stats)
    return errors, stats


def main():
    here = Path(__file__).resolve().parent
    paths = [Path(a) for a in sys.argv[1:]] or sorted(here.glob("*.jsonl"))
    failed = False
    for p in paths:
        errors, stats = check(p)
        print(f"== {p.name}: {'FAIL' if errors else 'PASS'}")
        for k, v in stats.items():
            print(f"   {k}: {v}")
        for e in errors[:50]:
            print(f"   ERROR {e}")
        failed |= bool(errors)
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
