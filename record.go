package internetdata

import (
	"net/http"
	"strconv"
	"strings"
)

// record is what is known of one address.
type record struct {
	// flags holds each signal the answer has. One it leaves out isn't in your plan or your databases, which is not
	// the same as false.
	flags         map[string]bool
	country       string
	city          string
	asn           int64
	asName        string
	networkType   string
	hasCompany    bool
	company       string
	companyDomain string
	companyType   string
	vpnProvider   string
	// verifiedBot is whether a bot's operator vouches for the address, as Google does for Googlebot's.
	verifiedBot bool
}

// proxySignals are the proxies the X-InternetData-Proxy header answers for together.
var proxySignals = []string{"pubproxy", "resproxy", "mobproxy", "dcproxy", "ispproxy"}

// dropRecord takes away every X-InternetData header a visitor sent, spelled with underscores or dots too, which some
// servers read as dashes. That is what lets the service behind Traefik trust the ones it gets.
func dropRecord(headers http.Header) {
	for name := range headers {
		if strings.HasPrefix(aliases.Replace(strings.ToLower(name)), "x-internetdata") {
			delete(headers, name)
		}
	}
}

var aliases = strings.NewReplacer("_", "-", ".", "-")

// setHeaders sets a header for each thing that is known, and none for the rest.
func (r *record) setHeaders(headers http.Header, matched []string) {
	set := func(name, value string) {
		if value != "" {
			headers.Set(name, printable(value))
		}
	}
	set("X-InternetData-Country", r.country)
	set("X-InternetData-City", r.city)
	if r.asn > 0 {
		set("X-InternetData-ASN", strconv.FormatInt(r.asn, 10))
	}
	set("X-InternetData-AS-Name", r.asName)
	set("X-InternetData-Network-Type", r.networkType)
	set("X-InternetData-Company", r.company)
	set("X-InternetData-Company-Domain", r.companyDomain)
	set("X-InternetData-Company-Type", r.companyType)
	set("X-InternetData-VPN", r.oneOrZero("vpn"))
	set("X-InternetData-VPN-Provider", r.vpnProvider)
	set("X-InternetData-Proxy", r.oneOrZero(proxySignals...))
	set("X-InternetData-Tor", r.oneOrZero("tor"))
	set("X-InternetData-Relay", r.oneOrZero("relay"))
	set("X-InternetData-Hosting", r.oneOrZero("hosting"))
	set("X-InternetData-Matched", strings.Join(matched, ","))
}

// printable is a value with no control character, which would fail the whole request.
func printable(value string) string {
	return strings.Map(func(letter rune) rune {
		if letter < ' ' || letter == 0x7f {
			return ' '
		}
		return letter
	}, value)
}

// oneOrZero is 1 where any of the signals holds, 0 where none of those known does, and empty where none is known.
func (r *record) oneOrZero(signals ...string) string {
	value := ""
	for _, signal := range signals {
		if holds, known := r.flags[signal]; known {
			if holds {
				return "1"
			}
			value = "0"
		}
	}
	return value
}
