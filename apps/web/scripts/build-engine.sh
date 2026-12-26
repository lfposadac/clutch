#!/bin/sh
# Compila el motor de brackets a WebAssembly para la demo (src/demo/wasm).
# Requiere el target wasm32-unknown-unknown y wasm-bindgen-cli 0.2.130, la misma
# versión que services/engine/crates/bracket-wasm.
set -eu
cd "$(dirname "$0")/../../../services/engine"
cargo build -p bracket-wasm --target wasm32-unknown-unknown --release --locked
wasm-bindgen target/wasm32-unknown-unknown/release/bracket_wasm.wasm --target web --out-dir ../../apps/web/src/demo/wasm
