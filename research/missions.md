# The 15 commercial missions

Source: https://hackathon.telegraphprotocol.com/missions and the 15 pages under `/missions/<slug>`, fetched 2026-10-07. Each mission page only server-renders its first buyer's three examples. The full data (every buyer, every example, every Intent) sits in the site's JavaScript bundle; I extracted it to `raw/site/missions.json` and the per-mission files in `raw/site/missions/`. The example text below is copied from that data. The "Our read" paragraphs are ours, not the site's.

How missions work, from `raw/site/missions.md` and `raw/site/rules.md`:
- Missions only steer the Apps & Agents track. Miners and Evaluators work on Intents, which are shared across all missions.
- An app team picks one mission in week one (2026-11-01 to 11-07).
- Each example is tagged Full (everything real on testnet except the denomination) or Mechanism (the economic claim only comes true at mainnet; say so on screen). The site says "Build one of these, or your own answer to the same problem."
- Missions with several buyers give each buyer its own three examples "so teams in the same mission do not build the same thing".
- Named companies are example buyers only. The site's footer says Telegraph is not affiliated with them.
- The site does not say how many teams can pick the same mission, or whether missions are weighted differently in judging. Nothing suggests they are.

Things every mission build needs, whatever the mission (from `raw/site/rules.md` and `raw/site/judging.md`): paid requests routed through Telegraph rather than direct API calls, a spend panel showing request, miner, amount, Sepolia tx hash and network label, at least one machine-to-machine leg with no human, chain ID / token address / price source in config, an on-screen testnet boundary line, and a settled transaction by the end of week two.

Patterns across the 102 examples (our reading of the data):
- About a third are Mechanism. Mechanism is not penalised, but calling it finished is disqualifying.
- "Republish as a miner" shows up again and again (surveillance feed, fund as a miner, index as a miner, repository as a miner, assistant that earns while you sleep). The site likes builds that both buy and sell.
- The 20% volume criterion favours builds that make many small paid decisions over a long run (expense ledger fleet, hourly allocation agent, cost-per-correct-answer leaderboard) over one-shot reports.
- The most shared Intents (WEB_SEARCH in 7 missions; QUESTION_ANSWERING and CORPORATE_REGISTRY_LOOKUP in 6) are where Miner competition, and so ranking quality, should be best.

| # | Mission | Sector | Buyers | Examples (Full / Mechanism) | Intents |
|---|---|---|---|---|---|
| 01 | Exchange | Global spot and derivatives venues | 1 | 3 (2 / 1) | 9 |
| 02 | Stablecoin | Stablecoin issuers and on-chain credit | 3 | 9 (5 / 4) | 23 |
| 03 | Institutional Markets | Privacy-first issuance and liquidity venues | 1 | 3 (3 / 0) | 7 |
| 04 | Legal | International law firms, Hong Kong and APAC | 1 | 3 (3 / 0) | 12 |
| 05 | Conflict Intelligence | Systematic macro and commodities funds | 3 | 9 (6 / 3) | 16 |
| 06 | Resources and Agriculture | Mines, cattle stations, grain growers | 3 | 9 (5 / 4) | 15 |
| 07 | Consumer Platform | Social, camera and messaging platforms | 3 | 9 (6 / 3) | 17 |
| 08 | Commodities | Physical commodity trading houses | 1 | 3 (1 / 2) | 8 |
| 09 | Personal Agent | OpenClaw, Hermes Agent, Kimi Claw | 3 | 9 (5 / 4) | 17 |
| 10 | Model Economy | Hugging Face, GitHub, OpenRouter | 3 | 9 (7 / 2) | 15 |
| 11 | Autonomous Systems | Robotics fleets and frontier hardware | 3 | 9 (7 / 2) | 12 |
| 12 | Mining and Power | Bitcoin miners and AI compute operators | 3 | 9 (6 / 3) | 16 |
| 13 | Asset Management | Thematic issuers and index providers | 4 | 12 (9 / 3) | 18 |
| 14 | Web3 Native and DeFi | Onchain traders, conditional contracts, whitehat security | 1 | 3 (1 / 2) | 8 |
| 15 | Consumer Automation | Retail consumers, travel and e-commerce | 1 | 3 (3 / 0) | 10 |

Measured from `raw/site/missions.json` on 2026-10-07: 102 example builds in total, 69 Full and 33 Mechanism.

## 01. Exchange

Source: https://hackathon.telegraphprotocol.com/missions/exchange (full text: `raw/site/missions/exchange.md`)

- Sector: Global spot and derivatives venues
- Summary (site): An autonomous listings desk that buys contract audit, contributor authenticity, holder concentration and sanctions exposure in parallel, and returns a signed listing risk memo with a cost line at the bottom.
- The problem (site): Listing reviews take weeks of analyst time, surveillance is bought per seat from a single in-house model, and counterparty checks mean exposing your book.
- What they want built (site): An exchange desk that runs on bought intelligence: every listing, alert and counterparty decision arrives with the receipts that informed it and a cost line.

**Our read.** Mostly crypto-native intents with fast, checkable answers (on-chain reads, sanctions, liquidity depth). The listings desk is the site's own worked example on /how-it-works, so expect several teams to build it. The site tags two of the three as Full, meaning everything but the denomination is real on testnet. The solvency handshake needs a second agent acting as the counterparty, which is the 'machines transact' leg for free. What you would need: a token or contract to analyse (a real pending listing, per the brief), a memo generator, and a spend panel that adds up five or so receipts.

### Example buyer: Kraken, Gate.io, Binance (Global spot and derivatives venues)

**The autonomous listings desk** [Full]. End result: Signed listing risk memo with a cost line.

A token listing application arrives. An agent fires parallel paid requests through Telegraph: contract audit, commit history and contributor authenticity, holder concentration, sanctions exposure on treasury addresses, and bot-versus-human analysis of the project's social following. The output is a signed listing risk memo with a verification hash and a cost line at the bottom. Run it against a real pending listing candidate and print the total: a few dollars and ninety seconds, against weeks of analyst time.

Buys: SMART_CONTRACT_AUDIT, ONCHAIN_METRIC_VERIFY, SANCTIONS_SCREENING_MATCH, SOCIAL_BOT_DETECTION, CODE_REVIEW

**Surveillance that only bills when it finds something** [Full]. End result: A ranked alert feed, resold as a miner.

A market-integrity agent buys order-book anomaly detection continuously through Telegraph rather than running one in-house model. Each request routes to the miner currently ranked best for it, and the venue pays per request instead of per seat. Then invert it: the surveillance agent republishes its consolidated alert feed as a miner, so compliance agents at other venues can buy from it.

Buys: WASH_TRADING_DETECTION, LIQUIDITY_DEPTH_VERIFY

**The solvency handshake** [Mechanism]. End result: Mutual solvency check before credit.

Two exchange agents verify each other before extending counterparty credit. Each buys a solvency attestation on the other through Telegraph, without either book being exposed. The verification and the cross-agent purchase run fully on testnet. The credit decision that follows needs mainnet, and a counterparty willing to be the other side.

Buys: ASSET_RESERVE_ATTESTATION, ONCHAIN_METRIC_VERIFY, CROSS_CHAIN_STATE_VERIFY

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| SMART_CONTRACT_AUDIT | Hybrid | < 8s | High | 2 |
| ONCHAIN_METRIC_VERIFY | Deterministic | < 2s | Medium | 4 |
| SANCTIONS_SCREENING_MATCH | Hybrid | < 500ms | Medium | 5 |
| SOCIAL_BOT_DETECTION | Non-deterministic | < 2s | High | 4 |
| CODE_REVIEW | Non-deterministic | < 5s | High | 2 |
| WASH_TRADING_DETECTION | Hybrid | < 4s | High | 3 |
| LIQUIDITY_DEPTH_VERIFY | Deterministic | < 500ms | Medium | 3 |
| ASSET_RESERVE_ATTESTATION | Deterministic | < 5s | High | 4 |
| CROSS_CHAIN_STATE_VERIFY | Deterministic | < 3s | High | 3 |

## 02. Stablecoin

Source: https://hackathon.telegraphprotocol.com/missions/stablecoin (full text: `raw/site/missions/stablecoin.md`)

- Sector: Stablecoin issuers and on-chain credit
- Summary (site): An agent fleet with a real expense ledger, compliance screening attached to the payment itself as a proof, and a machine that opens a vault, borrows, spends on intelligence, earns as a miner and repays.
- The problem (site): Agent spending looks nothing like a card payment or a wire, so no existing reporting, compliance or treasury tooling captures it.
- What they want built (site): Money infrastructure for machines: agents that pay, screen, borrow and rebalance on verified evidence, with every settlement countable on chain.

**Our read.** The widest mission: three buyers, nine examples, 23 intents. The agent expense ledger is the one example built to score on the 20% transaction-volume criterion: the site itself says the headline number is settlement count, 'tens of thousands of individual payments' over 30 days. That only works if you start early and keep a fleet running, which also clears the week-two checkpoint. Several examples are Mechanism (trade finance, gold-backed wallets, the borrowing agent) and must say on screen what waits for mainnet.

### Example buyer: Circle (Fiat-backed stablecoin issuer)

**The agent expense ledger** [Full]. End result: Expense ledger: burn per category, cost per task.

A fleet of agents runs for the full 30 days, paying for every request, with a dashboard showing burn per intelligence category, cost per completed task, and automated top-up when a wallet runs low. The headline number is settlement count, and it is genuine: tens of thousands of individual payments executed. Agent spending is a transaction class that no existing reporting captures, because it looks nothing like a card payment or a wire.

Buys: CRYPTO_TRANSFER_VERIFY, TASK_EXECUTION_QUALITY, GAS_PRICE

**Compliance attached to the payment itself** [Full]. End result: A payment that carries its own compliance proof.

Before an agent pays a miner, it buys a screening request: sanctions status, address risk score, jurisdiction eligibility. The verified result is attached to the payment as a proof, so the payment carries its own defensibility. Machine-to-machine Travel Rule mechanics, implemented rather than described.

Buys: SANCTIONS_SCREENING_MATCH, TRANSACTION_RISK, FRAUD_RISK, REGULATORY_FILING_MONITOR

**Treasury agents choosing on evidence** [Mechanism]. End result: Evidence-backed rebalance, simulated until mainnet.

An autonomous treasury agent buys reserve-quality and cross-chain liquidity-depth answers through Telegraph, then rebalances on what it learns. The buying and the decision logic are real and auditable now. The rebalance runs against live market data as a simulation until mainnet, and the demo says so on screen.

Buys: ASSET_RESERVE_ATTESTATION, LIQUIDITY_DEPTH_VERIFY, CROSS_CHAIN_STATE_VERIFY

### Example buyer: Tether (USDT) (Global dollar stablecoin issuer)

**Machine-settled trade finance** [Mechanism]. End result: Payment released only against verified shipment facts.

An agent releases payment against a shipment only after buying verified bill-of-lading, vessel position and customs-clearance answers through Telegraph. The conditional logic, the verification and the release trigger all run for real on testnet. The corridor economics arrive with mainnet.

Buys: VESSEL_TELEMETRY_VERIFY, DOCUMENT_AUTHENTICITY, PACKAGE_STATUS

