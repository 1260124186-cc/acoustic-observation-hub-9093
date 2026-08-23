package quality

import (
	"example.com/acoustic-observation-hub/internal/domain"
	"sort"
	"time"
)

func ComputeTimeline(recordings []domain.Recording) Timeline {
	if len(recordings) == 0 {
		return Timeline{}
	}
	values := append([]domain.Recording(nil), recordings...)
	sort.Slice(values, func(i, j int) bool { return values[i].CapturedAt.Before(values[j].CapturedAt) })
	timeline := Timeline{StartUnix: values[0].CapturedAt.Unix(), EndUnix: values[len(values)-1].CapturedAt.Unix(), Ordered: true}
	timeline.SpanSeconds = timeline.EndUnix - timeline.StartUnix
	for index := 1; index < len(values); index++ {
		if values[index].CapturedAt.Before(values[index-1].CapturedAt) {
			timeline.Ordered = false
		}
	}
	return timeline
}
func CadenceScore(timeline Timeline, count int) float64 {
	if count == 0 {
		return 0
	}
	if count == 1 {
		return 0.55
	}
	if timeline.SpanSeconds < 0 {
		return 0.2
	}
	if timeline.SpanSeconds > 6*3600 {
		return 0.75
	}
	return 0.92
}
func CadenceNote(timeline Timeline, count int) string {
	if count == 0 {
		return "no sampling cadence is available"
	}
	if count == 1 {
		return "only one capture time is available"
	}
	if !timeline.Ordered {
		return "capture timestamps are out of sequence"
	}
	if timeline.SpanSeconds == 0 {
		return "recordings were registered in the same second"
	}
	return "capture timeline is ordered"
}
func TimelineWindow(timeline Timeline) (time.Time, time.Time) {
	return time.Unix(timeline.StartUnix, 0).UTC(), time.Unix(timeline.EndUnix, 0).UTC()
}
func IsCompact(timeline Timeline) bool {
	return timeline.SpanSeconds >= 0 && timeline.SpanSeconds <= 3600
}
func GapEstimate(timeline Timeline, count int) int64 {
	if count < 2 {
		return 0
	}
	return timeline.SpanSeconds / int64(count-1)
}
func CadenceBand(gap int64) string {
	if gap == 0 {
		return "coincident"
	}
	if gap < 120 {
		return "dense"
	}
	if gap < 900 {
		return "regular"
	}
	return "sparse"
}
