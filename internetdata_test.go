package internetdata

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// paid is an answer as the API serves it on a paid plan, as far as the plugin reads it, and free the same address's on
// the free plan.
const (
	paid = `{"ip":"185.65.134.1","is_bogon":false,"is_vpn":true,"is_tor":false,"is_relay":false,"is_resproxy":false,
		"is_dcproxy":false,"is_mobproxy":false,"is_ispproxy":false,"is_pubproxy":false,"is_hosting":true,"is_smtp":false,
		"location":{"country":"NL","country_name":"The Netherlands","city":"Amsterdam"},
		"vpn":{"provider":"mullvad","provider_name":"Mullvad"},"bot":{},
		"asn":{"asn":39351,"name":"31173 Services AB","domain":"31173.se","type":"hosting"},
		"company":{"name":"31173 Services Netherlands","domain":"31173.se","type":"business"}}`
	free = `{"ip":"185.65.134.1","is_bogon":false,"is_tor":false,"is_relay":false,
		"location":{"country":"NL","country_name":"The Netherlands"},
		"asn":{"asn":39351,"name":"31173 Services AB","domain":"31173.se"}}`
)

// api stands in for the InternetData API.
type api struct {
	*httptest.Server
	mu     sync.Mutex
	calls  []*http.Request
	body   string
	status int
	delay  time.Duration
}

func newAPI(t *testing.T, body string) *api {
	a := &api{body: body, status: http.StatusOK}
	a.Server = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		a.mu.Lock()
		a.calls = append(a.calls, req)
		body, status, delay := a.body, a.status, a.delay
		a.mu.Unlock()
		time.Sleep(delay)
		rw.WriteHeader(status)
		_, _ = rw.Write([]byte(body))
	}))
	t.Cleanup(a.Close)
	return a
}

func (a *api) count() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.calls)
}

// site stands in for the service behind Traefik, keeping the last request it got.
type site struct {
	mu  sync.Mutex
	got *http.Request
}

func (s *site) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	s.mu.Lock()
	s.got = req
	s.mu.Unlock()
	rw.WriteHeader(http.StatusOK)
}

func build(t *testing.T, change func(*Config)) (http.Handler, *site) {
	t.Helper()
	config := CreateConfig()
	change(config)
	behind := &site{}
	handler, err := New(context.Background(), behind, config, "test")
	if err != nil {
		t.Fatal(err)
	}
	return handler, behind
}

func withAPI(a *api, change func(*Config)) func(*Config) {
	return func(config *Config) {
		config.APIKey, config.BaseURL = "test-key", a.URL
		if change != nil {
			change(config)
		}
	}
}

func visit(handler http.Handler, from string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "http://example.com/page", nil)
	req.RemoteAddr = from
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rw := httptest.NewRecorder()
	handler.ServeHTTP(rw, req)
	return rw
}

func TestSettingsThatAreWrong(t *testing.T) {
	cases := map[string]func(*Config){
		"set apiKey, or databases":       func(c *Config) {},
		"both set: set one of them":      func(c *Config) { c.APIKey, c.Databases = "k", "testdata" },
		`block names "proxies"`:          func(c *Config) { c.APIKey, c.Block = "k", []string{"proxies"} },
		`copy it again from the console`: func(c *Config) { c.APIKey = "\u201ck\u201d" },
		`names "uk", which is not a two-letter country code: Britain's is GB`: func(c *Config) { c.APIKey, c.AllowCountries = "k", []string{"uk"} },
		`blockCountries names "Cuba"`:                                         func(c *Config) { c.APIKey, c.BlockCountries = "k", []string{"Cuba"} },
		"blockCountries and allowCountries":                                   func(c *Config) { c.APIKey, c.BlockCountries, c.AllowCountries = "k", []string{"CU"}, []string{"US"} },
		`blockAsns names "AS0"`:                                               func(c *Config) { c.APIKey, c.BlockASNs = "k", []string{"AS0"} },
		`blockAsns names "4294967296"`:                                        func(c *Config) { c.APIKey, c.BlockASNs = "k", []string{"4294967296"} },
		`action is "deny"`:                                                    func(c *Config) { c.APIKey, c.Action = "k", "deny" },
		`trustedProxies names "10.0.0.0/33"`:                                  func(c *Config) { c.APIKey, c.TrustedProxies = "k", []string{"10.0.0.0/33"} },
		`allowIps names "office"`:                                             func(c *Config) { c.APIKey, c.AllowIPs = "k", []string{"office"} },
		"holds no InternetData MMDB file":                                     func(c *Config) { c.Databases = "scripts" },
		"timeoutMs and cacheSize are whole numbers":                           func(c *Config) { c.APIKey, c.TimeoutMs = "k", 0 },
	}
	for want, change := range cases {
		config := CreateConfig()
		change(config)
		_, err := New(context.Background(), &site{}, config, "test")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want an error with %q, got %v", want, err)
		}
	}
}

