package arrangement

import (
	"os"
	"testing"

	"gitlab.com/gomidi/midi/v2/smf"
)

func TestWriteMIDI(t *testing.T) {
	arrangement := Arrangement{
		Name: "test",
		Tracks: []Track{
			{
				Name:       "Melody",
				Role:       RoleMelody,
				Instrument: Piano,
				Notes: []Note{
					{
						Pitch:    60,
						Velocity: 100,
						Start:    0,
						End:      480,
					},
				},
			},
		},
	}

	outputPath := t.TempDir() + "/test.mid"

	err := WriteMIDI(
		outputPath,
		arrangement,
		smf.MetricTicks(480),
		120,
	)

	if err != nil {
		t.Fatalf(
			"failed to write MIDI: %v",
			err,
		)
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf(
			"output MIDI does not exist: %v",
			err,
		)
	}

	if info.Size() == 0 {
		t.Fatal("output MIDI is empty")
	}
}
