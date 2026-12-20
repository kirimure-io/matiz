#!/usr/bin/env bash
set -euo pipefail

# Gera completions estáticos e página de manual comprimida (reprodutível)
# em .pkg-assets/ (fora de dist/) para empacotamento em .deb, .rpm, .tar.gz, .zip e .pkg.
OUT_DIR="${1:-.pkg-assets}"
mkdir -p "${OUT_DIR}/completions" "${OUT_DIR}/man"

go run ./cmd/matiz completion bash > "${OUT_DIR}/completions/matiz.bash"
go run ./cmd/matiz completion zsh  > "${OUT_DIR}/completions/_matiz"
go run ./cmd/matiz completion fish > "${OUT_DIR}/completions/matiz.fish"
go run ./cmd/matiz man | gzip -n -9 > "${OUT_DIR}/man/matiz.1.gz"
