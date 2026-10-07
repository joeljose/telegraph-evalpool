# Toolchain

Nothing gets installed on the host. Every build and test runs in one Docker image.

## What is in the image

| Tool | Why |
|---|---|
| Rust + `wasm32-unknown-unknown` | builds scoring modules |
| Go 1.26 + wazero | runs the official tester, which uses the same WASM runtime as the network |
| `wasm-tools` | confirms a module has zero imports (the network rejects any OS import) |
| `xxd`, `python3` | hashing and small scripts |

Caches (cargo registry, Go modules, build output) live in the Docker volume `telegraph-cache`, so rebuilds are fast and the repo stays clean. Build output lands in `/cache/target` inside the container, not in the repo.

## Use

```bash
toolchain/run <command>          # builds the image on first use
toolchain/run bash               # a shell inside it
```

`toolchain/run` mounts the repo at `/repo` and keeps your current directory, so you can call it from any subfolder.

The first time only, make the cache volume writable for your user:

```bash
docker run --rm -v telegraph-cache:/cache telegraph-toolchain chmod 777 /cache
```

## Build and test the reference module

```bash
cd scoring/_reference/rust-module
../../../toolchain/run cargo build --release --target wasm32-unknown-unknown
../../../toolchain/run bash -c '
  w=/cache/target/wasm32-unknown-unknown/release/scoring_module.wasm
  wasm-tools print $w | grep -c "(import"      # must print 0
  cd ../go-tester && go run . $w "What is the capital of France?" \
    "Paris is the capital of France." "The capital of France is Paris."'
```

Measured on 2026-10-07: the module is 2,594 bytes, has 0 imports, and scores that correct paraphrase 0.6667. The docs say a perfect answer must score at least 0.75 on every benchmark question, so the official example would not pass stage 2 as it stands.

## Contract calls

For `cast` (hashing with keccak256, registering a module) use the official Foundry image instead of adding it here:

```bash
docker run --rm -v "$PWD:/w" -w /w ghcr.io/foundry-rs/foundry:latest "cast keccak 0x$(xxd -p -c 0 module.wasm)"
```

Registration spends testnet gas and is outward facing. Do it on purpose, never from a script by accident.
