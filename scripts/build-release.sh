#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="${ROOT_DIR}/dist/release"
EMBED_DIR="${ROOT_DIR}/backend/internal/webui/dist"

cleanup() {
  rm -rf "${EMBED_DIR}"
}
trap cleanup EXIT

echo "==> [1/4] Building Vue 3 production bundle..."
(
  cd "${ROOT_DIR}/frontend"
  npm ci
  npm run type-check
  npm run test
  npm run build
)

echo "==> [2/4] Staging static assets into backend/internal/webui/dist..."
rm -rf "${EMBED_DIR}"
mkdir -p "${EMBED_DIR}"
cp -R "${ROOT_DIR}/frontend/dist/." "${EMBED_DIR}/"

mkdir -p "${OUT_DIR}"

echo "==> [3/4] Building standalone Linux amd64 binary (with embedded Web UI)..."
(
  cd "${ROOT_DIR}/backend"
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -tags embed_web -trimpath -ldflags="-s -w" \
    -o "${OUT_DIR}/compiler-analysis-tool-linux-amd64" ./cmd/server
)

echo "==> [4/4] Cross-compiling standalone Windows amd64 binary..."
(
  cd "${ROOT_DIR}/backend"
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
    go build -tags embed_web -trimpath -ldflags="-s -w" \
    -o "${OUT_DIR}/compiler-analysis-tool-windows-amd64.exe" ./cmd/server
)

(
  cd "${OUT_DIR}"
  sha256sum compiler-analysis-tool-linux-amd64 compiler-analysis-tool-windows-amd64.exe > SHA256SUMS.txt
)

echo ""
echo "Build artifacts ready in ${OUT_DIR}:"
ls -lh "${OUT_DIR}"
cat "${OUT_DIR}/SHA256SUMS.txt"
