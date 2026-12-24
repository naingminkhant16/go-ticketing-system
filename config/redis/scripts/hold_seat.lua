
-- KEYS[1] = user active hold key
--
-- ARGV[1] = proposed hold_id
-- ARGV[2] = event_day_id
-- ARGV[3] = TTL seconds
-- ARGV[4] = seat key prefix
-- ARGV[5...] = seat IDs

local activeHoldKey = KEYS[1]

local proposedHoldID = ARGV[1]
local eventDayID = ARGV[2]
local ttl = tonumber(ARGV[3])
local seatPrefix = ARGV[4]

-- Validate TTL
if not ttl or ttl <= 0 then
    return redis.error_reply("INVALID_TTL")
end

-- Get existing hold ID or create a new one
local holdID = redis.call("GET", activeHoldKey)

if not holdID then
    holdID = proposedHoldID
end

local seatsKey =
"event_day:{" .. eventDayID .. "}:hold:" .. holdID .. ":seats"

-- Check all requested seats before modifying anything
for i = 5, #ARGV do
    local seatID = ARGV[i]
    local seatKey = seatPrefix .. seatID .. ":hold"

    local existingHold = redis.call("GET", seatKey)

    if existingHold and existingHold ~= holdID then
        return redis.error_reply("SEAT_UNAVAILABLE:" .. seatID)
    end
end

-- Set the new seats
for i = 5, #ARGV do
    local seatID = ARGV[i]
    local seatKey = seatPrefix .. seatID .. ":hold"

    redis.call("SET", seatKey, holdID, "EX", ttl)
    redis.call("SADD", seatsKey, seatID)
end

-- Refresh TTL for ALL seats in this hold
local existingSeats = redis.call("SMEMBERS", seatsKey)

for _, seatID in ipairs(existingSeats) do
    local seatKey = seatPrefix .. seatID .. ":hold"

    -- Only refresh keys still owned by this hold
    if redis.call("GET", seatKey) == holdID then
        redis.call("EXPIRE", seatKey, ttl)
    end
end

-- Save mapping
redis.call("EXPIRE", seatsKey, ttl)

-- Save user's active hold
redis.call("SET", activeHoldKey, holdID, "EX", ttl)

return holdID