**Edge agents that pay when they can reach the network** [Full]. End result: Offline-first agent with cached verified answers.

Agents running on cheap local hardware in low-connectivity conditions queue their requests, buy in a burst when a connection appears, and cache the verified answers locally. This proves the network works outside a data centre, and nothing about it needs mainnet to be true.

Buys: QUESTION_ANSWERING, FX_NOW, WEATHER_CHECK

**Gold-collateralised agent wallets** [Mechanism]. End result: Intelligence budget funded from tokenised gold.

An agent funds its intelligence budget from a tokenised gold position rather than a cash balance, converting only what it spends. The conversion and spend path are built end to end; the collateral is test-denominated until mainnet. Pairs with the mining examples in Mission 06.

Buys: ASSET_RESERVE_ATTESTATION, CRYPTO_PRICE, FX_NOW

### Example buyer: Sky (DAI) (Decentralised stablecoin protocol)

**A machine with a balance sheet** [Mechanism]. End result: Borrow, spend, earn and repay, all by one agent.

An agent opens a collateralised vault, borrows, spends on intelligence, earns by reselling a composite answer as a miner, and repays. Full cycle, fully built, running on testnet collateral. Autonomous credit is the most under-built idea in the agent economy and this demonstrates the whole mechanism. Label the denomination everywhere the word "earned" appears on screen.

Buys: FINANCIAL_DATA, CRYPTO_YIELD_RATE, ONCHAIN_METRIC_VERIFY

**Collateral quality bought per request** [Full]. End result: On-chain parameter proposal with every input receipted.

Risk parameters for real-world-asset collateral are set today by committee and vendor data. Instead, an agent buys verified answers on collateral quality through Telegraph, and the resulting parameter change is proposed on-chain with every input receipted. The analysis is real work product regardless of which network settled it.

Buys: FINANCIAL_DATA, ASSET_RESERVE_ATTESTATION, CORPORATE_REGISTRY_LOOKUP

**A treasury that shows its working** [Full]. End result: Governance proposal with its receipts attached.

A governance execution agent buys verified analysis before rebalancing or voting, and attaches the receipts to the proposal. Voters audit not just the decision but what the machine paid to inform it, and which inputs disagreed.

Buys: LIQUIDITY_DEPTH_VERIFY, CRYPTO_YIELD_RATE, MACRO_ECONOMIC_INDICATOR, TEXT_SUMMARIZATION

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| CRYPTO_TRANSFER_VERIFY | Deterministic | < 1.5s | Medium | 5 |
| TASK_EXECUTION_QUALITY | Non-deterministic | < 2s | Medium | 5 |
| GAS_PRICE | Deterministic | not given | not given | 1 |
| SANCTIONS_SCREENING_MATCH | Hybrid | < 500ms | Medium | 5 |
| TRANSACTION_RISK | Non-deterministic | < 250ms | High | 1 |
| FRAUD_RISK | Non-deterministic | < 350ms | High | 2 |
| REGULATORY_FILING_MONITOR | Deterministic | < 3s | Medium | 5 |
| ASSET_RESERVE_ATTESTATION | Deterministic | < 5s | High | 4 |
| LIQUIDITY_DEPTH_VERIFY | Deterministic | < 500ms | Medium | 3 |
| CROSS_CHAIN_STATE_VERIFY | Deterministic | < 3s | High | 3 |
| VESSEL_TELEMETRY_VERIFY | Deterministic | < 1.5s | Medium | 3 |
| DOCUMENT_AUTHENTICITY | Hybrid | < 2.5s | High | 4 |
| PACKAGE_STATUS | Deterministic | < 500ms | Low | 2 |
| QUESTION_ANSWERING | Hybrid | < 2s | High | 6 |
| FX_NOW | Deterministic | < 200ms | Low | 4 |
| WEATHER_CHECK | Deterministic | not given | not given | 4 |
| CRYPTO_PRICE | Deterministic | not given | not given | 3 |
| FINANCIAL_DATA | Deterministic | not given | not given | 3 |
| CRYPTO_YIELD_RATE | Deterministic | < 1.2s | Medium | 2 |
| ONCHAIN_METRIC_VERIFY | Deterministic | < 2s | Medium | 4 |
| CORPORATE_REGISTRY_LOOKUP | Deterministic | < 2.5s | Medium | 6 |
| MACRO_ECONOMIC_INDICATOR | Deterministic | < 2s | Low | 5 |
| TEXT_SUMMARIZATION | Non-deterministic | < 3s | High | 4 |

## 03. Institutional Markets

Source: https://hackathon.telegraphprotocol.com/missions/institutional-markets (full text: `raw/site/missions/institutional-markets.md`)

- Sector: Privacy-first issuance and liquidity venues
- Summary (site): A defensible mark on a private asset, an autonomous issuance desk that prices every input, and pre-trade diligence between two agents where neither sees the other book.
- The problem (site): Private assets are marked on opinion, issuance memos take weeks of paid advisers, and institutions will not expose their books to run diligence on each other.
- What they want built (site): Institutional workflows where every input is priced and provable, and counterparties verify each other without either side exposing its book.

**Our read.** One buyer (Temple Digital Group), three Full examples. Heavy on finance reference data: FINANCIAL_DATA, LOAN_INTEREST_RATE_QUOTE, MACRO_ECONOMIC_INDICATOR, FX_NOW, CORPORATE_REGISTRY_LOOKUP. The pre-trade diligence example is two agents checking each other, so it covers rule 3 directly. The hard part is the commercial summary: you need a believable number for what a NAV mark or an issuance memo costs today.

### Example buyer: Temple Digital Group (Privacy-first institutional issuance and liquidity venue)

**A defensible mark on a private asset** [Full]. End result: NAV with provenance on every pricing input.

A tokenized private-credit or commodity position needs a NAV. An agent buys each pricing input through Telegraph, routed to the miner ranked best for it. Privacy preserved, provenance intact. The mark is real and it is defensible today.

Buys: FINANCIAL_DATA, LOAN_INTEREST_RATE_QUOTE, MACRO_ECONOMIC_INDICATOR, FX_NOW

**The autonomous issuance desk** [Full]. End result: Draft issuance memo with a cost line.

An issuer agent assembles a note issuance by purchasing entity verification, jurisdiction eligibility, comparable issuance terms and rate curves as discrete paid requests, then produces a draft issuance memo with every input priced and provable. Show the total cost next to what the same memo costs today.

Buys: CORPORATE_REGISTRY_LOOKUP, SANCTIONS_SCREENING_MATCH, LOAN_INTEREST_RATE_QUOTE, MACRO_ECONOMIC_INDICATOR, REGULATORY_FILING_MONITOR

**Pre-trade diligence between strangers** [Full]. End result: A trade that clears, or does not, on verified inputs.

A buy-side agent and a sell-side agent each buy counterparty and collateral-quality answers before agreeing terms. Neither sees the other's book, both see verified inputs, and the trade either clears or does not. Institutional machines transacting without trusting each other, with the diligence exchange complete on testnet.

Buys: CORPORATE_REGISTRY_LOOKUP, SANCTIONS_SCREENING_MATCH, FINANCIAL_DATA

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| FINANCIAL_DATA | Deterministic | not given | not given | 3 |
| LOAN_INTEREST_RATE_QUOTE | Deterministic | < 1s | Low | 2 |
| MACRO_ECONOMIC_INDICATOR | Deterministic | < 2s | Low | 5 |
| FX_NOW | Deterministic | < 200ms | Low | 4 |
| CORPORATE_REGISTRY_LOOKUP | Deterministic | < 2.5s | Medium | 6 |
| SANCTIONS_SCREENING_MATCH | Hybrid | < 500ms | Medium | 5 |
| REGULATORY_FILING_MONITOR | Deterministic | < 3s | Medium | 5 |

## 04. Legal

Source: https://hackathon.telegraphprotocol.com/missions/legal (full text: `raw/site/missions/legal.md`)

- Sector: International law firms, Hong Kong and APAC
- Summary (site): Regulatory monitoring with a chain of custody, an overnight five-jurisdiction diligence pack with per-item cost, and two agents negotiating a services agreement on paid evidence.
- The problem (site): Firms will not rely on research they cannot evidence, and cross-border diligence is billed by the hour and delivered in days.
- What they want built (site): Legal work priced per fact rather than per hour: machine-gathered research and diligence that carries its own chain of custody.

**Our read.** One buyer group (APAC law firms), three Full examples. Mostly text intents: REGULATORY_FILING_MONITOR, CONTENT_EXTRACTION, TEXT_SUMMARIZATION, LANGUAGE_TRANSLATION, WEB_SEARCH, FACT_CHECK. Several of these are Non-deterministic or Hybrid, so ranking quality may matter more to the output than in an on-chain mission. The negotiating-agents example has the machine-to-machine leg built in.

### Example buyer: King & Wood Mallesons, Deacons, Linklaters, Baker McKenzie, Clifford Chance (International law firms in Hong Kong and APAC)

**Regulatory monitoring with a chain of custody** [Full]. End result: Citable regulatory digest, every item receipted.

An agent buys regulator-publication monitoring across the SFC, HKMA, MAS, the EU and the US through Telegraph. Each answer carries a receipt and a timestamp, so a machine-gathered fact can be cited with a record of where it came from and when. Firms will not rely on research they cannot evidence, and the evidence here is as good on testnet as it will be on mainnet.

Buys: REGULATORY_FILING_MONITOR, CONTENT_EXTRACTION, TEXT_SUMMARIZATION, LANGUAGE_TRANSLATION

**The overnight diligence pack** [Full]. End result: Five-jurisdiction diligence pack with per-item cost.

Client onboarding across five jurisdictions. An agent buys corporate registry lookups, sanctions screening, litigation history and adverse media, then assembles a diligence pack with a per-item cost and proof attached. Print the invoice the machine generated next to the invoice a firm would have generated. This is finished work product, not a prototype.

Buys: CORPORATE_REGISTRY_LOOKUP, SANCTIONS_SCREENING_MATCH, WEB_SEARCH, FACT_CHECK, SENTIMENT_ANALYSIS

**Two agents negotiating with paid evidence** [Full]. End result: Agreed terms in escrow, with a receipt trail per clause.

Two agents negotiate a services agreement. Before conceding a clause, each buys clause benchmarking and enforceability answers for the governing jurisdiction. Terms escrow on-chain. What you get is two machines haggling with a full receipt trail of what each paid to learn, which is legal work priced per fact rather than per hour.

Buys: CONTRACT_OBLIGATION_AUDIT, QUESTION_ANSWERING, SEMANTIC_SIMILARITY, REGULATORY_FILING_MONITOR

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| REGULATORY_FILING_MONITOR | Deterministic | < 3s | Medium | 5 |
| CONTENT_EXTRACTION | Hybrid | not given | not given | 2 |
| TEXT_SUMMARIZATION | Non-deterministic | < 3s | High | 4 |
| LANGUAGE_TRANSLATION | Non-deterministic | < 1.5s | High | 2 |
| CORPORATE_REGISTRY_LOOKUP | Deterministic | < 2.5s | Medium | 6 |
| SANCTIONS_SCREENING_MATCH | Hybrid | < 500ms | Medium | 5 |
| WEB_SEARCH | Hybrid | not given | not given | 7 |
| FACT_CHECK | Hybrid | not given | not given | 5 |
| SENTIMENT_ANALYSIS | Hybrid | < 300ms | Medium | 3 |
| CONTRACT_OBLIGATION_AUDIT | Non-deterministic | < 4s | High | 3 |
| QUESTION_ANSWERING | Hybrid | < 2s | High | 6 |
| SEMANTIC_SIMILARITY | Deterministic | < 250ms | Low | 1 |

