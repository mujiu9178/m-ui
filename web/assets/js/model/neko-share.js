// Link fields follow NekoBoxForAndroid's protocol-specific URI parsers.
const NekoShare = {
    supported: ['vmess', 'vless', 'trojan', 'shadowsocks', 'hysteria', 'hysteria2', 'tuic', 'anytls', 'socks', 'http', 'mixed'],

    users(inbound) {
        const settings = JSON.parse(inbound.settings || '{}');
        if (inbound.protocol === 'shadowsocks') return [{name: '默认用户'}];
        const users = settings.users || [];
        if (users.length === 0 && ['socks', 'http', 'mixed'].includes(inbound.protocol)) return [{name: '无认证'}];
        return users;
    },

    link(inbound, address, userIndex = 0, insecure = false, fingerprint = '') {
        const settings = JSON.parse(inbound.settings || '{}');
        const users = this.users(inbound);
        const user = users[userIndex];
        if (!user) throw new Error('请选择有效用户');
        let host = (address || '').trim().replace(/^\[|\]$/g, '');
        if (!host || /[\s/@?#]/.test(host)) throw new Error('请输入客户端可访问的服务器 IP 或域名');
        const authority = host.includes(':') ? `[${host}]` : host;
        try { new URL(`http://${authority}:${inbound.port}/`); } catch (_) { throw new Error('服务器地址或端口无效'); }
        const tag = [inbound.remark || inbound.protocol, user.name || user.username].filter(Boolean).join(' - ');
        const fragment = '#' + encodeURIComponent(tag);
        const tls = settings.tls || {};
        const tlsEnabled = !!tls.enabled || ['trojan','hysteria','hysteria2','tuic','anytls'].includes(inbound.protocol);
        if (tls.reality && tls.reality.enabled) throw new Error('Reality 分享需要公钥等客户端参数，请手动配置');
        const params = new URLSearchParams();
        const sni = tls.server_name || '';
        const alpn = Array.isArray(tls.alpn) ? tls.alpn.join(',') : (tls.alpn || '');
        const userinfo = value => encodeURIComponent(value);
        const url = (scheme, auth) => `${scheme}://${auth ? auth + '@' : ''}${authority}:${inbound.port}/${params.toString() ? '?' + params.toString() : ''}${fragment}`;
        const transport = settings.transport || {};
        const protocol = inbound.protocol;

        if (fingerprint && (!tlsEnabled || !['vmess','vless','trojan','anytls'].includes(protocol))) {
            throw new Error('NekoBox 不支持通过此协议分享链接设置 uTLS 指纹');
        }

        if (['vmess','vless','trojan'].includes(protocol)) {
            const type = transport.type || 'tcp';
            if (!['tcp','ws','http','grpc','httpupgrade'].includes(type)) throw new Error('此传输方式尚不能生成可靠的 NekoBox 分享链接');
            const headers = transport.headers || {};
            const otherHeaders = Object.keys(headers).filter(key => key.toLowerCase() !== 'host');
            if (otherHeaders.length) throw new Error('自定义传输请求头无法完整写入分享链接');
            const headerHost = Object.keys(headers).find(key => key.toLowerCase() === 'host');
            let transportHost = headerHost ? headers[headerHost] : (transport.host || '');
            if (Array.isArray(transportHost)) {
                if (transportHost.length > 1) throw new Error('多个传输 Host 暂不支持分享');
                transportHost = transportHost[0] || '';
            }
            if (protocol === 'vmess') {
                if (!user.uuid) throw new Error('用户 UUID 为空');
                if (insecure) throw new Error('NekoBox 的 VMess 二维码格式不能携带跳过证书验证，请导入后在客户端手动设置');
                if (transport.max_early_data || transport.early_data_header_name) throw new Error('VMess 早期数据参数无法完整写入二维码');
                const json = {v:'2', ps:tag, add:host, port:String(inbound.port), id:user.uuid, aid:String(user.alterId || 0), scy:'auto', net:type, type:'none', host:transportHost, path:type === 'grpc' ? (transport.service_name || '') : (transport.path || ''), tls:tlsEnabled ? 'tls' : '', sni, alpn, fp:fingerprint};
                return 'vmess://' + base64(JSON.stringify(json));
            }
            const credential = protocol === 'vless' ? user.uuid : user.password;
            if (!credential) throw new Error('用户凭据为空');
            params.set('type', type);
            params.set('security', tlsEnabled ? 'tls' : 'none');
            if (sni) params.set('sni', sni);
            if (alpn) params.set('alpn', alpn);
            if (insecure && tlsEnabled) params.set('allowInsecure', '1');
            if (fingerprint) params.set('fp', fingerprint);
            if (transportHost) params.set('host', transportHost);
            if (transport.path) params.set('path', transport.path);
            if (transport.service_name) params.set('serviceName', transport.service_name);
            if (transport.max_early_data) params.set('ed', String(transport.max_early_data));
            if (transport.early_data_header_name) params.set('eh', transport.early_data_header_name);
            if (user.flow) params.set('flow', user.flow);
            return url(protocol, userinfo(credential));
        }
        if (protocol === 'shadowsocks') {
            if ((settings.users || []).length || (settings.destinations || []).length) throw new Error('Shadowsocks 多用户配置暂不能可靠生成分享链接');
            if (!settings.method || !settings.password) throw new Error('Shadowsocks 加密方式或密码为空');
            return `ss://${safeBase64(settings.method + ':' + settings.password)}@${authority}:${inbound.port}${fragment}`;
        }
        if (protocol === 'socks' || protocol === 'http' || protocol === 'mixed') {
            if (tlsEnabled && protocol !== 'http') throw new Error('此 SOCKS TLS 配置不能通过分享链接表达');
            if (tlsEnabled && insecure) throw new Error('NekoBox HTTP 链接不支持跳过证书验证，请在客户端手动设置');
            const auth = user.username ? userinfo(user.username) + ':' + userinfo(user.password || '') : '';
            if (sni) params.set('sni', sni);
            return url(protocol === 'http' ? (tlsEnabled ? 'https' : 'http') : 'socks5', auth);
        }
        if (protocol === 'hysteria') {
            if (!user.auth_str || user.auth) throw new Error('Hysteria Base64 auth 暂不能可靠生成分享链接，请使用 auth_str');
            const mbps = (value, fallback) => {
                if (fallback) return Number(fallback);
                const match = /^\s*(\d+)\s*(bps|Bps|Kbps|KBps|Mbps|MBps|Gbps|GBps|Tbps|TBps)\s*$/.exec(value || '');
                if (!match) throw new Error('Hysteria 带宽格式无效');
                const factor = {bps:1,Bps:8,Kbps:1000,KBps:8000,Mbps:1000000,MBps:8000000,Gbps:1000000000,GBps:8000000000,Tbps:1000000000000,TBps:8000000000000}[match[2]];
                const result = Number(match[1]) * factor / 1000000;
                if (!Number.isSafeInteger(result) || result <= 0) throw new Error('NekoBox Hysteria 带宽必须为正整数 Mbps');
                return result;
            };
            params.set('auth', user.auth_str);
            params.set('upmbps', String(mbps(settings.up, settings.up_mbps)));
            params.set('downmbps', String(mbps(settings.down, settings.down_mbps)));
            if (sni) params.set('peer', sni);
            if (alpn) params.set('alpn', alpn);
            if (insecure) params.set('insecure', '1');
            if (settings.obfs) { params.set('obfs', 'xplus'); params.set('obfsParam', settings.obfs); }
            return url('hysteria', '');
        }
        if (protocol === 'hysteria2' || protocol === 'anytls') {
            if (!user.password) throw new Error('用户密码为空');
            if (protocol === 'anytls' && alpn) throw new Error('NekoBox AnyTLS 链接不包含 ALPN，请在客户端手动配置');
            if (protocol === 'hysteria2' && alpn && !alpn.split(',').includes('h3')) throw new Error('NekoBox Hysteria2 使用 h3 ALPN，此入站的 ALPN 不兼容');
            if (sni) params.set('sni', sni);
            if (insecure) params.set('insecure', '1');
            if (fingerprint) params.set('fp', fingerprint);
            if (protocol === 'hysteria2' && settings.obfs && settings.obfs.type) {
                if (settings.obfs.type !== 'salamander') throw new Error('当前 NekoBox 链接解析仅支持 salamander 混淆');
                if (!settings.obfs.password) throw new Error('混淆密码为空');
                params.set('obfs', 'salamander'); params.set('obfs-password', settings.obfs.password);
            }
            return url(protocol === 'hysteria2' ? 'hy2' : 'anytls', userinfo(user.password));
        }
        if (protocol === 'tuic') {
            if (!user.uuid || !user.password) throw new Error('TUIC 用户 UUID 或密码为空');
            if (sni) params.set('sni', sni);
            if (alpn) params.set('alpn', alpn);
            if (settings.congestion_control) params.set('congestion_control', settings.congestion_control);
            if (insecure) params.set('allow_insecure', '1');
            return url('tuic', userinfo(user.uuid) + ':' + userinfo(user.password));
        }
        throw new Error('该协议暂不支持生成 NekoBox 分享链接');
    }
};
