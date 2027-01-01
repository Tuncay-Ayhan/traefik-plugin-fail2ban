#!/usr/bin/env bash
# Restores docker-compose.yml and fail2ban.yml from the backup and restarts
# Traefik with the original plugin. jail.csv and your HTML files stay in place.
#
#   bash restore.sh            uses the newest backup
#   bash restore.sh <folder>   uses this backup
set -euo pipefail

TRAEFIK="${TRAEFIK_DIR:-$HOME/utils/docker/traefik}"
YML="dynamic/00_services/fail2ban.yml"

cd "$TRAEFIK"
BACKUP="${1:-$(ls -d backup-fail2ban/*/ 2>/dev/null | sort | tail -1)}"
if [ -z "$BACKUP" ] || [ ! -f "$BACKUP/docker-compose.yml" ] || [ ! -f "$BACKUP/fail2ban.yml" ]; then
  echo "STOPPED: no complete backup found" >&2
  exit 1
fi

sudo tee "$YML" < "$BACKUP/fail2ban.yml" >/dev/null
sudo tee docker-compose.yml < "$BACKUP/docker-compose.yml" >/dev/null
sudo docker compose up -d traefik
echo "Restored from $BACKUP"
