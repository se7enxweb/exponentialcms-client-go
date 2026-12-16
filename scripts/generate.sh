#!/usr/bin/env bash
# Generates models_gen.go and operations_gen.go from schema/exponential-core.openapi.json (scripts/generate.py) and
# formats them with gofmt. Never edit the generated files: change the generator and run this again.
set -euo pipefail
cd "$(dirname "$0")/.."
python3 scripts/generate.py
gofmt -w models_gen.go operations_gen.go
