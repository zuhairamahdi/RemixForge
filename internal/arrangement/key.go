package arrangement

import "fmt"

// Key represents a musical key.
type Key struct {
	Tonic uint8
	Minor bool
	Score float64
}

// PitchClassName returns the name of a pitch class.
func PitchClassName(pitch uint8) string {
	names := []string{
		"C",
		"C#",
		"D",
		"D#",
		"E",
		"F",
		"F#",
		"G",
		"G#",
		"A",
		"A#",
		"B",
	}

	return names[pitch%12]
}

// String returns a human-readable key name.
func (k Key) String() string {
	mode := "Major"

	if k.Minor {
		mode = "Minor"
	}

	return fmt.Sprintf(
		"%s %s",
		PitchClassName(k.Tonic),
		mode,
	)
}
