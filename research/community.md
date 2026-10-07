# Telegraph: company, links, timeline (outside sources)

Scope: what we could find about Telegraph Protocol away from hackathon.telegraphprotocol.com and docs.telegraphprotocol.com. Researched 2026-10-07. Raw captures are in `raw/social/`. "Claimed" means a page or person says it. "Measured" means we checked it ourselves.

## Which Telegraph

This is Telegraph Protocol, telegraphprotocol.com, X account @Telegraphprotoc (joined 2025-07-17). It is not Telegram, not the UK newspaper, and not any cross-chain messaging bridge. A search for a cross-chain "Telegraph" messaging protocol on 2026-10-07 turned up nothing under that name, only LayerZero, Axelar and Hyperlane (`raw/social/search-founders-funding.md`). One confusing detail: CoinGecko's slug for the token is `machina-2`, so some other "Machina" token already took `machina`.

## What it is, in one paragraph

An app asks a question. The question maps to an "Intent", a named task like GAS_PRICE or WEATHER_FORECAST. Miners (any model, API, dataset or script) register for Intents and compete. Evaluators write WASM scoring modules that decide how answers get graded, and a challenger module can replace the current one if it does better. Validators rerun the evaluation and finalize the ranking. Requests get routed to higher-ranked miners, paid per call in USDC over x402. Source: whitepaper TL;DR post, 2026-09-30, https://x.com/Telegraphprotoc/status/2105258941647094115 (`raw/social/x-2026-09-30-whitepaper-tldr.md`).

## People

| Person | Role | Source |
|---|---|---|
| Mark Basa | CEO and co-founder | https://www.theopensourcepress.com/telegraph-wants-to-be-the-visa-of-machine-intelligence/ (2026-06-08), e27 (2026-06-23), mpost (2026-09-02) |
| Ahmed Ali (@1xahmedali) | CTO and co-founder, author of the whitepaper | X bio and article, https://x.com/1xahmedali/status/2107702654864625759 (2026-10-07) |
| Slatts (@EvSlatts) | Growth at Telegraph; bio also says VC at @Going_VC, ex Coinbase | https://x.com/EvSlatts (bio read 2026-10-07) |

We found no X handle, LinkedIn or background for Mark Basa that ties clearly to Telegraph. There is a "Mark Basa of HOKK Finance" interview on Medium, but nothing confirms it is the same person, so we do not use it.

