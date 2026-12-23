// Package internetdata is a Traefik middleware that looks up every visitor's IP address with InternetData, tells the
// service behind Traefik who they are, and can refuse them by country, network, company and privacy signals.
//
// Traefik interprets a plugin's source with Yaegi, so this package uses the standard library alone.
package internetdata

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const userAgent = "internetdata-traefik/1.0.0"

// Config is the plugin's settings, as the README's Settings describes them.
type Config struct {
	APIKey         string   `json:"apiKey,omitempty"`
	BaseURL        string   `json:"baseUrl,omitempty"`
	Databases      string   `json:"databases,omitempty"`
	Block          []string `json:"block,omitempty"`
	BlockCountries []string `json:"blockCountries,omitempty"`
	AllowCountries []string `json:"allowCountries,omitempty"`
	BlockASNs      []string `json:"blockAsns,omitempty"`
	BlockCompanies []string `json:"blockCompanies,omitempty"`
	Action         string   `json:"action,omitempty"`
	TrustedProxies []string `json:"trustedProxies,omitempty"`
	AllowIPs       []string `json:"allowIps,omitempty"`
	AllowPaths     []string `json:"allowPaths,omitempty"`
	BlockMessage   string   `json:"blockMessage,omitempty"`
	FailClosed     bool     `json:"failClosed,omitempty"`
	Forward        bool     `json:"forward,omitempty"`
	TimeoutMs      int      `json:"timeoutMs,omitempty"`
	CacheTTL       int      `json:"cacheTtl,omitempty"`
	CacheSize      int      `json:"cacheSize,omitempty"`
}

// CreateConfig is the settings before yours: every visitor looked up, no one refused.
func CreateConfig() *Config {
	return &Config{
		BaseURL:   "https://api.internetdata.io",
		Action:    "block",
		Forward:   true,
		TimeoutMs: 2500,
		CacheTTL:  3600,
		CacheSize: 10000,
	}
}

// source answers what is known of an address.
type source interface {
	lookup(ip string) (*record, error)
}

type middleware struct {
	next       http.Handler
	name       string
	source     source
	rules      *rules
	proxies    []*net.IPNet
	allowIPs   []*net.IPNet
	allowPaths []string
	message    string
	log        bool
	failClosed bool
	forward    bool
	logger     *logger
}

// New makes the middleware. A setting that is wrong stops Traefik from using it, with the setting's name in the error.
func New(_ context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	if config.TimeoutMs < 1 || config.CacheTTL < 0 || config.CacheSize < 1 {
		return nil, errors.New("internetdata: timeoutMs and cacheSize are whole numbers from 1, and cacheTtl from 0")
	}
	rules, err := newRules(config)
	if err != nil {
		return nil, err
	}
	m := &middleware{
		next:       next,
		name:       name,
		rules:      rules,
		allowPaths: trimmed(config.AllowPaths),
		message:    config.BlockMessage,
		failClosed: config.FailClosed,
		forward:    config.Forward,
		logger:     newLogger(name),
	}
	switch strings.ToLower(config.Action) {
	case "", "block":
	case "log":
		m.log = true
	default:
		return nil, errors.New(`internetdata: action is "` + config.Action + `", not block or log`)
	}
	if m.proxies, err = parseRanges("trustedProxies", config.TrustedProxies); err != nil {
		return nil, err
	}
	if m.allowIPs, err = parseRanges("allowIps", config.AllowIPs); err != nil {
		return nil, err
	}
	if m.source, err = newSource(config, m.logger); err != nil {
		return nil, err
	}
	return m, nil
}

func newSource(config *Config, logger *logger) (source, error) {
	key := strings.TrimSpace(config.APIKey)
	switch {
	case config.Databases != "" && key != "":
		return nil, errors.New("internetdata: apiKey and databases are both set: set one of them")
	case config.Databases != "":
		// Not returned as it comes: Yaegi loses the error where both results pass through at once.
		files, err := openDatabases(config.Databases, config.CacheSize, logger)
		if err != nil {
			return nil, err
		}
		return files, nil
	case key == "":
		return nil, errors.New("internetdata: set apiKey, or databases to a folder of InternetData's MMDB files")
	}
	for _, letter := range key {
		// A key copied out of a document can bring a curly quote or an invisible space along.
		if letter <= ' ' || letter > '~' {
			return nil, errors.New("internetdata: apiKey holds a character no key has: copy it again from the console")
		}
	}
	return newClient(key, config.BaseURL, time.Duration(config.TimeoutMs)*time.Millisecond,
		time.Duration(config.CacheTTL)*time.Second, config.CacheSize), nil
}

