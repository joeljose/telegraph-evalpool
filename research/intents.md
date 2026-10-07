# Intents: the full list and where a new scoring module has a chance

Data pulled 2026-10-07:

- Intents, descriptions, miner counts: `GET https://devnode.telegraphprotocol.com/engine/v1/intents` (`raw/api/engine_intents_2026-10-07.json`). 134 intents, all canonical on chain.
- Champions and registration counts: `GET https://explorer.telegraphprotocol.com/api/wasm?limit=5000` (`raw/api/explorer_wasm_all_2026-10-07.json`).
- Wallets behind the miners: field `wallet_address` in `GET https://devnode.telegraphprotocol.com/api/miners` (`raw/api/api_miners_2026-10-07.json.gz`), distinct values per intent.
- Live scores: `GET https://devnode.telegraphprotocol.com/leaderboard/miners`, epoch 391 (`raw/api/leaderboard_miners_2026-10-07.json`).

Columns: **Miners** is `miner_count`. **Wallets** is how many distinct wallets registered those miners; it shows how much of the count is one operator registering many single-source miners. **Champion margin** is the champion's fixture margin when it was promoted. **Ep. 391 scored / non-zero** is how many miners got a leaderboard row in epoch 391 and how many of those scored above 1e-6. A row like `47 / 0` means the scorer gave every miner zero.

Summary: 45 intents have a champion, 89 do not. 86 have never had a registration. 12 intents had no leaderboard rows in epoch 391, so nothing was scored there (LIQUIDITY_DEPTH_VERIFY, GRID_POWER_PRICE, CRYPTO_YIELD_RATE, CRYPTO_TRANSFER_VERIFY, STOCK_PRICE, TASK_COMPLETION, AGENT_TASK, SOCIAL_BOT_DETECTION, SPEECH_TO_TEXT, HOTEL_AVAILABILITY, SHIP_RATE_ETA, PLAGIARISM_DETECTION). Descriptions are cut to their first clause; the full text is in the raw file.

