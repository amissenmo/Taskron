#!/bin/bash
set -u

DATA_ROOT="${DATA_DIR:-/data}"
DATADIR="/var/lib/mysql"

mkdir -p /var/run/mysqld /tmp 2>/dev/null || true
if mkdir -p "$DATA_ROOT/mysql" 2>/dev/null && touch "$DATA_ROOT/mysql/.write_test" 2>/dev/null; then
  rm -f "$DATA_ROOT/mysql/.write_test"
  DATADIR="$DATA_ROOT/mysql"
fi

chown -R mysql:mysql "$DATADIR" /var/run/mysqld 2>/dev/null || true

/usr/local/bin/docker-entrypoint.sh mysqld --datadir="$DATADIR" --bind-address=127.0.0.1 --port=3306 --default-time-zone=+03:30 &
MYSQL_PID=$!
trap 'kill "$MYSQL_PID" 2>/dev/null; exit 0' TERM INT

READY=0
for i in $(seq 1 100); do
  if mysqladmin ping -h 127.0.0.1 -P 3306 -u root -p"${MYSQL_ROOT_PASSWORD}" --silent >/dev/null 2>&1; then
    READY=1
    break
  fi
  sleep 2
done

if [ "$READY" != "1" ]; then
  echo "[crm] MySQL did not become ready in time" >&2
  exit 1
fi

export DB_HOST=127.0.0.1
export DB_PORT=3306
export DB_NAME=crm
export DB_USER=admin
export DB_PASSWORD="${MYSQL_PASSWORD}"
if [ -z "${JWT_SECRET:-}" ]; then
  if command -v openssl >/dev/null 2>&1; then
    JWT_SECRET="$(openssl rand -hex 32)"
  else
    JWT_SECRET="$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')"
  fi
  echo "[crm] WARNING: JWT_SECRET not set; generated random runtime secret (set JWT_SECRET env var in PaaS panel for persistent sessions)" >&2
fi
export JWT_SECRET
export ADDR=:8080
export WEB_DIR=/app/web
export DATA_DIR="${DATA_ROOT}"

/app/crm-server -env /app/crm.env -create-admin >/dev/null 2>&1 || true
exec /app/crm-server -env /app/crm.env
