#!/bin/bash
# Writes testdata/, a small copy of each InternetData database the plugin reads, with the mmdb command-line tool
# (https://github.com/internetdata/mmdb): bash scripts/testdata.sh
set -euo pipefail
cd "$(dirname "$0")/../testdata"

build() {
    mmdb import --no-network --size "$1" /dev/stdin "$2.mmdb" --csv > /dev/null
}

build 24 ip_country_v1 <<'CSV'
network,continent,country,country_name
185.65.134.0/24,EU,NL,The Netherlands
8.8.8.0/24,NA,US,United States
171.25.193.0/24,EU,SE,Sweden
2a03:1b20::/32,EU,SE,Sweden
CSV
build 28 ip_geolocation_v1 <<'CSV'
network,country,city,latitude
185.65.134.0/24,NL,Amsterdam,52.37403
CSV
build 32 ip_asn_v1 <<'CSV'
network,asn,name,domain,type,prefix,country,rpki_status
185.65.134.0/24,39351,31173 Services AB,31173.se,hosting,185.65.134.0/24,SE,valid
8.8.8.0/24,15169,Google LLC,google.com,hosting,8.8.8.0/24,US,valid
2a03:1b20::/32,39351,31173 Services AB,31173.se,hosting,2a03:1b20::/32,SE,valid
CSV
build 24 ip_company_v1 <<'CSV'
network,name,domain,type,country
185.65.134.0/24,31173 Services Netherlands,31173.se,business,NL
CSV
build 24 vpn_ip_v1 <<'CSV'
network,provider,confidence,last_seen
185.65.134.1/32,mullvad,high,2026-12-23
CSV
build 24 tor_ip_v1 <<'CSV'
network,confidence,last_seen
171.25.193.25/32,high,2026-12-23
CSV
build 24 relay_ip_v1 <<'CSV'
network,provider,confidence,last_seen
172.225.46.64/28,icloud_private_relay,high,2026-12-23
CSV
build 24 hosting_ip_v1 <<'CSV'
network,provider,confidence,last_seen
185.65.134.0/24,,medium,2026-12-23
172.225.46.0/24,akamai,high,2026-12-23
CSV
build 24 pubproxy_ip_7d_v1 <<'CSV'
network,exit,entry,protocols
45.33.32.156/32,true,false,http
45.33.32.157/32,false,true,http
CSV
build 24 dcproxy_ip_30d_v1 <<'CSV'
network,provider,hits
45.33.32.158/32,example,3
CSV
build 24 smtp_ip_v1 <<'CSV'
network,confidence,last_seen
45.33.32.158/32,high,2026-12-23
CSV
build 24 bot_ip_v1 <<'CSV'
network,provider,verified_by
66.249.66.0/27,google,ip_list
45.33.32.158/32,example,
CSV
build 24 anycast_ip_v1 <<'CSV'
network,confidence
8.8.8.0/24,high
CSV

