--!nonstrict
-- Фоновый опрос статуса Tasky. Раз в секунду запрашивает GET /status сервера
-- `tasky serve` и публикует результат в общее состояние плагина; виджет и
-- панель читают его через noctalia.state, не делая своих запросов.

local common = require("./common.luau")

noctalia.setUpdateInterval(1000)

local pending = false

local function publish(data)
  -- false вместо nil: состояние плагина надёжнее обновлять обычным значением.
  noctalia.state.set("status", data or false)
  noctalia.state.set("reachable", data ~= nil)
  noctalia.state.set("owned", common.owned())
end

function update()
  if pending then
    return -- прошлый запрос ещё в полёте
  end
  pending = true
  noctalia.http({ url = common.statusURL() }, function(res)
    pending = false
    local data = nil
    if res.ok and res.status == 200 then
      local ok, parsed = pcall(noctalia.json.decode, res.body)
      if ok and type(parsed) == "table" then
        data = {
          today_seconds = tonumber(parsed.today_seconds) or 0,
        }
        if type(parsed.subtask) == "table" and type(parsed.subtask.title) == "string" then
          data.subtask = {
            id = parsed.subtask.id,
            title = parsed.subtask.title,
          }
        end
      end
    end
    publish(data)
  end)
end