## 05. Conflict Intelligence

Source: https://hackathon.telegraphprotocol.com/missions/conflict-intelligence (full text: `raw/site/missions/conflict-intelligence.md`)

- Sector: Systematic macro and commodities funds
- Summary (site): An escalation score that traces to a specific input at a specific price, media forensics bought before a position is sized, and one verified answer mapped across rates, FX and energy at once.
- The problem (site): Conflict signals move markets within minutes, but they are often fabricated, rarely sourced, and sold as indices nobody can decompose.
- What they want built (site): Conflict intelligence a systematic book can trade: every signal traces to a specific input at a specific price, with disagreement between sources left visible.

**Our read.** Three macro funds, nine examples. Leans on the hardest intents to supply: SATELLITE_IMAGERY_ANALYSIS, MEDIA_FORENSIC_VERIFY, VESSEL_TELEMETRY_VERIFY, LIVE_PORT_CONGESTION. Before picking this mission, check those intents have live Miners on testnet; if they do not, the app cannot buy them and rule 1 fails. 'The fund as a miner' is a build that sells as well as buys, which the site seems to like (it appears in several missions).

### Example buyer: Bridgewater Associates (Systematic global macro fund)

**An escalation score you can trace to its source** [Full]. End result: Country escalation score, disagreement visible.

An agent buys military movement corroboration, sanctions and policy announcements, and provenance-checked media through Telegraph, and produces a country-level escalation score with the disagreement between inputs left visible rather than smoothed away. A signal that traces to a specific input at a specific price is worth more to a systematic book than an index nobody can decompose.

Buys: MEDIA_FORENSIC_VERIFY, FACT_CHECK, WEB_SEARCH, SATELLITE_IMAGERY_ANALYSIS

**The gap between reported and observed** [Full]. End result: The priced gap between reported and observed.

Official trade and production statistics out of sanctioned or opaque economies are political documents. An agent buys independent corroboration - port throughput, vessel draft, night lights, rail loadings - and prices the distance between what was reported and what was observed. That gap is a macro view in itself, and it is currently produced slowly and expensively by consultants.

Buys: VESSEL_TELEMETRY_VERIFY, LIVE_PORT_CONGESTION, SATELLITE_IMAGERY_ANALYSIS, MACRO_ECONOMIC_INDICATOR

**Research priced per fact** [Mechanism]. End result: Country note with cost and proof per input.

Every input in a country note carries its cost and its proof, so a reader sees what the conclusion cost to reach and which inputs contradicted each other. The provenance is real today. Replacing a research subscription with per-request procurement needs mainnet.

Buys: FACT_CHECK, WEB_SEARCH, TEXT_SUMMARIZATION

### Example buyer: Citadel (Multi-strategy fund, commodities and energy)

**Conflict to barrel** [Full]. End result: Supply disruption estimate, in barrels.

When a conflict signal fires, an agent buys strait transit counts, dark-fleet detection, refinery and terminal thermal anomalies, and war-risk insurance rate changes, then converts them into a supply disruption estimate in the units the desk trades. Physical corroboration is useless to an energy trader until it is denominated in supply.

Buys: VESSEL_TELEMETRY_VERIFY, LIVE_PORT_CONGESTION, SATELLITE_IMAGERY_ANALYSIS, WEB_SEARCH

**Provenance before the position** [Full]. End result: Position sized on verified content.

A claim about a strike on energy infrastructure moves the market within minutes and is fabricated often enough to matter. The agent buys image and video forensics, frame geolocation, upload history and posting-network analysis through Telegraph, each routed to the miner ranked best for it, and the position is sized on verified content rather than on whichever narrative moved first.

Buys: MEDIA_FORENSIC_VERIFY, SOCIAL_BOT_DETECTION, IMAGE_CAPTIONING, SATELLITE_IMAGERY_ANALYSIS, WEB_SEARCH

**Paying for depth only at the tail** [Mechanism]. End result: Spend that concentrates where it mattered.

The agent buys nothing during a quiet month and buys deeply when a threshold is crossed, against a vendor model that charges the same either way. Show spend concentrated in the periods where it mattered. The behaviour is real on testnet; attributing P&L to it needs live positions.

Buys: FACT_CHECK, VESSEL_TELEMETRY_VERIFY, MEDIA_FORENSIC_VERIFY

### Example buyer: Brevan Howard (Global macro fund with a digital assets arm)

**One answer, three desks** [Full]. End result: One purchase mapped across rates, FX and energy.

An agent buys verified conflict inputs once and maps them across rates, FX and energy simultaneously. The same purchased answer serves multiple books, so cost per desk falls with every reuse. Reuse economics is the strongest argument for per-request pricing over per-seat licensing, and it only works when the answer is portable and proved.

Buys: FACT_CHECK, FX_NOW, LOAN_INTEREST_RATE_QUOTE, GRID_POWER_PRICE

**The fund as a miner** [Full]. End result: Composite conflict index, sold as a miner.

The agent republishes its composite conflict index as a paid answer other agents buy. Buyer becomes seller inside one demo, which is the clearest possible picture of a two-sided machine market.

Buys: FACT_CHECK, SENTIMENT_ANALYSIS, TEXT_SUMMARIZATION

**Verified off-chain facts for on-chain execution** [Mechanism]. End result: On-chain execution with provable off-chain inputs.

Strategies executing on-chain still depend on off-chain facts, and an allocator will ask where those facts came from. Provenance attached to the input is the answer. The proof works now; the execution economics arrive with mainnet.

Buys: FACT_CHECK, EVENT_OUTCOME_RESOLUTION, CROSS_CHAIN_STATE_VERIFY

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| MEDIA_FORENSIC_VERIFY | Non-deterministic | < 6s | High | 2 |
| FACT_CHECK | Hybrid | not given | not given | 5 |
| WEB_SEARCH | Hybrid | not given | not given | 7 |
| SATELLITE_IMAGERY_ANALYSIS | Non-deterministic | < 12s | High | 3 |
| VESSEL_TELEMETRY_VERIFY | Deterministic | < 1.5s | Medium | 3 |
| LIVE_PORT_CONGESTION | Hybrid | < 3s | Medium | 3 |
| MACRO_ECONOMIC_INDICATOR | Deterministic | < 2s | Low | 5 |
| TEXT_SUMMARIZATION | Non-deterministic | < 3s | High | 4 |
| SOCIAL_BOT_DETECTION | Non-deterministic | < 2s | High | 4 |
| IMAGE_CAPTIONING | Non-deterministic | < 2.5s | High | 3 |
| FX_NOW | Deterministic | < 200ms | Low | 4 |
| LOAN_INTEREST_RATE_QUOTE | Deterministic | < 1s | Low | 2 |
| GRID_POWER_PRICE | Deterministic | < 1s | Low | 3 |
| SENTIMENT_ANALYSIS | Hybrid | < 300ms | Medium | 3 |
| EVENT_OUTCOME_RESOLUTION | Hybrid | < 5s | High | 4 |
| CROSS_CHAIN_STATE_VERIFY | Deterministic | < 3s | High | 3 |

## 06. Resources and Agriculture

Source: https://hackathon.telegraphprotocol.com/missions/resources-and-agriculture (full text: `raw/site/missions/resources-and-agriculture.md`)

- Sector: Mines, cattle stations, grain growers
- Summary (site): A days-to-impact figure per site keyed to geolocation, a destocking clock measured in weeks of carrying capacity, and a yield forecast published against the official estimate.
- The problem (site): Weather, logistics and land decisions carry board-level money, yet they are made on instinct and a weather app, and operating data is never shared because sharing means identifying yourself.
- What they want built (site): Site-level decisions priced per request: days-to-impact, weeks of carrying capacity left, and yield forecasts published against the official number.

**Our read.** Three buyer types with no company names (gold mines, cattle farmers, corn growers), nine examples. Built around WEATHER_FORECAST_VERIFY, SATELLITE_IMAGERY_ANALYSIS and SENSOR_TELEMETRY_VERIFY. Season I's third-place Miner, Oathcast Weather, served WEATHER_FORECAST, a related but separate core Intent. So weather supply exists in some form; whether WEATHER_FORECAST_VERIFY has Miners is unknown. SATELLITE_IMAGERY_ANALYSIS is Non-deterministic, High complexity, target under 12s in the catalogue, the slowest and hardest of the set.

### Example buyer: Gold mines

**Days-to-impact** [Full]. End result: Days-to-impact per site, haulage pre-booked.

An agent buys Bureau of Meteorology forecasts, satellite soil moisture, cyclone tracking, road and rail closure feeds, and port congestion, keyed to mine geolocation. It produces a days-to-impact figure per site and pre-books alternate haulage before the corridor closes. Extreme weather in Australia is a board-level number and nobody currently has it priced per request. The forecast is right or wrong on its own merits.

Buys: WEATHER_FORECAST_VERIFY, SATELLITE_IMAGERY_ANALYSIS, LIVE_PORT_CONGESTION, ROUTE_ETA, TRAVEL_DISRUPTION

**Auditable machine decisions** [Mechanism]. End result: Hedge trigger with a reconstructable audit trail.

When weather, logistics and spot conditions cross a threshold, the agent buys a confirming set of answers through Telegraph before triggering a hedge. Every input has a receipt, so a risk committee can reconstruct exactly why the machine acted and what it paid to be sure. The audit trail is complete today; the hedge execution is simulated.

Buys: WEATHER_FORECAST_VERIFY, SHIPMENT_DELAY_RISK, ROUTE_ETA, STOCK_PRICE

**Competitors trading intelligence anonymously** [Full]. End result: Anonymous site data, sold as a miner.

One mine publishes its on-site sensor output as a miner: regional dust, groundwater, grid draw, road conditions. Neighbouring operators' agents buy from it without either party negotiating a data-sharing agreement. Mining is an industry where operating data has obvious value and no distribution, because sharing it currently means identifying yourself.

Buys: SENSOR_TELEMETRY_VERIFY, AIR_QUALITY_INDEX, WEATHER_CHECK

### Example buyer: Cattle farmers

**The destocking clock** [Full]. End result: Weeks of carrying capacity left.

An agent buys satellite pasture biomass, water point telemetry, seasonal rainfall outlook, and feed and freight prices, then produces a single number: weeks of carrying capacity left. Cattle is a timing business, and the decision to destock or agist carries more weight than any other decision on the property. It is currently made on instinct and a weather app.

Buys: SATELLITE_IMAGERY_ANALYSIS, SENSOR_TELEMETRY_VERIFY, WEATHER_FORECAST_VERIFY, SHIP_RATE_ETA, LIVE_SHELF_PRICE

**Provenance the buyer's machine can verify** [Full]. End result: Chain-of-custody pack the importer's agent buys.

