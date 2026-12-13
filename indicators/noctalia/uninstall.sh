#!/usr/bin/env bash
# Удаляет индикатор Tasky для Noctalia.
set -euo pipefail

ID="detrenasama/tasky"
DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
PLUGIN_DIR="$DATA_HOME/noctalia/plugins/tasky"

if command -v noctalia >/dev/null 2>&1; then
    noctalia msg plugins disable "$ID" >/dev/null 2>&1 || true
fi
rm -rf "$PLUGIN_DIR"
echo "Плагин удалён: $PLUGIN_DIR (уберите виджет из панели в Settings → Bar → Bar Widgets)"
