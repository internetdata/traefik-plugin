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
			return errors.New(`internetdata: ` + setting + ` names "` + entry + `", which is not a two-letter country code` + hint)
		}
		into[code] = true
	}
	return nil
}

// judge names what a visitor matches: a signal block names, or country, asn or company. A rule on something the answer
// doesn't have never matches, and the log says so once. A bot whose operator vouches for its address is never refused
// for where it comes from: search engines crawl from hosting networks, and from one country.
func (r *rules) judge(found *record, logger *logger) []string {
	if found.verifiedBot {
		return nil
	}
	var matched []string
	for _, signal := range r.block {
		holds, known := found.flags[signal]
		if !known {
			logger.warn("block names " + signal + ", which your plan or your databases don't answer, so it never matches")
			continue
		}
		// iCloud Private Relay and company gateways run on hosting networks, so a relay is judged as a relay alone.
		if holds && !(signal == "hosting" && found.flags["relay"]) {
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
	if len(r.blockCompanies) > 0 {
		if !found.hasCompany {
			logger.warn("blockCompanies is set, but your plan or your databases don't answer the company, so it never matches")
		} else if r.blockCompanies[strings.ToLower(found.companyDomain)] || r.blockCompanies[strings.ToLower(found.company)] {
			matched = append(matched, "company")
		}
	}
	return matched
}

func contains(list []string, entry string) bool {
	for _, have := range list {
		if have == entry {
			return true
		}
	}
	return false
}