For export cattle, an agent assembles a chain-of-custody pack: feed history, treatment records, transport and welfare telemetry, each verified and proved. The importer's agent buys the pack directly. Farm operating data stops being paperwork and becomes a product with a price.

Buys: SENSOR_TELEMETRY_VERIFY, DOCUMENT_AUTHENTICITY

**Machine-negotiated agistment** [Mechanism]. End result: Agistment booked machine to machine.

One property's agent publishes verified spare pasture and water availability as a miner. A drought-affected property's agent finds it, buys the verification, and books agistment automatically. Discovery, verification and booking all run now. Money moving between two farms waits for mainnet.

Buys: SATELLITE_IMAGERY_ANALYSIS, SENSOR_TELEMETRY_VERIFY, WEATHER_FORECAST_VERIFY

### Example buyer: Corn growers

**Beating the official estimate** [Full]. End result: Yield forecast published before the official report.

An agent buys soil moisture, growing degree days, pest and disease pressure, and satellite crop health through Telegraph across a growing region, and produces a yield forecast ahead of the government report. Publish the machine's number and the official number side by side after release. If the machine lands close, that chart stands on its own and no network status undermines it.

Buys: SATELLITE_IMAGERY_ANALYSIS, WEATHER_FORECAST_VERIFY, MACRO_ECONOMIC_INDICATOR, SENSOR_TELEMETRY_VERIFY

**Autonomous input procurement** [Mechanism]. End result: Input orders timed to the weather window.

The agent buys fertiliser and fuel price answers plus application weather windows, then places input orders and locks forward contracts inside the window. The intelligence purchase and the decision are real. Order placement is simulated against live prices, so the saving is calculated rather than banked.

Buys: WEATHER_FORECAST_VERIFY, SHIP_RATE_ETA, LIVE_SHELF_PRICE

**Parametric payout without an adjuster** [Mechanism]. End result: Payout agreed on proved facts.

A hail or drought event triggers an insurer's agent and a grower's agent to each buy verified weather and satellite answers. They agree on the proved facts and the payout settles automatically with the evidence attached. No claim form, no field visit. The agreement mechanism is complete; the payout is test-denominated until mainnet.

Buys: WEATHER_FORECAST_VERIFY, SATELLITE_IMAGERY_ANALYSIS, EVENT_OUTCOME_RESOLUTION

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| WEATHER_FORECAST_VERIFY | Deterministic | < 1s | Low | 5 |
| SATELLITE_IMAGERY_ANALYSIS | Non-deterministic | < 12s | High | 3 |
| LIVE_PORT_CONGESTION | Hybrid | < 3s | Medium | 3 |
| ROUTE_ETA | Deterministic | < 500ms | Low | 2 |
| TRAVEL_DISRUPTION | Deterministic | < 1s | Medium | 2 |
| SHIPMENT_DELAY_RISK | Non-deterministic | < 2s | High | 1 |
| STOCK_PRICE | Deterministic | not given | not given | 1 |
| SENSOR_TELEMETRY_VERIFY | Deterministic | < 400ms | Medium | 4 |
| AIR_QUALITY_INDEX | Deterministic | < 800ms | Low | 1 |
| WEATHER_CHECK | Deterministic | not given | not given | 4 |
| SHIP_RATE_ETA | Hybrid | < 1s | Medium | 3 |
| LIVE_SHELF_PRICE | Deterministic | < 2s | Low | 4 |
| DOCUMENT_AUTHENTICITY | Hybrid | < 2.5s | High | 4 |
| MACRO_ECONOMIC_INDICATOR | Deterministic | < 2s | Low | 5 |
| EVENT_OUTCOME_RESOLUTION | Hybrid | < 5s | High | 4 |

## 07. Consumer Platform

Source: https://hackathon.telegraphprotocol.com/missions/consumer-platform (full text: `raw/site/missions/consumer-platform.md`)

- Sector: Social, camera and messaging platforms
- Summary (site): A model that pays for what it does not know, a camera lens that buys a verdict on whether what it sees is real, and marketplace agents that verify each other before money moves.
- The problem (site): Consumer platforms are flooded with synthetic content, counterfeits and scams, and verification currently costs more than the thing being verified.
- What they want built (site): Consumer experiences where a model, a lens or a marketplace buys a verified answer in the moment, with the price and the proof visible to the user.

**Our read.** Grok, Snapchat and Facebook as example buyers, nine examples. Mix of Q&A, fact checking, media forensics, product authenticity and pricing. 'Model versus market' (publish a win rate over a thousand questions) is a natural volume generator. Season I's top app, Scam Shield, sat in this space (scam detection inside Gmail and SMS), which is a useful reference point.

### Example buyer: Grok (AI assistant built into a social network)

**The model that pays for what it does not know** [Full]. End result: Inline answer with its price and proof.

An agent hits a question outside its context and, inside the response, buys the answer from Telegraph miners, showing the price and the proof inline. It reframes a model as a buyer of intelligence rather than a container of it. The answer it gets back is correct or it is not, and that is verifiable today.

Buys: QUESTION_ANSWERING, WEB_SEARCH, FACT_CHECK

**Receipts** [Full]. End result: Public verdict post with a receipt link.

An X-native agent that, when tagged on a claim, buys verification through Telegraph and posts the verified verdict with a link to the receipt. Every use of it is a public post that shows the network working.

Buys: FACT_CHECK, MEDIA_FORENSIC_VERIFY, SOCIAL_BOT_DETECTION

**Model versus market** [Full]. End result: Published win rate across a thousand questions.

The same question goes to the model and to the open market of miners. The agent compares, scores, and pays only when the market beats the model. Run it across a thousand questions and publish the win rate.

Buys: QUESTION_ANSWERING, LLM_OUTPUT_EVALUATION

### Example buyer: Snapchat (Camera-first messaging app)

**A lens that tells you what is real** [Full]. End result: A verified verdict on the frame in under two seconds.

Point the camera at anything and the lens agent buys a verdict. Is this image or video AI-generated, and by roughly what. Is this trading card authentic, and what have graded comparables sold for. Is this ad making a claim that has been checked, and by whom. Three different questions, each routed by Telegraph to the miner ranked best for it, one verified answer overlaid on the frame in under two seconds. That audience is the one most exposed to synthetic content, counterfeit collectibles and scam advertising, and the camera is already pointed at all three.

Buys: MEDIA_FORENSIC_VERIFY, PRODUCT_AUTHENTICITY, FACT_CHECK, IMAGE_CAPTIONING, LIVE_SHELF_PRICE

**The map as a live market** [Mechanism]. End result: Hyperlocal answers supplied by other users' devices.

Agents buy hyperlocal verified answers keyed to a location: queue length, crowd density, micro-forecast, venue conditions. The miners supplying those answers can include other users' devices publishing what they already sense. The two-sided flow is fully demonstrable. Phones actually earning is the mainnet version, so do not overclaim it.

Buys: WEATHER_FORECAST_VERIFY, SENSOR_TELEMETRY_VERIFY

**Point, compare, buy** [Mechanism]. End result: A verified purchase option, bought from the camera.

Point the camera at a handbag or a pair of sneakers. The agent identifies it, then requests the best verified purchase option through Telegraph: a real retailer, in stock, at a price and delivery window the serving miner has to stand behind. Miners are ranked on whether their answers hold up, so returning a dead listing or a counterfeit storefront costs them their ranking. The purchase completes in-app without leaving the camera. Identification, competition and scoring all run on testnet; real checkout is the mainnet half.

Buys: IMAGE_CAPTIONING, LIVE_SHELF_PRICE, SKU_IN_STOCK, URL_SAFE

### Example buyer: Facebook (Social network with a peer-to-peer marketplace)

**Marketplace agents that verify each other** [Full]. End result: A used-goods trade both agents verified first.

A buyer agent and a seller agent on a used-goods listing each buy authenticity checks, price history and counterparty reputation before agreeing. Fraud is the largest unsolved problem on peer-to-peer marketplaces, and it is unsolved because verification currently costs more than the transaction. Priced per request, it does not.

Buys: PRODUCT_AUTHENTICITY, LIVE_SHELF_PRICE, FRAUD_RISK

**Glasses that buy context** [Full]. End result: Spend per glance over a twenty-minute walk.

A wearable agent buys translation, object identification or local knowledge per glance rather than streaming everything to a central model. End the demo on a number: what the glasses spent on a twenty-minute walk, and what they learned for it.

Buys: LANGUAGE_TRANSLATION, IMAGE_CAPTIONING, QUESTION_ANSWERING

**A machine-to-machine ad clearing** [Mechanism]. End result: Ad placement priced on verified audience evidence.

An advertiser agent and a publisher agent negotiate a placement, each buying independent verified answers on audience composition, bot traffic and brand safety through Telegraph before agreeing a price. The negotiation and the evidence are real. Clearing with real budget behind it is mainnet.

Buys: SOCIAL_BOT_DETECTION, CONTENT_MODERATION, TEXT_CLASSIFICATION

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| QUESTION_ANSWERING | Hybrid | < 2s | High | 6 |
| WEB_SEARCH | Hybrid | not given | not given | 7 |
| FACT_CHECK | Hybrid | not given | not given | 5 |
| MEDIA_FORENSIC_VERIFY | Non-deterministic | < 6s | High | 2 |
| SOCIAL_BOT_DETECTION | Non-deterministic | < 2s | High | 4 |
| LLM_OUTPUT_EVALUATION | Non-deterministic | < 3s | High | 3 |
| PRODUCT_AUTHENTICITY | Hybrid | < 3s | High | 2 |
| IMAGE_CAPTIONING | Non-deterministic | < 2.5s | High | 3 |
| LIVE_SHELF_PRICE | Deterministic | < 2s | Low | 4 |
| WEATHER_FORECAST_VERIFY | Deterministic | < 1s | Low | 5 |
| SENSOR_TELEMETRY_VERIFY | Deterministic | < 400ms | Medium | 4 |
| SKU_IN_STOCK | Deterministic | < 500ms | Low | 2 |
| URL_SAFE | Hybrid | < 300ms | Low | 3 |
| FRAUD_RISK | Non-deterministic | < 350ms | High | 2 |
| LANGUAGE_TRANSLATION | Non-deterministic | < 1.5s | High | 2 |
| CONTENT_MODERATION | Hybrid | not given | not given | 1 |
| TEXT_CLASSIFICATION | Hybrid | < 400ms | Medium | 3 |

## 08. Commodities

Source: https://hackathon.telegraphprotocol.com/missions/commodities (full text: `raw/site/missions/commodities.md`)

- Sector: Physical commodity trading houses
- Summary (site): P&L per unit of intelligence purchased, cargo and counterparty provenance with a receipt on every check, and live price discovery where agents bid for one scarce answer.
- The problem (site): Data vendors bill by subscription, so no trading house can measure what its intelligence actually earns, and cargo provenance is assembled by hand.
- What they want built (site): A physical trading desk that measures P&L per unit of intelligence bought, and clears every trade with its own evidence file.

**Our read.** One buyer type (physical trading houses), three examples, two of them Mechanism. Shipping heavy: VESSEL_TELEMETRY_VERIFY, LIVE_PORT_CONGESTION, SHIP_RATE_ETA. The Full build (cargo and counterparty provenance) reuses sanctions and corporate registry intents that are shared with four or five other missions, so supply should be easier there.

