package arrangement

// GenerateDiatonicChords generates the chords belonging to a key.
func GenerateDiatonicChords(key Key) []Chord {
	intervals := majorScale

	if key.Minor {
		intervals = minorScale
	}

	chords := make([]Chord, 0, 7)

	for degree, interval := range intervals {
		root := (key.Tonic + interval) % 12

		minor := false

		if !key.Minor {
			switch degree {
			case 1, 2, 5:
				minor = true
			}
		} else {
			switch degree {
			case 2, 3, 4:
				minor = true
			}
		}

		name := PitchClassName(root)

		if minor {
			name += "m"
		}

		chord := Chord{
			Name:  name,
			Root:  root,
			Minor: minor,
			Notes: buildTriad(root, minor),
		}

		chords = append(chords, chord)
	}

	return chords
}

func buildTriad(root uint8, minor bool) []uint8 {
	third := uint8(4)

	if minor {
		third = 3
	}

	return []uint8{
		root,
		(root + third) % 12,
		(root + 7) % 12,
	}
}

// GenerateChordNotes generates sustained notes for a chord progression.
func GenerateChordNotes(
	progression []Chord,
	start uint64,
	duration uint64,
	octave uint8,
) []Note {
	var notes []Note

	for i, chord := range progression {
		chordStart := start + uint64(i)*duration

		for _, pitchClass := range chord.Notes {
			pitch := pitchClass + (octave * 12)

			notes = append(notes, Note{
				Pitch:    pitch,
				Velocity: 80,
				Start:    chordStart,
				End:      chordStart + duration,
			})
		}
	}

	return notes
}

// GenerateTimedChordNotes generates chord notes using
// the exact timing of each chord.
func GenerateTimedChordNotes(
	progression []TimedChord,
	octave uint8,
) []Note {
	var notes []Note

	for _, timedChord := range progression {
		for _, pitchClass := range timedChord.Chord.Notes {
			pitch := pitchClass + (octave * 12)

			notes = append(notes, Note{
				Pitch:    pitch,
				Velocity: 80,
				Start:    timedChord.Start,
				End:      timedChord.End,
			})
		}
	}

	return notes
}
