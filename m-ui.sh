#!/usr/bin/env bash
set -euo pipefail

service=m-ui
case "${1:-menu}" in
  start|stop|restart|status|enable|disable) systemctl "$1" "$service" ;;
  log) journalctl -u "$service" -e --no-pager ;;
  *)
    cat <<'EOF'
m-ui 管理命令：
  m-ui start|stop|restart|status
  m-ui enable|disable
  m-ui log
EOF
    ;;
esac
