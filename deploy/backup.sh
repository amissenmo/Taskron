#!/bin/sh
# Daily backup (cron: 30 2 * * * /opt/crm/deploy/backup.sh). Keeps 14 days.
set -e
DIR=/opt/crm/backups; mkdir -p "$DIR"
docker compose -f /opt/crm/docker-compose.yml exec -T db pg_dump -U "${DB_USER:-crm}" -Fc "${DB_NAME:-crm}" > "$DIR/crm_$(date +%F).dump"
find "$DIR" -name 'crm_*.dump' -mtime +14 -delete
