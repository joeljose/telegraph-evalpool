# Decisions

Newest first. Each entry says what we decided, why, and what would make us change it.

## 2026-10-07: Evaluator track only

We enter Season II in the Evaluator track (WASM scoring modules) and skip Miners and Apps & Agents.

Why:
- The pool is $10,000 for all three tracks. Season I paid $1,000 of its $5,000 to evaluators (1st $500). If Season II keeps that ratio, evaluators share about $2,000. Not income, so effort has to stay small.
- Evaluator work is what we already do: write a grader that tells right from wrong answers and cannot be gamed. Season I judged it 50% on improvement over the official script and 30% on robustness.
- Every public scoring module we could see on testnet on 2026-10-07 was rejected or withdrawn, and the official example scores a correct paraphrase 0.67, below the 0.75 bar.
- Apps & Agents needs a live product, on-chain volume, a video and a settled transaction by about 2026-11-14. Too much work for its share.

Budget: about 4 to 6 working days across November. Target 2 or 3 intents whose answers can be checked exactly.

Revisit if: the Season II evaluator rules or prize split come out very different, or mainnet rewards for evaluators get a real formula and date.

Sources: research/season1.md, research/hackathon.md, research/community.md, research/evaluator-spec.md.
