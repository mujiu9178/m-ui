#!/usr/bin/env bash
set -euo pipefail

APP_NAME="m-ui"
APP_DIR="/usr/local/m-ui"
CONFIG_DIR="/etc/m-ui"
REPOSITORY="${M_UI_REPOSITORY:-mujiu9178/m-ui}"

prompt_config() {
  local value
  if [[ -t 0 && -r /dev/tty ]]; then
    printf '\n欢迎使用 m-ui 安装向导\n'
    while true; do
      read -r -p '面板用户名 [默认 admin]：' value </dev/tty || return 1
      PANEL_USER="${value:-admin}"
      if [[ "$PANEL_USER" =~ ^[a-zA-Z0-9_.-]{1,64}$ ]]; then break; fi
      printf '用户名只能包含英文字母、数字、下划线、点和连字符，长度为 1–64。\n'
    done
    while true; do
      read -r -p '面板端口 [默认 54321]：' value </dev/tty || return 1
      PANEL_PORT="${value:-54321}"
      if [[ "$PANEL_PORT" =~ ^[0-9]{1,5}$ ]] && (( 10#$PANEL_PORT >= 1 && 10#$PANEL_PORT <= 65535 )); then
        PANEL_PORT=$((10#$PANEL_PORT))
        break
      fi
      printf '请输入 1–65535 之间的端口。\n'
    done
  else
    if [[ -z "${M_UI_USERNAME:-}" || -z "${M_UI_PORT:-}" ]]; then
      echo '没有交互终端。请在 SSH 终端执行安装，或同时设置 M_UI_USERNAME 和 M_UI_PORT。' >&2
      return 1
    fi
    PANEL_USER="$M_UI_USERNAME"
    PANEL_PORT="$M_UI_PORT"
    [[ "$PANEL_USER" =~ ^[a-zA-Z0-9_.-]{1,64}$ ]] || { echo '用户名格式无效' >&2; return 1; }
    [[ "$PANEL_PORT" =~ ^[0-9]{1,5}$ ]] && (( 10#$PANEL_PORT >= 1 && 10#$PANEL_PORT <= 65535 )) || { echo '端口无效' >&2; return 1; }
    PANEL_PORT=$((10#$PANEL_PORT))
  fi
}

install_base() {
  if command -v apt-get >/dev/null; then
    apt-get update && apt-get install -y curl tar openssl ca-certificates
  elif command -v dnf >/dev/null; then
    dnf install -y curl tar openssl ca-certificates
  elif command -v yum >/dev/null; then
    yum install -y curl tar openssl ca-certificates
  else
    echo '请先安装 curl、tar 和 openssl' >&2; return 1
  fi
}

server_ip() {
  local ip
  ip="$(curl -4fsS --max-time 5 https://api.ipify.org 2>/dev/null || true)"
  if [[ -z "$ip" ]]; then ip="$(hostname -I 2>/dev/null | awk '{print $1}')"; fi
  [[ -n "$ip" ]] || { echo '无法确定服务器 IP，无法生成证书' >&2; return 1; }
  printf '%s' "$ip"
}

create_certificate() {
  mkdir -p -m 700 "$CONFIG_DIR"
  if [[ -s "$CONFIG_DIR/tls.crt" && -s "$CONFIG_DIR/tls.key" ]]; then return; fi
  if [[ -e "$CONFIG_DIR/tls.crt" || -e "$CONFIG_DIR/tls.key" ]]; then
    echo '证书或私钥不完整，请先检查 /etc/m-ui；安装器不会覆盖现有文件。' >&2; return 1
  fi
  local ip
  ip="$(server_ip)"
  openssl req -x509 -nodes -newkey rsa:2048 -sha256 -days 3650 \
    -keyout "$CONFIG_DIR/tls.key" -out "$CONFIG_DIR/tls.crt" \
    -subj "/CN=${ip}" -addext "subjectAltName=IP:${ip}"
  chmod 600 "$CONFIG_DIR/tls.key"; chmod 644 "$CONFIG_DIR/tls.crt"
  echo "已生成自签名证书：$CONFIG_DIR/tls.crt（IP SAN：$ip）"
}

main() {
  [[ ${EUID:-$(id -u)} -eq 0 ]] || { echo '必须使用 root 用户运行此脚本' >&2; return 1; }
  [[ "$REPOSITORY" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] || { echo '仓库名格式无效' >&2; return 1; }
  case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) echo "不支持的 CPU 架构: $(uname -m)" >&2; return 1 ;;
  esac

  if [[ -e /etc/mj-ui/mj-ui.db || -e /usr/local/mj-ui/mj-ui ]]; then
    echo '检测到旧版 mj-ui 安装。为保护现有数据库和服务，安装器不会自动覆盖或迁移；请先备份并手动处理旧安装。' >&2
    return 1
  fi

  local fresh=true version archive core_version core_archive binary workdir password ip
  if [[ -f "$CONFIG_DIR/m-ui.db" ]]; then
    fresh=false
    echo '检测到现有 m-ui 数据库，升级时保留现有用户名、密码、端口和证书。'
  else
    prompt_config || return 1
  fi

  install_base
  version="${1:-}"
  if [[ -z "$version" ]]; then
    version="$(curl -fsSL "https://api.github.com/repos/${REPOSITORY}/releases/latest" | sed -nE 's/.*"tag_name"[[:space:]]*:[[:space:]]*"([^"]+)".*/\1/p' | head -n1)"
  fi
  [[ "$version" =~ ^[a-zA-Z0-9._-]+$ ]] || { echo '无法取得有效的面板版本' >&2; return 1; }
  workdir="$(mktemp -d /tmp/m-ui-install.XXXXXX)"
  trap 'if [[ -n "${workdir:-}" && "$workdir" == /tmp/m-ui-install.* && -d "$workdir" ]]; then rm -rf -- "$workdir"; fi' RETURN
  archive="m-ui-linux-${arch}.tar.gz"
  curl -fL "https://github.com/${REPOSITORY}/releases/download/${version}/${archive}" -o "$workdir/$archive"
  tar -xzf "$workdir/$archive" -C "$workdir"
  [[ -x "$workdir/m-ui/m-ui" && -f "$workdir/m-ui/m-ui.service" && -f "$workdir/m-ui/m-ui.sh" ]] || { echo '发布包不完整' >&2; return 1; }

  core_version="$(curl -fsSL https://api.github.com/repos/SagerNet/sing-box/releases/latest | sed -nE 's/.*"tag_name"[[:space:]]*:[[:space:]]*"([^"]+)".*/\1/p' | head -n1)"
  [[ "$core_version" =~ ^v[0-9][a-zA-Z0-9._-]*$ ]] || { echo '无法取得 sing-box 版本' >&2; return 1; }
  core_archive="sing-box-${core_version#v}-linux-${arch}.tar.gz"
  curl -fL "https://github.com/SagerNet/sing-box/releases/download/${core_version}/${core_archive}" -o "$workdir/$core_archive"
  tar -xzf "$workdir/$core_archive" -C "$workdir"
  binary="$workdir/sing-box-${core_version#v}-linux-${arch}/sing-box"
  [[ -f "$binary" ]] || { echo 'sing-box 压缩包不含可执行文件' >&2; return 1; }

  create_certificate
  systemctl stop m-ui 2>/dev/null || true
  mkdir -p "$APP_DIR/bin"
  install -m 755 "$workdir/m-ui/m-ui" "$APP_DIR/m-ui.new"
  mv -f "$APP_DIR/m-ui.new" "$APP_DIR/m-ui"
  install -m 755 "$binary" "$APP_DIR/bin/sing-box.new"
  mv -f "$APP_DIR/bin/sing-box.new" "$APP_DIR/bin/sing-box"
  install -m 644 "$workdir/m-ui/m-ui.service" /etc/systemd/system/m-ui.service
  install -m 755 "$workdir/m-ui/m-ui.sh" /usr/bin/m-ui

  if [[ "$fresh" == true ]]; then
    password="${M_UI_PASSWORD:-$(openssl rand -hex 18)}"
    "$APP_DIR/m-ui" setting -username "$PANEL_USER" -password "$password" -port "$PANEL_PORT" \
      -cert "$CONFIG_DIR/tls.crt" -key "$CONFIG_DIR/tls.key"
    ip="$(server_ip)"
    echo "面板地址：https://${ip}:${PANEL_PORT}/"
    echo "用户名：${PANEL_USER}"
    echo "密码：${password}"
  fi
  systemctl daemon-reload
  systemctl enable --now m-ui
  systemctl is-active --quiet m-ui || { echo '面板未能启动，请查看 journalctl -u m-ui' >&2; return 1; }
  echo "m-ui ${version} 安装完成。"
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
