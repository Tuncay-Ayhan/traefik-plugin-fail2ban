# To do for the next version (v0.11.1-mail.2)

Do not build this before a release is requested.

- [ ] Increasing ban time. Bans of the same IP are counted over 7 days:
      1st 1 hour, 2nd 6 hours, 3rd 24 hours, 4th and later 7 days.
      Steps and times are configurable in fail2ban.yml. Earlier bans are
      counted from jail.csv, so that it still works after a restart. The
      allowlist and the rule of 5 attempts in 10 minutes do not change. The
      email shows which ban in the series it is.
- [ ] install.sh: restart Traefik after the change of fail2ban.yml, and check
      that the new settings are really loaded.
- [ ] Ban and unban emails in English: both templates, and the texts that the
      code fills in (durations such as "1 uur" become "1 hour").
