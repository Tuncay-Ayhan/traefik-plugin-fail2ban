# Fail2Ban with a detailed ban email

Custom version of the Traefik plugin tomMoulard/fail2ban v0.11.1 (MIT license).

## Package layout

`install.sh` expects the plugin source next to it, in
`plugins-local/src/github.com/tomMoulard/fail2ban`.

## Usage

Check only, changes nothing in the running Traefik:

    bash install.sh check

Install, restarts Traefik once:

    bash install.sh

Back to the original, restarts Traefik once:

    bash restore.sh

Set `TRAEFIK_DIR` if Traefik is not in `~/utils/docker/traefik`.

Known issue: Traefik can miss the change of fail2ban.yml in the last step.
Run `sudo docker restart traefik` after the installation.

## Editing the email

Edit `data/fail2ban/templates/ban.html` in the Traefik folder. The top of the
file lists all available fields. The next email uses the new version. If the
file has an error, the plugin uses the built-in version and logs the error.
