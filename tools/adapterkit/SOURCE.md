# Adapter kit (vendored)

The Python part of Telegraph's official Evaluator adapter kit, unmodified.

- Source: https://github.com/telegraphprotocol/telegraph-wasm-baseline, commit `1ed063e` (2026-11-01), folder `float_runtime/`.
- Licence: MIT, see `LICENSE`.
- Copied: `__init__.py`, `train_adapter.py`, `export_adapter.py`, `lora_format.py`, and the Go module (`go.mod`, `go.sum`, `cmd/`, `pkg/`) under `go/` for `adapterbuild` and `adapterexec`. Left out: the engine build and test data.

We use `train_adapter.py` for its dataset gate and its training and evaluation code, so our numbers come from the same code the docs tell adapter authors to use. Run it in the GPU image: `toolchain/mlrun python -m float_runtime.train_adapter ...` from this folder.
