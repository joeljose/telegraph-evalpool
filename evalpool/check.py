#!/usr/bin/env python3
"""Check evaluation-pool rows against every rule we can apply before upload.

    toolchain/run python3 -I evalpool/check.py                 # every evalpool/out/*.jsonl
    toolchain/run python3 -I evalpool/check.py FILE.jsonl ...

Exits 1 if any file breaks any rule. Sources for the rules:
raw/docs-2026-10-29/scoring/contribute-evaluation-data.md (node limits and
reason codes) and raw/docs-2026-10-29/scoring/train-a-scoring-adapter.md
(the training kit's data checks).
"""
import json
import math
import re
import sys
import unicodedata
from collections import Counter
from pathlib import Path

OUT = Path(__file__).resolve().parent / "out"
sys.path.insert(0, str(OUT.parent))  # -I leaves the script's folder off sys.path
from shortcuts import shortcut_report  # noqa: E402  pair-level answer-only shortcut test

# Intents whose answer is a number: the node rejects a row (schema_mismatch) when
# chosen states none. WEATHER_FORECAST_VERIFY_GENERAL's response fields are numbers
# (temp_max_c, temp_min_c, precipitation_mm); corporate is a bool, crypto has no
# format yet. Source: raw/api/engine_intent_*_GENERAL_2026-10-29.json.
NUMERIC = {"WEATHER_FORECAST_VERIFY_GENERAL"}

LABEL_KINDS = {"preference_pair", "ground_truth", "graded_exemplar"}
ROW_MAX = 64 * 1024
PROMPT = (16, 16_000)
ANSWER = (8, 32_000)
NEAR_DUP = 0.85
LIMITS = dict(unique_rejected=0.80, top_rejected=0.02, same_pair=0.01, length=0.65, style=0.65)


def norm(s):
    """What the node does before comparing or counting: NFC, whitespace runs to one space."""
    return re.sub(r"\s+", " ", unicodedata.normalize("NFC", s)).strip()


def bad_chars(s):
    # Control characters other than tab, newline and carriage return, and the
    # replacement character (a sign of a broken UTF-8 decode upstream).
    return sorted({f"U+{ord(c):04X}" for c in s
                   if (unicodedata.category(c) == "Cc" and c not in "\t\n\r") or c == "�"})


def trigrams(s):
    s = s.lower()
    return {s[i:i + 3] for i in range(len(s) - 2)}


def jaccard(a, b):
    return len(a & b) / len(a | b) if a | b else 1.0


def words(s):
    return re.findall(r"\w+", s.lower())


def style_accuracy(pairs, folds=5):
    """How often a word-count model, shown only the two answers, picks the better one.

    Multinomial naive Bayes over lower-case words, trained on chosen vs rejected
    texts, 5-fold cross-validated by row. A tie counts half. This is our stand-in for
    the training kit's "simple word-count model"; the kit's own model is not published.
    """
    if len(pairs) < folds:
        return 0.5
    hits = 0.0
    for k in range(folds):
        train = [p for i, p in enumerate(pairs) if i % folds != k]
        good, bad = Counter(), Counter()
        for c, r in train:
            good.update(words(c))
            bad.update(words(r))
        vocab = len(set(good) | set(bad)) + 1
        ng, nb = sum(good.values()), sum(bad.values())

        def score(t):
            return sum(math.log((good[w] + 1) / (ng + vocab)) - math.log((bad[w] + 1) / (nb + vocab)) for w in words(t))

        for i, (c, r) in enumerate(pairs):
            if i % folds == k:
                sc, sr = score(c), score(r)
                hits += 1.0 if sc > sr else 0.5 if sc == sr else 0.0
    return hits / len(pairs)


