package arrangement

import "testing"

func TestDetectKeyCMajor(t *testing.T) {
	notes := []Note{
		{Pitch: 60, Start: 0, End: 480},     // C
		{Pitch: 64, Start: 480, End: 960},   // E
		{Pitch: 67, Start: 960, End: 1440},  // G
		{Pitch: 72, Start: 1440, End: 1920}, // C
	}

	key := DetectKey(notes)

	if key.Tonic != 0 {
		t.Fatalf(
			"expected C, got %s",
			key,
		)
	}

	if key.Minor {
		t.Fatalf(
			"expected major key, got %s",
			key,
		)
	}
}
