#!/usr/bin/env bash
# Reproduces the read-only GET pulls behind research/testnet.md, research/intents.md
# and research/wasm-registrations.md. Every call is a free, unauthenticated GET.
# No transactions, no wallets. Output files carry the date the script ran.
#
# Usage: bash raw/api/fetch.sh            (writes into the directory holding this script)
set -u
cd "$(dirname "$0")"
D=$(date -u +%F)
B=https://devnode.telegraphprotocol.com
E=https://explorer.telegraphprotocol.com
I=https://integrate.telegraphprotocol.com
UA="Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36"

get() { # get <name> <url>
  curl -s -m 60 -A "$UA" -o "$1_$D.json" -w "%{http_code} %{size_download} $2\n" "$2"
  sleep 0.5
}

# Engine (devnode /engine)
get engine_intents                  "$B/engine/v1/intents"
get engine_intent_CHAT_COMPLETION   "$B/engine/v1/intents/CHAT_COMPLETION"
get engine_intent_CRYPTO_PRICE_miners "$B/engine/v1/intents/CRYPTO_PRICE/miners"
get engine_intent_CHAT_COMPLETION_wasm "$B/engine/v1/intents/CHAT_COMPLETION/wasm"
get engine_intent_WEATHER_CHECK_wasm   "$B/engine/v1/intents/WEATHER_CHECK/wasm"
get engine_miners                   "$B/engine/v1/miners"
get engine_job_1                    "$B/engine/v1/job/1"
get engine_ask_402                  "$B/engine/v1/ask"
get engine_validator_wasm_5         "$B/engine/validator/v1/wasm/5"
get engine_validator_wasm_80        "$B/engine/validator/v1/wasm/80"
get engine_validator_address_0xffe8_wasm "$B/engine/validator/v1/addresses/0xffe89e1f0a77c600ad938b57180e5be3e3119f40/wasm"

# Scoring and leaderboard (devnode root)
get leaderboard_miners              "$B/leaderboard/miners"
get leaderboard_miners_epoch_390    "$B/leaderboard/miners/epoch/390"
get scores_CRYPTO_PRICE             "$B/scores?intent=CRYPTO_PRICE&limit=50"
get scores_latest                   "$B/scores?limit=500"

# Daemon (devnode /daemon)
get daemon_health                   "$B/daemon/health"
get daemon_categories               "$B/daemon/api/categories"
get daemon_questions                "$B/daemon/api/questions?limit=100"
get daemon_questions_top            "$B/daemon/api/questions/top?limit=10"
get engine_signal_example           "$B/engine/v1/signal/0xefdda8888518e555af5522f31c0c70545faa0edd7c0a1cb847f10390b8154d4f"

# Node / chain bridge (devnode root)
get node_root_events                "$B/"
get node_status                     "$B/status"
get node_network                    "$B/network"
get node_signer                     "$B/signer"
get node_fees                       "$B/fees"
get node_validators                 "$B/api/validators"
get node_total_validators           "$B/api/totalValidators"
get node_network_stats              "$B/api/network/stats"
get node_network_stats_lifetime     "$B/api/network/stats/lifetime"
get node_transactions_recent        "$B/api/transactions/recent"
get node_tx_count_history           "$B/api/transactions/countHistory"
get node_api_miner_84               "$B/api/miners/84"

# Miner dispatcher (devnode /miner-dispatcher)
get dispatcher_healthz              "$B/miner-dispatcher/healthz"

# Explorer proxy (explorer.telegraphprotocol.com/api/*). Only place the full
# WASM registry with champions comes back in one call.
get explorer_wasm_all               "$E/api/wasm?limit=5000"
get explorer_epoch                  "$E/api/epoch"
get explorer_epochs                 "$E/api/epochs?limit=1000"
get explorer_wasm_active            "$E/api/wasm?status=active&limit=5000"
get explorer_canonical_intents      "$E/api/canonical-intents"
get explorer_total_validators       "$E/api/total-validators"

# Integrate site proxy
get integrate_leaderboard_miners_5  "$I/api/leaderboard/miners?limit=5"

# Large ones, gzipped: full miner catalogue with endpoints (2.8 MB) and the
# dispatcher OpenAPI (12 MB). Uncomment to refresh.
# curl -s -A "$UA" "$B/api/miners" | gzip > "api_miners_$D.json.gz"
# curl -s -A "$UA" "$B/miner-dispatcher/openapi.json" | gzip > "dispatcher_openapi_$D.json.gz"

# Registration ids: /engine/validator/v1/wasm/{id} for id 1..4 returned 404,
# 5..3209 exist (cross-checked against explorer_wasm_all count). To walk them:
# for i in $(seq 5 3209); do curl -s -A "$UA" "$B/engine/validator/v1/wasm/$i"; echo; sleep 0.2; done > wasm_by_id_$D.jsonl

# wasm_registrations_<date>.tsv is derived from explorer_wasm_all_<date>.json:
# one row per registration with the eval fields flattened, the full rejection
# text, and a short reason code we assigned by matching that text.
