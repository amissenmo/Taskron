# CRM PaaS runtime: MySQL 8.0 + Go API + Angular in one container.
FROM node:22-alpine AS web
WORKDIR /src
COPY frontend/package*.json ./
RUN npm ci --no-audit --no-fund || npm install --no-audit --no-fund
COPY frontend/ .
RUN npx ng build --configuration production

FROM golang:1.26-alpine AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/crm-server ./cmd/server

FROM mysql:8.0
COPY --from=api /out/crm-server /app/crm-server
COPY --from=web /src/dist/frontend/browser /app/web
COPY crm.env /app/crm.env
COPY entrypoint.sh /app/entrypoint.sh
COPY initdb /docker-entrypoint-initdb.d
ENV MYSQL_DATABASE=crm
ENV MYSQL_USER=admin
ENV MYSQL_PASSWORD=Dn2jR2cLc-tBCrUj0XWo
ENV MYSQL_ROOT_PASSWORD=xtsLk64LBSsCTeoM4l_N
ENV TZ=Asia/Tehran
ENV DATA_DIR=/data
RUN chmod +x /app/crm-server /app/entrypoint.sh
WORKDIR /app
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s CMD mysqladmin ping -h 127.0.0.1 -P 3306 -uroot -p"${MYSQL_ROOT_PASSWORD}" --silent && curl -fsS http://127.0.0.1:8080/api/health >/dev/null || exit 1
ENTRYPOINT ["/app/entrypoint.sh"]
