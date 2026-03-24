package schedule

import (
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

func timeOfDayToTime(t domain.TimeOfDay) time.Time {
	return time.Date(2000, 1, 1, t.Hour, t.Minute, 0, 0, time.UTC)
}

func timeToTimeOfDay(t time.Time) domain.TimeOfDay {
	t = t.UTC()
	return domain.TimeOfDay{
		Hour:   t.Hour(),
		Minute: t.Minute(),
	}
}

func intSliceToInt16Slice(src []int) []int16 {
	dst := make([]int16, 0, len(src))
	for _, v := range src {
		dst = append(dst, int16(v))
	}
	return dst
}

func int16SliceToIntSlice(src []int16) []int {
	dst := make([]int, 0, len(src))
	for _, v := range src {
		dst = append(dst, int(v))
	}
	return dst
}
