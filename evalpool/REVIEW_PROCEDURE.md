# Human review procedure

Every row we upload is read by a person before it goes to the node. This file says how, so a reviewer can repeat it.

## The review app

`evalpool/live/review/` is a small local web app for the review. It runs in Docker and only on the reviewer's machine:

```bash
evalpool/live/review/run        # then open http://localhost:8765
```

It loads every row of every pool file (`evalpool/live/*.jsonl` and `evalpool/out/*.jsonl`, 577 rows on 2026-11-01) and shows one at a time. Filters pick a topic, unchecked rows, failed rows, or the audit sample.

How one row is checked in the app:

1. **Question first.** Only the prompt is shown. The reviewer decides the answer from the prompt and anything pasted in it before seeing either answer.
2. **Blind pick.** The two answers appear as A and B, in an order that varies by row, with nothing saying which is the labelled better answer. The reviewer picks one. A pick that disagrees with the label flags the row for a closer look.
3. **Reveal.** The app then shows which answer is labelled `chosen`, the one-line rationale from `evalpool/live/REVIEW.md` where one exists, and the row's source link.
4. **Checklist.** Five boxes:
   - the answer was decided from the question alone, before seeing the label;
   - the better answer is right (dates, sums, counts and conversions redone);
   - the worse answer is wrong for one clear reason, and that reason decides the question;
   - the question has one fair answer, with nothing missing and no reasonable case for the other side;
   - quoted source text matches the source (or there is no source link).
5. **Verdict.** Pass or Fail, with a note saying what is wrong. Each verdict is written at once to `evalpool/live/review/verdicts.json` (row key, status, checklist, note), which is committed with the data. If the save fails the app says so in red and stays on the row.

Per-topic checks the reviewer adds: walk the order book for the stated size and keep bps and percent apart (liquidity); time zone, DST, reschedule versus original, committed window versus ETA (delivery window); the answer must come from the passage alone (question answering); count digits in raw amounts and compare full addresses (crypto); calendar versus business days and whether a deadline counts its first day (contracts).

## Checks that back up the human pass

- `evalpool/check.py` and `evalpool/live/check.py`: the node's row rules, and the answer-only shortcut tests in `evalpool/shortcuts.py`.
- The adapter kit's own dataset gate (`tools/adapterkit`, unmodified), run on every file.
- Independent recomputation: for liquidity, 20 random rows re-derived from the raw snapshots by a separate script; for question answering, every chosen answer read against its passage and every arithmetic result recomputed.
- Disagreement audit: the 35 rows that two public reward models both got wrong were re-solved from the prompt and checked against the sources. 0 were mislabelled; 5 small flaws are listed in `evalpool/baseline/RESULTS.md`.

## What was reviewed, and what the record shows

| Files | Reviewed by | When | Label on upload |
|---|---|---|---|
| `live/TASK_EXECUTION_QUALITY_GENERAL`, `live/CONTRACT_OBLIGATION_AUDIT_GENERAL` (120 rows) | Joel Jose, every row, in the app | 2026-10-29 to 2026-11-01 | `synthetic-human-reviewed` |
| `out/QUESTION_ANSWERING_GENERAL`, `out/LIQUIDITY_DEPTH_VERIFY_GENERAL`, `out/DELIVERY_WINDOW_VERIFY_GENERAL` (251 rows) | Joel Jose, every row | 2026-11-01 | `api-human-reviewed`, `synthetic-human-reviewed` |
| `out/CORPORATE_REGISTRY_LOOKUP_GENERAL`, `out/CRYPTO_TRANSFER_VERIFY_GENERAL`, `out/WEATHER_FORECAST_VERIFY_GENERAL*` (206 rows) | Joel Jose, every row; also checked by script against the source records and the disagreement audit | 2026-10-27 to 2026-11-01 | `synthetic` (uploaded before the review label was chosen; the node keeps the first upload, so the label stays) |

Honest limit: the first pass on the 120 live rows was not saved per row, because of an app save bug fixed in `fbc268e`, and the passes on the other six files were not done in the app. So `verdicts.json` does not yet hold a per-row record of those passes. A second pass in the app, recorded in `verdicts.json` with dates, is the record we point judges to.
