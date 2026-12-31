#!/bin/sh
# Arma la demo pública en dist-demo/: la consola de organizadores en la raíz y
# la app de jugadores (Flutter web) en app/. Las dos traen su API en el
# navegador, con datos ficticios. Se publica en https://lfposadac.github.io/clutch/.
#
# Requiere Rust con wasm32-unknown-unknown, wasm-bindgen-cli, Node y Flutter.
set -eu
cd "$(dirname "$0")/.."
root=$(pwd)
rm -rf dist-demo

cd "$root/apps/web"
npm ci --silent
sh scripts/build-engine.sh
VITE_DEMO=true BASE_PATH=/clutch/ npm run build
cp -R dist "$root/dist-demo"

cd "$root/apps/mobile"
flutter pub get
flutter build web --release --dart-define=DEMO=true --base-href /clutch/app/ --no-web-resources-cdn
cp -R build/web "$root/dist-demo/app"
# Sin símbolos de depuración ni los renderizadores de la compilación a
# WebAssembly (skwasm, wimp), que este build en JavaScript no carga.
find "$root/dist-demo/app" \( -name '*.symbols' -o -name '*.map' -o -name 'skwasm*' -o -name 'wimp*' \) -delete
echo "Demo lista en dist-demo/ (consola) y dist-demo/app/ (app de jugadores)"
