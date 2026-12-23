// The InternetData API, on 9001, and the site behind Traefik, on 9002, which answers with the headers it got.
import { createServer } from 'node:http';

const flags = ['vpn', 'tor', 'relay', 'resproxy', 'dcproxy', 'mobproxy', 'ispproxy', 'pubproxy', 'hosting', 'smtp'];
const known = {
    '185.65.134.1': { is_vpn: true, location: { country: 'NL', city: 'Amsterdam' }, asn: { asn: 39351, name: '31173 Services AB', type: 'hosting' } },
    '8.8.8.8': { is_hosting: true, location: { country: 'US' }, asn: { asn: 15169, name: 'Google LLC', type: 'hosting' } },
    '2606:4700::1111': { location: { country: 'US' }, asn: { asn: 13335, name: 'Cloudflare, Inc.', type: 'hosting' } },
    '81.2.69.142': { location: { country: 'GB' }, asn: { asn: 20712, name: 'Andrews & Arnold', type: 'isp' } },
};
const none = Object.fromEntries(flags.map((flag) => [`is_${flag}`, false]));

const asked = {};
createServer((req, res) => {
    const ip = decodeURIComponent(req.url.slice(1));
    if (ip === 'asked') {
        res.end(JSON.stringify(asked));
        return;
    }
    asked[ip] = (asked[ip] ?? 0) + 1;
    const found = known[ip];
    const allowed = req.headers.authorization === 'Bearer test-key' && /^internetdata-traefik\//.test(req.headers['user-agent']);
    res.writeHead(!allowed ? 401 : (found ? 200 : 500), { 'content-type': 'application/json' });
    res.end(JSON.stringify(found ? { ip: ip, ...none, vpn: {}, bot: {}, company: { name: 'Example', domain: 'example.com', type: 'business' }, ...found } : {}));
}).listen(9001);

createServer((req, res) => {
    // In any spelling a server behind might read as the plugin's own.
    const got = Object.entries(req.headers).filter(([name]) => /^x[-_.]internetdata/.test(name));
    res.writeHead(200, { 'content-type': 'application/json' });
    res.end(JSON.stringify(Object.fromEntries(got.map(([name, value]) => [name.replace(/^x-internetdata-/, ''), value]))));
}).listen(9002);
