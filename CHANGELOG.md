# Changelog

What each release changed for you, newest first. Each line is a commit's summary, linked to its full description and diff.

## 1.0.2 - 2026-12-26

### Fixes

- Drop a visitor's own copy of our headers when its name holds any mark a web server reads as a dash, such as `~` ([`1c9709b`](https://github.com/internetdata/traefik-plugin/commit/1c9709bba9ac4dd3d760b77a6fe882350a09092e))

## 1.0.1 - 2026-12-23

### Fixes

- Never count a privacy relay, such as iCloud Private Relay, as a proxy ([`53546a2`](https://github.com/internetdata/traefik-plugin/commit/53546a238bbb7e043ec5aa26cbd72c2af04e56e3))
- Say in the log when your databases don't include the one that names relays ([`09400ca`](https://github.com/internetdata/traefik-plugin/commit/09400cae47ff0be01ba577ca1be3b609b788e166))

## 1.0.0 - 2026-12-23

### Features

- Look up every visitor in Traefik, by the API or from MMDB files, and refuse the ones your rules match ([`7af29cb`](https://github.com/internetdata/traefik-plugin/commit/7af29cb4f6b3d8e91d9b67930bf8efdf55ab1c07))