func TestAPITellsTheSiteWhoTheVisitorIs(t *testing.T) {
	a := newAPI(t, paid)
	handler, behind := build(t, withAPI(a, nil))
	rw := visit(handler, "185.65.134.1:4242", map[string]string{"X-InternetData-Country": "US", "X-InternetData-Matched": "forged"})
	if rw.Code != http.StatusOK {
		t.Fatalf("answered %d", rw.Code)
	}
	want := map[string]string{
		"Country": "NL", "City": "Amsterdam", "ASN": "39351", "AS-Name": "31173 Services AB", "Network-Type": "hosting",
		"Company": "31173 Services Netherlands", "Company-Domain": "31173.se", "Company-Type": "business",
		"VPN": "1", "VPN-Provider": "mullvad", "Proxy": "0", "Tor": "0", "Relay": "0", "Hosting": "1", "Matched": "", "Error": "",
	}
	for name, value := range want {
		if got := behind.got.Header.Get("X-InternetData-" + name); got != value {
			t.Errorf("X-InternetData-%s is %q, want %q", name, got, value)
		}
	}
	call := a.calls[0]
	if call.URL.Path != "/185.65.134.1" || call.Header.Get("Authorization") != "Bearer test-key" ||
		!strings.HasPrefix(call.Header.Get("User-Agent"), "internetdata-traefik/") {
		t.Errorf("asked %s as %q", call.URL.Path, call.Header.Get("User-Agent"))
	}
	visit(handler, "185.65.134.1:4243", nil)
	if a.count() != 1 {
		t.Errorf("one address took %d lookups", a.count())
	}
}

func TestAFieldThePlanLeavesOutIsAbsent(t *testing.T) {
	handler, behind := build(t, withAPI(newAPI(t, free), func(c *Config) {
		c.Block, c.BlockCompanies = []string{"vpn", "hosting"}, []string{"31173.se"}
	}))
	if rw := visit(handler, "185.65.134.1:1", nil); rw.Code != http.StatusOK {
		t.Fatalf("answered %d", rw.Code)
	}
	for _, name := range []string{"VPN", "Proxy", "Hosting", "Company", "City", "Network-Type"} {
		if _, set := behind.got.Header[http.CanonicalHeaderKey("X-InternetData-"+name)]; set {
			t.Errorf("X-InternetData-%s is set", name)
		}
	}
	if behind.got.Header.Get("X-InternetData-Tor") != "0" {
		t.Error("X-InternetData-Tor is not 0")
	}
}

