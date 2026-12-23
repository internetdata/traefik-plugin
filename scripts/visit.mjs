// Visits Traefik from addresses of its choosing, named in X-Forwarded-For as a proxy in front would.
import assert from 'node:assert/strict';
import { request } from 'node:http';

const { hostname } = new URL(process.argv[2]);

function visit(host, ip, headers = {}) {
    return new Promise((resolve, reject) => {
        request({ hostname: hostname, path: '/page', headers: { host: host, 'x-forwarded-for': ip, ...headers } }, (res) => {
            let body = '';
            res.on('data', (chunk) => (body += chunk)).on('end', () => resolve({ status: res.statusCode, body: body }));
        }).on('error', reject).end();
    });
}

async function ready() {
    for (let i = 0; i < 60; i++) {
        const res = await visit('files.test', '10.0.0.1').catch(() => undefined);
        if (res?.status === 200) {
            return;
        }
        await new Promise((resolve) => setTimeout(resolve, 500));
    }
    throw new Error('Traefik never answered');
}

await ready();
const site = async (host, ip, headers) => {
    const res = await visit(host, ip, headers);
    assert.equal(res.status, 200, `${host} from ${ip}: ${res.status} ${res.body.slice(0, 200)}`);
    return JSON.parse(res.body);
};

assert.deepEqual(await site('api.test', '185.65.134.1', { 'x-internetdata-country': 'US', 'X_InternetData_VPN': '0' }), {
    country: 'NL', city: 'Amsterdam', asn: '39351', 'as-name': '31173 Services AB', 'network-type': 'hosting',
    company: 'Example', 'company-domain': 'example.com', 'company-type': 'business',
    vpn: '1', proxy: '0', tor: '0', relay: '0', hosting: '0',
});
assert.equal((await site('api.test', '2606:4700::1111'))['as-name'], 'Cloudflare, Inc.');
assert.deepEqual(await site('api.test', '45.33.32.1'), { error: 'server_error' });
assert.deepEqual(await site('api.test', '10.9.8.7', { 'x-internetdata-country': 'US' }), {});

// The proxy drops what Connection names on the way to the site, so a visitor must not get to name these.
assert.equal((await site('api.test', '185.65.134.1', { connection: 'close, X-InternetData-VPN' })).vpn, '1');
// An address of this run's own, through two routers.
const own = `45.32.${Math.floor(Math.random() * 256)}.${Math.floor(Math.random() * 256)}`;
await site('api.test', own);
await site('api-too.test', own);
assert.equal((await (await fetch('http://stand-in:9001/asked')).json())[own], 1);

assert.deepEqual(await visit('refuse.test', '185.65.134.1'), { status: 403, body: '{"error":"access denied"}' });
const page = await visit('refuse.test', '8.8.8.8', { accept: 'text/html' });
assert.deepEqual([page.status, page.body.includes('from the network you&#39;re on')], [403, true]);
assert.equal((await site('refuse.test', '81.2.69.142')).country, 'GB');
assert.equal((await visit('broken.test', '81.2.69.142')).status, 404);

assert.deepEqual(await site('files.test', '185.65.134.1'), {
    country: 'NL', city: 'Amsterdam', asn: '39351', 'as-name': '31173 Services AB', 'network-type': 'hosting',
    company: '31173 Services Netherlands', 'company-domain': '31173.se', 'company-type': 'business',
    vpn: '1', 'vpn-provider': 'mullvad', proxy: '0', tor: '0', relay: '0', hosting: '1', matched: 'company',
});
assert.equal((await site('files.test', '171.25.193.25')).matched, 'tor');
assert.equal((await site('files.test', '2a03:1b20::1')).asn, '39351');

async function each(host, address) {
    const count = 200;
    const started = performance.now();
    for (let i = 0; i < count; i++) {
        await visit(host, address(i));
    }
    return (performance.now() - started) / count;
}
await each('plain.test', () => '45.32.0.1');
const plain = await each('plain.test', () => '45.32.0.1');
const fresh = await each('files.test', (i) => `45.33.40.${i}`);
const again = await each('files.test', () => '45.33.40.1');
console.log(`a request takes ${plain.toFixed(1)} ms without it, ${fresh.toFixed(1)} for a new visitor, ${again.toFixed(1)} for a known one`);
