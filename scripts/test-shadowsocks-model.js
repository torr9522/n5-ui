const assert = require('assert');
const fs = require('fs');
const path = require('path');
const vm = require('vm');

const root = path.resolve(__dirname, '..');
const context = { console, Math, Date, Object, Array, String, Number, Boolean, RegExp, JSON, parseInt, parseFloat, isNaN, location: { hostname: '127.0.0.1' } };
vm.createContext(context);

function loadScript(rel) {
    const code = fs.readFileSync(path.join(root, rel), 'utf8');
    vm.runInContext(code, context, { filename: rel });
}

loadScript('web/assets/js/util/common.js');
loadScript('web/assets/js/util/utils.js');
loadScript('web/assets/js/model/xray.js');
loadScript('web/assets/js/model/models.js');

const { Protocols, SSMethods, Inbound, DBInbound } = vm.runInContext('({ Protocols, SSMethods, Inbound, DBInbound })', context);

// 1. N5 must NOT expose SS2022 methods in UI model
assert.strictEqual(SSMethods.AES_256_GCM, 'aes-256-gcm');
assert.strictEqual(SSMethods.BLAKE3_AES_256_GCM_2022, undefined, 'N5 must not add SS2022 UI');

// 2. N5 aes-256-gcm across tcp / udp / tcp,udp
for (const netMode of ['tcp', 'udp', 'tcp,udp']) {
    const inbound = new Inbound(25300, '', Protocols.SHADOWSOCKS);
    inbound.settings.method = SSMethods.AES_256_GCM;
    inbound.settings.password = 'TestN5AesPass';
    inbound.settings.network = netMode;
    assert.strictEqual(inbound.validateBasic(), '');
    const json = inbound.settings.toJson();
    assert.strictEqual(json.method, 'aes-256-gcm');
    assert.strictEqual(json.password, 'TestN5AesPass');
    assert.strictEqual(json.network, netMode);
}

// 3. Firewall IP limit and rate limit UI controls must be completely removed while Total & Expiry remain
const formHtml = fs.readFileSync(path.join(root, 'web/html/xui/form/inbound.html'), 'utf8');
const listHtml = fs.readFileSync(path.join(root, 'web/html/xui/inbounds.html'), 'utf8');
for (const forbidden of ['ipLimit', '_ipTimeout', '_portRate', '_ipRate', 'syncPortLimit', 'showPortLimitStatus', 'showPortLimitLogs', 'showPortLimitDiag', 'IP 限制', '超额封禁', 'Port 速率', 'IP 速率']) {
    assert.strictEqual(formHtml.includes(forbidden), false, `form/inbound.html must not contain ${forbidden}`);
    assert.strictEqual(listHtml.includes(forbidden), false, `inbounds.html must not contain ${forbidden}`);
}
assert.strictEqual(formHtml.includes('总流量(GB)'), true, 'form/inbound.html must keep total traffic');
assert.strictEqual(formHtml.includes('到期时间'), true, 'form/inbound.html must keep expiry time');
assert.strictEqual(listHtml.includes('到期时间'), true, 'inbounds.html must keep expiry time column');

// 4. DBInbound must not carry deprecated firewall defaults
const dbi = new DBInbound();
assert.strictEqual(dbi.ipLimit, undefined);
assert.strictEqual(dbi.ipTimeout, undefined);
assert.strictEqual(dbi.portRate, undefined);
assert.strictEqual(dbi.ipRate, undefined);

console.log('N5 Shadowsocks & firewall-removal model checks passed.');