func TestRules(t *testing.T) {
	relay := strings.NewReplacer(`"is_relay":false`, `"is_relay":true`, `"is_vpn":true`, `"is_vpn":false`).Replace(paid)
	bot := strings.Replace(paid, `"bot":{}`, `"bot":{"provider":"google","verified":true}`, 1)
	nowhere := strings.Replace(paid, `"country":"NL"`, `"country":""`, 1)
	cases := []struct {
		name, body, want string
		change           func(*Config)
	}{
		{"a signal", paid, "vpn", func(c *Config) { c.Block = []string{"VPN", "tor", " "} }},
		{"several", paid, "vpn,hosting,country,asn,company", func(c *Config) {
			c.Block, c.BlockCountries, c.BlockASNs, c.BlockCompanies =
				[]string{"vpn", "hosting"}, []string{"nl"}, []string{"AS39351"}, []string{"31173 services netherlands"}
		}},
		{"a relay on a hosting network", relay, "", func(c *Config) { c.Block = []string{"hosting"} }},
		{"a relay", relay, "relay", func(c *Config) { c.Block = []string{"hosting", "relay"} }},
		{"a country off the list", paid, "country", func(c *Config) { c.AllowCountries = []string{"US"} }},
		{"a country on the list", paid, "", func(c *Config) { c.AllowCountries = []string{"US", "NL"} }},
		{"an unknown country", nowhere, "", func(c *Config) { c.AllowCountries = []string{"US"} }},
		{"a company by its domain", paid, "company", func(c *Config) { c.BlockCompanies = []string{"31173.SE"} }},
		{"part of a company's name", paid, "", func(c *Config) { c.BlockCompanies = []string{"31173 Services"} }},
		{"a verified bot", bot, "", func(c *Config) { c.Block, c.BlockCountries = []string{"vpn", "hosting"}, []string{"NL"} }},
	}
	for _, tt := range cases {
		a := newAPI(t, tt.body)
		handler, behind := build(t, withAPI(a, func(c *Config) { tt.change(c); c.Action = "log" }))
		visit(handler, "185.65.134.1:1", nil)
		if got := behind.got.Header.Get("X-InternetData-Matched"); got != tt.want {
			t.Errorf("%s: matched %q, want %q", tt.name, got, tt.want)
		}
		refusing, behind := build(t, withAPI(a, tt.change))
		rw := visit(refusing, "185.65.134.1:1", nil)
		if refused := rw.Code == http.StatusForbidden; refused != (tt.want != "") || refused == (behind.got != nil) {
			t.Errorf("%s: answered %d", tt.name, rw.Code)
		}
	}
}

func TestARefusal(t *testing.T) {
	a := newAPI(t, paid)
	handler, _ := build(t, withAPI(a, func(c *Config) { c.Block = []string{"vpn"} }))
	page := visit(handler, "185.65.134.1:1", map[string]string{"Accept": "text/html,*/*"})
	if page.Code != 403 || page.Header().Get("Cache-Control") != "no-store" ||
		!strings.Contains(page.Body.String(), "through a VPN. Turn it off and reload the page.") {
		t.Errorf("answered %d: %s", page.Code, page.Body)
	}
	if call := visit(handler, "185.65.134.1:1", nil); call.Body.String() != `{"error":"access denied"}` {
		t.Errorf("answered %s", call.Body)
	}
	own, _ := build(t, withAPI(a, func(c *Config) { c.Block, c.BlockMessage = []string{"vpn"}, "<b>No</b>" }))
	if page := visit(own, "185.65.134.1:1", map[string]string{"Accept": "text/html"}); !strings.Contains(page.Body.String(), "&lt;b&gt;No&lt;/b&gt;") {
		t.Error("your own message is not escaped")
	}
	for signals, want := range map[string]string{
		"country": "available in your country", "asn": "from the network you're on", "hosting": "from a hosting or cloud network.",
		"unavailable": "Try again in a minute", "tor,dcproxy,resproxy": "through Tor or through a proxy. Turn it off",
	} {
		if got := reason(strings.Split(signals, ",")); !strings.Contains(got, want) {
			t.Errorf("%s reads %q", signals, got)
		}
	}
}

func TestALookupThatFails(t *testing.T) {
	cases := map[string]func(*api){
		"unauthorized":   func(a *api) { a.status = 401 },
		"quota_exceeded": func(a *api) { a.status = 429 },
		"server_error":   func(a *api) { a.body = "<html>" },
		"network":        func(a *api) { a.delay = 300 * time.Millisecond },
	}
	for want, change := range cases {
		a := newAPI(t, paid)
		change(a)
		handler, behind := build(t, withAPI(a, func(c *Config) { c.Block, c.TimeoutMs = []string{"vpn"}, 100 }))
		rw := visit(handler, "185.65.134.1:1", nil)
		if rw.Code != http.StatusOK || behind.got.Header.Get("X-InternetData-Error") != want {
			t.Errorf("%s: answered %d, error %q", want, rw.Code, behind.got.Header.Get("X-InternetData-Error"))
		}
		visit(handler, "185.65.134.1:1", nil)
		if a.count() != 1 {
			t.Errorf("%s: asked %d times for two requests", want, a.count())
		}
		closed, _ := build(t, withAPI(a, func(c *Config) { c.FailClosed, c.TimeoutMs = true, 100 }))
		if rw := visit(closed, "185.65.134.1:1", nil); rw.Code != http.StatusForbidden {
			t.Errorf("%s: failClosed answered %d", want, rw.Code)
		}
	}
}