func (m *middleware) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	dropRecord(req.Header)
	ip := visitor(req, m.proxies)
	// A private address is no visitor's: a health check's, or that of a proxy trustedProxies doesn't name.
	if ip == nil || m.allowed(ip, req) || !isPublic(ip) {
		m.next.ServeHTTP(rw, req)
		return
	}
	found, err := m.source.lookup(ip.String())
	if err != nil {
		m.logger.failure(err)
		if m.failClosed {
			m.refuse(rw, req, ip.String(), []string{"unavailable"})
			return
		}
		if m.forward {
			req.Header.Set("X-InternetData-Error", errorKind(err))
		}
		m.next.ServeHTTP(rw, req)
		return
	}
	matched := m.rules.judge(found, m.logger)
	if len(matched) > 0 {
		m.logger.match(m.log, ip.String(), matched, req.URL.Path)
		if !m.log {
			m.refuse(rw, req, ip.String(), matched)
			return
		}
	}
	if m.forward {
		found.setHeaders(req.Header, matched)
	}
	m.next.ServeHTTP(rw, req)
}

func (m *middleware) allowed(ip net.IP, req *http.Request) bool {
	if !evasive(req.URL) {
		for _, prefix := range m.allowPaths {
			if strings.HasPrefix(req.URL.Path, prefix) {
				return true
			}
		}
	}
	return inRanges(ip, m.allowIPs)
}

// evasive is whether a server can read a path as leading elsewhere: /webhooks/..%2Fadmin is /admin to many.
func evasive(url *url.URL) bool {
	for _, part := range strings.FieldsFunc(url.Path, func(r rune) bool { return r == '/' || r == '\\' }) {
		if part == "." || part == ".." {
			return true
		}
	}
	return strings.Contains(url.Path, "\\") || strings.Contains(strings.ToLower(url.EscapedPath()), "%2f")
}

func (m *middleware) refuse(rw http.ResponseWriter, req *http.Request, ip string, signals []string) {
	rw.Header().Set("Cache-Control", "no-store")
	if !strings.Contains(req.Header.Get("Accept"), "text/html") {
		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(http.StatusForbidden)
		_, _ = rw.Write([]byte(`{"error":"access denied"}`))
		return
	}
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	rw.WriteHeader(http.StatusForbidden)
	message := m.message
	if message == "" {
		message = reason(signals)
	}
	_, _ = rw.Write([]byte(refusalPage(message, ip)))
}

// logger writes to Traefik's own output, which is all a plugin can write to.
type logger struct {
	name  string
	once  *onceEach
	spent *onceEach
}

func newLogger(name string) *logger {
	return &logger{name: name, once: newOnceEach(0), spent: newOnceEach(time.Minute)}
}

func (l *logger) write(message string) {
	_, _ = os.Stdout.WriteString("[internetdata] " + l.name + ": " + message + "\n")
}

// warn says each message once, since a misconfiguration is the same on every request.
func (l *logger) warn(message string) {
	if l.once.first(message) {
		l.write(message)
	}
}

// failure says why lookups fail, at most once a minute for each reason.
func (l *logger) failure(err error) {
	if l.spent.first(errorKind(err)) {
		l.write("a lookup failed (" + errorKind(err) + "): " + err.Error())
	}
}

func (l *logger) match(only bool, ip string, signals []string, path string) {
	action := "block"
	if only {
		action = "log"
	}
	line, err := json.Marshal(map[string]interface{}{"internetdata": action, "ip": ip, "signals": signals, "path": path})
	if err == nil {
		_, _ = os.Stdout.WriteString(string(line) + "\n")
	}
}
