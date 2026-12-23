#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ADDR="${COMPILER_ADDR:-127.0.0.1:8081}"

for cmd in go node npm; do
  if ! command -v "${cmd}" >/dev/null 2>&1; then
    echo "错误：未找到 '${cmd}' 命令。开发模式需要 Go 1.22+、Node.js 22+ 与 npm 10+。" >&2
    exit 1
  fi
done

if [ ! -d "${ROOT_DIR}/frontend/node_modules" ]; then
  echo "==> 检测到全新环境（缺少 frontend/node_modules），正在执行 npm ci 安装前端依赖..."
  (cd "${ROOT_DIR}/frontend" && npm ci)
fi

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