func TestWhoIsNotLookedUp(t *testing.T) {
	a := newAPI(t, paid)
	handler, behind := build(t, withAPI(a, func(c *Config) {
		c.AllowIPs, c.AllowPaths = []string{"203.0.113.0/24", "2001:db8::1"}, []string{"/health"}
	}))
	for _, from := range []string{"203.0.113.9:1", "[2001:db8::1]:1", "10.0.0.1:1", "[::1]:1", "100.64.0.1:1", "nonsense"} {
		visit(handler, from, map[string]string{"X-InternetData-Country": "US"})
		if behind.got.Header.Get("X-InternetData-Country") != "" {
			t.Errorf("%s kept a forged header", from)
		}
	}
	at := func(target string) {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.RemoteAddr = "185.65.134.1:1"
		handler.ServeHTTP(httptest.NewRecorder(), req)
	}
	at("/health/live")
	if a.count() != 0 {
		t.Errorf("%d lookups", a.count())
	}
	for i, target := range []string{"/health/../admin", "/health/..%2Fadmin", "/health/%2e%2e/admin", `/health/..%5Cadmin`, "/healt"} {
		handler, _ = build(t, withAPI(a, func(c *Config) { c.AllowPaths = []string{"/health"} }))
		if at(target); a.count() != i+1 {
			t.Errorf("%s was not looked up", target)
		}
	}
}

func TestAForgedHeaderInAnySpelling(t *testing.T) {
	handler, behind := build(t, withAPI(newAPI(t, paid), func(c *Config) { c.Forward = false }))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "185.65.134.1:1"
	req.Header = http.Header{"X_InternetData_Country": {"US"}, "X.InternetData.Tor": {"0"}, "x-internetdata-vpn": {"0"}, "X-Internetdata-Anything": {"1"}, "Accept": {"*/*"}}
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if len(behind.got.Header) != 1 {
		t.Errorf("the site got %v", behind.got.Header)
	}
}

func TestANameThatWouldBreakTheRequest(t *testing.T) {
	found := &record{flags: map[string]bool{}, city: "S\u00e3o Paulo", asName: "Example\r\nX-Forged: 1\x7f"}
	headers := http.Header{}
	found.setHeaders(headers, nil)
	if city, name := headers.Get("X-InternetData-City"), headers.Get("X-InternetData-AS-Name"); city != "S\u00e3o Paulo" || name != "Example  X-Forged: 1 " {
		t.Errorf("the headers are %q and %q", city, name)
	}
}

func TestTheVisitorBehindProxies(t *testing.T) {
	proxies, err := parseRanges("trustedProxies", []string{"10.0.0.0/8", "173.245.48.0/20", "2001:db8:ff::/48", ""})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ from, forwarded, want string }{
		{"185.65.134.1:1", "", "185.65.134.1"},
		{"185.65.134.1:1", "8.8.8.8", "185.65.134.1"},
		{"10.0.0.1:1", "", "10.0.0.1"},
		{"10.0.0.1:1", "8.8.8.8", "8.8.8.8"},
		{"10.0.0.1:1", "1.1.1.1, 8.8.8.8", "8.8.8.8"},
		{"10.0.0.1:1", "1.1.1.1, 8.8.8.8, 173.245.48.9, 10.0.0.2", "8.8.8.8"},
		{"10.0.0.1:1", "10.0.0.3, 10.0.0.2", "10.0.0.3"},
		{"10.0.0.1:1", "8.8.8.8, unknown", "10.0.0.1"},
		{"[2001:db8:ff::1]:1", "2a03:1b20::1", "2a03:1b20::1"},
		{"[::ffff:10.0.0.1]:1", "8.8.8.8", "8.8.8.8"},
		{"[fe80::1%eth0]:1", "8.8.8.8", "fe80::1"},
	}
	for _, tt := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = tt.from
		if tt.forwarded != "" {
			req.Header.Set("X-Forwarded-For", tt.forwarded)
		}
		if got := visitor(req, proxies); got.String() != tt.want {
			t.Errorf("%s with %q is %s, want %s", tt.from, tt.forwarded, got, tt.want)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:1"
	req.Header.Add("X-Forwarded-For", "1.1.1.1")
	req.Header.Add("X-Forwarded-For", "8.8.8.8")
	if got := visitor(req, proxies); got.String() != "8.8.8.8" {
		t.Errorf("a repeated header reads %s", got)
	}
}

