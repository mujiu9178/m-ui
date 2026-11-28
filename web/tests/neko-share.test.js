const fs = require('fs');
const vm = require('vm');
const assert = require('assert');

const context = vm.createContext({
    URL, URLSearchParams,
    base64: value => Buffer.from(value, 'utf8').toString('base64'),
    safeBase64: value => Buffer.from(value, 'utf8').toString('base64url'),
});
vm.runInContext(fs.readFileSync('web/assets/js/model/neko-share.js', 'utf8') + '\nglobalThis.share = NekoShare;', context);
const inbound = (protocol, settings) => ({protocol, settings:JSON.stringify(settings), port:443, remark:'节点 名称'});
const parse = link => new URL(link.replace(/^[a-z0-9]+:\/\//, 'https://'));
const tls = {enabled:true, server_name:'example.com'};

const hy1 = parse(context.share.link(inbound('hysteria', {up:'100 Mbps',down:'5 MBps',obfs:'混淆 & +',users:[{name:'一号',auth_str:'密:码@+'}],tls}), '2001:db8::1', 0, true));
assert.equal(hy1.hostname, '[2001:db8::1]');
assert.equal(hy1.searchParams.get('auth'), '密:码@+');
assert.equal(hy1.searchParams.get('upmbps'), '100');
assert.equal(hy1.searchParams.get('downmbps'), '40');
assert.equal(hy1.searchParams.get('obfsParam'), '混淆 & +');
assert.equal(hy1.searchParams.get('peer'), 'example.com');

const hy2in = inbound('hysteria2', {users:[{password:'first'}, {name:'second',password:'p:@ +/'}],obfs:{type:'salamander',password:'mix &'},tls});
const hy2link = context.share.link(hy2in, 'example.net', 1, true);
assert.ok(hy2link.startsWith('hy2://'));
const hy2 = parse(hy2link);
assert.equal(decodeURIComponent(hy2.username), 'p:@ +/');
assert.equal(hy2.searchParams.get('obfs-password'), 'mix &');
assert.equal(hy2.searchParams.get('insecure'), '1');
assert.throws(() => context.share.link(inbound('hysteria2', {users:[{password:'x'}],obfs:{type:'gecko',password:'x'}}), 'example.net'), /salamander/);

const tuic = parse(context.share.link(inbound('tuic', {users:[{uuid:'uuid',password:'p:@/'}],congestion_control:'bbr',tls}), 'example.net'));
assert.equal(decodeURIComponent(tuic.username), 'uuid');
assert.equal(decodeURIComponent(tuic.password), 'p:@/');
assert.equal(tuic.searchParams.get('congestion_control'), 'bbr');

const vless = parse(context.share.link(inbound('vless', {users:[{uuid:'abc',flow:'xtls-rprx-vision'}],transport:{type:'ws',path:'/path?x',headers:{Host:'ws.example'}},tls}), 'example.net'));
assert.equal(vless.searchParams.get('type'), 'ws');
assert.equal(vless.searchParams.get('host'), 'ws.example');
assert.equal(vless.searchParams.get('sni'), 'example.com');
assert.equal(vless.searchParams.get('flow'), 'xtls-rprx-vision');
const vlessFp = parse(context.share.link(inbound('vless', {users:[{uuid:'abc'}],tls}), 'example.net', 0, false, 'chrome'));
assert.equal(vlessFp.searchParams.get('fp'), 'chrome');
const anytlsFp = parse(context.share.link(inbound('anytls', {users:[{password:'x'}],tls}), 'example.net', 0, false, 'firefox'));
assert.equal(anytlsFp.searchParams.get('fp'), 'firefox');
assert.throws(() => context.share.link(hy2in, 'example.net', 0, false, 'chrome'), /不支持/);

const vmess = context.share.link(inbound('vmess', {users:[{uuid:'uuid',alterId:2}],transport:{type:'grpc',service_name:'svc'},tls}), 'example.net', 0, false, 'safari');
const vmessData = JSON.parse(Buffer.from(vmess.substring(8), 'base64').toString('utf8'));
assert.equal(vmessData.path, 'svc');
assert.equal(vmessData.aid, '2');
assert.equal(vmessData.ps, '节点 名称');
assert.equal(vmessData.fp, 'safari');
assert.throws(() => context.share.link(inbound('vmess', {users:[{uuid:'x'}],tls}), 'example.net', 0, true), /客户端手动设置/);

const ss = context.share.link(inbound('shadowsocks', {method:'aes-128-gcm',password:'p:@'}), 'example.net');
assert.equal(Buffer.from(ss.slice(5).split('@')[0], 'base64url').toString(), 'aes-128-gcm:p:@');
const socks = parse(context.share.link(inbound('socks',{users:[{username:'name@',password:'p:!'}]}),'example.net'));
assert.equal(decodeURIComponent(socks.username), 'name@');
assert.equal(decodeURIComponent(socks.password), 'p:!');
assert.throws(() => context.share.link(hy2in, 'https://example.net'), /服务器/);
console.log('NekoBox-compatible share link tests passed');
