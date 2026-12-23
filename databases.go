package internetdata

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// checkEvery is how often the folder is looked at for files that are new, replaced or gone.
	checkEvery = time.Second
	// answerTTL is how long an address's answer is kept, since a visitor's requests come close together.
	answerTTL = time.Minute
)

// databases looks addresses up in the InternetData MMDB files of one folder.
type databases struct {
	folder  string
	logger  *logger
	answers *cache

	mu      sync.Mutex
	files   map[string]*databaseFile
	checked time.Time
}

type databaseFile struct {
	db   *mmdb
	base string
	info os.FileInfo
}

// presence is each database an address is a signal's by being in.
var presence = map[string]string{
	"vpn_ip": "vpn", "vpn_ip_extended": "vpn", "tor_ip": "tor", "relay_ip": "relay", "hosting_ip": "hosting",
	"dcproxy_ip": "dcproxy", "resproxy_ip": "resproxy", "mobproxy_ip": "mobproxy", "ispproxy_ip": "ispproxy",
	"smtp_ip": "smtp",
}

// read is every database the plugin reads something else from.
var read = map[string]bool{
	"ip_country": true, "ip_geolocation": true, "ip_asn": true, "ip_company": true, "pubproxy_ip": true, "bot_ip": true,
}

func openDatabases(folder string, size int, logger *logger) (*databases, error) {
	d := &databases{
		folder: folder, logger: logger, answers: newCache(size, answerTTL), files: map[string]*databaseFile{},
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.refresh()
	if len(d.files) == 0 {
		return nil, errors.New("internetdata: databases is " + folder + ", which holds no InternetData MMDB file")
	}
	return d, nil
}

func (d *databases) lookup(ip string) (*record, error) {
	return d.answers.get(ip, func() (*record, error) {
		address := parseIP(ip)
		found := &record{flags: map[string]bool{}}
		for path, file := range d.current() {
			fields, err := file.db.lookup(address)
			if err != nil {
				// Being written over where it lies. What it answers is unknown until it is whole again.
				d.logger.warn("can't read " + path + ": " + err.Error() + ". Move a new file into place rather than writing over the old one")
				continue
			}
			file.apply(fields, found)
		}
		return found, nil
	})
}

// apply adds one database's record to what is known, nil being an address the database doesn't hold.
func (f *databaseFile) apply(fields map[string]string, r *record) {
	if signal, ok := presence[f.base]; ok {
		r.flags[signal] = r.flags[signal] || fields != nil
		if signal == "vpn" && fields["provider"] != "" {
			r.vpnProvider = fields["provider"]
		}
		return
	}
	switch f.base {
	case "ip_geolocation", "ip_country":
		// Both hold the country, and only the first a city.
		if fields["country"] != "" {
			r.country = fields["country"]
		}
		if fields["city"] != "" {
			r.city = fields["city"]
		}
	case "ip_asn":
		r.asn, _ = strconv.ParseInt(fields["asn"], 10, 64)
		r.asName = fields["name"]
		r.networkType = fields["type"]
	case "ip_company":
		r.hasCompany = true
		r.company = fields["name"]
		r.companyDomain = fields["domain"]
		r.companyType = fields["type"]
	case "pubproxy_ip":
		// An address a proxy only listens on isn't where its users' requests come from.
		r.flags["pubproxy"] = r.flags["pubproxy"] || fields["exit"] == "true"
	case "bot_ip":
		r.verifiedBot = r.verifiedBot || fields["verified_by"] != ""
	}
}

func (d *databases) current() map[string]*databaseFile {
	d.mu.Lock()
	defer d.mu.Unlock()
	if time.Since(d.checked) >= checkEvery {
		d.refresh()
	}
	files := make(map[string]*databaseFile, len(d.files))
	for path, file := range d.files {
		files[path] = file
	}
	return files
}

// refresh opens what is new or replaced in the folder. A new file that can't be read leaves the one it replaced in use,
// unless it was written over that one, which is then gone. A replaced file is closed once no lookup holds it, when Go
// collects it.
func (d *databases) refresh() {
	d.checked = time.Now()
	paths, _ := filepath.Glob(filepath.Join(d.folder, "*.mmdb"))
	present := map[string]bool{}
	for _, path := range paths {
		present[path] = true
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		have := d.files[path]
		if have != nil && have.info.Size() == info.Size() && have.info.ModTime().Equal(info.ModTime()) {
			continue
		}
		if have != nil && os.SameFile(have.info, info) {
			delete(d.files, path)
		}
		db, err := openMMDB(path)
		if err != nil {
			d.logger.warn("can't read " + path + ": " + err.Error())
			continue
		}
		base := datasetOf(db.kind)
		if _, ok := presence[base]; !ok && !read[base] {
			d.logger.warn("not using " + path + ", which is " + db.kind)
			_ = db.file.Close()
			continue
		}
		d.files[path] = &databaseFile{db: db, base: base, info: info}
	}
	for path := range d.files {
		if !present[path] {
			delete(d.files, path)
		}
	}
}

// A database names itself: "internetdata tor_ip_v1.mmdb", or "internetdata dcproxy_ip_7d_v1.sample.mmdb".
var datasetID = regexp.MustCompile(`^internetdata ([a-z_]+?)(?:_\d+d)?_v\d+(?:\.sample)?\.mmdb$`)

func datasetOf(kind string) string {
	if match := datasetID.FindStringSubmatch(strings.TrimSpace(kind)); match != nil {
		return match[1]
	}
	return ""
}
