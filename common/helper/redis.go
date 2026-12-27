package helper

import "fmt"

func GetBaseKey(eventDayId string) string {
	return fmt.Sprintf(
		"event_day:{%s}",
		eventDayId,
	)
}

func GetActiveHoldKey(eventDayId string, userId string) string {
	return fmt.Sprintf(
		"%s:user:%s:active_hold",
		GetBaseKey(eventDayId),
		userId,
	)
}

func GetSeatPrefix(eventDayId string) string {
	return fmt.Sprintf(
		"%s:seat:",
		GetBaseKey(eventDayId),
	)
}
