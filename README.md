# Telegraph Hackathon Season II

Our working repo for Telegraph Hackathon Season II (2026-11-01 to 2026-12-01, testnet). We compete in one track only: Evaluators, which means writing scoring modules. The reasons are in `notes/DECISIONS.md`.

Start with `NOW.md` for the current state. Follow `VOICE.md` for anything you write here.

## What Telegraph is, in one paragraph

Telegraph is a marketplace for answers. Apps and agents send a question of a known type (an "intent", such as `CRYPTO_PRICE` or `WEATHER_FORECAST`). Miners answer it. A scoring module compares each miner's answer with the correct answer and returns a number from 0 to 1, and those numbers rank the miners. Each intent has one scoring module in charge, the champion. Anyone can submit a challenger. The network runs it through a set of automatic checks, and if it beats the champion it takes over. That challenger is what we build.

## The checks a scoring module must pass

From `research/scoring-examples.md` (the node source is private; these come from a docs page that was published and then deleted, live rejection messages, and community re-implementations):

| Check | Rule |
|---|---|
| Loads | WASM with zero imports, exports `memory`, `alloc`, `dealloc`, `rank_answer` |
| Blank answer | scores exactly 0.0 |
| Self-match | `rank_answer(q, truth, truth)` is at least 0.75 on every test case |
| Spread | population stdev of all scores above 0.05 |
| Margin | mean(good minus bad) at least 0.15, and strictly above the champion's |
| Wins | wins at least as many test cases as the champion |
| Rank agreement | Spearman at least 0.60 against the champion on real miner answers (only when the intent has 2 or more miners with history) |
| Time | whole evaluation under 10 minutes, including module load |
| Input size | each text is capped at 128 KiB |

Rank agreement is where most good modules fail. A scorer that is more correct than the champion still gets rejected if it orders real answers differently.

## Key numbers (measured 2026-10-07 unless marked)

- 134 intents. 45 have a champion. One address holds 43 of them. 86 intents have never had a registration.
- 3,205 scoring module registrations so far, 2,817 rejected.
- Season II prize pool: $10,000 across three tracks, split not announced. Season I paid $5,000 total, of which $1,000 went to evaluators ($500, $300, $200).
- Mainnet is now pencilled in for January 2027 (homepage claim).

## Layout

```
NOW.md          current state and next steps, read first
VOICE.md        writing rules
notes/          decisions and working notes
research/       what we know, one file per topic (index below)
raw/            saved sources: site/, docs/, api/, social/ (github/ is local only, not committed)
toolchain/      Docker image and the run wrapper, nothing installs on the host
scoring/        our scoring modules; _reference/ is the untouched official example
```

## Research index

| File | What it covers |
|---|---|
| `research/hackathon.md` | Season II rules, timeline, prizes, judging, open questions |
| `research/season1.md` | Season I as shown on the hackathon site: prizes, judging, winners |
| `research/season1-external.md` | Season I from outside sources, incl. the winners article |
| `research/missions.md` | the 15 commercial missions (Apps track, kept for context) |
| `research/protocol.md` | how the network works end to end |
| `research/evaluator-spec.md` | building, testing and registering a scoring module, from the docs |
| `research/scoring-examples.md` | the gate in detail, and every scoring module found on GitHub |
| `research/wasm-registrations.md` | every registration on testnet and why modules fail |
| `research/intents.md` | all 134 intents, champion status, ranked shortlist |
| `research/testnet.md` | the public API: 43 endpoints, chain info |
| `research/code.md` | map of the official and community repos |
| `research/competitors.md` | who is active and what they hold |
| `research/community.md` | company, people, links, announcements |
| `research/context.md` | similar networks and how such contests get won or gamed |
| `research/miner-spec.md`, `research/apps-spec.md` | the other two tracks, for reference |

## Third-party code

`raw/github/` holds shallow clones of the official and community repos for reading. It is excluded from git (some of it is large and none of it is ours). `research/code.md` lists every repo with its URL, so the folder can be rebuilt. Never run code from there directly; copy what we need, check the licence, and build it with `toolchain/run`.
