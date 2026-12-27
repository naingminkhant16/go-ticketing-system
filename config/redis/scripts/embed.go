package scripts

import _ "embed"

//go:embed hold_seat.lua
var HoldSeatScript string

//go:embed active_held_seats.lua
var ActiveHeldSeatsScript string
