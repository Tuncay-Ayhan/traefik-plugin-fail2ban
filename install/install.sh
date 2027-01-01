#!/usr/bin/env bash
# Installs the custom Fail2Ban plugin in Traefik, or updates it.
#
#   bash install.sh check   tests everything, changes nothing in the running Traefik
#   bash install.sh         runs the same test and then installs
set -euo pipefail

SOURCE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TRAEFIK="${TRAEFIK_DIR:-$HOME/utils/docker/traefik}"
API="${TRAEFIK_API:-http://127.0.0.1:8088}"
YML="dynamic/00_services/fail2ban.yml"
MODULE="github.com/tomMoulard/fail2ban"
TEST_NAME="traefik-fail2ban-test"
MODE="${1:-install}"

stop() { echo "STOPPED: $*" >&2; exit 1; }
router_errors() {
  curl -fsS --max-time 5 "$API/api/overview" \
    | python3 -c 'import json,sys; r=json.load(sys.stdin)["http"]["routers"]; print(r["errors"], r["total"])'
}

[ "$MODE" = check ] || [ "$MODE" = install ] || stop "usage: bash install.sh [check]"
for program in docker curl python3 sudo; do
  command -v "$program" >/dev/null || stop "$program is missing on this server"
done
cd "$TRAEFIK" || stop "folder $TRAEFIK does not exist"
[ -f docker-compose.yml ] || stop "docker-compose.yml not found in $TRAEFIK"
sudo test -f "$YML" || stop "$YML not found"

TMP="$(mktemp -d)"
cleanup() {
  sudo docker rm -f "$TEST_NAME" >/dev/null 2>&1 || true
  rm -rf "$TMP"
  rm -f "$TRAEFIK/.compose-fail2ban-test.yml"
}
trap cleanup EXIT

echo "1/5 Preparing the new configuration in a temporary folder"
sudo cat "$YML" > "$TMP/fail2ban.old.yml"
python3 - docker-compose.yml "$TMP/compose.new.yml" "$TMP/fail2ban.old.yml" "$TMP/fail2ban.new.yml" <<'PY'
import re
import sys

compose_in, compose_out, yml_in, yml_out = sys.argv[1:]


def stop(text):
    sys.exit("STOPPED: " + text)


lines = open(compose_in, encoding="utf-8").read().splitlines(keepends=True)
installed = any(
    "--experimental.localplugins.fail2ban.modulename=" in r.lower() and not r.strip().startswith("#")
    for r in lines
)

out, module, version, volume = [], 0, 0, 0
for r in lines:
    bare = r.strip().lower()
    if bare.startswith("#"):
        out.append(r)
    elif "--experimental.plugins.fail2ban.modulename=" in bare:
        module += 1
        out.append(re.sub(r"(?i)experimental\.plugins\.", "experimental.localplugins.", r))
    elif "--experimental.plugins.fail2ban.version=" in bare:
        version += 1
    else:
        out.append(r)
        if re.match(r"""^\s*-\s*["']?\./data:/data["']?\s*$""", r):
            volume += 1
            indent = r[: len(r) - len(r.lstrip())]
            out.append(indent + "- ./plugins-local:/plugins-local:ro\n")
if installed:
    if module or version or not any("./plugins-local:/plugins-local" in r for r in lines):
        stop("docker-compose.yml has the local plugin, but is not what was expected")
    out = lines
elif (module, version, volume) != (1, 1, 1):
    stop(f"docker-compose.yml is not what was expected (module {module}, version {version}, volume {volume})")
open(compose_out, "w", encoding="utf-8").write("".join(out))

