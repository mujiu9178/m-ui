#!/usr/bin/env bash
set -euo pipefail

APP_NAME="mj-ui"
APP_DIR="/usr/local/${APP_NAME}"
CONFIG_DIR="/etc/${APP_NAME}"
REPOSITORY="${MJ_UI_REPOSITORY:-}"

[[ ${EUID:-$(id -u)} -eq 0 ]] || { echo "必须使用 root 用户运行此脚本"; exit 1; }
[[ "$REPOSITORY" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] || { echo "请通过 MJ_UI_REPOSITORY 指定自己的 GitHub 仓库，格式为 用户名/仓库名"; exit 1; }

case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "不支持的 CPU 架构: $(uname -m)"; exit 1 ;;
esac

install_base() {
  if command -v apt-get >/dev/null; then
    apt-get update && apt-get install -y curl tar openssl ca-certificates
  elif command -v dnf >/dev/null; then
    dnf install -y curl tar openssl ca-certificates
  elif command -v yum >/dev/null; then
    yum install -y curl tar openssl ca-certificates
  else
    echo "请先安装 curl、tar 和 openssl"; exit 1
  fi
}

server_ip() {
  local ip
  ip="$(curl -4fsS --max-time 5 https://api.ipify.org 2>/dev/null || true)"
  if [[ -z "$ip" ]]; then ip="$(hostname -I 2>/dev/null | awk '{print $1}')"; fi
  [[ -n "$ip" ]] || { echo "无法确定服务器 IP，无法生成证书"; exit 1; }
  printf '%s' "$ip"
}

create_certificate() {
  mkdir -p -m 700 "$CONFIG_DIR"
  local ip
  ip="$(server_ip)"
  if [[ -s "$CONFIG_DIR/tls.crt" && -s "$CONFIG_DIR/tls.key" ]]; then return; fi
  openssl req -x509 -nodes -newkey rsa:2048 -sha256 -days 3650 \
    -keyout "$CONFIG_DIR/tls.key" -out "$CONFIG_DIR/tls.crt" \
    -subj "/CN=${ip}" -addext "subjectAltName=IP:${ip}"
  chmod 600 "$CONFIG_DIR/tls.key"; chmod 644 "$CONFIG_DIR/tls.crt"
  echo "已生成自签名证书：$CONFIG_DIR/tls.crt（CN/SAN IP：$ip）"
}

download_panel() {
  local version="${1:-}" archive
  if [[ -z "$version" ]]; then
    version="$(curl -fsSL "https://api.github.com/repos/${REPOSITORY}/releases/latest" | sed -nE 's/.*"tag_name"[[:space:]]*:[[:space:]]*"([^"]+)".*/\1/p' | head -n1)"
  fi
  [[ -n "$version" ]] || { echo "无法取得 ${APP_NAME} 的发布版本"; exit 1; }
  archive="/tmp/${APP_NAME}-linux-${arch}.tar.gz"
  curl -fL "https://github.com/${REPOSITORY}/releases/download/${version}/${APP_NAME}-linux-${arch}.tar.gz" -o "$archive"
  systemctl stop "$APP_NAME" 2>/dev/null || true
  rm -rf "$APP_DIR"
  tar -xzf "$archive" -C /usr/local; rm -f "$archive"
  [[ -x "$APP_DIR/$APP_NAME" ]] || { echo "发布包缺少 $APP_DIR/$APP_NAME"; exit 1; }
}

install_sing_box() {
  local version archive url tmp binary
  version="$(curl -fsSL https://api.github.com/repos/SagerNet/sing-box/releases/latest | sed -nE 's/.*"tag_name"[[:space:]]*:[[:space:]]*"([^"]+)".*/\1/p' | head -n1)"
  [[ -n "$version" ]] || { echo "无法取得 sing-box 的发布版本"; exit 1; }
  archive="sing-box-${version#v}-linux-${arch}.tar.gz"
  url="https://github.com/SagerNet/sing-box/releases/download/${version}/${archive}"
  tmp="$(mktemp -d)"; curl -fL "$url" -o "$tmp/$archive"; tar -xzf "$tmp/$archive" -C "$tmp"
  binary="$(find "$tmp" -type f -name sing-box -print -quit)"
  [[ -n "$binary" ]] || { echo "sing-box 压缩包不含可执行文件"; exit 1; }
  install -Dm755 "$binary" "$APP_DIR/bin/sing-box"; rm -rf "$tmp"
}

configure_panel() {
  local user password port
  if [[ -f "$CONFIG_DIR/mj-ui.db" ]]; then
    echo "检测到已有面板数据库，保留原账户、端口及证书设置。"
    return
  fi
  user="${MJ_UI_USERNAME:-admin}"
  password="${MJ_UI_PASSWORD:-$(openssl rand -base64 18 | tr -d '/+=\n' | cut -c1-18)}"
  port="${MJ_UI_PORT:-54321}"
  "$APP_DIR/$APP_NAME" setting -username "$user" -password "$password" -port "$port" \
    -cert "$CONFIG_DIR/tls.crt" -key "$CONFIG_DIR/tls.key"
  echo "面板地址：https://$(server_ip):${port}/"; echo "用户名：${user}"; echo "密码：${password}"
}

install_base; create_certificate; download_panel "${1:-}"; install_sing_box
install -Dm644 "$APP_DIR/mj-ui.service" /etc/systemd/system/mj-ui.service
install -Dm755 "$APP_DIR/mj-ui.sh" /usr/bin/mj-ui
configure_panel; systemctl daemon-reload; systemctl enable --now mj-ui
echo "${APP_NAME} 安装完成。"
