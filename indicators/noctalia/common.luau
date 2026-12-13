--!nonstrict
-- Общие хелперы индикатора Tasky: форматирование, адреса, поиск бинаря и
-- управление сервером, запущенным этим плагином (PID хранится в pluginDataDir,
-- поэтому остановка не задевает сервер, запущенный вручную).
-- Модуль подключается через require("./common.luau") из всех entry-скриптов.

local M = {}

local DEFAULT_HTTP_ADDR = "127.0.0.1:9110"
local TITLE_MAX = 16

-- fmtDur повторяет fmtDur из TUI: «1ч 05м» / «45м 12с» / «10с».
function M.fmtDur(seconds)
  seconds = math.max(0, math.floor(tonumber(seconds) or 0))
  local h = math.floor(seconds / 3600)
  local m = math.floor((seconds % 3600) / 60)
  local s = seconds % 60
  if h > 0 then
    return `{h}ч {m}м`
  end
  if m > 0 then
    return `{m}м {s}с`
  end
  return `{s}с`
end

-- truncate обрезает по символам (корректно для эмодзи) и добавляет «…».
function M.truncate(text, max)
  local s = tostring(text)
  local len = utf8.len(s) or #s
  if len <= max then
    return s
  end
  local chars = {}
  local n = 0
  for _, cp in utf8.codes(s) do
    if n >= max - 1 then
      break
    end
    chars[#chars + 1] = utf8.char(cp)
    n += 1
  end
  return table.concat(chars) .. "…"
end

-- httpAddr читает TASKY_HTTP_ADDR при каждом опросе, как GNOME-расширение:
-- переменная может появиться в окружении оболочки без перезапуска плагина.
function M.httpAddr()
  local raw = noctalia.getenv("TASKY_HTTP_ADDR")
  if not raw or raw == "" then
    raw = DEFAULT_HTTP_ADDR
  end
  raw = raw:gsub("^https?://", "")
  raw = raw:gsub("/+$", "")
  if raw == "" then
    raw = DEFAULT_HTTP_ADDR
  end
  return raw
end

function M.statusURL()
  return "http://" .. M.httpAddr() .. "/status"
end

function M.browserURL()
  return "http://" .. M.httpAddr()
end

-- socketPath: явный TASKY_SOCKET или <TASKY_HOME>/tasky.sock; nil — дефолт.
function M.socketPath()
  local s = noctalia.getenv("TASKY_SOCKET")
  if s and s ~= "" then
    return s
  end
  local home = noctalia.getenv("TASKY_HOME")
  if home and home ~= "" then
    return home:gsub("/+$", "") .. "/tasky.sock"
  end
  return nil
end

-- taskyBin сначала пробует PATH, затем штатные места установки (у оболочки
-- PATH обычно урезан и ~/.local/bin там отсутствует).
function M.taskyBin()
  if noctalia.commandExists("tasky") then
    return "tasky"
  end
  local candidates = {
    noctalia.expandPath("~/.local/bin/tasky"),
    "/usr/local/bin/tasky",
    noctalia.expandPath("~/go/bin/tasky"),
  }
  local gopath = noctalia.getenv("GOPATH")
  if gopath and gopath ~= "" then
    candidates[#candidates + 1] = gopath:gsub("/+$", "") .. "/bin/tasky"
  end
  candidates[#candidates + 1] = "/usr/bin/tasky"
  for _, p in ipairs(candidates) do
    if noctalia.fileExists(p) then
      return p
    end
  end
  return nil
end

function M.pidPath()
  local dir = noctalia.pluginDataDir()
  if not dir then
    return nil
  end
  return dir .. "/tasky-serve.pid"
end

local function pidMatchesTasky(pid)
  local cmdline = noctalia.readFile("/proc/" .. pid .. "/cmdline")
  if not cmdline then
    return false
  end
  return cmdline:find("tasky", 1, true) ~= nil
    and cmdline:find("serve", 1, true) ~= nil
end

local function shellQuote(s)
  return "'" .. tostring(s):gsub("'", "'\\''") .. "'"
end

-- owned — true только если PID-файл указывает на живой tasky serve.
function M.owned()
  local path = M.pidPath()
  if not path then
    return false
  end
  local raw = noctalia.readFile(path)
  local pid = raw and tostring(raw):match("%d+")
  if not pid then
    return false
  end
  if not pidMatchesTasky(pid) then
    noctalia.removeFile(path) -- устаревший PID
    return false
  end
  return true
end

-- startServer запускает `tasky serve` отвязанным процессом и запоминает PID.
function M.startServer()
  if M.owned() then
    return true
  end
  local bin = M.taskyBin()
  local path = M.pidPath()
  if not bin or not path then
    return false
  end

  local argv = { bin, "serve" }
  if noctalia.getenv("TASKY_HTTP_ADDR") then
    argv[#argv + 1] = "--http-addr"
    argv[#argv + 1] = M.httpAddr()
  end
  local sock = M.socketPath()
  if sock then
    argv[#argv + 1] = "--socket"
    argv[#argv + 1] = sock
  end

  local parts = {}
  for _, a in ipairs(argv) do
    parts[#parts + 1] = shellQuote(a)
  end
  local cmd = "nohup " .. table.concat(parts, " ")
    .. " </dev/null >/dev/null 2>&1 & echo $! > " .. shellQuote(path)
  return noctalia.runAsync({ "/bin/sh", "-c", cmd })
end

-- stopServer останавливает только процесс, запущенный этим плагином.
function M.stopServer()
  local path = M.pidPath()
  if not path then
    return false
  end
  local raw = noctalia.readFile(path)
  local pid = raw and tostring(raw):match("%d+")
  if not pid or not pidMatchesTasky(pid) then
    noctalia.removeFile(path)
    return false
  end
  local ok = noctalia.runAsync({ "kill", "-TERM", pid })
  noctalia.removeFile(path)
  return ok
end

return M
