# [<img src="https://s3.internetdata.io/internetdata-public/brand/mark.svg" alt="InternetData" height="28"/>](https://internetdata.io/?utm_source=readme&utm_medium=referral&utm_campaign=traefik-plugin) InternetData Traefik Plugin

[![release](https://img.shields.io/github/v/release/internetdata/traefik-plugin)](CHANGELOG.md)
[![license](https://img.shields.io/github/license/internetdata/traefik-plugin)](LICENSE)

The official [InternetData](https://internetdata.io/?utm_source=readme&utm_medium=referral&utm_campaign=traefik-plugin) middleware for [Traefik](https://traefik.io/traefik). It looks up every visitor's IP address before their request reaches your service, and hands the service their country, network and company in request headers. It can refuse visitors by any of those, or by whether they come through a VPN, a proxy or Tor.

Lookups go to the InternetData API, or to its MMDB databases on your own disk, where no visitor's address leaves the server.

## Getting Started

1. Create a free API key, with no card, in the [InternetData console](https://app.internetdata.io/?utm_source=readme&utm_medium=referral&utm_campaign=traefik-plugin).
2. Add the plugin to Traefik's static configuration, and restart Traefik:

```yaml
experimental:
  plugins:
    internetdata:
      moduleName: github.com/internetdata/traefik-plugin
      version: v1.0.13
```

3. Define a middleware in the dynamic configuration, and name it on the routers that should have it:

```yaml
http:
  middlewares:
    visitors:
      plugin:
        internetdata:
          apiKey: '{{ env "INTERNETDATA_API_KEY" }}'
          block:
            - tor
          blockCountries:
            - CU
            - IR
            - KP

  routers:
    shop:
      rule: Host(`shop.example.com`)
      service: shop
      middlewares:
        - visitors
```

With no rules, it refuses no one and only tells your service who each visitor is. It runs on Traefik 2.11 and 3.

### Docker labels

A list is one label, separated by commas. A company's name that has a comma in it doesn't fit in one: use its domain, or define the middleware in a file.

```yaml
labels:
  - traefik.http.routers.shop.rule=Host(`shop.example.com`)
  - traefik.http.routers.shop.middlewares=visitors
  - traefik.http.middlewares.visitors.plugin.internetdata.apiKey=${INTERNETDATA_API_KEY}
  - traefik.http.middlewares.visitors.plugin.internetdata.block=tor,vpn
```

### Kubernetes

The key can stay in a Secret:

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: visitors
spec:
  plugin:
    internetdata:
      apiKey: urn:k8s:secret:internetdata:api-key
      block:
        - tor
```

### Behind another proxy

Where a load balancer or a CDN stands in front of Traefik, name its ranges in `trustedProxies`, and in Traefik's own `forwardedHeaders.trustedIPs` for the entry point. The visitor is then the last address in `X-Forwarded-For` that isn't one of those, and a request that names nobody there, such as a CDN's own health check, isn't checked. If there is another proxy between the CDN and Traefik, that health check arrives with the CDN's address in the header and is looked up like a visitor, so put its path in `allowPaths`. A Cloudflare Worker counts as a visitor too, though it calls from one of Cloudflare's ranges. Without `trustedProxies`, the plugin sees the proxy's address: a private one is never looked up, and a public one is looked up in place of your visitor's.

## Read the visitor

Your service gets a header for each thing that is known, and none for what isn't. The plugin removes every copy a visitor sends, so your service can trust them.

| Header | Example | What it holds |
| --- | --- | --- |
| `X-InternetData-Country` | `NL` | Where the address is, as a two-letter code |
| `X-InternetData-City` | `Amsterdam` | The city, in UTF-8 |
| `X-InternetData-ASN` | `39351` | The AS number of the network |
| `X-InternetData-AS-Name` | `31173 Services AB` | Who runs that network |
| `X-InternetData-Network-Type` | `hosting` | `isp`, `hosting`, `business`, `education` or `government` |
| `X-InternetData-Company` | `31173 Services Netherlands` | The company behind the address |
| `X-InternetData-Company-Domain` | `31173.se` | Its domain |
| `X-InternetData-Company-Type` | `business` | What kind of organization it is |
| `X-InternetData-VPN` | `1` | `1` for a VPN server, else `0` |
| `X-InternetData-VPN-Provider` | `mullvad` | Whose VPN it is, where that's known |
| `X-InternetData-Proxy` | `0` | `1` for a public, residential, mobile, datacenter or ISP proxy |
| `X-InternetData-Tor` | `0` | `1` for a Tor node |
| `X-InternetData-Relay` | `0` | `1` for a privacy relay, such as iCloud Private Relay |
| `X-InternetData-Hosting` | `1` | `1` for a server at a hosting or cloud provider |
| `X-InternetData-Matched` | `vpn,country` | The rules this visitor matched, when `action` is `log` |
| `X-InternetData-Error` | `quota_exceeded` | Why a lookup failed |

## Settings

| Setting | Default | What it does |
| --- | --- | --- |
| `apiKey` | | Your API key; set this or `databases` |
| `databases` | | A folder of InternetData's MMDB files, read in place of the API |
| `block` | | Signals to act on, from the table below |
| `blockCountries` | | Countries to act on, as two-letter codes |
| `allowCountries` | | The only countries to let through; set this or `blockCountries` |
| `blockAsns` | | Networks to act on by AS number, such as `AS9009` |
| `blockCompanies` | | Companies to act on by domain or full name, such as `example.com` |
| `action` | `block` | `block` answers a visitor who matches with a `403`; `log` lets them through marked |
| `trustedProxies` | | Addresses and ranges of the proxies in front of Traefik |
| `allowIps` | | Addresses and ranges never looked up |
| `allowPaths` | | Skip lookups for paths starting with one of these prefixes, such as `/webhooks/`. A path that can lead outside the prefix, or a request with `X-Original-URL`, `X-Rewrite-URL`, `X-Script-Name`, `SCRIPT_NAME` or `PATH_INFO`, still gets checked unless the address is in `allowIps` |
| `blockMessage` | | The sentence a refused visitor reads, in place of one naming what was found |
| `failClosed` | `false` | `true` refuses visitors while a lookup can't be made, or a database it was reading is gone, unless `action` is `log` |
| `forward` | `true` | Whether your service gets the headers |
| `timeoutMs` | `2500` | How long an API lookup may hold a request before the visitor is let through |
| `cacheTtl` | `3600` | How long an API answer is kept, in seconds |
| `cacheSize` | `10000` | How many addresses' answers are kept |

A setting that's wrong stops Traefik from using the middleware, and its log names the setting. Traefik answers a router with a broken middleware with a `404`, so check the log after a change.

## Signals

| Signal | Matches | By the API | In the databases |
| --- | --- | --- | --- |
| `tor` | Any Tor node | a free key | Tor IP |
| `relay` | iCloud Private Relay and company web gateways, mostly ordinary people | a free key | Relay IP |
| `vpn` | Commercial and self-hosted VPN servers | a paid plan | VPN IP |
| `pubproxy` | Open proxies anyone can connect through | a paid plan that includes it | Public Proxy IP |
| `resproxy` | Home connections rented out as proxies | a paid plan that includes it | Residential Proxy IP |
| `mobproxy` | Phone connections rented out as proxies | a paid plan that includes it | Mobile Proxy IP |
| `dcproxy` | Proxies running in datacenters | a paid plan that includes it | Datacenter Proxy IP |
| `ispproxy` | Datacenter proxies on an internet provider's address space | a paid plan that includes it | ISP Proxy IP |
| `hosting` | Servers at hosting and cloud providers | a paid plan | Hosting IP |
| `smtp` | Addresses that run a mail server | a paid plan that includes it | - |

Country and network rules work on a free key, and company rules on a paid plan that includes the company, at the volume you need. The [pricing page](https://internetdata.io/pricing?utm_source=readme&utm_medium=referral&utm_campaign=traefik-plugin) says which plan answers what. A rule on something your plan or your databases don't answer never matches, and the plugin logs that once.

A crawler whose operator vouches for its address, such as Googlebot, is never refused, where your plan answers `bot` or the folder holds Bot IP. Without that, let the ranges your search engines publish through with `allowIps` before you act on `hosting` or let in only some countries. The log reminds you once. A privacy relay never matches `hosting` or a proxy signal, though many of its addresses are both, since most people on one have an iPhone or a company laptop. `relay` alone decides about them. With databases, that takes the Relay IP file in the folder, and the log says so when it isn't there.

## From the databases

Set `databases` to a folder inside Traefik's container, and leave `apiKey` out:

```yaml
http:
  middlewares:
    visitors:
      plugin:
        internetdata:
          databases: /databases
          block:
            - tor
```

The plugin reads every InternetData MMDB file in the folder, whatever it's called, and each adds what it knows: IP Country or IP Geolocation the country, IP ASN the network, IP Company the company, Bot IP the crawlers to let through, and the rest one signal each. A free key downloads the open ones, IP Country, IP ASN, Tor IP and Relay IP among them, and the others take a [database license](https://internetdata.io/databases?utm_source=readme&utm_medium=referral&utm_campaign=traefik-plugin). Turn on **Download databases** under the key's **Permissions** in the console, then download them on the host:

```bash
for id in ip_country_v1 ip_asn_v1 tor_ip_v1 relay_ip_v1; do
  curl -fsSL -o "databases/$id.mmdb.tmp" \
    "https://internetdata.io/api/v2/database/download?id=$id&format=mmdb&apikey=$INTERNETDATA_API_KEY" &&
    mv "databases/$id.mmdb.tmp" "databases/$id.mmdb"
done
```

Run it again on a schedule. A new file is in use within a minute of its `mv`, with no restart. If one is taken away or written over where it lies, the others still answer, and `X-InternetData-Error` says `database` until it's back. While Relay IP or Bot IP is the one missing, nobody is refused for `hosting` or a proxy, since nothing says who's on a relay or which crawler is genuine.

## Costs and failures

An address is looked up once and its answer kept: an hour from the API, a minute from the databases. Every router whose middleware has the same key and lookup settings shares those answers, and they outlast a change of Traefik's dynamic configuration. Private addresses are never looked up.

If the API doesn't answer within `timeoutMs`, or your quota is used up, the visitor goes through with the reason in `X-InternetData-Error`, unless `failClosed` is `true`. After three failures in a row, lookups rest for half a minute, so an outage holds up a few visitors and not all of them.

Traefik interprets its plugins rather than compiling them, so looking a new visitor up in ten databases takes two to three milliseconds. A visitor it already knows costs a fraction of one.

## What it sends

With `apiKey`, the visitor's IP address and your key, to `https://api.internetdata.io`. With `databases`, nothing.

## Development

`make test` runs the tests, `make yaegi` runs them again in the interpreter Traefik uses, and `make e2e` runs the plugin in the oldest and newest Traefik it supports, in Docker. `testdata/` holds a small copy of each database, which `scripts/testdata.sh` writes with the [`mmdb`](https://github.com/internetdata/mmdb) command.

To try a change in your own Traefik, mount this folder at `/plugins-local/src/github.com/internetdata/traefik-plugin` and name it under `experimental.localPlugins`.

## Other Libraries

There are official InternetData client libraries available for many languages including PHP, Python, Go, Java, and Ruby. See our GitHub at https://github.com/internetdata for more.

## About InternetData

Geolocation, anonymity, ownership, network, service and domain data for any IP address, AS or domain, by API or as databases you download.

[<picture><source media="(prefers-color-scheme: dark)" srcset="https://s3.internetdata.io/internetdata-public/brand/logo-dark.svg"><img src="https://s3.internetdata.io/internetdata-public/brand/logo.svg" alt="InternetData" height="40"/></picture>](https://internetdata.io/?utm_source=readme&utm_medium=referral&utm_campaign=traefik-plugin)

## License

This project is licensed under the [MIT License](LICENSE).
