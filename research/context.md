# Context: similar networks and how these contests get won or gamed

Short on purpose. Researched 2026-10-07.

## The neighbours

Telegraph says it was built after Bitcoin and Bittensor (https://x.com/Telegraphprotoc/status/2060379821666894101, 2026-05-29) and it started life as a wrapper around Bittensor subnet output (https://x.com/Telegraphprotoc/status/2004520156157075535). So Bittensor is the closest relative.

| | Who produces | Who grades | How the grading rule is set |
|---|---|---|---|
| Bittensor | Miners on a subnet | Validators score miners and publish weights | The subnet owner writes the validator code |
| Allora | Workers (inferences and forecasts of other workers' loss) | Reputers compare inferences to ground truth, rewarded for closeness to the stake-weighted consensus | Topic creator picks a loss function (https://docs.allora.network/learn/key-terms) |
| Telegraph | Miners per Intent | Validators rerun a WASM scoring module and finalize by stake-weighted median | **The scoring module itself is a contest.** A challenger replaces the champion by beating it (whitepaper TL;DR, https://x.com/Telegraphprotoc/status/2105258941647094115) |

The last column is the real difference. In Bittensor and Allora the yardstick is fixed by whoever owns the subnet or topic. In Telegraph, anyone can submit a better yardstick and get paid for it (20% of emissions go to evaluators, per https://x.com/Telegraphprotoc/status/2106340093283701040). Ritual is a different kind of thing (verifiable compute for on-chain inference), not a graded marketplace, so we leave it out.

## Known ways these systems get gamed

**Copying the graders.** In Bittensor, "weight copying is when a validator copies the consensus weights (or other validators' weights) instead of evaluating miners itself" (https://taostats.io/docs/concepts/validators/weight-copying). The fix was commit-reveal: weights are timelock-encrypted and only used later, so copiers see stale data. Telegraph says it does the same thing: "Validators lock in their score before anyone else's is revealed" (https://x.com/Telegraphprotoc/status/2087438591203099130, 2026-08-12). Not a hackathon concern, since participants do not run validators.

**Fitting the test instead of the task.** The yardstick is public and the reward goes to whoever scores best on it. In Season I this happened in plain view:
- Early champion scorers mostly counted word overlap between the answer and the question (https://x.com/IamHarrie/status/2094559832632180796). A miner can farm that by echoing the question's words back. And a numerically correct answer can lose to a wordy wrong one.
- Scorers were promoted on a fixed set of about 15 comparison cases with an ordering count and a margin (see `research/season1-external.md`). A fixed visible set is exactly what gets overfit.
- Telegraph's answer, in the 2026-09-30 whitepaper: a challenger must also "pass hidden verification on material it has never seen". If this is live in Season II, a scorer tuned only to the visible cases should fail the hidden check. Build scorers that are right for the task, test them on cases you wrote yourself, and expect a held-out set.

**Picking thin markets.** Miner rank is your average divided by the best average in that intent, and an intent needed 3 miners and 100 app requests to count (participant READMEs, `raw/social/gh-drained69-degenlens.md`, `raw/social/gh-arkade01-onchain-miner.md`). One Season I team chose intents with exactly 3 miners to qualify with the fewest rivals. That is within the rules, but it depends on the field not moving, and it did move.

**Self-dealing traffic.** If prizes need request volume, the cheap move is an app that only calls your own miner. Telegraph warned about this by name: "Judges will notice" (https://x.com/Telegraphprotoc/status/2089706379313586685). Season I volume of 120,000 to 130,000 requests was, by the CTO's own account, driven by prize incentives (https://x.com/1xahmedali/status/2107702654864625759). Expect judges to look at who is calling whom.

**Silence when unsure.** In many systems, skipping a hard question is safer than answering it wrong. Telegraph closes that: a non-answer scores zero and the miner loses routing for the rest of the epoch, "punished harder than answering wrong" (https://x.com/Telegraphprotoc/status/2089212150548185354).

**Champion churn.** A scorer slot was held for about 40 minutes before being taken (https://x.com/BangDropID/status/2104502416481857805). Whatever the deadline-state rule is in Season II, being champion once is not the same as winning the track.

## How Season I was actually won

Looking at the placings against the methods above:

- Miners: be up, answer exactly what was asked (right chain, right units), cover intents where you can be best, and keep fixing after each scoring round. The Track 1 winner had the most requests on the network and kept shipping after the deadline.
- Evaluators: grade the facts in an answer, not its wording. Every public write-up from a placing scorer says some version of "parse the numbers, hashes and negations; stop counting shared words."
- Apps: put Telegraph inside something people already use (Gmail, SMS, a signing flow, a payment release), buy several different kinds of intelligence before an irreversible action, and get real users. Do not build a second router or a jury over one intent; an organizer called that spam.
- Across all tracks: post progress on X tagging @Telegraphprotoc. In Season I, participants recorded it as 25% of the score.
