# Changelog of this fork

## v0.11.1-mail.2

- Changed: the emails are in English.
- Fixed: the install script restarts Traefik after all changes, and checks that
  the new settings are really loaded. It can also update an installed version.

## v0.11.1-mail.1

- New: an HTML ban email with the websites, endpoints and status codes that led
  to the ban, from a template file that you can edit.

Based on v0.11.1 of tomMoulard/fail2ban.