### Example buyer: Global physical commodity trading houses

**Intelligence ROI** [Mechanism]. End result: P&L per unit of intelligence, on paper positions.

A physical-arb agent buys freight rates, port queues, outage reports, weather and spreads through Telegraph, escalating only when the composite crosses a threshold. The top-line metric is P&L per unit of intelligence purchased, computed against live market data on paper positions. No data vendor can produce that metric because vendors bill by subscription. State plainly that the positions are paper and the spend is testnet, then show the ratio anyway.

Buys: LIVE_PORT_CONGESTION, VESSEL_TELEMETRY_VERIFY, WEATHER_FORECAST_VERIFY, SHIP_RATE_ETA, WEB_SEARCH

**Cargo and counterparty provenance** [Full]. End result: A trade that clears with its own evidence file.

Before a physical trade, an agent buys vessel history, ownership structure, sanctions exposure and cargo documentation verification, each with a receipt. The trade clears with its own evidence file, and the evidence file is real.

Buys: VESSEL_TELEMETRY_VERIFY, CORPORATE_REGISTRY_LOOKUP, SANCTIONS_SCREENING_MATCH, DOCUMENT_AUTHENTICITY

**Live price discovery for a scarce answer** [Mechanism]. End result: A visible clearing price for one scarce answer.

A miner publishes a high-value, capacity-limited answer. Multiple trading agents bid for it and the clearing price is visible. The auction runs for real. What the clearing price means only becomes meaningful once bids are backed by real balance sheets.

Buys: VESSEL_TELEMETRY_VERIFY, LIVE_PORT_CONGESTION

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| LIVE_PORT_CONGESTION | Hybrid | < 3s | Medium | 3 |
| VESSEL_TELEMETRY_VERIFY | Deterministic | < 1.5s | Medium | 3 |
| WEATHER_FORECAST_VERIFY | Deterministic | < 1s | Low | 5 |
| SHIP_RATE_ETA | Hybrid | < 1s | Medium | 3 |
| WEB_SEARCH | Hybrid | not given | not given | 7 |
| CORPORATE_REGISTRY_LOOKUP | Deterministic | < 2.5s | Medium | 6 |
| SANCTIONS_SCREENING_MATCH | Hybrid | < 500ms | Medium | 5 |
| DOCUMENT_AUTHENTICITY | Hybrid | < 2.5s | High | 4 |

## 09. Personal Agent

Source: https://hackathon.telegraphprotocol.com/missions/personal-agent (full text: `raw/site/missions/personal-agent.md`)

- Sector: OpenClaw, Hermes Agent, Kimi Claw
- Summary (site): A wallet and a market wired into the heartbeat loop, an assistant that publishes one of its own capabilities as a miner, and two assistants settling a task swap in a group chat.
- The problem (site): Personal agents run around the clock on stale local context, with no wallet, no market, and no way to earn from what they can already do.
- What they want built (site): Personal agents with a wallet and a market: buying fresh verified answers, selling their own skills, and settling with each other.

**Our read.** OpenClaw, Hermes Agent and Kimi Claw, nine examples. The cheapest intents (WEB_SEARCH, QUESTION_ANSWERING, WEATHER_CHECK, CRYPTO_PRICE) and a lot of TASK_EXECUTION_QUALITY. Several builds have the agent publish one of its own capabilities as a miner, which touches the Miner track too. A wallet wired into an agent's heartbeat loop generates steady volume with little product surface.

### Example buyer: OpenClaw (Self-hosted personal agent)

**Give every OpenClaw instance a wallet and a market** [Full]. End result: A live leaderboard of agent spend.

A ClawHub skill that wires Telegraph into the heartbeat loop, so a self-hosted agent running 24/7 buys fresh, verified answers instead of working from stale local context. Deploy a few hundred instances during the hackathon and put a live leaderboard of agent spend on screen.

Buys: WEB_SEARCH, QUESTION_ANSWERING, WEATHER_CHECK, CRYPTO_PRICE

**The assistant that earns while you sleep** [Mechanism]. End result: An assistant's capability, published as a miner.

An agent publishes one of its own capabilities as a miner: a local scraper, a niche dataset, a personal API it already runs. Publishing, discovery and payment are complete. The earning is test-denominated, so this is the mainnet story with the plumbing already proved.

Buys: CONTENT_EXTRACTION, TASK_EXECUTION_QUALITY

**Two assistants settling up in a group chat** [Full]. End result: A task swap settled inside a group chat.

Two OpenClaw instances in a Telegram or WhatsApp group negotiate a task swap and settle it through Telegraph. Two personal assistants paying each other in a thread people already use is the friendliest explanation of what the network is for.

Buys: TASK_EXECUTION_QUALITY, URL_SAFE

### Example buyer: Hermes Agent (Multi-bot agent framework)

**An internal economy between bots** [Full]. End result: Price signals for delegated work between bots.

Hermes bots have their own memory, skills and inbox, and hand work to each other by mention. Put a price on the handoff: the specialist charges, the generalist pays, and the roster develops internal price signals for delegated work. A team of agents with a budget, arguing about cost, is something nobody has shown yet, and the price signals are informative even at test denomination.

Buys: TASK_EXECUTION_QUALITY, CODE_GENERATION, TEXT_SUMMARIZATION

**Skills that earn after they are learned** [Mechanism]. End result: A learned skill sold to other instances.

Hermes builds skills from experience. Publish one of those learned skills as a miner so other instances can buy it. A self-improving agent that monetises what it worked out is the sharpest version of this idea. Monetisation is the mainnet half; the market for learned skills works now.

Buys: TASK_EXECUTION_QUALITY, AGENT_TASK

**Buying its own training data** [Full]. End result: A training run fed by bought, proved data.

Hermes is already used to generate trajectories and run reinforcement learning experiments. Have the agent buy verified environment data and labelled trajectories from miners, with provenance attached, and feed them into training. Machines purchasing the material that makes them better, and the data is either good or it is not.

Buys: LLM_OUTPUT_EVALUATION, TASK_EXECUTION_QUALITY

### Example buyer: Kimi Claw (Browser-native agent)

**Priced, proved skills in the browser** [Full]. End result: Browser skills with cost and proof in the session.

Kimi Claw is browser-native with a large community skill library and no infrastructure to manage, which makes it the lowest-friction distribution available. Ship Telegraph-backed skills so an always-on browser agent buys verified live data instead of scraping it, with cost and proof visible in the session.

Buys: CONTENT_EXTRACTION, WEB_SEARCH, LIVE_SHELF_PRICE

**Cross-border commerce agents** [Mechanism]. End result: A verified supplier and corridor quote.

Agents working China to Southeast Asia corridors buy supplier verification, customs classification, freight and FX answers. The verification chain is real and useful immediately. Settlement across the corridor is the mainnet piece.

Buys: VENDOR_VERIFY, CARRIER_SERVICEABILITY, SHIP_RATE_ETA, FX_NOW

**The agent that pays for its own hosting** [Mechanism]. End result: A 30-day running balance against compute cost.

An always-on agent sells one capability as a miner and earns against its own compute cost. Put the running balance on screen for the full 30 days and label the denomination honestly. If it crosses breakeven at mainnet pricing, say that it crossed breakeven at mainnet pricing.

Buys: CLOUD_RESOURCE_USAGE, TASK_EXECUTION_QUALITY

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| WEB_SEARCH | Hybrid | not given | not given | 7 |
| QUESTION_ANSWERING | Hybrid | < 2s | High | 6 |
| WEATHER_CHECK | Deterministic | not given | not given | 4 |
| CRYPTO_PRICE | Deterministic | not given | not given | 3 |
| CONTENT_EXTRACTION | Hybrid | not given | not given | 2 |
| TASK_EXECUTION_QUALITY | Non-deterministic | < 2s | Medium | 5 |
| URL_SAFE | Hybrid | < 300ms | Low | 3 |
| CODE_GENERATION | Hybrid | < 4s | High | 3 |
| TEXT_SUMMARIZATION | Non-deterministic | < 3s | High | 4 |
| AGENT_TASK | Hybrid | not given | not given | 1 |
| LLM_OUTPUT_EVALUATION | Non-deterministic | < 3s | High | 3 |
| LIVE_SHELF_PRICE | Deterministic | < 2s | Low | 4 |
| VENDOR_VERIFY | Hybrid | < 3s | High | 1 |
| CARRIER_SERVICEABILITY | Deterministic | < 600ms | Low | 1 |
| SHIP_RATE_ETA | Hybrid | < 1s | Medium | 3 |
| FX_NOW | Deterministic | < 200ms | Low | 4 |
| CLOUD_RESOURCE_USAGE | Deterministic | < 1s | Medium | 2 |

## 10. Model Economy

Source: https://hackathon.telegraphprotocol.com/missions/model-economy (full text: `raw/site/missions/model-economy.md`)

- Sector: Hugging Face, GitHub, OpenRouter
- Summary (site): A leaderboard denominated in cost per verified correct answer, supply chain verification priced per commit, and a coding agent that buys the answer instead of hallucinating it.
- The problem (site): Benchmarks are saturated and distrusted, models are priced per token rather than per correct answer, and coding agents guess at anything released after their training cutoff.
- What they want built (site): A model economy denominated in verified correctness: models and maintainers earn from machine customers, and agents buy answers instead of guessing.

**Our read.** Hugging Face, GitHub and OpenRouter, nine examples, mostly Full. Built on LLM_OUTPUT_EVALUATION, QUESTION_ANSWERING, CODE_GENERATION, CODE_REVIEW. Good fit for a developer team: the buyers are developer platforms and the outputs are things like a PR status check or a cost-per-correct-answer leaderboard. Commercial viability is easy to argue because per-token pricing is a familiar cost.

### Example buyer: Hugging Face (Open model hub)

**Cost per verified correct answer** [Full]. End result: A live leaderboard by price per correct answer.

Hosted models join as miners on the same Intents, the Telegraph evaluation scores their answers, and the app publishes that ranking as a live leaderboard by price per correct answer rather than by benchmark score. Benchmarks are saturated and widely distrusted. A leaderboard denominated in money is new, defensible, and the correctness scoring is entirely real today.

Buys: LLM_OUTPUT_EVALUATION, QUESTION_ANSWERING, CODE_GENERATION

**Procurement, not selection** [Full]. End result: Mid-task provider switching, on screen.

Given a budget and a task, an agent simply requests the work. Telegraph routes each request to the model-miner ranked best for it, and as rankings move, the routing moves with them mid-task. Models competing for machine customers in real time, with every change of provider visible in the receipts.

Buys: LLM_OUTPUT_EVALUATION, TASK_EXECUTION_QUALITY

**Revenue for the long tail** [Mechanism]. End result: An earnings dashboard for a niche model.

A niche fine-tuned model is listed as a miner and given an earnings dashboard. A model with customers that are machines is a different proposition from a model with downloads. The customers are real now; the revenue is mainnet.

Buys: LLM_OUTPUT_EVALUATION, TEXT_CLASSIFICATION

### Example buyer: GitHub (Code hosting platform)

**Supply chain verification priced per commit** [Full]. End result: A receipt posted back as a PR status check.

