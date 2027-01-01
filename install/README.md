# Fail2Ban with a detailed ban email

Custom version of the Traefik plugin tomMoulard/fail2ban v0.11.1 (MIT license).

The script is written for one folder layout: `docker-compose.yml` in the Traefik
folder, the middlewares `fail2ban-direct` and `fail2ban-cloudflare` in
`dynamic/00_services/fail2ban.yml`, and the Traefik API on port 8088. It stops
without a change if something is not what it expects.

Replace `/path/to/traefik` with your Traefik folder in all commands.

## Install from GitHub

1. Get the plugin and put the scripts next to it:

   ```sh
   sudo git clone https://github.com/Tuncay-Ayhan/traefik-plugin-fail2ban.git \
     fail2ban-github/plugins-local/src/github.com/tomMoulard/fail2ban
   sudo cp fail2ban-github/plugins-local/src/github.com/tomMoulard/fail2ban/install/*.sh fail2ban-github/
   ```

2. Check. This changes nothing in the running Traefik:

   ```sh
   sudo env TRAEFIK_DIR=/path/to/traefik bash fail2ban-github/install.sh check
   ```

3. Install, if the check ends with `CHECK PASSED`. This makes a backup and
   restarts Traefik:

   ```sh
   sudo env TRAEFIK_DIR=/path/to/traefik bash fail2ban-github/install.sh
   ```

   It must end with `DONE`. An email template that you changed stays as it is,
   and the new one is placed next to it.

## Clean up

After the installation, keep the restore script and remove the download:

```sh
sudo cp fail2ban-github/restore.sh /path/to/traefik/backup-fail2ban/
sudo rm -rf fail2ban-github
```

Keep these folders in the Traefik folder: `plugins-local` (the plugin), `data`
(the email templates and the jail file) and `backup-fail2ban`.

## Update

```sh
sudo git -C /path/to/traefik/plugins-local/src/github.com/tomMoulard/fail2ban pull
sudo docker restart traefik
```

## Restore

This restores the setup from before the last installation, and restarts
Traefik:

```sh
sudo env TRAEFIK_DIR=/path/to/traefik bash /path/to/traefik/backup-fail2ban/restore.sh
```

## Editing the email

Edit `data/fail2ban/templates/ban.html` in the Traefik folder. The top of the
file lists all available fields. The next email uses the new version. If the
file has an error, the plugin uses the built-in version and logs the error.
