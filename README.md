# m-ui

m-ui 是基于 sing-box 的轻量级入站管理面板，项目地址：[mujiu9178/m-ui](https://github.com/mujiu9178/m-ui)。

## 一键安装

在支持 systemd 的 Linux 服务器上，以 root 用户在 SSH 终端运行：

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/mujiu9178/m-ui/main/install.sh)
```

安装向导会询问面板用户名和端口。分别直接回车使用默认用户名 `admin` 和默认端口 `54321`；密码由安装器随机生成并在安装完成时显示。请保存密码并放行选择的端口。

面板证书和数据库位于 `/etc/m-ui`，程序位于 `/usr/local/m-ui`，运行 `m-ui status` 查看服务状态。自签名证书不会被浏览器或客户端自动信任。

节点监听 IP 留空时，带认证的代理协议默认使用本机可绑定的公网 IPv4；如果服务器通过 NAT 接入且公网 IP 不在网卡上，则监听 `0.0.0.0`。升级后，原先留空的此类节点可能从仅本机访问变为公网可访问，请检查账户密码和防火墙。没有有效用户名、密码的 SOCKS、HTTP、Mixed 以及转发类入站留空时仍仅监听 `127.0.0.1`；手动填写的监听 IP 不受影响。

同名 m-ui 升级会保留已有面板数据库和设置。为保护旧数据，检测到旧版 `mj-ui` 安装时脚本会停止，不会自动覆盖或迁移旧服务。旧版数据请先备份，再单独处理迁移。

非交互运行必须显式设置 `M_UI_USERNAME` 和 `M_UI_PORT`；也可设置 `M_UI_PASSWORD` 和 `M_UI_REPOSITORY`。发布包从本项目 Release 下载，sing-box 内核从官方 Release 下载。

Hysteria2 的上、下行速率需要同时填写，单位为 Mbps；均留空时面板设置 `ignore_client_bandwidth`，由服务器要求使用 BBR。设置速率后则要求使用 Hysteria CC，实际拥塞控制还取决于客户端支持。编辑并保存旧节点时也会按此规则更新配置。

侧栏的「本机 DNS」可查看并修改 systemd-resolved 的全局 DNS，预置 Google 和 Cloudflare 地址供选择；必须点击保存才会生效。此功能仅支持运行中的 systemd-resolved 且 `/etc/resolv.conf` 指向其配置的系统。各网络接口单独设置的 DNS 可能同时生效；其他系统的 DNS 配置不会被覆盖。

## 构建

```bash
CGO_ENABLED=0 go build -o m-ui .
go test ./...
```

Linux 发布包分别命名为 `m-ui-linux-amd64.tar.gz`、`m-ui-linux-arm64.tar.gz`，包内目录为 `m-ui/`，包含程序、`m-ui.service` 和 `m-ui.sh`。

## 当前限制

- 每用户流量统计、限额和到期限制尚未完成，请勿依赖其限制用户。
- 部分高级传输配置无法通过 NekoBox 分享链接完整表达；面板会给出提示。
- sing-box 自签证书需要在客户端手动信任或明确选择跳过验证。

本项目基于 [FranzKafkaYu/x-ui](https://github.com/FranzKafkaYu/x-ui)，遵循仓库中的 GPL-3.0 许可证。
