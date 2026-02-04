package booking

import (
	"time"
)

type FilterRest struct {
	RoomId      int       `form:"roomId"`
	StartTime   time.Time `form:"startTime" binding:"required"`
	EndTime     time.Time `form:"endTime" binding:"required"`
	NotCanceled bool      `form:"notCanceled"`
}
