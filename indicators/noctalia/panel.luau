--!nonstrict
-- Меню индикатора Tasky: детали статуса и управление сервером. Открывается
-- по клику по бар-виджету (или noctalia msg panel-toggle detrenasama/tasky:menu).

local common = require("./common.luau")

local opened = false

local function hint(reachable, owned)
  if reachable then
    if owned then
      return "Сервер запущен этим индикатором."
    end
    return "Сервер запущен внешним процессом — остановка недоступна."
  end
  if owned then
    return "Сервер запускается…"
  end
  if not common.taskyBin() then
    return "tasky не найден. Установите его и добавьте в PATH."
  end
  return "Сервер не запущен."
end

local function render()
  if not opened then
    return
  end

  local st = noctalia.state.get("status")
  local reachable = noctalia.state.get("reachable") == true
  local owned = noctalia.state.get("owned") == true
  local today = "—"
  local running = nil
  if type(st) == "table" then
    today = common.fmtDur(st.today_seconds)
    if type(st.subtask) == "table" and type(st.subtask.title) == "string" then
      running = st.subtask.title
    end
  end

  panel.render(ui.column({ gap = 10, align = "stretch", flexGrow = 1 }, {
    ui.row({ align = "center", justify = "space_between" }, {
      ui.label({ text = "Tasky", fontSize = 16, fontWeight = "bold", flexGrow = 1 }),
      ui.button({ glyph = "close", variant = "ghost", controlSize = "sm", onClick = "onCloseClicked" }),
    }),
    ui.label({
      text = running and ("Сейчас: " .. common.truncate(running, 42)) or "Сейчас: —",
      maxLines = 2,
    }),
    ui.label({ text = "За сегодня: " .. today }),
    ui.row({ gap = 8 }, {
      ui.button({
        text = "Запустить сервер",
        glyph = "player-play",
        enabled = not reachable and not owned and common.taskyBin() ~= nil,
        onClick = "onStart",
      }),
      ui.button({
        text = "Остановить сервер",
        glyph = "player-stop",
        enabled = reachable and owned,
        onClick = "onStop",
      }),
    }),
    ui.button({
      text = "Открыть в браузере",
      glyph = "external-link",
      enabled = reachable,
      onClick = "onOpenBrowser",
    }),
    ui.label({ text = hint(reachable, owned), color = "on_surface_variant", maxLines = 2 }),
  }))
end

noctalia.state.watch("status", render)
noctalia.state.watch("reachable", render)
noctalia.state.watch("owned", render)

function onOpen()
  opened = true
  render()
end

function onClose()
  opened = false
end

function onCloseClicked()
  panel.close()
end

function onStart()
  if common.startServer() then
    noctalia.state.set("owned", true)
    noctalia.notify("Tasky", "Сервер запускается…")
  else
    noctalia.notifyError("Tasky", "Не удалось запустить tasky serve")
  end
end

function onStop()
  if common.stopServer() then
    noctalia.state.set("owned", false)
    noctalia.state.set("reachable", false)
    noctalia.state.set("status", false)
    noctalia.notify("Tasky", "Сервер остановлен")
  else
    noctalia.notifyError("Tasky", "Не удалось остановить сервер")
  end
end

function onOpenBrowser()
  local url = common.browserURL()
  if noctalia.commandExists("xdg-open") then
    noctalia.runAsync({ "xdg-open", url })
  elseif noctalia.commandExists("gio") then
    noctalia.runAsync({ "gio", "open", url })
  else
    noctalia.notifyError("Tasky", "Не найден xdg-open или gio")
  end
end

-- Управление из скриптов: noctalia msg plugin detrenasama/tasky:menu all start
function onIpc(event, _payload)
  if event == "start" then
    onStart()
  elseif event == "stop" then
    onStop()
  elseif event == "open" then
    onOpenBrowser()
  end
end
