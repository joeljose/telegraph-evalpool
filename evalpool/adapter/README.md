# CRYPTO_TRANSFER_VERIFY adapter

Built 2026-11-01 with `evalpool/adapter/build.sh`. Not hosted, not registered.

| | |
|---|---|
| Family prefix | `CRYPTO_TRANSFER_VERIFY` (judgment) |
| Trained on | all 577 of our pool pairs, 8 intents; 491 train, 86 validation (the kit's 15% split) |
| Setting | 6 epochs, lr 2e-4, grad accum 8, LoRA rank 16, alpha 32; chosen from `evalpool/improve` before this run |
| Validation | 79.1% pairwise (length baseline 54.7%), kit evaluation gate PASS |
| Package | `/cache/runs/crypto-final/CRYPTO_TRANSFER_VERIFY.safetensors` in the `telegraph-cache` volume, 13,535,612 bytes |
| sha256 | `b59ea2406fe5f4c8c61418867249c952e148b4f12a2ccfd222373029b5f6a161` |
| keccak256 (the hash to register) | `0x00dd130fa2286b6ad3f5cba79322fb8c9ccca97056f4c2a5443cbdf48fb87b4e` |
| Node Stage 1 check | passed `adapterbuild lora`, loaded on the released Foundation Model and scored twice with identical bits (`0x3f9066d5`) |
| Foundation | `modernbert-base-lora16-v1` release of `telegraphprotocol/telegraph-foundation`, `SHA256SUMS` verified |

Held-out estimate for crypto from cross-validation: 80% to 83% (`evalpool/improve/RESULTS.md`). Validation above mixes all 8 intents.

## Snags in the kit (as of commit `1ed063e`)

1. `train_adapter` crashes after training with `NameError: name 'pkg' is not defined` while printing its next-step hint. The adapter and `result.json` are already written; `build.sh` judges the run by `result.json`.
2. `train_adapter` saves `tokenizer.json` with a truncation setting, so its sha256 is not the pinned one (the vocabulary is identical), and `result.json` records that hash. `export_adapter` refuses either. `build.sh` exports from a copy holding the released `tokenizer.json`, without `--run`.
3. `adapterbuild`'s compiled-in intent catalog does not list `CRYPTO_TRANSFER_VERIFY`, so it refuses to pick a class ("not a judgment or hybrid intent in the compiled-in catalog"). The node classes it judgment (`GET /api/wasm?resolve=`, `research/adapter-registration.md`). The check above ran on a scratch copy of `tools/adapterkit/go` with that one catalog line added; the vendored copy is unchanged.
4. `export_adapter` logs a sha256 (`a5196265...`) that differs from the file it writes (`b59ea240...`, unchanged since). Use the hash of the file on disk.

## Before registering

See `research/adapter-registration.md`. The family pool needs 5 contributors before a round can run (2 on 2026-11-01). Tokens: `evalpool/adapter/tokens`.
