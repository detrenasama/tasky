--!nonstrict
-- Бар-виджет Tasky: «запущенная подзадача · время за сегодня», как в GNOME.
-- Клик открывает меню-панель плагина с деталями и управлением сервером.

local common = require("./common.luau")

barWidget.setGlyph("clock")

local function render()
  local st = noctalia.state.get("status")
  local today = "—"
  local running = nil
  if type(st) == "table" then
    today = common.fmtDur(st.today_seconds)
    if type(st.subtask) == "table" and type(st.subtask.title) == "string" then
      running = st.subtask.title
    end
  end

  local parts = {}
  if running then
    parts[#parts + 1] = common.truncate(running, 16)
  end
  parts[#parts + 1] = today
  barWidget.setText(table.concat(parts, " · "))

  if type(st) == "table" then
    local rows = {}
    if running then
      rows[#rows + 1] = { "Сейчас", running }
    end
    rows[#rows + 1] = { "За сегодня", today }
    barWidget.setTooltip(rows)
  else
    barWidget.setTooltip("Tasky: сервер не запущен — откройте меню и нажмите «Запустить сервер»")
  end
end

noctalia.state.watch("status", render)
noctalia.state.watch("reachable", render)

function update()
  noctalia.setUpdateInterval(1000)
  render()
end

function onClick()
  noctalia.togglePanel("detrenasama/tasky:panel")
end

render()
