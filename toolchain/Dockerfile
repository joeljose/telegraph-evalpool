# Everything needed to build and test Telegraph scoring modules, so nothing goes on the host.
#   rust + wasm32-unknown-unknown   build the module
#   go + wazero                     run the official tester (same runtime the network uses)
#   wasm-tools                      check the module has zero imports
# Contract calls (cast) use the official foundry image instead, see toolchain/README.md.
FROM rust:1-slim-bookworm

ARG GO_VERSION=1.26.8
ARG WASM_TOOLS_VERSION=1.261.0

RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates curl git xxd python3 \
 && rm -rf /var/lib/apt/lists/*

RUN rustup target add wasm32-unknown-unknown

RUN curl -fsSL https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz | tar -C /usr/local -xz
ENV PATH=/usr/local/go/bin:$PATH GOPATH=/cache/go GOCACHE=/cache/go-build GOFLAGS=-modcacherw

RUN curl -fsSL https://github.com/bytecodealliance/wasm-tools/releases/download/v${WASM_TOOLS_VERSION}/wasm-tools-${WASM_TOOLS_VERSION}-x86_64-linux.tar.gz \
  | tar -xz -C /tmp \
 && mv /tmp/wasm-tools-*/wasm-tools /usr/local/bin/ \
 && rm -rf /tmp/wasm-tools-*

ENV CARGO_HOME=/cache/cargo CARGO_TARGET_DIR=/cache/target
WORKDIR /repo
