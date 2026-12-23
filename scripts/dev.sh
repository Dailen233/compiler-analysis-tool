#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ADDR="${COMPILER_ADDR:-127.0.0.1:8081}"

echo "==> Starting Go backend on http://${ADDR}"
(
  cd "${ROOT_DIR}/backend"
  COMPILER_ADDR="${ADDR}" exec go run ./cmd/server
) &
BACKEND_PID=$!

cleanup() {
  echo ""
  echo "==> Stopping dev services..."
  kill -TERM "${BACKEND_PID}" 2>/dev/null || true
  wait "${BACKEND_PID}" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

echo "==> Starting Vite frontend on http://127.0.0.1:5173 (proxying /api -> http://${ADDR})"
cd "${ROOT_DIR}/frontend"
VITE_API_TARGET="http://${ADDR}" npm run dev -- --host 127.0.0.1 --port 5173
