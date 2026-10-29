#!/usr/bin/env python3
"""Pair-level shortcut test: can a judge that never reads the prompt pick the better answer?

    toolchain/run python3 -I evalpool/shortcuts.py FILE.jsonl ...

Used by evalpool/check.py and evalpool/live/check.py. Stdlib only.

For each pair we look only at the two answers. Each answer-only feature (word
count, characters, sentences, hedging words, negation words, numbers) votes for
the answer with the higher value. We count how often that vote lands on
`chosen`, ties counting half, and report the better of the two directions
("more wins" or "fewer wins"), so a feature that predicts the loser is caught
too. Picking the direction after seeing the data flatters the feature a little,
which makes the gate stricter, not looser.

The bag-of-words model is a logistic regression on word presence (unigrams and
bigrams), trained on the difference chosen minus rejected, no bias term, so it
scores both answers with the same weights and calls the higher one better. It is
10-fold cross-validated by pair: every pair is scored by a model that never saw
it. On 60 pairs a random labelling lands within about 50% +/- 13 points (two
standard deviations), so the 65% gate fails only on a real shortcut, and the
50% to 60% target is what clean data should show.

Stock phrases: any 3 to 5 word sequence that occurs in answers of at least
PHRASE_MIN different pairs, every time on the same side (only in chosen or only
in rejected). Overlapping n-grams from one repeated sentence count as one
phrase. By chance a phrase in 5 pairs lands all on one side 1 time in 16, so
those are reported as a warning. A phrase in PHRASE_FAIL or more pairs, all on
one side, fails the gate (by chance 1 time in 32 at 6, and halving per pair).
"""
import json
import math
import random
import re
import sys
import unicodedata

GATE = 0.65
PHRASE_MIN = 5
PHRASE_FAIL = 6
FOLDS = 10

HEDGES = {"may", "might", "could", "likely", "unlikely", "probably", "possibly", "perhaps", "arguably",
          "appears", "appear", "seems", "seem", "generally", "typically", "usually", "unclear",
          "depends", "depend", "suggests", "roughly", "approximately", "about", "should", "presumably"}
NEGATIONS = {"not", "no", "never", "none", "nothing", "nor", "neither", "cannot", "without", "nobody",
             "isn't", "doesn't", "don't", "didn't", "wasn't", "aren't", "won't", "can't", "hasn't", "fails"}


def norm(s):
    return re.sub(r"\s+", " ", unicodedata.normalize("NFC", s)).strip()


def toks(s):
    return re.findall(r"[a-z0-9']+", s.lower())


FEATURES = {
    "words": lambda s: len(toks(s)),
    "chars": len,
    "sentences": lambda s: len(re.findall(r"[.!?](?:\s|$)", s)) or 1,
    "hedges": lambda s: sum(w in HEDGES for w in toks(s)),
    "negations": lambda s: sum(w in NEGATIONS or w.endswith("n't") for w in toks(s)),
    "numbers": lambda s: len(re.findall(r"\d+(?:[.,:/-]\d+)*", s)),
}


def feature_accuracy(pairs, f):
    """Share of pairs where 'pick the higher f' (or 'the lower', whichever is better) picks chosen."""
    up = sum(1.0 if f(c) > f(r) else 0.5 if f(c) == f(r) else 0.0 for c, r in pairs) / len(pairs)
    return max(up, 1 - up), ("more" if up >= 0.5 else "fewer")


def bag(s):
    w = toks(s)
    return set(w) | {a + " " + b for a, b in zip(w, w[1:])}


def bow_accuracy(pairs, folds=FOLDS, seeds=3, l2=1.0, steps=150, lr=0.5):
    """Cross-validated logistic regression on bag(chosen) - bag(rejected). Ties count half."""
    diffs = []
    for c, r in pairs:
        bc, br = bag(c), bag(r)
        diffs.append({t: 1.0 for t in bc - br} | {t: -1.0 for t in br - bc})
    hits = 0.0
    for seed in range(seeds):
        order = list(range(len(pairs)))
        random.Random(seed).shuffle(order)
        for k in range(folds):
            test = set(order[k::folds])
            train = [diffs[i] for i in range(len(diffs)) if i not in test]
            w = {}
            for _ in range(steps):
                grad = {}
                for d in train:
                    z = sum(w.get(t, 0.0) * v for t, v in d.items())
                    g = -1.0 / (1.0 + math.exp(z))  # d/dz of log(1 + e^-z)
                    for t, v in d.items():
                        grad[t] = grad.get(t, 0.0) + g * v
                n = len(train)
                for t in set(grad) | set(w):
                    w[t] = w.get(t, 0.0) - lr * (grad.get(t, 0.0) / n + l2 / n * w.get(t, 0.0))
            for i in test:
                z = sum(w.get(t, 0.0) * v for t, v in diffs[i].items())
                hits += 1.0 if z > 1e-9 else 0.5 if abs(z) <= 1e-9 else 0.0
    return hits / (len(pairs) * seeds)


