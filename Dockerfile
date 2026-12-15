# ---- 1) Angular build ----
FROM node:22-alpine AS web
WORKDIR /src
COPY frontend/package*.json ./
RUN npm ci --no-audit --no-fund || npm install --no-audit --no-fund
COPY frontend/ .
RUN npx ng build --configuration production

# ---- 2) Go build (static binary) ----
FROM golang:1.26-alpine AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/crm-server ./cmd/server

# ---- 3) runtime: one small image serving API + Angular ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H crm
ENV TZ=Asia/Tehran ADDR=:8080 WEB_DIR=/app/web
WORKDIR /app
COPY --from=api /out/crm-server /app/crm-server
COPY --from=web /src/dist/frontend/browser /app/web
USER crm
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s CMD wget -qO- http://127.0.0.1:8080/api/health || exit 1
ENTRYPOINT ["/app/crm-server"]