lines = open(yml_in, encoding="utf-8").read().splitlines(keepends=True)
add_template = not any("templateFiles" in r for r in lines)
out, subjects = [], 0
for r in lines:
    if r.strip() and not r.endswith("\n"):
        r += "\n"
    out.append(r)
    i = r[: len(r) - len(r.lstrip())]
    if re.match(r"^\s*subject:\s*[\"']?Traefik Fail2Ban[\"']?\s*$", r):
        subjects += 1
        if add_template:
            out += [
                f'{i}timezone: "Europe/Amsterdam"\n',
                f"{i}templateFiles:\n",
                f"{i}  ban: /data/fail2ban/templates/ban.html\n",
                f"{i}  unban: /data/fail2ban/templates/unban.html\n",
            ]
if subjects != 2:
    stop(f"fail2ban.yml has the subject Traefik Fail2Ban {subjects}x, expected 2x")
open(yml_out, "w", encoding="utf-8").write("".join(out))
PY
cp "$TMP/compose.new.yml" .compose-fail2ban-test.yml
sudo docker compose -f .compose-fail2ban-test.yml config -q || stop "the new docker-compose.yml is invalid"
rm -f .compose-fail2ban-test.yml

echo "2/5 Testing the plugin in a separate container without a network"
IMAGE="$(sudo docker inspect traefik --format '{{.Image}}')" || stop "the traefik container is not running"
mkdir "$TMP/test"
chmod 755 "$TMP" "$TMP/test"
cat > "$TMP/test/test.yml" <<'TESTCONFIG'
http:
  routers:
    test:
      rule: "PathPrefix(`/`)"
      entryPoints: [test]
      middlewares: [test]
      service: test
  middlewares:
    test:
      plugin:
        fail2ban:
          rules:
            enabled: true
            findtime: "10m"
            bantime: "1h"
            maxretry: 5
            statuscode: "401,403"
          notifications:
            email:
              enabled: true
              server: 127.0.0.1
              port: 587
              timezone: "Europe/Amsterdam"
              templateFiles:
                ban: /data/fail2ban/templates/ban.html
  services:
    test:
      loadBalancer:
        servers:
          - url: "http://127.0.0.1:1"
TESTCONFIG
chmod 644 "$TMP/test/test.yml"
sudo docker rm -f "$TEST_NAME" >/dev/null 2>&1 || true
sudo docker run -d --name "$TEST_NAME" --network none \
  -v "$SOURCE_DIR/plugins-local:/plugins-local:ro" -v "$TMP/test:/test:ro" \
  "$IMAGE" \
  --entrypoints.test.address=:9000 \
  --providers.file.directory=/test \
  --experimental.localplugins.fail2ban.modulename="$MODULE" >/dev/null
RESPONSE=""
for _ in $(seq 30); do
  RESPONSE="$(sudo docker exec "$TEST_NAME" wget -S -O /dev/null http://127.0.0.1:9000/ 2>&1 || true)"
  # 502: the plugin works and passed the request on to an address where nothing runs.
  case "$RESPONSE" in *" 502 "*) break ;; esac
  sleep 1
done
case "$RESPONSE" in
  *" 502 "*) echo "    The plugin loads and works in your Traefik version" ;;
  *) sudo docker logs "$TEST_NAME" 2>&1 | tail -20; stop "the plugin does not work in the test container, nothing was changed" ;;
esac
sudo docker rm -f "$TEST_NAME" >/dev/null

BEFORE="$(router_errors)" || stop "the Traefik API at $API does not respond"
echo "    Routers now (errors, total): $BEFORE"

if [ "$MODE" = check ]; then
  echo
  echo "These lines would change:"
  diff -u docker-compose.yml "$TMP/compose.new.yml" | grep '^[+-] ' || true
  diff -u "$TMP/fail2ban.old.yml" "$TMP/fail2ban.new.yml" | grep '^[+-] ' || true
  echo
  echo "CHECK PASSED. Nothing was changed."
  exit 0
fi

echo "3/5 Creating a backup and placing the files"
BACKUP="backup-fail2ban/$(date +%Y%m%d-%H%M%S)"
mkdir -p "$BACKUP"
chmod 700 backup-fail2ban "$BACKUP"
cp docker-compose.yml "$BACKUP/docker-compose.yml"
cp "$TMP/fail2ban.old.yml" "$BACKUP/fail2ban.yml"
if [ -e "plugins-local/src/$MODULE" ]; then
  mkdir -p "$BACKUP/plugin"
  sudo mv "plugins-local/src/$MODULE" "$BACKUP/plugin/"
