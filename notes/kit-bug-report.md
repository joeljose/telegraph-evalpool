Posted 2026-11-01 as https://github.com/telegraphprotocol/telegraph-wasm-baseline/issues/8 (joeljose).

Title: Following the README end to end: export_adapter refuses train_adapter's output, plus three smaller bugs

---

I trained and packaged a judgment adapter for `CRYPTO_TRANSFER_VERIFY` with the kit at `1ed063e`, following the README steps in order. It works in the end, but four things broke on the way. Environment: Linux, Python 3.11, torch 2.7.1+cu126, transformers 4.57.1, tokenizers 0.22.2, safetensors 0.8.0, peft 0.21.2; Foundation release `modernbert-base-lora16-v1` with `SHA256SUMS` verified.

**1. `export_adapter` refuses every run that `train_adapter` produces (tokenizer hash)**

`export_adapter` fails with:

```
ERROR: the run's tokenizer 9fd55248d51d33976b324fc11592e28071da7d41e0e9401dfb7082e30574b7b1 is not the node's 67bc76f8b9386efba1a761c1c8e5ad439fd0eaf1c2826e9dd1a205c7af4dc456
```

There are two separate causes:

- `result.json`'s `tokenizer_sha256` is the hash of `tokenizer.json` as downloaded from `answerdotai/ModernBERT-base` (snapshot `8949b909`). That file is not byte-identical to the pinned one. It stores `merges` as `"Ġ Ġ"` strings rather than `["Ġ", "Ġ"]` pairs, and it carries `truncation` (1536) and `padding` blocks. The vocabulary and merges are the same, and both files give identical token ids on a test string.
- The adapter's own `tokenizer.json`, written by `tok.save_pretrained(adapter_dir)` in `train()`, has sha256 `3703d011...`. It differs from the pinned file only in `truncation.max_length: 512`.

So `export_adapter --run <dir>` fails on the `result.json` check, and `--adapter <dir>/adapter` fails on the adapter's `tokenizer.json` check. Workaround: copy the release's `tokenizer.json` over the adapter's, then export with `--adapter` and `--out` and no `--run`. A fix could compare a canonical form (vocab, merges as pairs, added tokens) instead of raw bytes, or have `train_adapter` write the pinned file.

**2. `train_adapter` exits 1 after a passing run**

`train_adapter.py` line 838 prints `--package {pkg}`, but the variable defined just above is `deltapkg`:

```
NameError: name 'pkg' is not defined
```

This happens after `result.json` and the adapter are written, so nothing is lost. But the run exits non-zero, which breaks scripts that chain training and export.

**3. `export_adapter` logs a sha256 that is not the file's**

`write_package()` in `lora_format.py` serialises twice: `save()` for the returned bytes and `save_file()` for the file. The two outputs are the same size but not byte-identical. The logged hash (`a5196265...`) is of the in-memory bytes; the file on disk hashes to `b59ea240...`. The keccak to register is computed from the file, so a user who copies the logged hash gets the wrong one. Writing `data` to `path` (`Path(path).write_bytes(data)`) would make them the same.

**4. `adapterbuild lora` refuses `CRYPTO_TRANSFER_VERIFY`**

```
adapterbuild lora: FAILED: adapterbuild: CRYPTO_TRANSFER_VERIFY is not a judgment or hybrid intent in the compiled-in catalog — refusing to guess a class
```

`/api/wasm?resolve=CRYPTO_TRANSFER_VERIFY` reports `judgment`, but `pkg/scoring/catalog/catalog.go` does not list it, and `--class judgment` cannot override a missing entry. PR #5 already reports the same thing for `WEATHER_FORECAST_VERIFY` and proposes a fix in `class.go`. With the one catalog line added locally, the package passes Stage 1 and scores twice with identical bits (`0x3f9066d5`).

I can open a PR for 2 and 3 if that helps.