def one_sided_phrases(pairs, nmin=3, nmax=5, min_pairs=PHRASE_MIN):
    """Word n-grams seen in at least min_pairs pairs, always on the same side."""
    sides = {}
    for i, (c, r) in enumerate(pairs):
        for side, text in (("chosen", c), ("rejected", r)):
            w = toks(text)
            for n in range(nmin, nmax + 1):
                for j in range(len(w) - n + 1):
                    sides.setdefault(" ".join(w[j:j + n]), {}).setdefault(i, set()).add(side)
    # Overlapping n-grams from one repeated sentence share the same pairs. Count each such
    # family once (same side, same set of pairs) and show its longest phrase.
    family = {}
    for g, by_pair in sides.items():
        if len(by_pair) >= min_pairs:
            seen = set().union(*by_pair.values())
            if len(seen) == 1:
                key = (next(iter(seen)), frozenset(by_pair))
                if key not in family or len(g) > len(family[key]):
                    family[key] = g
    return sorted(((g, s, len(ps)) for (s, ps), g in family.items()), key=lambda x: (-x[2], x[0]))


def length_balance(pairs, gap=0.15):
    """Pairs whose answers differ in length by more than gap, and how often chosen is the longer one."""
    wide = sum(abs(len(c) - len(r)) / max(len(c), len(r)) > gap for c, r in pairs)
    longer = sum(len(c) > len(r) for c, r in pairs)
    return wide, longer


def shortcut_report(pairs):
    """Returns (stats dict, list of error strings). pairs are normalised (chosen, rejected)."""
    stats, errors = {}, []
    for name, f in FEATURES.items():
        acc, way = feature_accuracy(pairs, f)
        bad = acc > GATE
        stats[f"shortcut_{name}"] = f"{acc:.1%} ({way} wins){'  FAIL' if bad else ''}"
        if bad:
            errors.append(f"shortcut: '{way} {name} wins' picks chosen in {acc:.1%} of pairs, gate {GATE:.0%}")
    acc = bow_accuracy(pairs)
    stats["shortcut_bag_of_words_lr"] = f"{acc:.1%} ({FOLDS}-fold CV){'  FAIL' if acc > GATE else ''}"
    if acc > GATE:
        errors.append(f"shortcut: bag-of-words model picks chosen in {acc:.1%} of pairs, gate {GATE:.0%}")
    wide, longer = length_balance(pairs)
    stats["pairs_length_gap_over_15pct"] = f"{wide}/{len(pairs)}"
    stats["chosen_longer"] = f"{longer}/{len(pairs)}"
    phrases = one_sided_phrases(pairs)
    stats["one_sided_stock_phrases"] = len(phrases)
    for k, (g, side, n) in enumerate(phrases[:10], 1):
        stats[f"  phrase {k}"] = f"{g!r} only in {side}, {n} pairs"
    for g, side, n in phrases:
        if n >= PHRASE_FAIL:
            errors.append(f"shortcut: stock phrase {g!r} appears only in {side}, in {n} pairs (limit {PHRASE_FAIL - 1})")
    return stats, errors


def load_pairs(path):
    pairs = []
    for line in open(path, encoding="utf-8"):
        if line.strip():
            row = json.loads(line)
            pairs.append((norm(row["chosen"]), norm(row["rejected"])))
    return pairs


def _selftest():
    # A set where chosen is always longer and says "verified": every shortcut must fire.
    leaky = [(f"case {i} verified fully with all the details given here", f"case {i} failed") for i in range(40)]
    stats, errors = shortcut_report(leaky)
    assert any("words" in e for e in errors) and any("bag-of-words" in e for e in errors), errors
    # The same answers with chosen and rejected swapped on every other pair carry no signal.
    fair = [(a, b) if i % 2 else (b, a) for i, (a, b) in enumerate(leaky)]
    assert bow_accuracy(fair) < GATE and feature_accuracy(fair, FEATURES["words"])[0] < GATE


if __name__ == "__main__":
    if sys.argv[1:] == ["--selftest"]:
        _selftest()
        print("selftest ok")
        sys.exit(0)
    failed = False
    for p in sys.argv[1:]:
        stats, errors = shortcut_report(load_pairs(p))
        print(f"== {p}: {'FAIL' if errors else 'pass'}")
        for k, v in stats.items():
            print(f"   {k}: {v}")
        for e in errors:
            print(f"   ! {e}")
        failed |= bool(errors)
    sys.exit(1 if failed else 0)
