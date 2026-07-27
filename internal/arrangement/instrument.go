package arrangement

// Instrument represents a MIDI instrument.
type Instrument struct {
	Name    string
	Program uint8
	Channel uint8
}

var (
	Piano = Instrument{
		Name:    "piano",
		Program: 0,
		Channel: 0,
	}

	AcousticGuitar = Instrument{
		Name:    "acoustic-guitar",
		Program: 24,
		Channel: 1,
	}

	AcousticBass = Instrument{
		Name:    "acoustic-bass",
		Program: 32,
		Channel: 2,
	}

	Saxophone = Instrument{
		Name:    "saxophone",
		Program: 66, // Tenor Sax
		Channel: 3,
	}

	Violin = Instrument{
		Name:    "violin",
		Program: 40,
		Channel: 4,
	}

	Strings = Instrument{
		Name:    "strings",
		Program: 48,
		Channel: 5,
	}
)
