#!/usr/bin/env bash
# Restores the setup from before an installation: docker-compose.yml,
# fail2ban.yml, the email templates and the plugin. jail.csv stays in place.
#
#   bash restore.sh            uses the newest backup
#   bash restore.sh <folder>   uses this backup
#
# The oldest backup has the original plugin.
set -euo pipefail

TRAEFIK="${TRAEFIK_DIR:-$HOME/utils/docker/traefik}"
YML="dynamic/00_services/fail2ban.yml"
MODULE="github.com/tomMoulard/fail2ban"

cd "$TRAEFIK"
BACKUP="${1:-$(ls -d backup-fail2ban/*/ 2>/dev/null | sort | tail -1)}"
if [ -z "$BACKUP" ] || [ ! -f "$BACKUP/docker-compose.yml" ] || [ ! -f "$BACKUP/fail2ban.yml" ]; then
  echo "STOPPED: no complete backup found" >&2
  exit 1
fi

if [ -d "$BACKUP/plugin/fail2ban" ]; then
  if [ -e "plugins-local/src/$MODULE" ]; then
    sudo mv "plugins-local/src/$MODULE" "$BACKUP/replaced-$(date +%Y%m%d-%H%M%S)"
  fi
  sudo cp -r "$BACKUP/plugin/fail2ban" "plugins-local/src/$MODULE"
fi
if [ -d "$BACKUP/templates" ]; then
  sudo cp "$BACKUP"/templates/*.html data/fail2ban/templates/
fi
sudo tee "$YML" < "$BACKUP/fail2ban.yml" >/dev/null
sudo tee docker-compose.yml < "$BACKUP/docker-compose.yml" >/dev/null
sudo docker compose up -d --force-recreate traefik
echo "Restored from $BACKUP"
