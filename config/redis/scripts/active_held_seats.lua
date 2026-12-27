-- ARGV[1] = event_day:{100}:seat:*

local cursor = "0"
local result = {}

repeat
    local res = redis.call("SCAN", cursor, "MATCH", ARGV[1], "COUNT", 100)
    cursor = res[1]
    local keys = res[2]

    if #keys > 0 then
        for _, key in ipairs(keys) do
            local value = redis.call("GET", key)
            local ttl = redis.call("PTTL", key)

            local expireAt = -1

            if ttl > 0 then
                local time = redis.call("TIME")
                local nowMs = time[1] * 1000 + math.floor(time[2] / 1000)
                expireAt = nowMs + ttl
            end

            table.insert(result, {
                key,
                value,
                ttl,
                expireAt
            })
        end
    end
until cursor == "0"

return result