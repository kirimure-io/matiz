#!/bin/sh
# Executa go vet, go test, build estático e testes E2E em todas as distros via Podman.
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
LOG_DIR="${ROOT_DIR}/logs"
BIN_TMP="$(mktemp -d)"
PKG_DIR=""
trap 'rm -rf "${BIN_TMP}"' EXIT

while [ $# -gt 0 ]; do
  case "$1" in
    --pkg-dir)
      if [ $# -lt 2 ]; then
        echo "ERRO: --pkg-dir requer um diretório." >&2
        exit 1
      fi
      PKG_DIR="$2"
      shift 2
      ;;
    *)
      echo "Uso: $0 [--pkg-dir <diretório-com-.deb/.rpm>]" >&2
      exit 1
      ;;
  esac
done

# Autodetecta ./dist se existir pacote .deb ou .rpm.
if [ -z "${PKG_DIR}" ] && [ -d "${ROOT_DIR}/dist" ]; then
  if ls "${ROOT_DIR}/dist/"*.deb >/dev/null 2>&1 || ls "${ROOT_DIR}/dist/"*.rpm >/dev/null 2>&1; then
    PKG_DIR="${ROOT_DIR}/dist"
  fi
fi

mkdir -p "${LOG_DIR}"

echo "=== [1/2] Builder (go vet + go test + go build) ==="
CGO_ENABLED=0 go -C "${ROOT_DIR}" vet ./...
CGO_ENABLED=0 go -C "${ROOT_DIR}" test -v -count=1 ./... | tee "${LOG_DIR}/matiz-test-builder.log"
CGO_ENABLED=0 go -C "${ROOT_DIR}" build -ldflags "-X main.version=dev-compose" -o "${BIN_TMP}/matiz" ./cmd/matiz

DISTROS="
debian:trixie|docker.io/library/debian:trixie-slim
ubuntu:26.04|docker.io/library/ubuntu:26.04
fedora:45|quay.io/fedora/fedora:45
alpine:3.25|docker.io/library/alpine:3.25
archlinux:latest|docker.io/library/archlinux:latest
"

echo "=== [2/2] Testes multi-distro ==="
if [ -n "${PKG_DIR}" ] && [ -d "${PKG_DIR}" ]; then
  echo "Modo pacote ativo: montando ${PKG_DIR} em /dist (testa .deb/.rpm onde disponível)"
else
  PKG_DIR=""
  echo "Modo binário estático ativo (nenhum pacote .deb/.rpm encontrado)"
fi

FAILED=""
for entry in ${DISTROS}; do
  name="${entry%%|*}"
  image="${entry##*|}"
  echo "--- Rodando ${name} (${image}) ---"
  if [ -n "${PKG_DIR}" ]; then
    if ! podman run --rm \
      -v "${BIN_TMP}/matiz:/out/matiz:ro,z" \
      -v "${PKG_DIR}:/dist:ro,z" \
      -v "${LOG_DIR}:/logs:z" \
      -v "${ROOT_DIR}/test/distros/test_distros.sh:/usr/local/bin/test_distros.sh:ro,z" \
      "${image}" \
      /bin/sh /usr/local/bin/test_distros.sh "${name}"; then
      FAILED="${FAILED} ${name}"
    fi
  else
    if ! podman run --rm \
      -v "${BIN_TMP}/matiz:/out/matiz:ro,z" \
      -v "${LOG_DIR}:/logs:z" \
      -v "${ROOT_DIR}/test/distros/test_distros.sh:/usr/local/bin/test_distros.sh:ro,z" \
      "${image}" \
      /bin/sh /usr/local/bin/test_distros.sh "${name}"; then
      FAILED="${FAILED} ${name}"
    fi
  fi
done

if [ -n "${FAILED}" ]; then
  echo "FALHA nas distros:${FAILED}" >&2
  exit 1
fi

echo "=== Todas as distros passaram! Logs em ${LOG_DIR}/ ==="
