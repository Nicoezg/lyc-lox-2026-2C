#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"
TIMEFORMAT=%Rs

go build -o golox ..

if [[ ! -x plox/.venv/bin/plox ]]; then
  git clone --depth 1 https://github.com/FdelMazo/plox.git
  uv sync --project plox
fi

if [[ ! -x craftinginterpreters/build/clox ]]; then
  git clone --depth 1 https://github.com/munificent/craftinginterpreters.git
  make -C craftinginterpreters clox
fi

for prog in *.lox; do
  echo "== $prog"
  for interpreter in ./golox "./golox --vm" plox/.venv/bin/plox craftinginterpreters/build/clox; do
    echo -n "$(basename "$interpreter"): "
    time $interpreter "$prog" >/dev/null
  done
done