func TestDatabases(t *testing.T) {
	handler, behind := build(t, func(c *Config) { c.Databases, c.Block, c.Action = "testdata", []string{"smtp"}, "log" })
	cases := map[string]map[string]string{
		"185.65.134.1:1": {
			"Country": "NL", "City": "Amsterdam", "ASN": "39351", "AS-Name": "31173 Services AB", "Network-Type": "hosting",
			"Company": "31173 Services Netherlands", "Company-Domain": "31173.se", "VPN": "1", "VPN-Provider": "mullvad",
			"Proxy": "0", "Tor": "0", "Relay": "0", "Hosting": "1",
		},
		"8.8.8.8:1":           {"Country": "US", "City": "", "ASN": "15169", "Company": "", "VPN": "0", "Hosting": "0"},
		"171.25.193.25:1":     {"Country": "SE", "Tor": "1", "ASN": ""},
		"172.225.46.65:1":     {"Relay": "1", "Hosting": "1", "Country": ""},
		"45.33.32.156:1":      {"Proxy": "1"},
		"45.33.32.157:1":      {"Proxy": "0", "Matched": ""},
		"45.33.32.158:1":      {"Proxy": "1", "Matched": "smtp"},
		"[2a03:1b20::1]:1":    {"Country": "SE", "ASN": "39351", "VPN": "0"},
		"[2606:4700::1111]:1": {"Country": "", "ASN": "", "VPN": "0", "Tor": "0"},
		"[::ffff:8.8.8.8]:1":  {"Country": "US"},
		"223.255.255.255:1":   {"Country": "", "Hosting": "0"},
	}
	for from, want := range cases {
		visit(handler, from, nil)
		for name, value := range want {
			if got := behind.got.Header.Get("X-InternetData-" + name); got != value {
				t.Errorf("%s: X-InternetData-%s is %q, want %q", from, name, got, value)
			}
		}
	}
	bots, behind := build(t, func(c *Config) {
		c.Databases, c.AllowCountries, c.Block = "testdata", []string{"DE"}, []string{"dcproxy"}
	})
	if rw := visit(bots, "66.249.66.1:1", nil); rw.Code != http.StatusOK || behind.got == nil {
		t.Errorf("a verified bot answered %d", rw.Code)
	}
	if rw := visit(bots, "45.33.32.158:1", nil); rw.Code != http.StatusForbidden {
		t.Errorf("a bot no one vouches for answered %d", rw.Code)
	}
}

