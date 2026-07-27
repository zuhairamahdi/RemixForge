package arrangement

// GenerateBassNotes generates sustained bass notes
// using the root note of each chord.
func GenerateBassNotes(
	progression []Chord,
	start uint64,
	duration uint64,
	octave uint8,
) []Note {
	var notes []Note

	for i, chord := range progression {
		chordStart := start + uint64(i)*duration

		pitch := chord.Root + (octave * 12)

		notes = append(notes, Note{
			Pitch:    pitch,
			Velocity: 90,
			Start:    chordStart,
			End:      chordStart + duration,
		})
	}

	return notes
}

// GenerateTimedBassNotes generates bass notes using
// the exact timing of each chord.
func GenerateTimedBassNotes(
	progression []TimedChord,
	octave uint8,
) []Note {
	var notes []Note

	for _, timedChord := range progression {
		pitch := timedChord.Chord.Root + (octave * 12)

		notes = append(notes, Note{
			Pitch:    pitch,
			Velocity: 90,
			Start:    timedChord.Start,
			End:      timedChord.End,
		})
	}

	return notes
}
