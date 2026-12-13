# Tasky Noctalia indicator

Индикатор [Tasky](https://github.com/detrenasama/tasky) в панели
[Noctalia](https://noctalia.dev): показывает «время за сегодня» и название
запущенной подзадачи (до 16 символов). Клик открывает меню с деталями,
запуском/остановкой сервера Tasky и ссылкой на веб-интерфейс.

Плагин написан на Luau (нативный формат плагинов Noctalia, API 24). Работает
на Noctalia ≥ 5.0.0-beta.9 (проверено на 5.5.0).

## Требования

- Noctalia Shell ≥ 5.0.0-beta.9
- Установленный `tasky` — плагин ищет его в `PATH`, затем в
  `~/.local/bin/tasky`, `/usr/local/bin/tasky`, `~/go/bin/tasky`,
  `$GOPATH/bin/tasky`, `/usr/bin/tasky`.
  ```sh
  tasky serve   # либо нажмите «Запустить сервер» в меню индикатора
  ```

## Установка

```sh
cd indicators/noctalia
./install.sh
```

Скрипт копирует плагин в `$XDG_DATA_HOME/noctalia/plugins/tasky/`
(по умолчанию `~/.local/share/noctalia/plugins/tasky/`) и включает его командой
`noctalia msg plugins enable detrenasama/tasky`. Kopия в data-каталоге —
источник с наивысшим приоритетом, поэтому она перекрывает остальные источники.

**После установки добавьте виджет в панель** — одно включение плагина
виджет в панель не добавляет:

- через GUI: Settings → Bar → Bar Widgets → Add → «Tasky Indicator»;
- либо в своём конфиге, например `~/.config/noctalia/tasky.toml`:
  ```toml
  [widget.tasky]
  type = "detrenasama/tasky:indicator"

  [bar.default]
  # ... добавьте tasky в нужную секцию:
  end = ["tasky"]
  ```

Luau-файлы hot-reloadятся при изменении; `plugin.toml` подхватывается после
`noctalia msg config-reload`.

## Меню индикатора

Левый клик открывает меню **по умолчанию** (привязка объявлена в манифесте как
`[widget.actions] left = "panel-toggle detrenasama/tasky:menu"`). Настраивать её
вручную не нужно; при желании пользователь может переопределить жест в
Settings → Bar → Widgets → Actions или в `[widget.<name>.actions]`.

Также меню можно открыть командой `noctalia msg panel-toggle detrenasama/tasky:menu`. Внутри:

- **Сейчас:** — название запущенной подзадачи полностью.
- **За сегодня:** — суммарное время за день.
- **Запустить сервер** — запускает `tasky serve` (недоступно, пока сервер уже
  отвечает — свой или внешний).
- **Остановить сервер** — останавливает **только** сервер, запущенный этим
  плагином (PID хранится в каталоге данных плагина); внешний не трогается.
- **Открыть в браузере** — открывает веб-интерфейс `http://<TASKY_HTTP_ADDR>`
  (по умолчанию `http://127.0.0.1:9110`) через `xdg-open`/`gio`.

Управление из скриптов (без открытия меню):

```sh
noctalia msg plugin detrenasama/tasky:menu all start   # запустить сервер
noctalia msg plugin detrenasama/tasky:menu all stop    # остановить свой сервер
noctalia msg plugin detrenasama/tasky:menu all open    # открыть веб-интерфейс
```

## Как это работает

- Фоновый `[[service]]` раз в секунду делает `GET /status` через `noctalia.http`
  и публикует результат через `noctalia.state`; виджет и панель только читают
  состояние и не делают своих запросов.
- Адрес — `TASKY_HTTP_ADDR` (по умолчанию `127.0.0.1:9110`, принимается и формат
  `http://host:port`). Сокет — `TASKY_SOCKET` / `TASKY_HOME/tasky.sock`.
  При запуске сервера плагин передаёт их как `--http-addr` / `--socket`.
- Ответ сервера — тот же JSON, что у `tasky status`:
  ```json
  {"today_seconds":3720,"subtask":{"id":6,"title":"Правки в README"}}
  ```
  Без запущенной подзадачи — `"subtask":null`; без сервера в панели «—».
- `export` в терминале до уже запущенной оболочки не дойдёт — задавайте
  переменные через `~/.config/environment.d/*.conf` или
  `systemctl --user import-environment VAR` и перезапускайте оболочку.

## Обновление

`tasky upgrade` обновляет файлы плагина из встроенных в бинарник копий, если
плагин установлен в data-каталог Noctalia (как и GNOME-расширение).

## Удаление

```sh
./uninstall.sh
```

## Разработка

- `plugin.toml` — манифест (три entry: `widget`, `service`, `panel`).
- `common.luau` — форматирование, адреса, поиск бинаря, управление сервером.
- Проверка манифеста без запущенной оболочки:
  ```sh
  noctalia plugins lint .
  ```
  Логи плагина — `~/.cache/noctalia/noctalia.log`.
