package arrangement

import "testing"

func TestGenerateCMajorChords(t *testing.T) {
	key := Key{
		Tonic: 0,
		Minor: false,
	}

	chords := GenerateDiatonicChords(key)

	if len(chords) != 7 {
		t.Fatalf(
			"expected 7 chords, got %d",
			len(chords),
		)
	}

	expected := []string{
		"C",
		"Dm",
		"Em",
		"F",
		"G",
		"Am",
		"B",
	}

	for i, expectedName := range expected {
		if chords[i].Name != expectedName {
			t.Fatalf(
				"chord %d: expected %s, got %s",
				i,
				expectedName,
				chords[i].Name,
			)
		}
	}
}

func TestGenerateChordNotes(t *testing.T) {
	key := Key{
		Tonic: 0,
		Minor: false,
	}

	progression := GenerateProgression(key)

	notes := GenerateChordNotes(
		progression,
		0,
		1920,
		4,
	)

	if len(notes) != 12 {
		t.Fatalf(
			"expected 12 notes, got %d",
			len(notes),
		)
	}

	if notes[0].Pitch != 48 {
		t.Fatalf(
			"expected first note to be C4 (48), got %d",
			notes[0].Pitch,
		)
	}

	if notes[0].Start != 0 {
		t.Fatalf(
			"expected first note to start at 0, got %d",
			notes[0].Start,
		)
	}

	if notes[3].Start != 1920 {
		t.Fatalf(
			"expected second chord to start at 1920, got %d",
			notes[3].Start,
		)
	}
}
