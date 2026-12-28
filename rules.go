package internetdata

import (
	"errors"
	"strconv"
	"strings"
)

// signals are what block can name.
var signals = []string{
	"vpn", "tor", "pubproxy", "resproxy", "mobproxy", "dcproxy", "ispproxy", "hosting", "relay", "smtp",
}

type rules struct {
	block          []string
	blockCountries map[string]bool
	allowCountries map[string]bool
	blockASNs      map[int64]bool
	blockCompanies map[string]bool
}

func newRules(config *Config) (*rules, error) {
	r := &rules{
		blockCountries: map[string]bool{},
		allowCountries: map[string]bool{},
		blockASNs:      map[int64]bool{},
		blockCompanies: map[string]bool{},
	}
	for _, entry := range trimmed(config.Block) {
		signal := strings.ToLower(entry)
		if !contains(signals, signal) {
			return nil, errors.New(`internetdata: block names "` + entry + `", which is none of ` + strings.Join(signals, ", "))
		}
		if !contains(r.block, signal) {
			r.block = append(r.block, signal)
		}
	}
	if err := readCountries("blockCountries", config.BlockCountries, r.blockCountries); err != nil {
		return nil, err
	}
	if err := readCountries("allowCountries", config.AllowCountries, r.allowCountries); err != nil {
		return nil, err
	}
	if len(r.blockCountries) > 0 && len(r.allowCountries) > 0 {
		return nil, errors.New("internetdata: blockCountries and allowCountries are both set: set one of them")
	}
	for _, entry := range trimmed(config.BlockASNs) {
		asn, err := strconv.ParseUint(strings.TrimPrefix(strings.ToUpper(entry), "AS"), 10, 32)
		if err != nil || asn == 0 {
			return nil, errors.New(`internetdata: blockAsns names "` + entry + `", which is not an AS number like AS9009`)
		}
		r.blockASNs[int64(asn)] = true
	}
	for _, entry := range trimmed(config.BlockCompanies) {
		r.blockCompanies[strings.ToLower(entry)] = true
	}
	return r, nil
}

func readCountries(setting string, entries []string, into map[string]bool) error {
	for _, entry := range trimmed(entries) {
		code := strings.ToUpper(entry)
		if !contains(countries, code) {
			hint := ""
			if code == "UK" {
				hint = ": Britain's is GB"
			}
			return errors.New(`internetdata: ` + setting + ` names "` + entry + `", which is not a two-letter country code` +
				hint)
		}
		into[code] = true
	}
	return nil
}

// commonOnRelays are what many of iCloud Private Relay's own addresses are as well, and search engines' crawlers some of
// them. None counts against a relay: the relay signal alone says what becomes of its people.
var commonOnRelays = []string{"hosting", "pubproxy", "resproxy", "mobproxy", "dcproxy", "ispproxy"}

// judge names what a visitor matches: a signal block names, or country, asn or company. A rule on something the answer
// doesn't have never matches. A bot whose operator vouches for its address is never refused for where it comes from:
// search engines crawl from hosting networks, and from one country. Where the file that names the relays or those bots is
// lost, nobody is refused for what they are too.
func (r *rules) judge(found *record) []string {
	if found.verifiedBot {
		return nil
	}
	var matched []string
	for _, signal := range r.block {
		if found.flags[signal] && !((found.flags["relay"] || found.sparesLost) && contains(commonOnRelays, signal)) {
			matched = append(matched, signal)
		}
	}
	// A visitor whose country is unknown matches neither list.
	if found.country != "" && (r.blockCountries[found.country] ||
		(len(r.allowCountries) > 0 && !r.allowCountries[found.country])) {
		matched = append(matched, "country")
	}
	if found.asn > 0 && r.blockASNs[found.asn] {
		matched = append(matched, "asn")
	}
	if found.hasCompany && (r.blockCompanies[strings.ToLower(found.companyDomain)] ||
		r.blockCompanies[strings.ToLower(found.company)]) {
		matched = append(matched, "company")
	}
	return matched
}

const neverAnswered = "your plan or your databases don't answer, so it never matches"

const relaysUnknown = "nothing says which addresses are privacy relays, so block's hosting and proxy signals can refuse " +
	"people on iCloud Private Relay: put the Relay IP file in the folder"

// warn names the rules on what no answer has, since nothing else shows that they never match, and those that can catch
// a search engine where no answer says who is one.
func (r *rules) warn(found *record, logger *logger) {
	for _, signal := range r.block {
		if _, known := found.flags[signal]; !known {
			logger.warn("block names " + signal + ", which " + neverAnswered)
		}
	}
	if len(r.blockCountries) > 0 && !found.hasCountry {
		logger.warn("blockCountries is a rule on the country, which " + neverAnswered)
	}
	if len(r.allowCountries) > 0 && !found.hasCountry {
		logger.warn("allowCountries is a rule on the country, which " + neverAnswered)
	}
	if len(r.blockASNs) > 0 && !found.hasASN {
		logger.warn("blockAsns is a rule on the network, which " + neverAnswered)
	}
	if len(r.blockCompanies) > 0 && !found.hasCompany {
		logger.warn("blockCompanies is a rule on the company, which " + neverAnswered)
	}
	if _, known := found.flags["relay"]; !known {
		for _, signal := range r.block {
			if contains(commonOnRelays, signal) {
				logger.warn(relaysUnknown)
				break
			}
		}
	}
	if !found.hasBots && (contains(r.block, "hosting") || len(r.allowCountries) > 0) {
		logger.warn("nothing says which crawlers are genuine, in your plan or your databases, so block's hosting and " +
			"allowCountries can refuse a search engine: name its ranges in allowIps")
	}
}

func contains(list []string, entry string) bool {
	for _, have := range list {
		if have == entry {
			return true
		}
	}
	return false
}
