# Changelog

What each release changed for you, newest first. Each line is a commit's summary, linked to its full description and diff.

## 1.0.13 - 2027-01-02

### Fixes

- Check the visitor at more spellings of a path out of `/assets`, such as `/assets/img..%E9/admin` and `/assets/img..%00x` ([`ab54880`](https://github.com/internetdata/traefik-plugin/commit/ab548801530acd8b892e6c4c62957c7f229cef3e))
- Check the visitor at `/assets.../admin` when `/assets.` is allowed ([`ab54880`](https://github.com/internetdata/traefik-plugin/commit/ab548801530acd8b892e6c4c62957c7f229cef3e))

## 1.0.12 - 2027-01-02

### Fixes

- Check the visitor at a path such as `/assets../admin` when `/assets` is allowed. A server that puts a folder in the prefix's place could open a folder beside it with no check ([`3d211fb`](https://github.com/internetdata/traefik-plugin/commit/3d211fb678aa512a296cfd04e64562e393071230))

## 1.0.11 - 2026-12-31

### Fixes

- Check visitors when the server can strip an allowed prefix using `X-Script-Name` ([`3c7b175`](https://github.com/internetdata/traefik-plugin/commit/3c7b17537146eec47c8a5c154c699d829eb22b18))

## 1.0.10 - 2026-12-31

### Fixes

- Check the visitor when a header can send a request for an allowed path to a different page. An address you allowed still gets through ([`939a252`](https://github.com/internetdata/traefik-plugin/commit/939a252d3ead3a456213e213871868f43e9d6d93))
- Check more paths that can leave an allowed directory and leave file names with a dot beside an emoji alone ([`939a252`](https://github.com/internetdata/traefik-plugin/commit/939a252d3ead3a456213e213871868f43e9d6d93))

## 1.0.9 - 2026-12-31

### Fixes

- Look up more paths that can step out of `allowPaths`, such as `/health/.%C2.%E9admin` and `/health/%c0%ae%c0%ae%c0%c0admin` ([`2f40d25`](https://github.com/internetdata/traefik-plugin/commit/2f40d2518f8efa63140c93ee3d16ce4bf965f93d), [`4b8de55`](https://github.com/internetdata/traefik-plugin/commit/4b8de5550dd29dae3d63b8f59dfb9ec97b4baf08))
- Leave names such as `%8A.%8A.%8Akoda.pdf` alone under `allowPaths`, where every initial is an accent in an old encoding ([`2f40d25`](https://github.com/internetdata/traefik-plugin/commit/2f40d2518f8efa63140c93ee3d16ce4bf965f93d))

## 1.0.8 - 2026-12-30

### Fixes

- Look up more paths that can step out of `allowPaths`, such as `/health/%u00c0%ud841%u00ae%u00c0%ud841%u00ae/admin` ([`6e6b7a6`](https://github.com/internetdata/traefik-plugin/commit/6e6b7a6ff33ddc0fb3666d7d474967cf379497b1), [`6812b1c`](https://github.com/internetdata/traefik-plugin/commit/6812b1c90ded03117251459dc5d6b2cb938ceab7))
- Leave names such as `%C9.%C9.%C9tude.pdf` alone under `allowPaths`, where every initial is an accent in an old encoding ([`6e6b7a6`](https://github.com/internetdata/traefik-plugin/commit/6e6b7a6ff33ddc0fb3666d7d474967cf379497b1))

## 1.0.7 - 2026-12-29

### Fixes

- Leave long ordinary paths alone under `allowPaths`. One past 1024 characters was looked up, such as a signed token, and so were names such as `l%25u2019%25E9t%25E9.pdf`, so their visitors could be refused ([`a66e255`](https://github.com/internetdata/traefik-plugin/commit/a66e25560930b93879c59bac75453faca354cb4e), [`c5808ec`](https://github.com/internetdata/traefik-plugin/commit/c5808ecd4fdaf7f497251e853f9b6253aff62638))
- Look up more paths that can step out of `allowPaths`, such as `/health/%c0%c0%ae%c0%c0%ae/admin` ([`a66e255`](https://github.com/internetdata/traefik-plugin/commit/a66e25560930b93879c59bac75453faca354cb4e), [`c5808ec`](https://github.com/internetdata/traefik-plugin/commit/c5808ecd4fdaf7f497251e853f9b6253aff62638))

## 1.0.6 - 2026-12-29

### Fixes

- Leave ordinary file names alone under `allowPaths`. One with a full-width sign, a percent sign or an accent in an old encoding, such as `50％.pdf`, was looked up, and its visitor could be refused ([`e7bf097`](https://github.com/internetdata/traefik-plugin/commit/e7bf09788d4ddafbca2500b801e466cc392726a6), [`6ba5c00`](https://github.com/internetdata/traefik-plugin/commit/6ba5c007304402c2ec3645b287a304446ba043d5), [`bc99e1d`](https://github.com/internetdata/traefik-plugin/commit/bc99e1da49853d0c59d117b0c50a09f48821c02e))
- Look up more paths that can step out of `allowPaths`, such as `/webhooks/%ef%b8%b0/admin`, and any that is too long or too tangled to read through ([`e7bf097`](https://github.com/internetdata/traefik-plugin/commit/e7bf09788d4ddafbca2500b801e466cc392726a6), [`6ba5c00`](https://github.com/internetdata/traefik-plugin/commit/6ba5c007304402c2ec3645b287a304446ba043d5), [`bc99e1d`](https://github.com/internetdata/traefik-plugin/commit/bc99e1da49853d0c59d117b0c50a09f48821c02e))

## 1.0.5 - 2026-12-28

### Fixes

- Look up more paths that can step out of `allowPaths`: ones with a dot or slash encoded twice in part (`/webhooks/.%e0%2580%25ae/admin`), in broken UTF-8, or written as a look-alike such as the full-width dot. A visitor you refuse could get in with one on a server that still takes it for one ([`e55f9a8`](https://github.com/internetdata/traefik-plugin/commit/e55f9a849fc7fdcbac063016ebb06907a69ff7fd), [`0c3cb8b`](https://github.com/internetdata/traefik-plugin/commit/0c3cb8b915eee37ba487bef45b1c83aadd4b343d))
- Say once an hour that a trusted proxy names no visitor, whichever address the request comes from. On a private network, each pod and probe added a line to the log and an entry to the plugin's memory ([`e55f9a8`](https://github.com/internetdata/traefik-plugin/commit/e55f9a849fc7fdcbac063016ebb06907a69ff7fd))

## 1.0.4 - 2026-12-28

### Fixes

- Look up whoever calls through a Cloudflare Worker by the Worker's address, even with Cloudflare's ranges in `trustedProxies`. Anybody with a Worker could name any visitor in `X-Forwarded-For` and get in as them ([`2885189`](https://github.com/internetdata/traefik-plugin/commit/28851892291313269441326fb21a5d8482e8afa4))
- Look up every path that can step out of `allowPaths`, whatever is written between or in place of its dots, such as `/webhooks/..%20x` or `/webhooks/%c0%ae%c0%ae/admin` ([`2885189`](https://github.com/internetdata/traefik-plugin/commit/28851892291313269441326fb21a5d8482e8afa4), [`5839ff2`](https://github.com/internetdata/traefik-plugin/commit/5839ff2b5e0a0aebc4f837e114315df96dcf3fea))
- Say in the log when a trusted proxy on a private address names no visitor, which leaves everybody unchecked where the entry point's `forwardedHeaders.trustedIPs` lacks it ([`f99d381`](https://github.com/internetdata/traefik-plugin/commit/f99d3815a2d00ebf5b0cb49a900c0b13591c6ae4))
- Go on answering with a `database` error when a lost database has only a sample of its fuller one in the folder ([`2885189`](https://github.com/internetdata/traefik-plugin/commit/28851892291313269441326fb21a5d8482e8afa4))

## 1.0.3 - 2026-12-28

### Fixes

- With databases, refuse nobody for `hosting` or a proxy while the Relay IP or Bot IP file is gone. People on an iPhone and Googlebot were refused then ([`0c2ecda`](https://github.com/internetdata/traefik-plugin/commit/0c2ecdaf141ede4977a67eb57c8f46772e4ca0f5))
- Let everybody in with `action: log`, with `failClosed` on too ([`0c2ecda`](https://github.com/internetdata/traefik-plugin/commit/0c2ecdaf141ede4977a67eb57c8f46772e4ca0f5))
- Leave a trusted proxy's own requests alone, such as a CDN's health checks. They were judged by the proxy's address ([`0c2ecda`](https://github.com/internetdata/traefik-plugin/commit/0c2ecdaf141ede4977a67eb57c8f46772e4ca0f5)), ([`6adaa6d`](https://github.com/internetdata/traefik-plugin/commit/6adaa6d4d43acff2146262b5fb49c37325d5f4b0))
- Ask somebody nobody could look up to try again in a minute, where `failClosed` showed them your `blockMessage` ([`0c2ecda`](https://github.com/internetdata/traefik-plugin/commit/0c2ecdaf141ede4977a67eb57c8f46772e4ca0f5))
- Look up a path that steps out of `allowPaths` in front of a `%00` or behind a second encoding, such as `/webhooks/%252e%252e/admin` ([`0c2ecda`](https://github.com/internetdata/traefik-plugin/commit/0c2ecdaf141ede4977a67eb57c8f46772e4ca0f5))
- Take IP Country away once IP Geolocation is in the folder, or VPN IP once VPN IP Extended is, without a `database` error until Traefik restarts ([`6adaa6d`](https://github.com/internetdata/traefik-plugin/commit/6adaa6d4d43acff2146262b5fb49c37325d5f4b0))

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
