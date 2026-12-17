#!/usr/bin/env bash
# Generates models_gen.go and operations_gen.go from schema/exponential-$CONTRACT.openapi.json (scripts/generate.py) and
# formats them with gofmt. Never edit the generated files: change the generator and run this again.
set -euo pipefail
cd "$(dirname "$0")/.."
# CONTRACT=core|extended picks the kernel document (scripts/sync-contract.sh); default extended
CONTRACT=${CONTRACT:-extended}
case "$CONTRACT" in core|extended) ;; *) echo "FAIL CONTRACT=$CONTRACT: use core or extended" >&2; exit 1 ;; esac
python3 scripts/generate.py
gofmt -w models_gen.go operations_gen.go