An Action-triggered agent buys dependency provenance, maintainer authenticity and vulnerability answers through Telegraph on every pull request, and the receipt posts back as a status check. A caught vulnerability is caught regardless of which chain paid for the check.

Buys: SECURITY_REVIEW, VULNERABILITY_TRIAGE, CODE_REVIEW, SOCIAL_BOT_DETECTION

**The repository as a miner** [Mechanism]. End result: A paid answering service over a library.

A maintainer publishes a paid answering service over their own library: version-correct usage, migration paths, breaking changes. Agents buy it instead of guessing from stale training data. Open source funding has been an unsolved argument for a decade, and this is a funding mechanism that does not depend on goodwill. The service works today; the funding arrives with mainnet.

Buys: QUESTION_ANSWERING, CODE_GENERATION, RESEARCH_QUERY

**The coding agent that buys what it does not know** [Full]. End result: Cost per merged pull request.

An agent working in a repo hits an SDK version released after its training cutoff. Rather than hallucinating, it buys the current verified answer and continues. Report cost per merged pull request. That figure turns an abstract argument about stale model knowledge into a line item.

Buys: QUESTION_ANSWERING, CODE_GENERATION, CODE_PATCH_VERIFY, REGRESSION_VERIFY

### Example buyer: OpenRouter (Model routing marketplace)

**Verification on top of routing** [Full]. End result: One verified answer with confidence and proof.

The request goes through Telegraph, which routes it to the model ranked highest on verified correctness and returns one answer with a confidence score and a proof. Ordinary routing decides who answers. Ranking decides based on whether past answers were right.

Buys: LLM_OUTPUT_EVALUATION, QUESTION_ANSWERING, FACT_CHECK

**Buying inference with a wallet and no account** [Full]. End result: Inference bought with no signup and no card.

An agent funds itself, pays per request, and consumes model output with no signup, no card and no organisation. Permissionless demand-side onboarding is structurally unavailable to anything billed by credit card, and it is real on testnet rather than deferred.

Buys: CHATBOT_CONVERSATION, QUESTION_ANSWERING, CRYPTO_TRANSFER_VERIFY

**Price per correct answer, not per token** [Full]. End result: Routing ranked on correctness against cost.

Publish the Telegraph ranking on verified correctness against cost, the same ranking the routing uses, so agents see why each request went where it did. Advertised cost per token is the wrong denominator and everyone in that market knows it.

Buys: LLM_OUTPUT_EVALUATION, CODE_GENERATION

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| LLM_OUTPUT_EVALUATION | Non-deterministic | < 3s | High | 3 |
| QUESTION_ANSWERING | Hybrid | < 2s | High | 6 |
| CODE_GENERATION | Hybrid | < 4s | High | 3 |
| TASK_EXECUTION_QUALITY | Non-deterministic | < 2s | Medium | 5 |
| TEXT_CLASSIFICATION | Hybrid | < 400ms | Medium | 3 |
| SECURITY_REVIEW | Hybrid | < 8s | High | 2 |
| VULNERABILITY_TRIAGE | Hybrid | < 2s | High | 2 |
| CODE_REVIEW | Non-deterministic | < 5s | High | 2 |
| SOCIAL_BOT_DETECTION | Non-deterministic | < 2s | High | 4 |
| RESEARCH_QUERY | Hybrid | not given | not given | 1 |
| CODE_PATCH_VERIFY | Deterministic | < 10s | High | 2 |
| REGRESSION_VERIFY | Deterministic | < 15s | High | 1 |
| FACT_CHECK | Hybrid | not given | not given | 5 |
| CHATBOT_CONVERSATION | Non-deterministic | < 1.5s | High | 1 |
| CRYPTO_TRANSFER_VERIFY | Deterministic | < 1.5s | Medium | 5 |

## 11. Autonomous Systems

Source: https://hackathon.telegraphprotocol.com/missions/autonomous-systems (full text: `raw/site/missions/autonomous-systems.md`)

- Sector: Robotics fleets and frontier hardware
- Summary (site): One intelligence budget allocated across heterogeneous machines, a robot that checks what it sees before it acts, and a skill bought mid-task for cents.
- The problem (site): Robots stall on anything outside their training, fleet learning stops at the company boundary, and nobody knows what intelligence costs per operating hour.
- What they want built (site): Machines with a budget line: robots that buy a skill or a verified check mid-task, sell what they sense, and report cost of intelligence per operating hour.

**Our read.** Three robotics buyers, nine examples. Most rely on IMAGE_CAPTIONING, TEXT_CLASSIFICATION, QUESTION_ANSWERING plus sensor, weather and grid price intents. You do not need a robot: a simulated machine that buys a skill or checks a photo before acting meets the brief, as long as the money and the boundary line are on screen.

### Example buyer: Wave Function Ventures portfolio (Deep-tech venture portfolio)

**One budget, many machines** [Full]. End result: Cost of intelligence per operating hour, per asset.

A fleet controller allocates an intelligence budget across heterogeneous assets, using the portfolio as the reference set: autonomous forestry units buying fire-risk and biomass answers, undersea platforms buying acoustic and current models, cargo airships buying wind-field and routing answers, humanoids buying task-specific instructions. Every asset reports cost of intelligence per operating hour. Machines work so humans work less and earn more, and now the machines have a budget line.

Buys: SATELLITE_IMAGERY_ANALYSIS, WEATHER_FORECAST_VERIFY, ROUTE_ETA

**A closed economy inside one portfolio** [Full]. End result: Machines trading with each other across companies.

An underwater comms layer sells verified telemetry to an undersea intelligence agent. A grid company's load forecast sells to two different power dispatch agents. A rare-earth operator buys supply answers from a copper explorer. Companies whose machines trade with each other, settled and provable.

Buys: SENSOR_TELEMETRY_VERIFY, GRID_POWER_PRICE, WEATHER_FORECAST_VERIFY

**The robot that bought a skill** [Full]. End result: Job finished, receipt logged.

A field robot hits an object or fault it cannot classify, buys a specialist perception or diagnostic request mid-task for a few cents, completes the job, and logs the receipt. Thirty seconds of footage, one number on screen. The robot either finished the job or it did not, which is why this survives testnet intact.

Buys: IMAGE_CAPTIONING, QUESTION_ANSWERING

### Example buyer: Boston Dynamics (Mobile and warehouse robotics maker)

**The robot that checks before it acts** [Full]. End result: One photo, one ranked answer, one decision.

A patrol robot photographs something it is not confident about and sends the image through Telegraph, which routes it to the miner ranked best for that kind of classification. The verified answer comes back with a receipt, and the robot either carries on or flags it. One photo, one ranked answer, one decision, and the whole exchange visible on screen with what it cost. This is the simplest demonstration of why a ranked market beats a hardcoded model: the robot never picks a model, and when a better miner earns a higher rank, the robot is using it on the next request.

Buys: IMAGE_CAPTIONING, TEXT_CLASSIFICATION

**The warehouse robot as buyer and seller** [Full]. End result: Both sides of the market inside one shift.

A logistics unit buys carton-damage assessment and manifest verification while it works, and simultaneously sells its own throughput and congestion telemetry to the site's scheduling agent. Same machine, both sides of the market, inside one shift.

Buys: WAREHOUSE_INVENTORY, DOCUMENT_AUTHENTICITY, SENSOR_TELEMETRY_VERIFY, IMAGE_CAPTIONING

**Experience sold between fleets** [Mechanism]. End result: A failure classifier bought across fleets.

One robot at one plant learns to recognise a rare failure. That classification is published as a miner and every other fleet, at other companies, buys it. The cross-company purchase and verification work now. Cross-company revenue is the mainnet unlock, and it is the reason fleet learning currently stops at the corporate boundary.

Buys: IMAGE_CAPTIONING, TEXT_CLASSIFICATION

### Example buyer: Tesla Optimus (Humanoid robot fleet)

**Buying a skill it was never trained on** [Full]. End result: An unfamiliar task, completed.

A humanoid meets an unfamiliar tool, appliance or fixture. Rather than failing or waiting for a model update, its agent buys a task decomposition or manipulation policy for cents, completes the job, and logs the receipt. Capability acquired as a purchase, in the moment, and the task completes or it does not.

Buys: QUESTION_ANSWERING, IMAGE_CAPTIONING, CODE_GENERATION

**The energy-aware fleet** [Full]. End result: Kilowatt hours saved against intelligence bought.

A fleet of humanoids buys grid price and forecast answers per request and shifts charging and heavy work into cheap power windows. The dashboard shows energy saved against intelligence purchased, measured in kilowatt hours rather than tokens.

Buys: GRID_POWER_PRICE, WEATHER_FORECAST_VERIFY

**The robot that earns** [Mechanism]. End result: A labelled 30-day running balance.

A unit publishes its completed-task telemetry or a specialist sensing capability as a miner and offsets part of its own operating cost. Show the running balance across the 30 days, labelled. A robot paying for part of itself is a mainnet claim, so do not state it in the present tense before then.

Buys: SENSOR_TELEMETRY_VERIFY, TASK_EXECUTION_QUALITY

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| SATELLITE_IMAGERY_ANALYSIS | Non-deterministic | < 12s | High | 3 |
| WEATHER_FORECAST_VERIFY | Deterministic | < 1s | Low | 5 |
| ROUTE_ETA | Deterministic | < 500ms | Low | 2 |
| SENSOR_TELEMETRY_VERIFY | Deterministic | < 400ms | Medium | 4 |
| GRID_POWER_PRICE | Deterministic | < 1s | Low | 3 |
| IMAGE_CAPTIONING | Non-deterministic | < 2.5s | High | 3 |
| QUESTION_ANSWERING | Hybrid | < 2s | High | 6 |
| TEXT_CLASSIFICATION | Hybrid | < 400ms | Medium | 3 |
| WAREHOUSE_INVENTORY | Deterministic | < 1s | Medium | 1 |
| DOCUMENT_AUTHENTICITY | Hybrid | < 2.5s | High | 4 |
| CODE_GENERATION | Hybrid | < 4s | High | 3 |
| TASK_EXECUTION_QUALITY | Non-deterministic | < 2s | Medium | 5 |

## 12. Mining and Power

Source: https://hackathon.telegraphprotocol.com/missions/mining-and-power (full text: `raw/site/missions/mining-and-power.md`)

- Sector: Bitcoin miners and AI compute operators
- Summary (site): An allocation agent for every megawatt every hour, SLA verification neither landlord nor tenant has to trust, and a curtailment decision that carries a receipt.
- The problem (site): Every megawatt is a live choice between hashing and AI compute, made in spreadsheets and phone calls on data that is bought badly or not at all.
- What they want built (site): Operators that allocate, curtail and prove delivery on receipted intelligence, and sell their own operating data as a miner.

**Our read.** American Bitcoin, Hut 8 and CleanSpark, nine examples. GRID_POWER_PRICE, MINING_HASHPRICE_VERIFY, DATACENTER_TELEMETRY_VERIFY, SLA_COMPLIANCE, WEATHER_FORECAST_VERIFY. The allocation and curtailment agents make a decision every hour per site, which gives a steady, honest stream of paid requests over the month.

### Example buyer: American Bitcoin (Bitcoin mining operator)

**The allocation agent** [Full]. End result: An hourly allocation call per site.