Telegraph was hiring a CPO, Head of AI, Commercial Director, Head of Growth, a designer/full-stack engineer and a "Lead Viber Coder" on 2026-03-24 (https://x.com/Telegraphprotoc/status/2036277309938999727), and a PM or CPO again on 2026-08-19 (https://x.com/Telegraphprotoc/status/2089999698652250440). Small team, still filling product roles.

## Funding and token

- **No funding round or investor was found.** The MACHINA article says there is "no premine, no Team allocation and no VC allocation" (https://x.com/Telegraphprotoc/status/2106340093283701040, 2026-10-03). That speaks to token allocation, not to whether the company raised money. A 2026-03-25 reply tags several VC accounts with no text (https://x.com/Telegraphprotoc/status/2036775233261375939); that is not evidence of investment.
- Claimed: a "$13 billion asset manager" runs one of the first validator nodes (mpost, 2026-09-02, `raw/social/web-mpost-mark-basa-interview.md`). Not named anywhere we looked.
- Token MACHINA (claimed in the 2026-10-03 article): 21,000,000 max supply, 7,200 per day initial emission, roughly four-year halvings. Emissions split 60% validators, 20% evaluators, 20% treasury. Miners get zero emissions. Consumers pay USDC; 2% goes to treasury, 98% buys MACHINA on the open market for miners.
- CoinGecko lists MACHINA as a preview on Base with no contract address and no price (fetched 2026-10-07, `raw/social/web-coingecko-machina.md`). Not trading yet.

## Chain: Base or Ethereum?

The sources disagree, and the change looks deliberate.

- Earlier sources say Base: Open Source Press (2026-06-08), mpost (2026-09-02), CoinGecko. The hackathon runs on Base Sepolia USDC (https://x.com/Telegraphprotoc/status/2089346000947458244, 2026-08-17).
- Newer sources say settlement anchors on Ethereum: the homepage ("Queries settled in USDC on Ethereum", read 2026-10-07), the whitepaper TL;DR (2026-09-30: "That USDC is aggregated on Ethereum"), the Vitalik post response (2026-09-29, https://x.com/Telegraphprotoc/status/2104987766312374660) and the MACHINA article.

What we trust: for hackathon work, Base Sepolia is the live network. A Season I participant wrote that "the live deployment is on Base Sepolia, not the mainnet address older READMEs advertise" (https://github.com/mrnetwork0001/Truvian). Mainnet settlement appears to have moved toward Ethereum in the 2026-09-30 whitepaper.

## Mainnet date has slipped twice

| Date said | Target | Source |
|---|---|---|
| 2025-12-26 | "full ecosystem live" by end of May 2026 | https://x.com/Telegraphprotoc/status/2004520177376055367 |
| 2026-06-08 | Q3 2026 mainnet | https://x.com/Telegraphprotoc/status/2064068241517887733 |
| read 2026-10-07 | January 2027 | https://telegraphprotocol.com/ homepage |

Season II (2026-11-01 to 2026-12-01) will almost certainly run on testnet.

## Where it came from

Telegraph started as a layer on top of Bittensor. The first thread (2025-12-26) calls it "a permissionless signal layer that captures Bittensor subnet inference ... wraps it in verifiable on-chain proofs, and tokenizes it" (https://x.com/Telegraphprotoc/status/2004520156157075535). On 2026-01-12 the local testnet supported five Bittensor subnets (https://x.com/Telegraphprotoc/status/2010614718650851422). On 2026-03-16 it shipped x402 payments for a "Subnet REST API" on Base Sepolia and Solana Devnet (https://x.com/Telegraphprotoc/status/2033497191608877236). By mid 2026 the pitch had widened to any model, API or tool, and Bittensor became one supply source among many. No prior company name was found.

## Integrations and partners (all claimed)

- External APIs @ai_detection and @saplingai integrated for miners (2026-07-01, https://x.com/Telegraphprotoc/status/2072379263991554385).
- ERC-8183 (Agentic Commerce) / @virtuals_io integration so agents can hire miners on-chain (2026-06-23 update post).
- Telegraph's own demo apps: Truthwire, ScholarGuard, ReviewRadar (2026-07-01 post).
- No formal partner announcements beyond these. Bittensor is named as inspiration and supply, not as a partner.

## Links

| What | Link | Status on 2026-10-07 |
|---|---|---|
| Site | https://telegraphprotocol.com/ | live |
| X | https://x.com/Telegraphprotoc | 3,376 followers, 1,019 posts |
| Discord | https://discord.gg/telegraphprotocol | **measured**: guild "Telegraph Protocol", about 387 members, about 52 online |
| Telegram | https://t.me/telegraphprotocol | exists, empty description, not linked from any official source. Unverified |
| Whitepaper | https://telegraphprotocol.com/whitepaper (new, 2026-09-30); old PDF https://telegraphprotocol.com/Whitepapers%20-%20Telegraph%20Protocol.pdf | |
| Alexandria (query UI, app listings) | https://alexandria.telegraphprotocol.com | |
| Miner registry / registration | https://integrate.telegraphprotocol.com/ | |
| Season I submissions | https://submissions.telegraphprotocol.com/ | |
| Explorer | https://explorer.telegraphprotocol.com | linked by participants |
| Dev node | https://devnode.telegraphprotocol.com/engine/v1/intents | cited in participant READMEs |
| GitHub org | https://github.com/telegraphprotocol | |
| LinkedIn | https://linkedin.com/company/telegraphprotocol | from CoinGecko |
| MCP server | https://glama.ai/mcp/servers/telegraphprotocol/telegraph-mcp | |

No blog, Medium, Mirror or Substack exists that we could find. Long-form posts go out as X articles. No AMAs, Spaces or office hours were announced on X in the 603 posts we pulled (2025-12-26 to 2026-10-07). Organizer answers happen in Discord: one participant logged an organizer reply there on 2026-09-04 (`raw/social/gh-harshyadav-morse-plan.md`).

## Announcement timeline

| Date | What | Source |
|---|---|---|
| 2025-07-17 | X account created | X profile |
| 2025-12-26 | Launch thread: Bittensor signal layer | https://x.com/Telegraphprotoc/status/2004520156157075535 |
| 2026-03-16 | x402 payments live on testnet | https://x.com/Telegraphprotoc/status/2033497191608877236 |
| 2026-06-08 | Open Source Press piece, "Q3 mainnet" | https://x.com/Telegraphprotoc/status/2064068241517887733 |
| 2026-06-17 | "Hackathon coming soon" | https://x.com/Telegraphprotoc/status/2067318192838701260 |
| 2026-07-01 | Season I registration opens | https://x.com/Telegraphprotoc/status/2072419551371817283 |
| 2026-08-09 | 1,000+ signed up, $15,000 pool | https://x.com/Telegraphprotoc/status/2086519453529821502 |
| 2026-08-17 | Tracks 1 and 2 start; 1,300+ registered | https://x.com/Telegraphprotoc/status/2089358987179286752 |
| 2026-08-20 | "hackathon runs on v1, but v2 is already designed" | https://x.com/Telegraphprotoc/status/2090332692038783465 |
| 2026-08-31 | Tracks 1 and 2 close; Track 3 opens for 7 days | https://x.com/Telegraphprotoc/status/2094385302718521764 |
| 2026-09-07 | Track 3 submissions close | same post, plus participant posts dated 2026-09-07 |
| 2026-09-28 | Season I winners article; Season II announced at $10,000 | https://x.com/Telegraphprotoc/status/2104484144684098021 |
| 2026-09-30 | New whitepaper; evaluator replacement now needs "hidden verification" | https://x.com/Telegraphprotoc/status/2105258941647094115 |
| 2026-09-30 | A Season I winner says Season II registration is open at hackathon.telegraphprotocol.com | https://x.com/Sireadell/status/2105327283447988435 |
| 2026-10-03 | MACHINA explainer | https://x.com/Telegraphprotoc/status/2106340093283701040 |
| 2026-10-07 | CTO thesis article | https://x.com/1xahmedali/status/2107702654864625759 |

## Season II, what social says that might not be on the site

From the winners article (2026-09-28, `raw/social/x-2026-09-28-season1-winners-article.md`):

- About 30 days, $10,000, three tracks: Miner, Evaluator, Application/Agent. The app track is "focused across 15 commercial missions" in "fifteen industries".
- "The exact prize split, judging criteria and qualification requirements will be published with the final Season II rules." Check the site for the final version; social has nothing newer as of 2026-10-07.
- "As with Season I, prizes will be awarded after the hackathon ends and final results are announced." Season I ended 2026-09-07 and winners came 2026-09-28, so expect about three weeks.
- Season I was "the first half of Telegraph's $15,000 hackathon program." See `research/season1-external.md` on why that matters.

From the 2026-09-30 whitepaper post: a challenger Evaluator must outperform the current one "and pass hidden verification on material it has never seen." If that is live in Season II, tuning a scorer to the visible test cases will not be enough. Season I participants described a visible 15-case ordering gauntlet; this sounds like a held-out set on top.

No Season II judges, sponsors, bonus prizes, AMAs or office hours have been announced on X as of 2026-10-07. No listing on DoraHacks, Devfolio, Devpost, Gitcoin, Akindo, Taikai, HackQuest or Encode was found (`raw/social/search-hackathon-platform-listings.md`).
