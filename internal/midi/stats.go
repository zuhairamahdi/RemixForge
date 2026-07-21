package midi

import (
	"sort"
)

type PitchCount struct {
	Pitch uint8
	Count int
}

type DurationBucket struct {
	Name  string
	Min   uint64
	Max   uint64
	Count int
}

type MIDIStats struct {
	TotalNotes int

	PitchCounts []PitchCount

	DurationBuckets []DurationBucket

	MinDuration uint64
	MaxDuration uint64
	AvgDuration float64

	MinVelocity uint8
	MaxVelocity uint8
	AvgVelocity float64
}

func CalculateStats(notes []NoteInfo) MIDIStats {
	stats := MIDIStats{
		TotalNotes: len(notes),

		DurationBuckets: []DurationBucket{
			{
				Name: "Very short",
				Min:  0,
				Max:  50,
			},
			{
				Name: "Short",
				Min:  50,
				Max:  200,
			},
			{
				Name: "Medium",
				Min:  200,
				Max:  500,
			},
			{
				Name: "Long",
				Min:  500,
				Max:  0,
			},
		},
	}

	if len(notes) == 0 {
		return stats
	}

	pitchCounts := make(map[uint8]int)

	var (
		totalDuration uint64
		totalVelocity uint64
	)

	stats.MinDuration = ^uint64(0)
	stats.MinVelocity = 127

	for _, note := range notes {
		duration := note.End - note.Start

		pitchCounts[note.Pitch]++

		totalDuration += duration
		totalVelocity += uint64(note.Velocity)

		if duration < stats.MinDuration {
			stats.MinDuration = duration
		}

		if duration > stats.MaxDuration {
			stats.MaxDuration = duration
		}

		if note.Velocity < stats.MinVelocity {
			stats.MinVelocity = note.Velocity
		}

		if note.Velocity > stats.MaxVelocity {
			stats.MaxVelocity = note.Velocity
		}

		for i := range stats.DurationBuckets {
			bucket := &stats.DurationBuckets[i]

			if duration >= bucket.Min &&
				(bucket.Max == 0 || duration < bucket.Max) {
				bucket.Count++
				break
			}
		}
	}

	for pitch, count := range pitchCounts {
		stats.PitchCounts = append(
			stats.PitchCounts,
			PitchCount{
				Pitch: pitch,
				Count: count,
			},
		)
	}

	sort.Slice(
		stats.PitchCounts,
		func(i, j int) bool {
			return stats.PitchCounts[i].Count >
				stats.PitchCounts[j].Count
		},
	)

	stats.AvgDuration =
		float64(totalDuration) / float64(len(notes))

	stats.AvgVelocity =
		float64(totalVelocity) / float64(len(notes))

	return stats
}