func TestDatabasesFollowTheFolder(t *testing.T) {
	folder := t.TempDir()
	put := func(name, as string, at time.Time) {
		raw, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(folder, as)
		if err := os.WriteFile(path+".tmp", raw, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path+".tmp", at, at); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(path+".tmp", path); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	put("tor_ip_v1.mmdb", "anonymity.mmdb", now)
	d, err := openDatabases(folder, 10, newLogger("test"))
	if err != nil {
		t.Fatal(err)
	}
	flags := func() string {
		// Two statements: Yaegi drops the first where one sets both.
		d.checked = time.Time{}
		d.answers = newCache(10, answerTTL)
		found, err := d.lookup("185.65.134.1")
		if err != nil {
			t.Fatal(err)
		}
		text, _ := json.Marshal(found.flags)
		return string(text)
	}
	if got := flags(); got != `{"tor":false}` {
		t.Errorf("Tor IP alone: %s", got)
	}
	put("vpn_ip_v1.mmdb", "anonymity.mmdb", now.Add(time.Second))
	put("hosting_ip_v1.mmdb", "hosting.mmdb", now)
	if got := flags(); got != `{"hosting":true,"vpn":true}` {
		t.Errorf("one file replaced and one added: %s", got)
	}
	if err := os.WriteFile(filepath.Join(folder, "new"), []byte("cut short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(folder, "new"), filepath.Join(folder, "anonymity.mmdb")); err != nil {
		t.Fatal(err)
	}
	if got := flags(); got != `{"hosting":true,"vpn":true}` {
		t.Errorf("a file that can't be read, in the place of one that can: %s", got)
	}
	if err := os.WriteFile(filepath.Join(folder, "hosting.mmdb"), []byte("cut short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := flags(); got != `{"vpn":true}` {
		t.Errorf("a file being written over: %s", got)
	}
	put("hosting_ip_v1.mmdb", "hosting.mmdb", now.Add(time.Second))
	if got := flags(); got != `{"hosting":true,"vpn":true}` {
		t.Errorf("the same file, whole again: %s", got)
	}
	if err := os.Remove(filepath.Join(folder, "hosting.mmdb")); err != nil {
		t.Fatal(err)
	}
	if got := flags(); got != `{"vpn":true}` {
		t.Errorf("a file taken away: %s", got)
	}
}

func TestMMDBThatIsDamaged(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "ip_asn_v1.mmdb"))
	if err != nil {
		t.Fatal(err)
	}
	for cut := 0; cut < len(raw); cut += 13 {
		damaged := append([]byte{}, raw...)
		damaged[cut] ^= 0xff
		path := filepath.Join(t.TempDir(), "a.mmdb")
		for _, content := range [][]byte{damaged, raw[:cut], raw[cut:]} {
			if err := os.WriteFile(path, content, 0o600); err != nil {
				t.Fatal(err)
			}
			if db, err := openMMDB(path); err == nil {
				_, _ = db.lookup(parseIP("185.65.134.1"))
				_, _ = db.lookup(parseIP("2a03:1b20::1"))
				_ = db.file.Close()
			}
		}
	}
}

func TestALookupThatPanicsLeavesNoOneWaiting(t *testing.T) {
	c := newCache(10, time.Hour)
	started := make(chan struct{})
	release := make(chan struct{})
	go func() {
		defer func() { _ = recover() }()
		_, _ = c.get("8.8.8.8", func() (*record, error) {
			close(started)
			<-release
			panic("a lookup's own fault")
		})
	}()
	<-started
	waited := make(chan error)
	go func() {
		_, err := c.get("8.8.8.8", func() (*record, error) { return &record{}, nil })
		waited <- err
	}()
	time.Sleep(20 * time.Millisecond)
	close(release)
	select {
	case err := <-waited:
		if err == nil {
			t.Error("the one that waited got an answer no lookup gave")
		}
	case <-time.After(5 * time.Second):
		t.Error("the one that waited still waits")
	}
}

func TestTheCacheSharesOneLookup(t *testing.T) {
	a := newAPI(t, paid)
	a.delay = 50 * time.Millisecond
	handler, _ := build(t, withAPI(a, func(c *Config) { c.CacheSize = 2 }))
	var all sync.WaitGroup
	for i := 0; i < 20; i++ {
		all.Add(1)
		go func() {
			defer all.Done()
			visit(handler, "185.65.134.1:1", nil)
		}()
	}
	all.Wait()
	if a.count() != 1 {
		t.Errorf("20 requests at once took %d lookups", a.count())
	}
	for _, from := range []string{"185.65.134.2:1", "185.65.134.3:1", "185.65.134.1:1"} {
		visit(handler, from, nil)
	}
	if a.count() != 4 {
		t.Errorf("%d lookups, want 4: the oldest address makes room", a.count())
	}
}
