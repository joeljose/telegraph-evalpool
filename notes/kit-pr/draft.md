Draft, not posted. For telegraphprotocol/telegraph-wasm-baseline, branch fix/train-exit-and-package-hash from joeljose's fork, base main (1ed063e).

Title: Fix train_adapter exiting 1 after a passing run, and make the package file match the logged hash

---

Fixes bugs 2 and 3 from #8. Two files, five lines.

**train_adapter exits 1 after a passing run.** The "Next" hint at the end of `main()` uses `{pkg}`, but the variable is `deltapkg`. A passing run writes `result.json` and the adapter, then raises `NameError` and exits 1. Scripts that chain training and export stop there. The fix renames the variable in the f-string.

**The sha256 that export_adapter logs is not always the file's.** `write_package()` serialises twice: `save()` for the returned bytes and `save_file()` for the file. Both are valid safetensors with the same tensors and metadata, but the bytes can differ. The logged hash comes from the returned bytes, while the keccak to register comes from the file, so copying the logged hash can give the wrong one. The fix writes the returned bytes to the file and drops the second serialisation.

Tested in the kit's Python environment (Python 3.11, safetensors 0.8.0, numpy 2.2.6):

- Over 20 random packages, the file now matches the returned bytes 20 of 20 times. With the old `save_file()` call, the file matched only 4 of 20.
- `read_package()` reads every tensor and the metadata back unchanged.
- `main()` no longer refers to an undefined name. Checked with `ast`, since a full training run needs the Foundation release.

Bugs 1 (tokenizer hash) and 4 (catalog entry) are left alone. Bug 4 overlaps with #5, and bug 1 is a design choice for you.
