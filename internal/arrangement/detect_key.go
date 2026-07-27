package arrangement

// DetectKey detects the most likely major or minor key
// based on the notes present in the melody.
func DetectKey(notes []Note) Key {
	if len(notes) == 0 {
		return Key{}
	}

	var pitchClasses [12]float64

	for _, note := range notes {
		pitchClass := note.Pitch % 12

		// Longer notes are more musically important,
		// so weight them more heavily.
		duration := float64(note.End - note.Start)

		if duration <= 0 {
			duration = 1
		}

		pitchClasses[pitchClass] += duration
	}

	var best Key
	best.Score = -1

	for tonic := uint8(0); tonic < 12; tonic++ {
		majorScore := scoreScale(
			pitchClasses,
			tonic,
			majorScale,
		)

		if majorScore > best.Score {
			best = Key{
				Tonic: tonic,
				Minor: false,
				Score: majorScore,
			}
		}

		minorScore := scoreScale(
			pitchClasses,
			tonic,
			minorScale,
		)

		if minorScore > best.Score {
			best = Key{
				Tonic: tonic,
				Minor: true,
				Score: minorScore,
			}
		}
	}

	return best
}

func scoreScale(
	pitchClasses [12]float64,
	tonic uint8,
	scale []uint8,
) float64 {
	var score float64

	for _, interval := range scale {
		pitchClass := (tonic + interval) % 12

		score += pitchClasses[pitchClass]
	}

	return score
}