| # | Intent | What it asks for (short) | Miners | Wallets | Champion | Champion margin | Registrations | Ep. 391 scored / non-zero |
|---|---|---|---|---|---|---|---|---|
| 1 | CRYPTO_PRICE | A cryptocurrency asset and asks for its current or historical price | 47 | 17 | y | 0.800 | 162 | 47 / 0 |
| 2 | VULNERABILITY_TRIAGE | A set of already-detected vulnerabilities or CVEs and asks how to rank or prioritise them, by C... | 34 | 4 | n | - | 0 | 34 / 18 |
| 3 | ONCHAIN_METRIC_VERIFY | For a specific value read from a blockchain node at a stated block height or 'latest': an event... | 33 | 2 | n | - | 0 | 33 / 9 |
| 4 | LIQUIDITY_DEPTH_VERIFY | A market, pair or pool and asks for order book depth, bid-ask spread, or the slippage a stated ... | 32 | 2 | n | - | 0 | 0 / 0 |
| 5 | EVENT_OUTCOME_RESOLUTION | A specific real-world event with a settled or settleable outcome (an election, a fixture, a fli... | 31 | 5 | n | - | 0 | 31 / 15 |
| 6 | WEATHER_CHECK | A specific, resolvable location (city, region, coordinates) AND asks about CURRENT atmospheric/... | 29 | 11 | y | 0.983 | 59 | 28 / 13 |
| 7 | FRAUD_DETECTION | How likely a specific entity, transaction or action is to be fraudulent | 28 | 17 | y | 1.000 | 291 | 28 / 2 |
| 8 | CROSS_CHAIN_STATE_VERIFY | Whether a state root, Merkle-Patricia proof, block header or bridge message from one chain veri... | 26 | 5 | n | - | 0 | 26 / 13 |
| 9 | GAS_PRICE | For the current or recent transaction fee level on a named blockchain network | 25 | 11 | y | 0.933 | 142 | 25 / 0 |
| 10 | WEATHER_FORECAST | A specific, resolvable location and asks for FUTURE weather conditions over a stated time windo... | 25 | 13 | y | 0.857 | 127 | 24 / 10 |
| 11 | WEB_SEARCH | Query needs current, live, or externally-sourced information not reliably answerable from stati... | 25 | 9 | y | 0.800 | 85 | 25 / 1 |
| 12 | MACRO_ECONOMIC_INDICATOR | A published macroeconomic statistic for a country or region - policy rate, CPI, unemployment, G... | 23 | 4 | n | - | 0 | 23 / 5 |
| 13 | MINING_HASHPRICE_VERIFY | What a unit of hashing power currently earns on a proof-of-work network, derived from block rew... | 23 | 2 | n | - | 0 | 23 / 12 |
| 14 | ONCHAIN_TX_LOOKUP | A transaction hash or names a specific on-chain transaction and asks for its details, status or... | 23 | 14 | y | 0.792 | 106 | 23 / 9 |
| 15 | DNS_RECORD_LOOKUP | Resolves and validates authoritative DNS records (A, AAAA, CNAME, MX, TXT) across global resolvers | 22 | 4 | n | - | 0 | 22 / 12 |
| 16 | GRID_POWER_PRICE | A grid, node, hub or region and asks for electricity prices from the operator: locational margi... | 22 | 1 | n | - | 0 | 0 / 0 |
| 17 | LANGUAGE_TRANSLATION | Text and names a target language, asking for translation between two languages | 22 | 6 | y | 0.933 | 93 | 22 / 0 |
| 18 | OPTIMAL_EXECUTION_ROUTE | For the best venue or multi-hop path to execute a stated trade size, judged on slippage, fees a... | 22 | 1 | n | - | 0 | 22 / 2 |
| 19 | STOCK_PRICE | A listed equity or ticker and asks for its current or historical share price | 22 | 7 | y | 0.733 | 125 | 0 / 0 |
| 20 | URL_SCAN | A URL and asks for it to be scanned and judged safe or unsafe | 22 | 11 | y | 0.948 | 35 | 22 / 7 |
| 21 | SSL_VERIFICATION | A hostname or domain and asks about its TLS/SSL certificate, chain or configuration | 21 | 8 | y | 0.899 | 14 | 21 / 13 |
| 22 | THREAT_IP_REPUTATION | Assesses malicious IP address risk scores, botnet associations, and brute-force history across ... | 21 | 3 | n | - | 0 | 21 / 10 |
| 23 | TVL_LOOKUP | A specific DeFi protocol, pool or chain and asks for the total value locked in it | 21 | 11 | y | 0.796 | 113 | 21 / 10 |
| 24 | ASSET_RESERVE_ATTESTATION | A stablecoin, tokenized asset or custodian and asks whether attested reserves back the circulat... | 20 | 2 | n | - | 0 | 20 / 8 |
| 25 | RESEARCH_QUERY | A research question and expects an answer supported by citations to sources | 20 | 9 | y | 0.990 | 13 | 20 / 13 |
| 26 | SECURITY_REVIEW | Code, dependencies, endpoints or configuration and asks for security findings with severity: kn... | 20 | 3 | n | - | 0 | 20 / 3 |
| 27 | TEXT_CLASSIFICATION | Text and asks for it to be assigned to one or more predefined categories or labels | 20 | 8 | y | 1.000 | 8 | 20 / 2 |
| 28 | WALLET_BALANCE_CHECK | A specific blockchain address or ENS name and asks for its current native-coin or token balance... | 20 | 11 | y | 0.692 | 90 | 20 / 0 |
| 29 | AI_TEXT_DETECTION | Query provides a specific block of text and asks whether it was written by an AI or a human | 19 | 10 | y | 1.000 | 50 | 19 / 0 |
| 30 | CHAT_COMPLETION | General knowledge, reasoning, explanation, or conversational question answerable directly witho... | 19 | 5 | y | 0.867 | 105 | 19 / 3 |
| 31 | CORPORATE_REGISTRY_LOOKUP | A company and asks for its official register record: incorporation status, company number, regi... | 19 | 4 | n | - | 0 | 19 / 12 |
| 32 | CRYPTO_YIELD_RATE | Tracks annualized percentage yields (APY), staking reward rates, and lending pool yields across... | 19 | 2 | n | - | 0 | 0 / 0 |
| 33 | CURRENCY_EXCHANGE | Two currencies and asks for the exchange rate or a converted amount between them | 19 | 10 | y | 0.933 | 134 | 19 / 14 |
| 34 | FINANCIAL_DATA | For market data, company fundamentals, or financial statistics beyond a single quoted price | 19 | 9 | y | 0.867 | 47 | 19 / 0 |
| 35 | LANGUAGE_GENERATION | About how language generation works as a capability or technique, or requests free-form natural... | 19 | 7 | y | 0.666 | 142 | 19 / 6 |
| 36 | LIVE_SHELF_PRICE | A retail product, SKU or listing and asks what it currently sells for at one or more merchants | 19 | 1 | n | - | 0 | 19 / 16 |
| 37 | SENTIMENT_ANALYSIS | Text and asks what sentiment or emotional tone it expresses | 19 | 7 | y | 1.000 | 8 | 19 / 2 |
| 38 | TOKEN_TOTAL_SUPPLY_VERIFY | Verifies token circulating supply, burnt token balances, and total minted token counts on-chain | 19 | 4 | n | - | 0 | 19 / 11 |
| 39 | CONTENT_EXTRACTION | Unstructured content and asks for specific structured fields to be pulled out of it | 18 | 6 | y | 1.000 | 160 | 18 / 2 |
| 40 | CRYPTO_TRANSFER_VERIFY | Verifies on-chain transaction status, gas fee burn, sender/recipient addresses, and block confi... | 18 | 2 | n | - | 0 | 0 / 0 |
| 41 | CVE_LOOKUP | A CVE identifier and asks for its details, severity or affected versions | 18 | 9 | y | 1.000 | 202 | 18 / 0 |
| 42 | LOAN_INTEREST_RATE_QUOTE | Aggregates residential mortgage APRs, prime lending rates, and personal loan interest quotes | 18 | 1 | n | - | 0 | 18 / 4 |
| 43 | NEWS_SEARCH | For news articles or coverage matching a topic, entity or time period | 18 | 7 | y | 0.713 | 24 | 18 / 13 |
| 44 | PAYMENT_METHOD_VERIFY | A card BIN, payment token, bank account or routing number and asks whether it is valid, active ... | 18 | 3 | n | - | 0 | 18 / 11 |
| 45 | WEATHER_FORECAST_VERIFY | A previously issued forecast and asks whether it verified against what was actually observed | 18 | 3 | n | - | 0 | 18 / 12 |
| 46 | ACADEMIC_SEARCH | To search scholarly papers, journals or academic literature specifically, rather than the gener... | 17 | 7 | y | 0.680 | 90 | 17 / 14 |
| 47 | AIR_QUALITY_INDEX | Aggregates particulate matter (PM2.5/PM10), ground ozone, and composite AQI metrics from monito... | 17 | 1 | n | - | 0 | 17 / 8 |
| 48 | FACT_CHECK | A specific claim or statement and asks whether it is true, with supporting evidence | 17 | 8 | y | 0.933 | 130 | 17 / 0 |
| 49 | GRAMMAR_SPELL_CHECK | Detects typographical, orthographic, punctuation, and grammatical syntax errors with correction... | 17 | 3 | n | - | 0 | 17 / 10 |
| 50 | IP_GEOLOCATION | An IP address and asks where it is located geographically | 17 | 7 | y | 0.857 | 41 | 17 / 15 |
| 51 | RESEARCH_SYNTHESIS | To gather findings across multiple sources and synthesise them into a combined answer or summar... | 17 | 8 | y | 0.992 | 9 | 17 / 11 |
| 52 | STORM_ALERT | A specific, resolvable location and asks specifically about active or upcoming storm systems, h... | 17 | 8 | y | 0.990 | 15 | 17 / 8 |
| 53 | THREAT_INTELLIGENCE | For indicators of compromise, malicious infrastructure or adversary activity tied to an IP, dom... | 17 | 4 | n | - | 0 | 17 / 13 |
| 54 | VENDOR_VERIFY | A supplier and asks whether it checks out for onboarding or payment: tax identifiers, registrat... | 17 | 2 | n | - | 0 | 17 / 1 |
| 55 | CHATBOT_CONVERSATION | Maintains multi-turn conversational context, tone alignment, and empathetic response delivery | 16 | 4 | n | - | 0 | 16 / 7 |
| 56 | SENSOR_TELEMETRY_VERIFY | An IoT device, MQTT topic or sensor feed and asks whether its readings are live, within calibra... | 16 | 2 | n | - | 0 | 16 / 5 |
| 57 | TASK_COMPLETION | About what makes an AI agent effective at completing multi-step tasks, or is itself a request t... | 16 | 5 | y | 1.000 | 68 | 0 / 0 |
| 58 | TEXT_GENERATION | For free-form written output for a described task , drafting, rewriting, summarising or composi... | 16 | 6 | y | 1.000 | 23 | 16 / 1 |
| 59 | TEXT_SUMMARIZATION | Generates concise, factual executive summaries capturing primary themes of long-form source doc... | 16 | 3 | n | - | 0 | 16 / 6 |
| 60 | TOKEN_HOLDER_COUNT | A specific token or contract address and asks how many distinct addresses hold it | 16 | 7 | y | 0.857 | 11 | 16 / 0 |
| 61 | CODE_PATCH_VERIFY | A patch, commit or branch and asks for a mechanical verdict: does it build, does the suite pass... | 15 | 1 | n | - | 0 | 15 / 3 |
| 62 | EMAIL_SECURITY | A domain or an email message and asks about mail authentication and spoofing: SPF, DKIM and DMA... | 15 | 3 | n | - | 0 | 14 / 11 |
| 63 | FX_NOW | For the live institutional mid-market rate or spread on a named currency pair, as a market data... | 15 | 3 | n | - | 1 | 15 / 10 |
| 64 | GAME_RESULT | A specific completed sports fixture or competition and asks for its final outcome or winner | 15 | 6 | y | 0.715 | 36 | 15 / 5 |
| 65 | NEWS_HEADLINES | For current news headlines for a topic or region, as a list rather than full articles | 15 | 6 | y | 0.994 | 7 | 15 / 7 |
| 66 | SPORTS_SCORE | A specific sports fixture, team or competition and asks for the current or most recent score | 15 | 6 | y | 0.867 | 53 | 15 / 0 |
| 67 | TELEGRAPH_KNOWLEDGE | About Telegraph, Telegraph protocol, its products, or ecosystem , including Alexandria (flagshi... | 15 | 6 | y | 1.000 | 14 | 15 / 0 |
| 68 | VALIDATOR_PERFORMANCE_VERIFY | A validator, index or staking operator on a proof-of-stake network and asks for its uptime, att... | 15 | 2 | n | - | 0 | 15 / 7 |
| 69 | CONTENT_MODERATION | Query is itself asking to classify, flag, or moderate a specific piece of provided content, OR ... | 14 | 5 | y | 0.800 | 13 | 14 / 0 |
| 70 | CONTENT_VERIFICATION | Whether a specific piece of supplied content is genuine and unaltered, covering provenance and ... | 14 | 5 | y | 1.000 | 6 | 14 / 0 |
| 71 | TEXT_AUTHENTICITY_CHECK | A block of text and asks whether it is genuine, original, or machine-generated | 14 | 5 | y | 0.667 | 246 | 14 / 0 |
| 72 | AGENT_TASK | About autonomous AI agent behavior specifically (tool use, taking actions, multi-step autonomy)... | 13 | 3 | y | 0.888 | 36 | 0 / 0 |
| 73 | API_HEALTH_CHECK | Verifies REST/GraphQL API responsiveness, JSON schema payload structure, and HTTP status codes | 13 | 2 | n | - | 0 | 13 / 6 |
| 74 | CARRIER_SERVICEABILITY | Whether a carrier will carry a given shipment on a given lane at all: coverage, weight and dime... | 13 | 2 | n | - | 0 | 13 / 3 |
| 75 | CLOUD_RESOURCE_USAGE | Audits virtual machine and container compute utilization, memory pressure, and network throughp... | 13 | 2 | n | - | 0 | 13 / 8 |
| 76 | CONTRACT_OBLIGATION_AUDIT | Contract text and asks what obligations it creates - deliverables, milestones, payment terms, p... | 13 | 4 | n | - | 0 | 13 / 5 |
| 77 | CUSTOMER_TICKET_RESOLUTION | A support conversation or ticket and asks how well it was handled: whether the issue was actual... | 13 | 4 | n | - | 0 | 13 / 7 |
| 78 | IMAGE_VERIFICATION | Query includes an actual image URL/reference and asks whether it has been digitally manipulated... | 13 | 4 | y | 1.000 | 15 | 13 / 0 |
| 79 | LLM_OUTPUT_EVALUATION | A generative model's output and asks for it to be judged: factual fidelity, citation support, h... | 13 | 4 | n | - | 0 | 13 / 6 |
| 80 | PORT_SCAN_AUDIT | Identifies open network service ports, banner disclosures, and listening daemon protocols on sp... | 13 | 2 | n | - | 0 | 13 / 7 |
| 81 | REGULATORY_FILING_MONITOR | An issuer, ticker or regulator and asks whether a specific statutory filing has appeared, or fo... | 13 | 2 | n | - | 0 | 13 / 8 |
| 82 | ROUTE_ETA | An origin and destination and asks for travel time, distance or the route itself under current ... | 13 | 2 | n | - | 0 | 13 / 11 |
| 83 | SANCTIONS_SCREENING_MATCH | A person, company or wallet and asks whether it appears on OFAC, EU, UN or other consolidated s... | 13 | 3 | n | - | 0 | 13 / 10 |
| 84 | SEMANTIC_SIMILARITY | Calculates mathematical cosine similarity and semantic relatedness distance between pairs of se... | 13 | 3 | n | - | 0 | 13 / 6 |
| 85 | SERVER_UPTIME_MONITOR | Monitors synthetic HTTP/HTTPS endpoint availability, handshake latency, and uptime status from ... | 13 | 2 | n | - | 0 | 13 / 10 |
| 86 | TASK_EXECUTION_QUALITY | An agent or job's actual output together with the task it was given, and asks how well it was e... | 13 | 4 | n | - | 0 | 13 / 8 |
| 87 | TEXT_TO_SPEECH | Synthesizes natural-sounding spoken voice waveforms from text input with adjustable emotion and... | 13 | 2 | n | - | 0 | 13 / 7 |
| 88 | CODE_GENERATION | Generates executable, type-safe code snippets and algorithms meeting specified functional speci... | 12 | 3 | n | - | 0 | 12 / 0 |
| 89 | CODE_REVIEW | Source code, a diff or a pull request and asks for a review of design, maintainability, readabi... | 12 | 3 | n | - | 0 | 12 / 3 |
| 90 | CREDIT_SCORE_VERIFY | Validates consumer credit bureau score ranges, adverse factors, and debt-to-income benchmarks | 12 | 3 | n | - | 0 | 12 / 5 |
| 91 | DEEPFAKE_DETECTION | Query includes an actual image or video URL/reference and specifically asks whether it is a dee... | 12 | 3 | y | 1.000 | 6 | 12 / 0 |
| 92 | DELIVERY_WINDOW_VERIFY | What delivery appointment window, route slot or signature requirement a dispatch system has com... | 12 | 3 | n | - | 0 | 12 / 9 |
| 93 | INVOICE_LEDGER_RECONCILE | Invoices, purchase orders and receipts and asks whether they reconcile: three-way match on line... | 12 | 3 | n | - | 0 | 12 / 5 |
| 94 | MALWARE_DETECTION | A file, binary or file hash and asks whether it is malicious according to antivirus engines or ... | 12 | 3 | n | - | 0 | 12 / 4 |
| 95 | MEDIA_AUTHENTICITY_CHECK | Query includes an actual image or video URL/reference and asks broadly whether it is authentic,... | 12 | 3 | y | 1.000 | 29 | 12 / 0 |
| 96 | RETURN_POLICY_VERIFY | An order or purchase context and asks whether it can still be returned under the merchant's pol... | 12 | 3 | n | - | 0 | 12 / 8 |
| 97 | TRAVEL_DISRUPTION | A flight, route or airport and asks about current operational disruption: delays, cancellations... | 12 | 2 | n | - | 0 | 12 / 4 |
| 98 | URL_SAFE | A URL or domain and asks whether it is listed as malicious across live threat feeds, DNS blockl... | 12 | 3 | n | - | 0 | 12 / 12 |
| 99 | VESSEL_TELEMETRY_VERIFY | A vessel by name, MMSI or IMO and asks for its AIS-reported position, speed, heading, draft or ... | 12 | 2 | n | - | 0 | 12 / 9 |
| 100 | VIDEO_VERIFICATION | Query references an actual video file or URL and asks to verify its authenticity, origin, or wh... | 12 | 3 | y | 1.000 | 11 | 12 / 0 |
| 101 | WASH_TRADING_DETECTION | A token, pool or set of wallets and asks whether its trading volume is artificial: circular tra... | 12 | 2 | n | - | 0 | 12 / 5 |
| 102 | B2B_IDENTITY_ENRICHMENT | A partial business record - a domain, brand or work email - and asks for it to be filled out wi... | 11 | 2 | n | - | 0 | 11 / 2 |
| 103 | COMMERCE_PURCHASE_VERIFY | An order id, receipt or payment reference and asks whether that purchase genuinely exists and m... | 11 | 2 | n | - | 0 | 11 / 4 |
| 104 | DOCUMENT_AUTHENTICITY | A document plus its signature, seal or timestamp data and asks whether it is genuine and unalte... | 11 | 2 | n | - | 0 | 11 / 5 |
| 105 | FARE_RULE_VERIFY | A ticket, fare or booking and asks what its rules permit: baggage allowance, change fees, cance... | 11 | 2 | n | - | 0 | 11 / 4 |
| 106 | FLIGHT_AVAILABILITY | A route or flight and dates and asks what seats, cabins or fare classes are bookable | 11 | 2 | n | - | 0 | 11 / 1 |
| 107 | FRAUD_RISK | Actor context - device fingerprint, IP, email, signup or session behaviour - and asks for a for... | 11 | 2 | n | - | 1 | 11 / 7 |
| 108 | IMAGE_CAPTIONING | Generates descriptive, contextual alt-text captions describing the primary subjects and scenes ... | 11 | 2 | n | - | 0 | 11 / 6 |
| 109 | KYC_BIOMETRIC_LIVENESS | A selfie, liveness capture or video plus an identity document and asks whether the subject is a... | 11 | 2 | n | - | 0 | 11 / 7 |
| 110 | PACKAGE_STATUS | A tracking number or shipment reference and asks where the parcel is and what its latest carrie... | 11 | 2 | n | - | 0 | 11 / 4 |
| 111 | PURCHASE_ORDER_VERIFY | A purchase order and asks whether it exists in the ERP with the stated vendor, amounts, approva... | 11 | 2 | n | - | 0 | 11 / 3 |
| 112 | REGRESSION_VERIFY | For an automated test suite to be run against a build, service or API and for the resulting pas... | 11 | 1 | n | - | 0 | 11 / 1 |
| 113 | SATELLITE_IMAGERY_ANALYSIS | Or supplies satellite or aerial imagery over an area and asks what it shows: land use change, v... | 11 | 2 | n | - | 0 | 11 / 7 |
| 114 | SKU_IN_STOCK | A product, SKU or listing and asks whether it is purchasable right now, in what quantity, or at... | 11 | 1 | n | - | 0 | 11 / 1 |
| 115 | SOCIAL_BOT_DETECTION | A social account or a set of accounts and asks whether they are automated or coordinated: posti... | 11 | 2 | n | - | 0 | 0 / 0 |
| 116 | SPEECH_TO_TEXT | Transcribes spoken audio streams into punctuated, timestamped text transcriptions with speaker ... | 11 | 2 | n | - | 0 | 0 / 0 |
| 117 | TRANSACTION_RISK | Payment-transaction context - amount, merchant category, cardholder velocity, chargeback histor... | 11 | 2 | n | - | 0 | 11 / 9 |
| 118 | DATACENTER_TELEMETRY_VERIFY | For facility or rack telemetry at a named site: power usage effectiveness, power draw, inlet an... | 10 | 2 | n | - | 0 | 10 / 2 |
| 119 | EMBEDDING_GENERATION | Transforms input text strings into standardized high-dimensional float vector embeddings for re... | 10 | 1 | n | - | 0 | 10 / 4 |
| 120 | ENTITY_EXTRACTION | Extracts named entities (people, organizations, locations, dates) with character offsets from u... | 10 | 1 | n | - | 0 | 10 / 5 |
| 121 | HOTEL_AVAILABILITY | A property, city and dates and asks what rooms are available, at what nightly rate and under wh... | 10 | 1 | n | - | 0 | 0 / 0 |
| 122 | KEYWORD_EXTRACTION | Extracts representative topical keywords, keyphrases, and n-grams from body text | 10 | 1 | n | - | 1 | 10 / 6 |
| 123 | LIVE_PORT_CONGESTION | A seaport or terminal and asks how congested it is: vessels waiting at anchor, berth occupancy,... | 10 | 1 | n | - | 0 | 10 / 5 |
| 124 | MEDIA_FORENSIC_VERIFY | An image, audio or video file and asks for forensic analysis of manipulation: generative artifa... | 10 | 1 | n | - | 0 | 10 / 6 |
| 125 | SHIPMENT_DELAY_RISK | A shipment, container or lane in transit and asks for the forward-looking probability that it a... | 10 | 2 | n | - | 0 | 10 / 2 |
| 126 | SLA_COMPLIANCE | Whether measured response time, resolution time or uptime met a stated service level threshold ... | 10 | 2 | n | - | 0 | 10 / 10 |
| 127 | SMART_CONTRACT_AUDIT | Inspects bytecode and smart contract source code for reentrancy, access control, and integer ov... | 10 | 1 | n | - | 0 | 10 / 4 |
| 128 | TRAVEL_TRANSIT_LOCK | Whether a fare hold, seat lock or booking guarantee currently exists and is still valid, naming... | 10 | 2 | n | - | 0 | 10 / 2 |
| 129 | TWITTER_SEARCH | To search posts, accounts or discussion on X/Twitter specifically | 10 | 1 | y | 1.000 | 8 | 10 / 0 |
| 130 | WAREHOUSE_INVENTORY | For stock counts inside a fulfilment centre: bin or pallet quantities, allocations to open orde... | 10 | 1 | n | - | 0 | 10 / 3 |
| 131 | PRODUCT_AUTHENTICITY | A serial number, barcode, GTIN or product identifier and asks whether the item is genuine accor... | 9 | 2 | n | - | 0 | 9 / 5 |
| 132 | QUESTION_ANSWERING | Answers open-domain and context-bounded user queries with cited factual assertions and logical ... | 9 | 1 | n | - | 0 | 9 / 4 |
| 133 | SHIP_RATE_ETA | An origin, destination and parcel and asks what carriers would charge and when they would deliver | 9 | 1 | n | - | 0 | 0 / 0 |
| 134 | PLAGIARISM_DETECTION | Detects verbatim text duplication, disguised paraphrasing, and uncredited citations across corp... | 7 | 1 | n | - | 0 | 0 / 0 |

## Shortlist: 10 intents for a new scoring module

### What we ranked on

- **Miners.** More miners means more answers to rank each epoch, and the champion module's author earns from the 20% script-author share of emissions (docs, `raw/docs/protocol/addresses-and-params.md`, claimed). Wallet count tempers this: 33 miners from 2 wallets is really 2 operators.
- **Who holds it.** No champion is best. Then the bar is the default MiniLM scorer, whose fixture margin on recent intents was 0.176 (FRAUD_RISK), 0.316 (FX_NOW) and 0.320 (KEYWORD_EXTRACTION) (registry, 2026-10-01 registrations). Every claimed intent has a champion margin of 0.666 or higher, and a tie loses.
- **Objectively checkable ground truth.** Numbers, hashes, yes/no, record sets, IDs. Not prose.
- **Parseable answers.** Miners mostly return JSON with stable field names (`value`, `records`, `listed`, `resolved`, `total_supply_raw`). A module can pull those out without a model.
- **Live scoring happens.** The intent must have leaderboard rows. LIQUIDITY_DEPTH_VERIFY has 32 miners and no champion, but nothing was scored in epochs 390 or 391, so it is out.

### Two risks that apply to all ten

1. **Real-traffic agreement with the default scorer.** None of these intents has a champion, so the incumbent is the default MiniLM module. Once an intent has scored history, a new module must reach Spearman 0.60 against the default's stored scores on replayed real answers. FX_NOW failed exactly this on 2026-10-01 (agreement 0.172) after winning the fixtures easily. A pure exact-match checker will probably fail it. The module should keep a MiniLM-like base signal (the baseline source and weights are public at `telegraphprotocol/telegraph-wasm-baseline`) and add a parsed-field correctness term that reorders within that, rather than replacing it.
2. **The 128 KiB answer cap.** If any miner on the intent returns more than 131,072 bytes, the replay errors and the registration is rejected, whatever the module does. Check recent answers on the intent before registering.

We also cannot see the fixture set or live ground truth for any of these (see `research/testnet.md`). The format guesses below come from miner output schemas and descriptions, not from the ground truth itself.

### The ten

| Rank | Intent | Miners / wallets | Ep. 391 non-zero / scored, top score | Ground truth looks like |
|---|---|---|---|---|
| 1 | EVENT_OUTCOME_RESOLUTION | 31 / 5 | 15 / 31, 0.660 | A resolved outcome: yes/no, winner, final score |
| 2 | VULNERABILITY_TRIAGE | 34 / 4 | 18 / 34, 0.605 | CVE ids with CVSS scores and an order |
| 3 | ONCHAIN_METRIC_VERIFY | 33 / 2 | 9 / 33, 0.318 | One number at a block height |
| 4 | DNS_RECORD_LOOKUP | 22 / 4 | 12 / 22, 0.664 | A set of records (IPs, hostnames) or has_record 1/0 |
| 5 | CROSS_CHAIN_STATE_VERIFY | 26 / 5 | 13 / 26, 0.470 | Match or no match, hashes, a 1/0 execution flag |
| 6 | MACRO_ECONOMIC_INDICATOR | 23 / 4 | 5 / 23, 0.672 | A published number with indicator, country and period |
| 7 | TOKEN_TOTAL_SUPPLY_VERIFY | 19 / 4 | 11 / 19, 0.548 | An integer supply in base units, with decimals |
| 8 | THREAT_IP_REPUTATION | 21 / 3 | 10 / 21, 0.461 | listed 1/0 per blocklist, ASN |
| 9 | CORPORATE_REGISTRY_LOOKUP | 19 / 4 | 12 / 19, 0.775 | Company status, LEI or company number, legal name |
| 10 | MINING_HASHPRICE_VERIFY | 23 / 2 | 12 / 23, 0.680 | A USD per PH/s per day figure |

**1. EVENT_OUTCOME_RESOLUTION.** 31 miners from 5 wallets, tied for the widest operator base among unclaimed intents with CROSS_CHAIN_STATE_VERIFY. The answer is a settled fact: who won, did the flight land, yes or no. Miner outputs carry `resolved`, `summary`, `source_url` (schema in `/api/miners`), and 28 of the 31 serve only this intent, many of them single-source feeds (ESPN MLB/NBA/NFL scoreboards, Polymarket, Manifold, Jolpica F1, NHL). A module can parse the outcome token and compare it with the reference outcome, then fall back to the semantic base. Half the miners scored non-zero in epoch 391 and the top was 0.660, so the default scorer is separating them somewhat, which helps the agreement check. It is also the intent a prediction-market agent would pay for.

**2. VULNERABILITY_TRIAGE.** The highest miner count without a champion (34). The question asks to rank CVEs by CVSS and exploitation; the parts that matter are checkable: CVE ids, CVSS base scores, CISA KEV membership. Many miners are pinned single-source lookups (`vuln-circl-cvss`, `vuln-ghsa-severity`, `vuln-cisa-kev`) that return one number. Weaker than rank 1 because the full "priority order" also depends on asset context, which is not objective. Ranked second for size and because 18 of 34 miners already score non-zero, so there is real variation to agree with.

**3. ONCHAIN_METRIC_VERIFY.** 33 miners, but only 2 wallets, so the fee upside is smaller than it looks. The answer is one number read at a stated block (`value`, `block`, `chain`, `metric` in the schema). Relative error against the reference value is the obvious scorer. The default scorer tops out at 0.318 here, the lowest of the ten, which means it struggles to tell answers apart and a numeric module has room. That same weakness makes the 0.60 agreement check harder to predict.

**4. DNS_RECORD_LOOKUP.** The cleanest ground truth on the list: a DNS answer is a set of records, and set overlap (Jaccard on IPs or hostnames) is exact and cheap. Miners return `records`, `record_type`, `dns_status`, or a single `has_record` 1/0. 22 miners from 4 wallets. Answers are small, so the 128 KiB cap is unlikely to bite.

**5. CROSS_CHAIN_STATE_VERIFY.** 26 miners from 5 wallets. Answers are booleans and hashes (`identical`, `chains_verified`, `execution_ok` 1/0). Hash equality is exact. Lower than DNS because the questions mix several sub-tasks (bridge message status, state root match, supply on several chains), so one parser has to handle more shapes.

**6. MACRO_ECONOMIC_INDICATOR.** 23 miners. The answer is a published figure (`indicator`, `country`, `value`, `as_of`). Numbers with tolerance, plus a check that the indicator and period match. Only 5 of 23 scored non-zero in epoch 391, so many miners answer the wrong indicator (they are pinned to World Bank GDP, BIS rates and so on). A correctness module would push those down; whether that stays within 0.60 of the default's ordering is the open question.

**7. TOKEN_TOTAL_SUPPLY_VERIFY.** 19 miners. Supply is an integer and the reference is checkable on chain. Watch the units: some miners return `total_supply_raw` in base units, others a decimal-adjusted number, so the module must normalise by `decimals` before comparing. 11 of 19 non-zero.

**8. THREAT_IP_REPUTATION.** 21 miners, 3 wallets. Most miners answer "listed 1/0 on blocklist X" (CINS, DroneBL, DShield, Spamhaus). The label is objective but registry-specific: an IP can be clean on one list and listed on another, so the ground truth's source matters and we cannot see it.

**9. CORPORATE_REGISTRY_LOOKUP.** 19 miners. Fields are exact strings: `legal_name`, `lei`, `entity_status`, `jurisdiction`. Normalised string match on ids plus status label is deterministic. The default already reaches 0.775 at the top, the highest on this list, which means fixture separation might be harder to beat by a wide margin.

**10. MINING_HASHPRICE_VERIFY.** 23 miners from 2 wallets. One number, but it moves with difficulty and fees, so the tolerance has to be generous and the module has to accept different units (per TH/s vs per PH/s). Included for size; lowest confidence of the ten.

### Close but left out

- **CRYPTO_PRICE** (47 miners, 17 wallets, the biggest intent). It has a champion (id 3170, margin 0.800, 15 of 15 fixtures), but in epoch 391 that champion gave all 47 miners a score of at most 3.2e-28. On live traffic it ranks nobody. Beating it still needs a fixture margin strictly above 0.800 and Spearman 0.60 against those near-zero stored scores; the last two attempts (ids 3190, 3191 on 2026-09-06) failed agreement at 0.078 and 0.005. Worth watching, not a first target.
- **GAS_PRICE, WALLET_BALANCE_CHECK, STOCK_PRICE.** Same pattern: numeric, many miners, a champion that zeroes everyone live, and champion margins of 0.933, 0.692 and 0.733 that are hard to beat strictly.
- **LIQUIDITY_DEPTH_VERIFY** (32 miners): no scoring in epochs 390 or 391.
- **AIR_QUALITY_INDEX, LIVE_SHELF_PRICE, OPTIMAL_EXECUTION_ROUTE**: numeric and unclaimed, but each has one wallet behind all its miners.
- **FX_NOW**: numeric and only one rejected attempt, but that attempt shows the agreement check is live there (148 real rows). A good second target once a module has passed agreement somewhere else.
- **Champions at exactly 1.0** (AI_TEXT_DETECTION, CVE_LOOKUP, FRAUD_DETECTION and nine others listed in `research/wasm-registrations.md`): cannot be beaten on the current fixtures.