fi
sudo mkdir -p "plugins-local/src/$(dirname "$MODULE")" data/fail2ban/templates
sudo cp -r "$SOURCE_DIR/plugins-local/src/$MODULE" "plugins-local/src/$(dirname "$MODULE")/"
# The templates of v0.11.1-mail.1. A file that is still the same is replaced.
OLD_TEMPLATES="a32540df67fbfb1c3a501b728d0853adeea4f3a323e22abca797f9fdd19e1163 b3a0718514fe4966f409f7f4ce4cb046e008784bee8936b4bb55f824dc5a90d4"
for file in ban.html unban.html; do
  if sudo test -e "data/fail2ban/templates/$file"; then
    mkdir -p "$BACKUP/templates"
    sudo cat "data/fail2ban/templates/$file" > "$BACKUP/templates/$file"
    sum="$(sha256sum < "$BACKUP/templates/$file" | cut -d' ' -f1)"
    case " $OLD_TEMPLATES " in
      *" $sum "*)
        echo "    $file is updated"
        sudo cp "$SOURCE_DIR/plugins-local/src/$MODULE/templates/$file" "data/fail2ban/templates/$file"
        ;;
      *)
        echo "    $file has your own changes and stays as it is, the new version is ${file%.html}.new.html"
        sudo cp "$SOURCE_DIR/plugins-local/src/$MODULE/templates/$file" "data/fail2ban/templates/${file%.html}.new.html"
        ;;
    esac
  else
    sudo cp "$SOURCE_DIR/plugins-local/src/$MODULE/templates/$file" "data/fail2ban/templates/$file"
  fi
done
sudo chown -R "$(id -u):$(id -g)" plugins-local data/fail2ban/templates
chmod -R u+rwX,go+rX plugins-local data/fail2ban/templates

rollback() {
  echo "Something went wrong, restoring the previous setup" >&2
  TRAEFIK_DIR="$TRAEFIK" bash "$SOURCE_DIR/restore.sh" "$BACKUP" || true
  stop "the installation was rolled back"
}
healthy() {
  local now i
  for i in $(seq 30); do
    sleep 2
    now="$(router_errors 2>/dev/null || true)"
    # As many routers as before, and no more errors than before.
    if [ -n "$now" ] && [ "${now#* }" = "${BEFORE#* }" ] && [ "${now% *}" -le "${BEFORE% *}" ]; then return 0; fi
  done
  echo "    Routers now: ${now:-no response}, before: $BEFORE" >&2
  return 1
}

# Traefik does not always see a change in a subfolder of its dynamic folder, so
# ask it which settings it really uses.
loaded() {
  local name settings
  for name in fail2ban-direct fail2ban-cloudflare; do
    settings="$(curl -fsS --max-time 5 "$API/api/http/middlewares/$name@file" || true)"
    for setting in '"templateFiles"' '"timezone"'; do
      case "$settings" in
        *"$setting"*) ;;
        *) echo "    $name does not use $setting" >&2; return 1 ;;
      esac
    done
  done
}

echo "4/5 Restarting Traefik with the new plugin (websites are down for a few seconds)"
sudo tee "$YML" < "$TMP/fail2ban.new.yml" >/dev/null
sudo tee docker-compose.yml < "$TMP/compose.new.yml" >/dev/null
sudo docker compose up -d --force-recreate traefik || rollback
healthy || rollback

echo "5/5 Checking that Traefik uses the new settings"
loaded || rollback
echo "    The new settings are loaded"

echo
echo "DONE. Routers (errors, total): $(router_errors)"
echo "Edit the email: $TRAEFIK/data/fail2ban/templates/ban.html"
echo "Back to the previous setup: bash $SOURCE_DIR/restore.sh"