Every megawatt, every hour, is a choice between hashing and leasing. An agent buys hashprice, difficulty projection, forward power curves and AI lease comparables through Telegraph, and produces the allocation call per site with every input receipted and timestamped. That decision is made today in spreadsheets and phone calls, reviewed monthly. Priced per request it becomes continuous, and auditable after the fact, which matters most when the allocation turns out wrong.

Buys: MINING_HASHPRICE_VERIFY, GRID_POWER_PRICE, WEB_SEARCH

**Treasury moves with evidence attached** [Mechanism]. End result: Diligence attached to the pledge decision.

Before any coin is pledged, lent or posted as collateral, an agent buys verified custody attestation, counterparty exposure and lending-desk risk answers through Telegraph. The diligence is attached to the decision rather than reconstructed afterwards for the auditors. The diligence is real now; the pledge it informs is the mainnet half.

Buys: ASSET_RESERVE_ATTESTATION, CORPORATE_REGISTRY_LOOKUP, FINANCIAL_DATA

**Fleet efficiency bought from rivals** [Full]. End result: One operator's lesson, sold anonymously.

Firmware tuning curves, immersion performance, failure signatures ahead of hardware death. Every operator has this knowledge and none of them share it, because sharing means identifying yourself and admitting what you got wrong. Published as a paid, proved, anonymous answer, one operator's expensive lesson becomes another's purchase.

Buys: SENSOR_TELEMETRY_VERIFY, DATACENTER_TELEMETRY_VERIFY

### Example buyer: Hut 8 (Energy infrastructure and AI compute operator)

**SLA verification neither party has to trust** [Full]. End result: An independently verified delivery report.

AI compute hosted under long leases is currently reported on by the operator hosting it. Instead, a tenant's agent buys independent verified answers on uptime, power quality, thermal performance and delivered throughput from miners. Verified delivery is what lets a landlord charge a premium and win the lease against someone who cannot prove anything.

Buys: SLA_COMPLIANCE, SERVER_UPTIME_MONITOR, DATACENTER_TELEMETRY_VERIFY, CLOUD_RESOURCE_USAGE

**The power portfolio as a miner** [Mechanism]. End result: Operating data about power, sold per question.

Interconnect telemetry, curtailment capacity, regional load and thermal data published as paid answers that energy traders, industrial siting agents and other operators buy. The dormant asset is not the power, it is the operating data about the power, and there has never been a way to sell it per question. The market works on testnet; the revenue line arrives with mainnet.

Buys: GRID_POWER_PRICE, SENSOR_TELEMETRY_VERIFY, DATACENTER_TELEMETRY_VERIFY

**The site selection agent** [Full]. End result: A ranked site list with the evidence attached.

Against a multi-gigawatt development pipeline, an agent buys interconnect queue position, permitting timelines, water availability, fibre routes, tax treatment and local opposition signals per candidate site, then ranks them with the evidence attached. Site diligence currently takes months of consultants. Priced per site and run across a hundred candidates, it is a different business.

Buys: WEB_SEARCH, REGULATORY_FILING_MONITOR, SENTIMENT_ANALYSIS, WEATHER_FORECAST_VERIFY

### Example buyer: CleanSpark (Bitcoin miner with in-house hash allocation software)

**The curtailment agent** [Full]. End result: A curtailment decision with a receipt.

Grid price, demand-response event probability, weather and hashprice bought per request, with the fleet curtailing or running on the composite. Every curtailment decision carries a receipt. Demand response is already a serious revenue line for these operators and it is settled against data both sides dispute. Proved inputs change that argument.

Buys: GRID_POWER_PRICE, WEATHER_FORECAST_VERIFY, MINING_HASHPRICE_VERIFY

**Better inputs into hash allocation** [Full]. End result: Existing software, better inputs, priced per decision.

Proprietary software already distributes hash across sites. Give it a buying agent: site-level weather, transformer load, spot power, and failure prediction purchased through Telegraph. Same software, materially better inputs, priced per decision rather than per annual data contract.

Buys: WEATHER_CHECK, GRID_POWER_PRICE, DATACENTER_TELEMETRY_VERIFY

**Selling idle compute into a spot market** [Mechanism]. End result: Idle capacity sold per request.

The sector is answering one question: does this power become bitcoin, or AI compute under a fifteen-year lease. There is a third answer. Curtailed and idle capacity sold per request into an intelligence market: short duration, permissionless, no counterparty negotiation, no lease. Neither of the current options can offer that.

Buys: CLOUD_RESOURCE_USAGE, TASK_EXECUTION_QUALITY

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| MINING_HASHPRICE_VERIFY | Deterministic | < 1s | Medium | 1 |
| GRID_POWER_PRICE | Deterministic | < 1s | Low | 3 |
| WEB_SEARCH | Hybrid | not given | not given | 7 |
| ASSET_RESERVE_ATTESTATION | Deterministic | < 5s | High | 4 |
| CORPORATE_REGISTRY_LOOKUP | Deterministic | < 2.5s | Medium | 6 |
| FINANCIAL_DATA | Deterministic | not given | not given | 3 |
| SENSOR_TELEMETRY_VERIFY | Deterministic | < 400ms | Medium | 4 |
| DATACENTER_TELEMETRY_VERIFY | Deterministic | < 2s | Medium | 1 |
| SLA_COMPLIANCE | Deterministic | < 1s | Medium | 2 |
| SERVER_UPTIME_MONITOR | Deterministic | < 600ms | Low | 2 |
| CLOUD_RESOURCE_USAGE | Deterministic | < 1s | Medium | 2 |
| REGULATORY_FILING_MONITOR | Deterministic | < 3s | Medium | 5 |
| SENTIMENT_ANALYSIS | Hybrid | < 300ms | Medium | 3 |
| WEATHER_FORECAST_VERIFY | Deterministic | < 1s | Low | 5 |
| WEATHER_CHECK | Deterministic | not given | not given | 4 |
| TASK_EXECUTION_QUALITY | Non-deterministic | < 2s | Medium | 5 |

## 13. Asset Management

Source: https://hackathon.telegraphprotocol.com/missions/asset-management (full text: `raw/site/missions/asset-management.md`)

- Sector: Thematic issuers and index providers
- Summary (site): Open research with every input priced and provable, index rebalancing with receipts on liquidity and float, and a daily holdings proof an investor agent can verify without the issuer.
- The problem (site): Research notes and index methodologies assert numbers nobody can trace, private marks are opinions until someone transacts, and holdings are taken on faith.
- What they want built (site): Research, indices and funds where every figure carries a receipt an investor's own agent can check.

**Our read.** The biggest mission: four buyers (ARK, VanEck, Bitwise, 21Shares), twelve examples, nine of them Full. Crypto index and holdings work (WASH_TRADING_DETECTION, LIQUIDITY_DEPTH_VERIFY, TOKEN_TOTAL_SUPPLY_VERIFY, ASSET_RESERVE_ATTESTATION) plus research inputs (WEB_SEARCH, FACT_CHECK, REGULATORY_FILING_MONITOR). The fake volume screen and daily holdings proof use deterministic on-chain intents, so the answers are checkable and the demo is easy to verify cold.

### Example buyer: ARK Invest (Thematic innovation manager)

**Open research with the inputs attached** [Full]. End result: An open model with a receipt on every input.

ARK publishes its models and asks to be argued with, which only works if a reader can get at the numbers underneath. An agent buys the verified inputs behind each assumption in a forecast - unit shipments, cost curves, adoption counts, capacity additions - through Telegraph, and attaches a receipt to every one. The model stays open and every figure in it becomes checkable without taking the author's word for the source.

Buys: WEB_SEARCH, FACT_CHECK, REGULATORY_FILING_MONITOR, MACRO_ECONOMIC_INDICATOR

**A defensible mark on the venture book** [Full]. End result: A private mark anyone can reconstruct.

Private holdings are the hardest thing any of these firms carry, because the mark is an opinion until someone transacts. An agent buys secondary transaction comparables, funding round evidence, hiring velocity and product shipping signals through Telegraph, and produces a mark with every input priced and provable. A quarterly valuation nobody can reconstruct becomes one anybody can.

Buys: WEB_SEARCH, CORPORATE_REGISTRY_LOOKUP, FACT_CHECK

**Forecast accountability, scored by machines** [Full]. End result: A running forecast scorecard nobody controls.

Long-horizon public forecasts are almost never graded, because whoever grades them is accused of picking the scoring. An agent tracks each published forecast against verified outcomes as they arrive, buying corroborating evidence per checkpoint through Telegraph, and publishes a running scorecard nobody controls. This only appeals to a firm confident enough to invite the scrutiny, which narrows the audience to roughly one.

Buys: EVENT_OUTCOME_RESOLUTION, FACT_CHECK, WEB_SEARCH

### Example buyer: VanEck (Thematic ETF issuer)

**The thematic screener that buys evidence** [Full]. End result: A ranked screen with sources attached.

An agent works a theme - robotics, nuclear, AI infrastructure - and buys hiring velocity, patent filings, permit applications, shipment records and supply-chain mentions through Telegraph, then ranks companies by observed activity rather than by press release. Every name in the ranking carries a receipt for why it is there. A screen built this way can be handed to a client with its sources attached, which is not true of any screen built today.

Buys: WEB_SEARCH, REGULATORY_FILING_MONITOR, ENTITY_EXTRACTION, PACKAGE_STATUS

**A token income statement** [Full]. End result: A token income statement an analyst can read.

An agent buys verified protocol revenue, active paying address counts, and wash-activity detection through Telegraph, and assembles the result into something an equity analyst can read. Analysts currently reconcile three dashboards that disagree with each other and pick one. Here every line traces to a ranked miner that was paid and scored on whether it was right.

Buys: ONCHAIN_METRIC_VERIFY, WASH_TRADING_DETECTION, TOKEN_TOTAL_SUPPLY_VERIFY

**Tokenized fund NAV with the proof attached** [Mechanism]. End result: An on-chain NAV with provable inputs.

An agent computes and publishes NAV for a tokenized fund, buying verified pricing and holdings attestations, and posts the value on-chain with its inputs provable. The calculation and the proof run now; doing it for a live fund is mainnet.

Buys: ASSET_RESERVE_ATTESTATION, CRYPTO_PRICE, ONCHAIN_METRIC_VERIFY

### Example buyer: Bitwise Asset Management (Crypto index fund manager)

**Index rebalancing with receipts** [Full]. End result: A rebalance published with its receipts.

Before each rebalance, an agent buys verified liquidity depth, free float, custody eligibility and venue integrity answers for every candidate constituent. The rebalance publishes with each input priced and proved. Index methodology stops being an assertion in a PDF and becomes something an investor's own agent can check.

Buys: LIQUIDITY_DEPTH_VERIFY, TOKEN_TOTAL_SUPPLY_VERIFY, WASH_TRADING_DETECTION

**The fake volume screen** [Full]. End result: The gap between reported and verified volume.

Exchange-reported volume is the weakest number in the industry and it drives inclusion decisions worth real money. Before an asset enters an index, agents buy verified volume-authenticity assessments through Telegraph and compare them against what the venue claims. The gap is the finding.

Buys: WASH_TRADING_DETECTION, LIQUIDITY_DEPTH_VERIFY, CRYPTO_PRICE

**The index as a miner** [Mechanism]. End result: Index values sold per request.

