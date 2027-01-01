# Fail2Ban with a detailed ban email

Custom version of the Traefik plugin tomMoulard/fail2ban v0.11.1 (MIT license).

## Package layout

`install.sh` expects the plugin source next to it, in
`plugins-local/src/github.com/tomMoulard/fail2ban`.

## Usage

Check only, changes nothing in the running Traefik:

    bash install.sh check

Install or update, restarts Traefik once:

    bash install.sh

Back to the setup from before the last installation, restarts Traefik once:

    bash restore.sh

Set `TRAEFIK_DIR` if Traefik is not in `~/utils/docker/traefik`.

The script also updates an installed version. It keeps an email template that
you changed, and puts the new one next to it.

## Editing the email

Edit `data/fail2ban/templates/ban.html` in the Traefik folder. The top of the
file lists all available fields. The next email uses the new version. If the
file has an error, the plugin uses the built-in version and logs the error.
