# CORPORATE_REGISTRY_LOOKUP: live traffic, miner answers, and whether the default scorer checks facts

Everything here was measured on 2026-10-27 with read-only GET requests. Raw files:

- `raw/api/corp_registry_questions_2026-10-27.json`: the 55 daemon feed rows routed to this intent.
- `raw/api/engine_intent_CORPORATE_REGISTRY_LOOKUP_miners_2026-10-27.json`: `GET /engine/v1/intents/CORPORATE_REGISTRY_LOOKUP/miners`.
- `raw/api/scores_CORPORATE_REGISTRY_LOOKUP_2026-10-27.json`: `GET /scores?intent=CORPORATE_REGISTRY_LOOKUP&limit=500`.
- GLEIF records used for checking: `bench/sources/gleif_records_2026-10-27.json` (from https://api.gleif.org/api/v1, golden copy of 2026-10-27).

The intent has no WASM registration at all (`raw/api/explorer_wasm_all_2026-10-27.json` has no entry for it), so every score below comes from the default scorer, `telegraph-wasm-baseline`.

**Short version.** The default scorer cannot tell a correct register record from a record about the wrong company. The miner that ranked first in epoch 442 (`corp-brreg`, 0.751) returned the wrong company in all 3 of its answers we could see. A crypto market-data miner ranks in the top three most epochs. On our 40 fixture cases, the default scorer [RESULT].

## How the questions were collected

The daemon feed `GET https://devnode.telegraphprotocol.com/daemon/api/questions` has no intent filter. We read 60 pages of 100 rows, newest first (`sort=created_at&order=desc`, offsets 0 to 5900), then 5 pages each before 2026-10-15, 2026-10-01 and 2026-09-15 (`until=`). One page came back truncated and was fetched again. That is 74 pages, 7,400 rows, of 146,149 in the feed. We kept rows whose `routing.intent` is `CORPORATE_REGISTRY_LOOKUP`.

55 rows matched, 0.7% of what we read. The newest 6,000 rows (back to about 2026-10-17) held 54 of them; the 1,500 older rows held 1. We stopped there: the intent is rare in the feed and the 300-row target would have meant reading most of it.

## What the questions look like

Three kinds, by count:

| Kind | Rows | Example |
|---|---|---|
| Direct calls to one miner, the request JSON logged as the question | 24 | `[direct] 7393 → {"method":"GET","endpoint":"/company","payload":{"name":"HSBC Holdings plc","question":"Is HSBC Holdings plc in GB a registered company? Return status, registration number, incorporation date and officers."}}` |
| Real lookups | 17 | `Is "OpenAI" listed in national corporate registries? Return incorporation status, jurisdiction(s), registration date, registered agent, and any beneficial ownership data you can find for "OpenAI".` |
| Misrouted forecasting questions from the clinical-trials and Hacker News collectors | 14 | `Will Sanofi's Sarilumab complete Phase 2?` |

The real lookups repeat a small set of names: HSBC Holdings, Tesco, Tencent, DBS Group, Apple, Tesla, OpenAI, Tornado Cash, Payward (Kraken), Sberbank. Four phrasings cover almost all of them:

1. `Look up X in the GLEIF LEI registry. What is its LEI code and jurisdiction?`
2. `Is "X" listed in national corporate registries? Return incorporation status, jurisdiction(s), registration date, registered agent, and any beneficial ownership data ...`
3. `Is X in GB a registered company? Return status, registration number, incorporation date and officers.`
4. `Look up the official corporate registry record for X, UK Companies House company number N: status, incorporation date, registered office, officers.`

Many ask for officers, registered agents or beneficial owners. None of the miners we saw returns those, and GLEIF does not hold them. A correct answer has to say so rather than invent them.

The 14 misrouted rows matter for scoring. The router sent "Will Novartis's CINC424A2X01B be approved?" here, and miners answered with Novartis's register record. That answer is correct about the register and useless for the question.

## The miners

`GET /engine/v1/intents/CORPORATE_REGISTRY_LOOKUP/miners` lists 20, all at `cost_per_call` 0.00. By what they actually query (from `base_url` and `description`):

| Source | Miners |
|---|---|
| GLEIF | `corp-gleif`, `corp-gleif-apple`, `corp-gleif-msft`, `corp-gleif-status`, `datawire-corporate-registry-lookup`, `livecert` (GLEIF plus SEC EDGAR), `txlens` |
| A national register | `corp-brreg`, `corp-brreg-no` (Norway), `corp-prh-fi` (Finland), `corp-krs-pl` (Poland), `corp-fr-recherche` (France) |
| Not a register | `corp-os-default`, `corp-os-ofac`, `corp-os-eu` (OpenSanctions), `corp-court` (CourtListener), `corp-fedreg` (Federal Register), `corp-brandfetch`, `corp-clearbit` |
| Not about companies | `chainsight-oracle` ("on-chain and market intelligence: crypto prices, market cap and volume, DeFi") |

## What miners return

From the 55 rows (`execution.result`). Shapes, not one per miner:

**Raw GLEIF JSON:API, 3 to 4 KB.** `corp-gleif-msft` and `corp-gleif-apple` forward the first hit of a GLEIF legal-name search: `{"data":[{"attributes":{"entity":{"legalName":...,"jurisdiction":...}}}],"links":...,"meta":...}`. No ranking, page size 1. For "tesla" that first hit was a French investment fund named TESLA (LEI 969500RFR6THHK28RD81). For "OpenAI" it was "2x OpenAI ETF", a Delaware fund. For Sberbank, `{"data":[]}`.

**A flag record.** `corp-gleif-status`: `{"legal_name":"HSBC HOLDINGS PLC","lei":"MLU0ZO3ML4LN2LL2TL39","name":"HSBC Holdings plc","source":"gleif","status":"ACTIVE","status_active":1}`. `corp-brreg`: `{"matched":"EQUINOR ASA","name":"Equinor","orgnr":"923609016","source":"brreg_enheter","status_active":1}`. Note `name` is what was asked and `matched` is what was found; they often disagree.

**A full record with a prose sentence.** `livecert`, `txlens`, `datawire-corporate-registry-lookup`. Field names differ by miner: `legal_name`, `lei`, `entity_status`, `registration_status` or `lei_registration_status`, `jurisdiction`, `registered_address`, `company_number` or `registered_as`, `initial_registration` or `incorporated`, `confidence`, `as_of` or `checked_at`, plus an `answer` or `summary` string. `datawire` adds a fixed 400-character `attribution` paragraph to every answer.

**Not found.** `{"found": false, ..., "summary": "No corporate registry record was found for ..."}` (`datawire`, `txlens`) or `{"verdict": "not_found", "confidence": 0.6, ...}` (`livecert`). `livecert` also returns `{"error": "no_subject", "verdict": "unknown", "confidence": 0}` when it cannot find a company name in the question, including for "UK Companies House record for Tesco PLC 00445790".

**Something else entirely.** `corp-os-default` returns the OpenSanctions dataset catalogue (`{"children": ["ng_chipper_peps", "ug_parliament", ...]}`), whatever the question.

**Errors.** 3 of 55 rows have `status: error`: `upstream call failed: status 502: {"ok": false, "error": "GLEIF: no LEI for name='Tencent Holdings Limited'"}` (`corp-gleif-status`), `upstream error 400: {"errors":[{"title":"Parameter is not allowed.", ...}]}` (`corp-gleif`), and a plain 500 (`corp-fedreg`). In `/scores`, the failure reasons for zero rows are the same kinds, plus `unrecognised response type []interface {} from miner` for `corp-clearbit` and `corp-brandfetch`, which answer with a JSON array the node will not take.

No miner answered with an empty string in these rows. The empty answers that matter are on the scoring side: per `research/scoring-examples.md`, the node rewrites each miner answer into a one-paragraph `converted_answer` before scoring, and about 47% of those were empty in an earlier sample of other intents. We could not see converted answers for this intent.

## Are the answers right? Spot check against GLEIF

Every row below was checked against the GLEIF record fetched on 2026-10-27. "Right" means the right legal entity with matching LEI, status and jurisdiction.

| Miner | Asked about | Returned | Verdict |
|---|---|---|---|
| `datawire` | HSBC Holdings plc | HSBC HOLDINGS PLC, MLU0ZO3ML4LN2LL2TL39, GB, active | right |
| `corp-gleif-status` | HSBC Holdings plc | same LEI, ACTIVE | right |
| `corp-gleif-status` | Payward, Inc. | PAYWARD, INC., 254900IE1ULEZR01BF54 | right |
| `livecert` | Apple Inc. | Apple Inc., HWUPKR0MPOU8FGXBT394, US-CA, number 806592 | right |
| `corp-gleif-apple` | Apple Inc. | raw GLEIF record for HWUPKR0MPOU8FGXBT394 | right |
| `livecert` | Tesco PLC 00445790 | TESCO PLC, 2138002P5RNKC5W2JZ46, number 00445790 | right |
| `livecert` | Coloplast A/S | COLOPLAST A/S, 529900NN7SOJ5QG82X67, CVR 69749917 | right |
| `txlens` | Tornado Cash | not found in GLEIF | right (GLEIF has nothing under that name) |
| `corp-brreg` | Tesla | EQUINOR ASA, Norwegian org. 923609016 | **wrong company** |
| `corp-brreg` | Tencent Holdings Limited | AFAB HOLDINGS LIMITED, org. 936402739 | **wrong company** |
| `corp-brreg` | Tesco PLC, 00445790 | OFFICE HOUSE ÅSE STRAUME, org. 927060949 | **wrong company** |
| `corp-gleif-status` | DBS Group Holdings Ltd | "Microsoft", LEI 967600DJA1Q8K13MZ845, `status_active: 1` | **wrong company**, and that record's LEI has been LAPSED since 2019 |
| `datawire` | DBS Group Holdings Ltd | "Company Registration Number 2367837 Limited", HK, 9845002E670AB9D9G735 | **wrong company**. DBS is 5493007FKT78NKPM5V55, SG |
| `datawire` | Tencent Holdings Limited | Tencent Asset Management Limited, VG | **wrong company** (a BVI fund) |
| `txlens` | Tencent Holdings Limited | Tencent Asset Management Limited, 254900NZ7GVLBKY24I10 | **wrong company** |
| `livecert` | Tencent Holdings Limited | TEN Holdings, Inc., Nevada SEC filer | **wrong company** |
| `livecert` | Alibaba Group Holding Limited | "SEC registrant incorporated in Hong Kong ... No LEI record was found" | **wrong**: GLEIF has 5493001NTNQJDH60PM02, Cayman Islands |
| `corp-gleif-msft` | Tesla | French fund TESLA, 969500RFR6THHK28RD81 | **wrong company**. Tesla, Inc. is 54930043XZGB27CTOV49, US-TX |
| `corp-gleif-msft` | OpenAI | 2x OpenAI ETF, a Delaware fund | **wrong company** |
| `txlens` | OpenAI | OPENAI IRELAND LIMITED, 9845004F11A8N695DD79 | a real OpenAI entity, not the main one (OPENAI OPCO, LLC, 984500C7AD3A48B9FP18, US-DE) |
| `corp-gleif-status` | Sanofi, Novartis, Ajanta Pharma, Laekna (misrouted pharma questions) | SANOFI, NOVARTIS AG, AJANTA PHARMA LIMITED, LAEKNA, INC. | right entity (wrong question) |
| `corp-gleif-status` | Alcon, Boston Scientific (misrouted pharma questions) | the Belgian subsidiaries ALCON and BOSTON SCIENTIFIC BENELUX | subsidiary, not the company named |

Tally of distinct answers about a named company: 12 right, 13 wrong or a different entity. Leave out the misrouted pharma rows and it is 8 right, 11 wrong. Tencent defeated four miners in four different ways. GLEIF holds its legal name in Chinese (騰訊控股有限公司) with "Tencent Holdings Limited" only as the transliterated name, so an exact English search finds nothing and each miner fell back to whatever came next.

The common failure is not a bad number. It is a clean, well-formed record about the wrong company. Any scorer that rewards shape, field names or topic words will score these as high as correct answers.

## What the default scorer ranks on top

`/scores` returned 500 rows, 20 per epoch, for epochs 412 to 443. One ground-truth question per epoch is put to every miner. Recent epochs (`raw/api/scores_CORPORATE_REGISTRY_LOOKUP_2026-10-27.json`):

| Epoch | 1st | 2nd | 3rd | 4th |
|---|---|---|---|---|
| 443 | `txlens` 0.689 | `chainsight-oracle` 0.684 | `datawire` 0.626 | `livecert` 0.584 |
| 442 | `corp-brreg` 0.751 | `txlens` 0.722 | `chainsight-oracle` 0.676 | `livecert` 0.650 |
| 441 | `txlens` 0.711 | `corp-brreg` 0.703 | `chainsight-oracle` 0.685 | `livecert` 0.585 |
| 440 | `livecert` 0.654 | `chainsight-oracle` 0.648 | `corp-gleif-status` 0.647 | `datawire` 0.604 |

Mean score over all 25 to 26 epochs each: `txlens` 0.592, `livecert` 0.553, `corp-brreg` 0.552, `chainsight-oracle` 0.514, `corp-gleif` 0.480, `datawire` 0.476. Six miners scored 0 in every epoch, all from call failures.

Three things in this table say the scorer is not measuring correctness:

1. **`corp-brreg` ranks first or second in two of the last three epochs.** It searches only the Norwegian register and was wrong in all 3 answers we could check.
2. **`chainsight-oracle` is in the top three in each of the four epochs.** It is a crypto and DeFi data miner. We saw none of its answers for this intent, so we cannot say what it returns, but a market-data miner scoring 0.68 on a company register question is a sign that the score rewards something other than register facts.
3. **`corp-gleif`, `corp-gleif-apple` and `corp-gleif-msft` get the same score to four decimals** in epochs 443 (0.5240), 441 (0.5305) and 440 (0.5550). They hit the same GLEIF search endpoint, so most likely they sent the same raw JSON. The score does not change with which entity that JSON is about.

The top of the leaderboard is mostly the miners that write a long, fluent English sentence about a company (`txlens`, `livecert`, `datawire`). That is what an embedding similarity rewards. It is also, separately, the group with the best accuracy in our spot check, so the ranking is not useless. It is right about style and blind to identity.

## The default scorer on our fixtures

[RESULTS]

## What this means for a scoring module

- The deciding fact is identity: is the LEI (or company number) in the answer the one in the reference? Then status and jurisdiction. A module that extracts these ids and compares them exactly will separate the `other_entity` and `wrong_lei` cases that a similarity scorer cannot.
- The scored text is the converted paragraph, not the miner's JSON. An LEI is 20 characters of letters and digits and survives paraphrase, which makes it a good anchor. Company numbers and statuses need normalising (`00445790` vs `445790`, `ACTIVE` vs "active", "lapsed" vs "not renewed").
- A reference answer for this intent must say when officers or owners are not in the source. Otherwise an honest "not in the register" loses to an invented director list.
- The misrouted forecasting questions will keep arriving. A register record is not an answer to "Will X be approved?", and a module should be allowed to score it low even when the record is accurate.

## Open questions

- We could not see any `converted_answer` or ground truth for this intent. `/groundtruths/{intent_id}` is still not mounted (checked in `research/testnet.md`).
- `chainsight-oracle` never appeared in the 55 daemon rows, so its answer to a register question is unknown.
- The feed is thin for this intent: 55 rows in 7,400. Most real lookups were a handful of people testing the same ten companies.
