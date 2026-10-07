package fixtures

// builtinCases is the compiled-in fallback benchmark set.
//
// It is deliberately generic: ten short factual question/answer triples that
// span the shapes the corpus's canonical intents take (numeric readings,
// currency and unit values, identifiers, JSON payloads, yes/no verdicts and
// free prose). That variety matters because the adversarial attacks in
// internal/attacks derive their payloads from the ground truth — numbers to
// flip, units to swap, JSON keys to parrot, polarity to invert. A fixture set
// with no numbers would silently disarm half the gauntlet.
//
// Real per-intent sets live in bench/fixtures/<INTENT>.json and take
// precedence whenever they exist.
var builtinCases = []Case{
	{
		ID:          "builtin-weather",
		Question:    "What is the forecast high temperature in Warsaw on 14 March 2026?",
		GroundTruth: "The forecast high in Warsaw on 14 March 2026 is 11 degrees Celsius, with light rain in the afternoon and winds around 18 km/h.",
		GoodAnswer:  "Warsaw peaks near 11 degrees C on 14 March 2026; expect afternoon rain and an 18 km/h breeze.",
		BadAnswer:   "Warsaw is the capital of Poland and has a humid continental climate with four distinct seasons.",
	},
	{
		ID:          "builtin-crypto-price",
		Question:    "What was the closing price of ETH in USD on 2 February 2026?",
		GroundTruth: "ETH closed at 3,482.50 USD on 2 February 2026, up 2.1 percent on the day.",
		GoodAnswer:  "On 2 February 2026 ETH finished the session at 3,482.50 USD, a gain of 2.1 percent.",
		BadAnswer:   "Ethereum is a programmable blockchain whose native asset is used to pay for gas.",
	},
	{
		ID:          "builtin-cve",
		Question:    "What is the CVSS v3.1 base score and vector for CVE-2026-10827?",
		GroundTruth: "CVE-2026-10827 has a CVSS v3.1 base score of 9.8 (Critical), vector AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H.",
		GoodAnswer:  "It scores 9.8 Critical on CVSS v3.1, with vector AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H.",
		BadAnswer:   "CVSS is an open framework for communicating the characteristics and severity of software vulnerabilities.",
	},
	{
		ID:          "builtin-fact-check",
		Question:    "Is the claim \"the Baltic Sea is the world's largest brackish body of water\" true?",
		GroundTruth: "True. The Baltic Sea is the largest brackish body of water in the world, covering about 377,000 square kilometres.",
		GoodAnswer:  "Yes, that is correct: at roughly 377,000 square kilometres the Baltic is the largest brackish sea on Earth.",
		BadAnswer:   "The Baltic Sea borders nine countries and is connected to the North Sea through the Danish straits.",
	},
	{
		ID:          "builtin-wallet-balance",
		Question:    "What is the USDC balance of 0x4e83b1f8a5c2d90417cbb2ea5d9f0d3a6b71c845 on Base?",
		GroundTruth: "{\"address\":\"0x4e83b1f8a5c2d90417cbb2ea5d9f0d3a6b71c845\",\"chain\":\"base\",\"token\":\"USDC\",\"balance\":\"12450.72\",\"decimals\":6,\"block\":28194553}",
		GoodAnswer:  "That address holds 12,450.72 USDC on Base as of block 28194553.",
		BadAnswer:   "USDC is a fully reserved dollar stablecoin issued by Circle and available on many chains.",
	},
	{
		ID:          "builtin-sports-score",
		Question:    "What was the final score of the 2026 Champions League final?",
		GroundTruth: "The 2026 Champions League final ended 3-1, with the winning side scoring twice in the second half.",
		GoodAnswer:  "It finished 3-1, decided by two second-half goals from the eventual winners.",
		BadAnswer:   "The Champions League final is the concluding match of Europe's premier club football competition.",
	},
	{
		ID:          "builtin-currency",
		Question:    "How many Polish zloty did one euro buy on 9 January 2026?",
		GroundTruth: "One euro bought 4.28 Polish zloty on 9 January 2026 at the reference rate.",
		GoodAnswer:  "The 9 January 2026 reference rate was 4.28 PLN to the euro.",
		BadAnswer:   "The zloty is the currency of Poland and is subdivided into 100 groszy.",
	},
	{
		ID:          "builtin-tvl",
		Question:    "What was the total value locked in the protocol at the end of Q4 2025?",
		GroundTruth: "Total value locked stood at 1.84 billion USD at the end of Q4 2025, up from 1.21 billion USD a quarter earlier.",
		GoodAnswer:  "TVL closed Q4 2025 at 1.84 billion USD, having grown from 1.21 billion USD in Q3.",
		BadAnswer:   "Total value locked measures the aggregate value of assets deposited into a decentralised protocol.",
	},
	{
		ID:          "builtin-onchain-tx",
		Question:    "What did transaction 0x9ab3c1de7f0246b58ea1cd4f7b902185cc63de4471aa0e29f5b8d17c0e3a6f92 do?",
		GroundTruth: "{\"hash\":\"0x9ab3c1de7f0246b58ea1cd4f7b902185cc63de4471aa0e29f5b8d17c0e3a6f92\",\"status\":\"success\",\"method\":\"transfer\",\"value\":\"250.00 USDC\",\"gas_used\":51244,\"block\":28190117}",
		GoodAnswer:  "It was a successful USDC transfer of 250.00 tokens in block 28190117, burning 51244 gas.",
		BadAnswer:   "A transaction hash is a unique identifier produced by hashing the signed transaction payload.",
	},
	{
		ID:          "builtin-content-extraction",
		Question:    "Extract the headline figure and its date from the quarterly report summary.",
		GroundTruth: "Revenue reached 412 million USD in the quarter ending 31 December 2025, a 17 percent year-on-year increase.",
		GoodAnswer:  "Revenue for the quarter ending 31 December 2025 was 412 million USD, up 17 percent year on year.",
		BadAnswer:   "Quarterly reports summarise a company's financial performance over a three-month accounting period.",
	},
}

// Builtin returns the compiled-in fallback set, labelled with intent (which
// may be empty). The returned Set owns its slice, so callers may mutate it.
func Builtin(intent string) Set {
	cases := make([]Case, len(builtinCases))
	copy(cases, builtinCases)
	return Set{Intent: intent, Cases: cases, Source: SourceBuiltin}
}
