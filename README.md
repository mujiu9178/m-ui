# mj-ui

`mj-ui` 是一个使用 **sing-box** 内核的轻量级入站管理面板。它不再捆绑或调用 Xray。

## 特性

- 生成并运行标准 sing-box JSON 配置；面板设置中的模板会作为最终配置的基础。
- 入站可选择 sing-box 协议：direct、mixed、socks、http、shadowsocks、vmess、vless、trojan、hysteria、hysteria2、shadowtls、tuic、anytls。
- 每种入站提供协议级 JSON 编辑器，以跟随 sing-box 的新字段；面板保留 `type`、`tag`、`listen`、`listen_port` 的控制权。
- Trojan、Hysteria、Hysteria2、TUIC、AnyTLS 在没有显式 `tls` 配置时，自动使用 `/etc/mj-ui/tls.crt` 和 `/etc/mj-ui/tls.key`。
- 安装器会创建含当前服务器 IP 的 CN 与 IP SAN 的自签名证书，并让面板默认以 HTTPS 启动。

## 构建

需要 Go 1.16 或更高版本：

```bash
go build -o mj-ui .
go test ./...
```

发布 Linux 包时，归档根目录应为 `mj-ui/`，其中包含 `mj-ui`、`mj-ui.service`、`mj-ui.sh` 和 `bin/`。安装脚本期望 GitHub release 文件名为 `mj-ui-linux-amd64.tar.gz` 或 `mj-ui-linux-arm64.tar.gz`。

## 安装

上传源码和 release 后，将下面地址与仓库名替换为你自己的：

```bash
MJ_UI_REPOSITORY=你的用户名/你的仓库名 bash <(curl -fsSL https://raw.githubusercontent.com/你的用户名/你的仓库名/main/install.sh)
```

必须设置 `MJ_UI_REPOSITORY`；还可设置 `MJ_UI_USERNAME`、`MJ_UI_PASSWORD`、`MJ_UI_PORT`。

浏览器会提示自签名证书不受信任；这是预期现象。生产环境建议在面板设置中替换为受信任证书。
