#!/usr/bin/env bash
# Установщик индикатора Tasky для Noctalia (Luau-плагин).
# Копирует плагин в локальный data-каталог и включает его.
set -euo pipefail

ID="detrenasama/tasky"
SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
PLUGIN_DIR="$DATA_HOME/noctalia/plugins/tasky"

echo "Tasky Noctalia indicator — установка"
echo

# 1. Noctalia
if ! command -v noctalia >/dev/null 2>&1; then
    echo "Ошибка: Noctalia не найден в PATH." >&2
    exit 1
fi
echo "Noctalia: $(noctalia --version 2>/dev/null | head -n 1)"

# 2. Сервер tasky (для HTTP /status)
if ! command -v tasky >/dev/null 2>&1 && [ ! -x "$HOME/.local/bin/tasky" ]; then
    echo "Предупреждение: tasky не найден — установите его (just install) и запустите «tasky serve»:"
    echo "                 https://github.com/detrenasama/tasky"
fi

# 3. Копирование плагина (drop-in source: имеет наивысший приоритет)
mkdir -p "$PLUGIN_DIR"
cp "$SRC_DIR/plugin.toml" \
   "$SRC_DIR/widget.luau" \
   "$SRC_DIR/service.luau" \
   "$SRC_DIR/panel.luau" \
   "$SRC_DIR/common.luau" \
   "$PLUGIN_DIR/"
echo "Плагин установлен: $PLUGIN_DIR"

# 4. Включение
if noctalia msg plugins enable "$ID" >/dev/null 2>&1; then
    echo "Плагин включён."
else
    echo "Не удалось включить плагин через IPC. Включите вручную:"
    echo "  noctalia msg plugins enable $ID"
fi

echo
echo "Последний шаг: добавьте виджет в панель."
echo "  Settings → Bar → Bar Widgets → Add → Tasky Indicator"
echo "  либо в своём конфиге, например ~/.config/noctalia/tasky.toml:"
echo "    [widget.tasky]"
echo "    type = \"$ID:indicator\""
echo "    # и добавьте tasky в нужную секцию [bar.<name>].start/center/end"
echo
echo "Готово. Индикатор покажет «—», пока не запущен «tasky serve»."
