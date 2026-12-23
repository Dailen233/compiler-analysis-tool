# syntax=docker/dockerfile:1

# Stage 1: Build Vue 3 + TypeScript static assets
FROM node:22-alpine AS frontend-builder
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build static Go standalone binary with embedded Web UI
FROM golang:1.22-alpine AS backend-builder
WORKDIR /src/backend
COPY backend/go.mod ./
COPY backend/ ./
COPY --from=frontend-builder /src/frontend/dist ./internal/webui/dist
RUN CGO_ENABLED=0 GOOS=linux go build -tags embed_web -trimpath -ldflags="-s -w" -o /out/compiler-analysis-tool ./cmd/server

# Stage 3: Minimal non-root runtime image
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=backend-builder /out/compiler-analysis-tool /app/compiler-analysis-tool

# 容器内默认监听 0.0.0.0:8081；宿主机映射时推荐仅绑定 127.0.0.1:8081:8081
# 建议资源限制：--memory=256m --cpus=1 --read-only
ENV COMPILER_ADDR=0.0.0.0:8081
EXPOSE 8081
USER nonroot:nonroot
ENTRYPOINT ["/app/compiler-analysis-tool"]
