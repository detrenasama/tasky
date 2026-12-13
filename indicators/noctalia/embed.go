// Package noctalia содержит встроенные файлы плагина Noctalia, чтобы команда
// `tasky upgrade` могла обновить его на месте, если плагин уже установлен.
// На Windows эти файлы не используются, но безвредно встроены в бинарник.
package noctalia

import "embed"

// Files — встроенные файлы плагина (манифест и Luau-скрипты).
//
//go:embed plugin.toml widget.luau service.luau panel.luau common.luau
var Files embed.FS