def check_file(paths):
    """One intent's files checked as one set, the way the pool holds them. Row numbers
    count through the files in order."""
    intent = paths[0].name.split(".")[0]
    errors, pairs, prompts = [], [], []
    raw = b"".join(p.read_bytes() for p in paths)
    try:
        text = raw.decode("utf-8")
    except UnicodeDecodeError as e:
        return intent, [f"file is not valid UTF-8: {e}"], {}
    if "\x00" in text:
        errors.append("file contains a NUL character")
    lines = text.split("\n")
    if lines and lines[-1] == "":
        lines.pop()
    for n, line in enumerate(lines, 1):
        where = f"row {n}"
        if len(line.encode("utf-8")) + 1 > ROW_MAX:
            errors.append(f"{where}: {len(line.encode())} bytes, over 64 KiB")
        try:
            row = json.loads(line)
        except json.JSONDecodeError as e:
            errors.append(f"{where}: invalid JSON: {e}")
            continue
        if not isinstance(row, dict):
            errors.append(f"{where}: not a JSON object")
            continue
        extra = set(row) - {"prompt", "chosen", "rejected", "label_kind", "intent_id", "provenance", "margin"}
        if extra:
            errors.append(f"{where}: unknown fields {sorted(extra)}")
        kind = row.get("label_kind", "preference_pair")
        if kind not in LABEL_KINDS:
            errors.append(f"{where}: unknown_label_kind {kind!r}")
        if row.get("intent_id", intent) != intent:
            errors.append(f"{where}: intent_id {row.get('intent_id')!r} does not match file {intent}")
        prov = row.get("provenance")
        if prov is not None:
            if not isinstance(prov, dict) or set(prov) - {"source_kind", "source_url"}:
                errors.append(f"{where}: provenance must be an object with source_kind and source_url")
            elif not str(prov.get("source_kind") or "").strip():
                errors.append(f"{where}: provenance.source_kind is empty")
            elif prov.get("source_url") is not None and not re.match(r"https?://\S+$", str(prov["source_url"])):
                # A missing or null URL is allowed: the row is just `unverified` (contribute-evaluation-data.md).
                errors.append(f"{where}: provenance.source_url is not an http(s) URL")
        fields = {}
        for f in ("prompt", "chosen", "rejected"):
            v = row.get(f)
            if v is None:
                continue
            if not isinstance(v, str):
                errors.append(f"{where}: {f} is not a string")
                continue
            if bad_chars(v):
                errors.append(f"{where}: control_chars in {f}: {', '.join(bad_chars(v))}")
            fields[f] = norm(v)
        p, c, r = fields.get("prompt", ""), fields.get("chosen", ""), fields.get("rejected", "")
        if not p:
            errors.append(f"{where}: missing_field prompt")
        elif not PROMPT[0] <= len(p) <= PROMPT[1]:
            errors.append(f"{where}: prompt is {len(p)} chars, outside {PROMPT[0]} to {PROMPT[1]}")
        need = ("chosen", "rejected") if kind == "preference_pair" else ("chosen",)
        for f in ("chosen", "rejected"):
            v = fields.get(f, "")
            if not v:
                if f in need:
                    errors.append(f"{where}: missing_field {f}")
                continue
            if not ANSWER[0] <= len(v) <= ANSWER[1]:
                errors.append(f"{where}: {f} is {len(v)} chars, outside {ANSWER[0]} to {ANSWER[1]}")
        if c and r and c == r:
            errors.append(f"{where}: identical_answers")
        if intent in NUMERIC and c and not re.search(r"\d", c):
            errors.append(f"{where}: schema_mismatch, chosen states no number")
        prompts.append((n, p))
        if c and r:
            pairs.append((c, r))

    # One question, one row.
    seen = {}
    for n, p in prompts:
        if p in seen:
            errors.append(f"row {n}: duplicate_case, same prompt as row {seen[p]}")
        else:
            seen[p] = n
    # Near-duplicates: character trigram Jaccard on the normalised, lower-cased prompt.
    grams = [(n, trigrams(p)) for n, p in prompts]
    worst = (0.0, None, None)
    for i in range(len(grams)):
        for j in range(i + 1, len(grams)):
            s = jaccard(grams[i][1], grams[j][1])
            if s > worst[0]:
                worst = (s, grams[i][0], grams[j][0])
            if s >= NEAR_DUP:
                errors.append(f"row {grams[j][0]}: near_duplicate of row {grams[i][0]} ({s:.0%})")

    stats = {"rows": len(lines), "pairs": len(pairs),
             "max_prompt_similarity": f"{worst[0]:.0%} (rows {worst[1]} and {worst[2]})"}
    if pairs:
        rej = Counter(r for _, r in pairs)
        m = len(pairs)
        checks = {
            "unique_rejected": (len(rej) / m, ">=", LIMITS["unique_rejected"]),
            "top_rejected_share": (rej.most_common(1)[0][1] / m, "<=", LIMITS["top_rejected"]),
            "chosen_equals_rejected": (sum(c == r for c, r in pairs) / m, "<=", LIMITS["same_pair"]),
            "longer_wins": (sum(len(c) > len(r) for c, r in pairs) / m, "<=", LIMITS["length"]),
            "shorter_wins": (sum(len(c) < len(r) for c, r in pairs) / m, "<=", LIMITS["length"]),
            "word_count_model_wins": (style_accuracy(pairs), "<=", LIMITS["style"]),
        }
        for name, (v, op, lim) in checks.items():
            ok = v >= lim if op == ">=" else v <= lim
            stats[name] = f"{v:.1%} (limit {op} {lim:.0%}){'' if ok else '  FAIL'}"
            if not ok:
                errors.append(f"{name} is {v:.1%}, limit {op} {lim:.0%}")
        short_stats, short_errors = shortcut_report(pairs)
        stats.update(short_stats)
        errors += short_errors
    return intent, errors, stats


def main():
    files = [Path(a) for a in sys.argv[1:]] or sorted(OUT.glob("*.jsonl"))
    if not files:
        sys.exit("no files to check")
    # INTENT.jsonl and add-ons like INTENT.add-2026-11.jsonl share an intent and a pool,
    # so they are checked together: an add-on that corrects a lean in the first file is
    # one-sided on its own by design.
    groups = {}
    for path in files:
        groups.setdefault(path.name.split(".")[0], []).append(path)
    failed = False
    for paths in groups.values():
        intent, errors, stats = check_file(paths)
        print(f"== {intent}: {'FAIL' if errors else 'pass'} ({' + '.join(p.name for p in paths)})")
        for k, v in stats.items():
            print(f"   {k}: {v}")
        for e in errors[:50]:
            print(f"   ! {e}")
        if len(errors) > 50:
            print(f"   ! ... and {len(errors) - 50} more")
        failed |= bool(errors)
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
