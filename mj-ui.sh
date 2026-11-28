#!/usr/bin/env bash
set -euo pipefail

service=mj-ui
case "${1:-menu}" in
  start|stop|restart|status|enable|disable) systemctl "$1" "$service" ;;
  log) journalctl -u "$service" -e --no-pager ;;
  *)
    cat <<'EOF'
mj-ui 管理命令：
  mj-ui start|stop|restart|status
  mj-ui enable|disable
  mj-ui log
EOF
    ;;
esac
