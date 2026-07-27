package arrangement

import "testing"

func TestGenerateProgressionCMajor(t *testing.T) {
	key := Key{
		Tonic: 0,
		Minor: false,
	}

	progression := GenerateProgression(key)

	expected := []string{
		"C",
		"G",
		"Am",
		"F",
	}

	if len(progression) != len(expected) {
		t.Fatalf(
			"expected %d chords, got %d",
			len(expected),
			len(progression),
		)
	}

	for i, expectedName := range expected {
		if progression[i].Name != expectedName {
			t.Fatalf(
				"chord %d: expected %s, got %s",
				i,
				expectedName,
				progression[i].Name,
			)
		}
	}
}

func TestGenerateProgressionForDuration(t *testing.T) {
	key := Key{
		Tonic: 0,
		Minor: false,
	}

	progression := GenerateProgressionForDuration(
		key,
		7680,
		1920,
	)

	if len(progression) != 4 {
		t.Fatalf(
			"expected 4 chords, got %d",
			len(progression),
		)
	}

	expected := []string{
		"C",
		"G",
		"Am",
		"F",
	}

	for i, expectedName := range expected {
		if progression[i].Chord.Name != expectedName {
			t.Fatalf(
				"chord %d: expected %s, got %s",
				i,
				expectedName,
				progression[i].Chord.Name,
			)
		}
	}

	if progression[0].Start != 0 {
		t.Fatalf("expected first chord to start at 0")
	}

	if progression[0].End != 1920 {
		t.Fatalf("expected first chord to end at 1920")
	}

	if progression[3].Start != 5760 {
		t.Fatalf("expected fourth chord to start at 5760")
	}

	if progression[3].End != 7680 {
		t.Fatalf("expected fourth chord to end at 7680")
	}
}
