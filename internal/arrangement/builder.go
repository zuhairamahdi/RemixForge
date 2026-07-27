package arrangement

// TimedChord represents a chord placed on the MIDI timeline.
type TimedChord struct {
	Chord Chord
	Start uint64
	End   uint64
}

// BuildBasicArrangement creates a basic multi-track arrangement
// from an existing melody.
func BuildBasicArrangement(
	melody []Note,
	key Key,
	chordDuration uint64,
) Arrangement {
	totalDuration := melodyDuration(melody)

	progression := GenerateProgressionForDuration(
		key,
		totalDuration,
		chordDuration,
	)

	chordNotes := GenerateTimedChordNotes(
		progression,
		4,
	)

	bassNotes := GenerateTimedBassNotes(
		progression,
		2,
	)

	return Arrangement{
		Name: "basic",
		Tracks: []Track{
			{
				Name:       "Melody",
				Role:       RoleMelody,
				Instrument: Saxophone,
				Notes:      melody,
			},
			{
				Name:       "Piano",
				Role:       RoleChords,
				Instrument: Piano,
				Notes:      chordNotes,
			},
			{
				Name:       "Bass",
				Role:       RoleBass,
				Instrument: AcousticBass,
				Notes:      bassNotes,
			},
		},
	}
}

func melodyDuration(notes []Note) uint64 {
	var duration uint64

	for _, note := range notes {
		if note.End > duration {
			duration = note.End
		}
	}

	return duration
}

// BuildBasicArrangementFromNotes creates an arrangement
// using the detected key from the melody.
func BuildBasicArrangementFromNotes(
	melody []Note,
	chordDuration uint64,
) Arrangement {
	key := DetectKey(melody)

	return BuildBasicArrangement(
		melody,
		key,
		chordDuration,
	)
}

// GenerateProgressionForDuration repeats the basic chord progression
// until the requested duration is covered.
func GenerateProgressionForDuration(
	key Key,
	totalDuration uint64,
	chordDuration uint64,
) []TimedChord {
	if totalDuration == 0 || chordDuration == 0 {
		return nil
	}

	base := GenerateProgression(key)

	if len(base) == 0 {
		return nil
	}

	var progression []TimedChord

	var currentTime uint64
	index := 0

	for currentTime < totalDuration {
		chord := base[index%len(base)]

		end := currentTime + chordDuration

		if end > totalDuration {
			end = totalDuration
		}

		progression = append(progression, TimedChord{
			Chord: chord,
			Start: currentTime,
			End:   end,
		})

		currentTime += chordDuration
		index++
	}

	return progression
}