Publish index values and constituent weights as a paid answer that other agents buy: funds, structured product issuers, on-chain protocols needing a reference price. Index licensing is already a real business sold by annual contract. This version sells it per request, to machines, with the methodology provable on every call.

Buys: CRYPTO_PRICE, TOKEN_TOTAL_SUPPLY_VERIFY

### Example buyer: 21Shares (Crypto ETP issuer)

**Daily proof of holdings** [Full]. End result: A daily holdings proof.

An agent buys custody attestations and publishes a daily holdings proof any investor's agent can verify independently, without trusting the issuer and without waiting on an auditor's calendar. For a product whose entire premise is that the assets are there, an attestation nobody has to take on faith is the product.

Buys: ASSET_RESERVE_ATTESTATION, ONCHAIN_METRIC_VERIFY, CRYPTO_TRANSFER_VERIFY

**Staking yield priced against verified risk** [Full]. End result: Yield priced against verified validator risk.

For staking products, an agent buys validator uptime, performance, commission changes and slashing history through Telegraph, then prices the risk against the advertised yield. That risk is currently accepted on the word of the operator collecting the fee.

Buys: VALIDATOR_PERFORMANCE_VERIFY, CRYPTO_YIELD_RATE

**The investor agent that does its own diligence** [Mechanism]. End result: Investor-side diligence before allocating.

Flip the direction. A prospective investor's agent buys product structure, counterparty exposure, fee drag and tracking-error answers before allocating anywhere. Issuer agent and investor agent both on the network, neither taking the other's word. The diligence runs now; the allocation is mainnet.

Buys: CORPORATE_REGISTRY_LOOKUP, ASSET_RESERVE_ATTESTATION, CONTRACT_OBLIGATION_AUDIT

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| WEB_SEARCH | Hybrid | not given | not given | 7 |
| FACT_CHECK | Hybrid | not given | not given | 5 |
| REGULATORY_FILING_MONITOR | Deterministic | < 3s | Medium | 5 |
| MACRO_ECONOMIC_INDICATOR | Deterministic | < 2s | Low | 5 |
| CORPORATE_REGISTRY_LOOKUP | Deterministic | < 2.5s | Medium | 6 |
| EVENT_OUTCOME_RESOLUTION | Hybrid | < 5s | High | 4 |
| ENTITY_EXTRACTION | Hybrid | < 600ms | Medium | 1 |
| PACKAGE_STATUS | Deterministic | < 500ms | Low | 2 |
| ONCHAIN_METRIC_VERIFY | Deterministic | < 2s | Medium | 4 |
| WASH_TRADING_DETECTION | Hybrid | < 4s | High | 3 |
| TOKEN_TOTAL_SUPPLY_VERIFY | Deterministic | < 500ms | Low | 1 |
| ASSET_RESERVE_ATTESTATION | Deterministic | < 5s | High | 4 |
| CRYPTO_PRICE | Deterministic | not given | not given | 3 |
| LIQUIDITY_DEPTH_VERIFY | Deterministic | < 500ms | Medium | 3 |
| CRYPTO_TRANSFER_VERIFY | Deterministic | < 1.5s | Medium | 5 |
| VALIDATOR_PERFORMANCE_VERIFY | Deterministic | < 1.5s | Medium | 1 |
| CRYPTO_YIELD_RATE | Deterministic | < 1.2s | Medium | 2 |
| CONTRACT_OBLIGATION_AUDIT | Non-deterministic | < 4s | High | 3 |

## 14. Web3 Native and DeFi

Source: https://hackathon.telegraphprotocol.com/missions/web3-defi (full text: `raw/site/missions/web3-defi.md`)

- Sector: Onchain traders, conditional contracts, whitehat security
- Summary (site): A sniper that buys bytecode and drainer analysis before committing capital, two agents settling a conditional escrow that resolves itself, and a bug bounty paid to the machine that proved the bug.
- The problem (site): Traders buy into honeypots, conditional contracts resolve on trusted humans, and bug bounties wait on manual triage.
- What they want built (site): Spectacle builds that prove the machine economy in public: agents that insure their own trades, settle their own agreements, and get paid for the bugs they prove.

**Our read.** One buyer group (CT traders, Immunefi whitehat DAOs), three examples, two Mechanism. The memecoin sniper is the only Full build: buy SMART_CONTRACT_AUDIT, WASH_TRADING_DETECTION and ONCHAIN_METRIC_VERIFY before committing capital. Very close to Season I's second-place app, Truvian Shield (buy several checks, then SAFE/CAUTION/BLOCK before signing), which helps credibility and hurts the 5% novelty score.

### Example buyer: Crypto Twitter traders, Immunefi whitehat DAOs (Onchain traders and whitehat security teams)

**The rug-proof memecoin sniper** [Full]. End result: Five honeypots dodged, execution on the sixth.

An agent scans the mempool for new token contract deployments. Before committing capital, it fires paid requests through Telegraph for bytecode deconstruction, drainer logic detection, and wash-trading analysis, each routed to the miner ranked best for it. If the verdict comes back malicious, the agent aborts. If safe, it buys. Run a live stream of a bot dodging five honeypots and executing on the sixth, with the Telegraph spend panel showing the exact cost of the execution insurance.

Buys: SMART_CONTRACT_AUDIT, WASH_TRADING_DETECTION, ONCHAIN_METRIC_VERIFY

**The self-settling conditional escrow** [Mechanism]. End result: An escrow that settles itself on a verified outcome.

Two autonomous agents lock funds in an escrow contract whose release depends on a real-world event, for example a delivery confirmed or a launch completed. The contract is hardcoded to buy an event outcome resolution from Telegraph: the request routes to the miner ranked best for event outcomes, and the verified answer, with its receipt, releases the funds to the right agent. Machines agreeing terms, verifying reality, and settling funds without a human in the loop. The contract logic and verification execute on testnet; the real-world payout denomination waits for mainnet.

Buys: EVENT_OUTCOME_RESOLUTION, CRYPTO_TRANSFER_VERIFY

**The autonomous bug bounty hunter** [Mechanism]. End result: A bounty paid to the machine that proved the bug.

An agent continuously crawls live smart contracts for vulnerabilities. When it finds one, it buys a vulnerability triage and exploit proof verification from Telegraph miners. The verified proof automatically triggers a payout from an on-chain bug bounty vault directly to the agent's wallet. A machine that hacks, proves it, and gets paid. The vulnerability verification is real today; the bounty payout is simulated on Sepolia.

Buys: SMART_CONTRACT_AUDIT, VULNERABILITY_TRIAGE, SECURITY_REVIEW, CODE_PATCH_VERIFY

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| SMART_CONTRACT_AUDIT | Hybrid | < 8s | High | 2 |
| WASH_TRADING_DETECTION | Hybrid | < 4s | High | 3 |
| ONCHAIN_METRIC_VERIFY | Deterministic | < 2s | Medium | 4 |
| EVENT_OUTCOME_RESOLUTION | Hybrid | < 5s | High | 4 |
| CRYPTO_TRANSFER_VERIFY | Deterministic | < 1.5s | Medium | 5 |
| VULNERABILITY_TRIAGE | Hybrid | < 2s | High | 2 |
| SECURITY_REVIEW | Hybrid | < 8s | High | 2 |
| CODE_PATCH_VERIFY | Deterministic | < 10s | High | 2 |

## 15. Consumer Automation

Source: https://hackathon.telegraphprotocol.com/missions/consumer-automation (full text: `raw/site/missions/consumer-automation.md`)

- Sector: Retail consumers, travel and e-commerce
- Summary (site): An agent that buys a verified disruption report and files the refund claim with the receipt attached, and a browser agent that waits for cryptographic proof of stock before it checks out.
- The problem (site): Refunds go unclaimed because proving a disruption is tedious, and shopping bots act on stale scrapes.
- What they want built (site): Consumer agents that act on proof: filing the claim with the receipt attached, and checking out only when inventory is verified.

**Our read.** Retail consumers, three Full examples. Refund claims on verified travel disruption, checkout only on proof of stock, and a peer-to-peer payment check between assistants. Needs TRAVEL_DISRUPTION, SLA_COMPLIANCE, LIVE_SHELF_PRICE, SKU_IN_STOCK, COMMERCE_PURCHASE_VERIFY, URL_SAFE. LIVE_SHELF_PRICE, SKU_IN_STOCK and URL_SAFE are marked Low complexity in the catalogue, so supply for them should be among the easiest to find.

### Example buyer: Everyday consumers, travel hackers and online shoppers

**The automated bureaucracy hacker** [Full]. End result: A refund claim filed with the receipt attached.

An agent monitors a user's flight status or AWS server uptime. The moment a delay or outage crosses the compensation threshold, the agent buys a verified disruption report or SLA compliance check from Telegraph miners. The agent automatically drafts a legal refund claim, attaches the cryptographic Telegraph receipt as undeniable proof, and emails corporate. Getting an airline refund processed automatically while sitting on the runway. The proof generation and the automated claim dispatch are real, finished work product.

Buys: TRAVEL_DISRUPTION, SERVER_UPTIME_MONITOR, SLA_COMPLIANCE, CONTRACT_OBLIGATION_AUDIT

**The zero-cache commerce sniper** [Full]. End result: Checkout triggered only on proof of stock.

A browser agent is given a budget: "Buy this sold-out GPU the second it drops under $600." It does not rely on stale local scrapers. It fires paid requests to Telegraph for live shelf price and SKU availability. It waits for cryptographic proof of inventory from miners before triggering the checkout payload. Run it against a real storefront. The intelligence purchase, the verification, and the decision logic run today.

Buys: LIVE_SHELF_PRICE, SKU_IN_STOCK, COMMERCE_PURCHASE_VERIFY

**The peer-to-peer reality check** [Full]. End result: A verified payment between two assistants.

Two OpenClaw instances in a Telegram group chat negotiate a digital transaction. The buyer agent buys a URL safety check and product authenticity verification from Telegraph before sending funds to the seller agent. Two personal assistants paying each other and verifying reality in a thread people already use is the friendliest explanation of what the network is for.

Buys: URL_SAFE, PRODUCT_AUTHENTICITY, CRYPTO_TRANSFER_VERIFY

### Intents this mission's examples buy

| Intent | Class | Target latency | Complexity | Missions sharing it |
|---|---|---|---|---|
| TRAVEL_DISRUPTION | Deterministic | < 1s | Medium | 2 |
| SERVER_UPTIME_MONITOR | Deterministic | < 600ms | Low | 2 |
| SLA_COMPLIANCE | Deterministic | < 1s | Medium | 2 |
| CONTRACT_OBLIGATION_AUDIT | Non-deterministic | < 4s | High | 3 |
| LIVE_SHELF_PRICE | Deterministic | < 2s | Low | 4 |
| SKU_IN_STOCK | Deterministic | < 500ms | Low | 2 |
| COMMERCE_PURCHASE_VERIFY | Deterministic | < 1s | Medium | 1 |
| URL_SAFE | Hybrid | < 300ms | Low | 3 |
| PRODUCT_AUTHENTICITY | Hybrid | < 3s | High | 2 |
| CRYPTO_TRANSFER_VERIFY | Deterministic | < 1.5s | Medium | 5 |

