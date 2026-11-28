const fs = require('fs');
const vm = require('vm');
const assert = require('assert');
const { webcrypto } = require('crypto');

const context = vm.createContext({
    crypto: webcrypto, Uint8Array, URLSearchParams, console,
    btoa: value => Buffer.from(value, 'binary').toString('base64'),
    RandomUtil: { randomIntRange: () => 12345 },
    ObjectUtil: { isEmpty: value => value == null || value === '', execute: (fn, ...args) => fn(...args) },
    DBInbound: class { constructor(data) { Object.assign(this, data); } },
    Vue: Object.assign(function Vue(config) { context.vueConfig = config; }, { prototype: { $message: { error: message => { throw new Error(message); } } } }),
});
const model = fs.readFileSync('web/assets/js/model/xray.js', 'utf8');
const modal = fs.readFileSync('web/html/xui/inbound_modal.html', 'utf8').match(/<script>([\s\S]*?)<\/script>/)[1];
vm.runInContext(model + '\n' + modal + '\nglobalThis.modal = inModal; globalThis.Model = SingBoxInbound;', context);

for (const protocol of ['vmess','vless','trojan','hysteria','hysteria2','tuic','anytls','socks','http','mixed']) {
    const settings = JSON.parse(context.Model.defaultSettings(protocol));
    settings.users = [{ name: 'existing', uuid: '00000000-0000-4000-8000-000000000000', password: 'old', username: 'alice', auth_str: 'secret', custom: 'preserved' }];
    const inbound = context.Model.fromJson({port: 12345, protocol, settings});
    let saved;
    context.modal.show({inbound, confirm: value => { saved = JSON.parse(value.settingsText); }});
    context.modal.options.users[0].password = 'changed';
    context.modal.options.users.push(Object.assign({}, context.modal.options.users[0], {name: 'second', uuid: '00000000-0000-4000-8000-000000000001', password:'different', auth_str:'different'}));
    context.modal.ok();
    assert.equal(saved.users.length, 2, protocol);
    assert.equal(saved.users[0].custom, 'preserved', protocol);
    assert.equal(saved.users[1].name, 'second', protocol);
}

const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
for (const protocol of ['trojan','hysteria','hysteria2','tuic','anytls','socks','http','mixed']) {
    const first = JSON.parse(context.Model.defaultSettings(protocol)).users[0];
    const second = JSON.parse(context.Model.defaultSettings(protocol)).users[0];
    assert.match(first.name || first.username, /^user-[0-9a-f]{12}$/);
    assert.match(first.auth_str || first.password, uuidPattern);
    assert.notEqual(first.auth_str || first.password, second.auth_str || second.password);
}
const methods = context.vueConfig.methods;
const ui = {options:{ssMethod:'aes-128-gcm'}, $set:(object, key, value) => {object[key] = value;}, $delete:(object, key) => {delete object[key];}};
const generated = {auth:'b2xk'};
methods.generateName.call(ui, generated, 'name');
methods.regeneratePassword.call(ui, generated, 'auth_str');
assert.match(generated.name, /^user-[0-9a-f]{12}$/);
assert.match(generated.auth_str, uuidPattern);
assert.equal(generated.auth, undefined);

const duplicate = context.Model.fromJson({port:12345, protocol:'trojan', settings:{users:[{name:'first',password:'same'},{name:'second',password:'same'}]}});
context.modal.show({inbound:duplicate, confirm:() => assert.fail('duplicate passwords accepted')});
assert.throws(() => context.modal.ok(), /用户凭据不能重复/);

const existingHy2 = context.Model.fromJson({port:12345, protocol:'hysteria2', settings:{users:[{password:'secret'}], masquerade:{type:'proxy',url:'http://localhost:8080',rewrite_host:false}}});
let savedHy2;
context.modal.show({inbound:existingHy2, confirm:value => {savedHy2 = JSON.parse(value.settingsText);}});
context.modal.ok();
assert.equal(savedHy2.masquerade.url, 'http://localhost:8080');
assert.equal(savedHy2.masquerade.rewrite_host, false);

const ss = context.Model.fromJson({port: 12345, protocol: 'shadowsocks', settings: {method:'aes-128-gcm', password:'before', extra:'kept'}});
let savedSS;
context.modal.show({inbound:ss, confirm: value => { savedSS = JSON.parse(value.settingsText); }});
context.modal.options.ssPassword = 'after';
context.modal.ok();
assert.equal(savedSS.password, 'after');
assert.equal(savedSS.extra, 'kept');
console.log('inbound user editor tests passed');

assert.equal(savedHy2.ignore_client_bandwidth, true);
context.modal.show({inbound:existingHy2, confirm:value => {savedHy2 = JSON.parse(value.settingsText);}});
context.modal.options.hy2Up = 100;
context.modal.options.hy2Down = 200;
context.modal.options.obfsType = 'salamander';
methods.regeneratePassword.call(ui, context.modal.options, 'obfsPassword');
assert.match(context.modal.options.obfsPassword, uuidPattern);
context.modal.ok();
assert.equal(savedHy2.up_mbps, 100);
assert.equal(savedHy2.down_mbps, 200);
assert.equal(savedHy2.ignore_client_bandwidth, undefined);
assert.match(savedHy2.obfs.password, uuidPattern);
context.modal.show({inbound:existingHy2, confirm:() => assert.fail('incomplete bandwidth accepted')});
context.modal.options.hy2Up = 100;
assert.throws(() => context.modal.ok(), /上下行/);
