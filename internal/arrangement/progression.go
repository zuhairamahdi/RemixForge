package arrangement

// GenerateProgression generates a basic I-V-vi-IV chord progression.
func GenerateProgression(key Key) []Chord {
	chords := GenerateDiatonicChords(key)

	if len(chords) < 6 {
		return nil
	}

	return []Chord{
		chords[0], // I
		chords[4], // V
		chords[5], // vi
		chords[3], // IV
	}
}
