package midi

import (
	"fmt"
	"math"
	"os"
	"sort"

	"gitlab.com/gomidi/midi/v2/smf"
)

type NoteInfo struct {
	Pitch    uint8
	Velocity uint8
	Start    uint64
	End      uint64
}

type MIDIAnalysis struct {
	Tracks        int
	Notes         int
	DurationTicks uint64
	LowestNote    uint8
	HighestNote   uint8
	AveragePitch  float64
	NoteEvents    []NoteInfo
	TimeFormat    smf.TimeFormat
	Tempo         float64
}

func Inspect(path string) (MIDIAnalysis, error) {
	file, err := os.Open(path)
	if err != nil {
		return MIDIAnalysis{}, fmt.Errorf(
			"could not open MIDI file: %w",
			err,
		)
	}

	defer file.Close()

	midiFile, err := smf.ReadFrom(file)
	if err != nil {
		return MIDIAnalysis{}, fmt.Errorf(
			"could not parse MIDI file: %w",
			err,
		)
	}

	var notes []NoteInfo

	for _, track := range midiFile.Tracks {
		trackNotes := extractNotes(track)
		notes = append(notes, trackNotes...)
	}

	if len(notes) == 0 {
		return MIDIAnalysis{}, fmt.Errorf(
			"no notes found in MIDI file",
		)
	}

	var (
		lowest  = uint8(127)
		highest uint8
		total   uint64
		endTime uint64
	)

	for _, note := range notes {
		if note.Pitch < lowest {
			lowest = note.Pitch
		}

		if note.Pitch > highest {
			highest = note.Pitch
		}

		total += uint64(note.Pitch)

		if note.End > endTime {
			endTime = note.End
		}
	}

	return MIDIAnalysis{
		Tracks:        len(midiFile.Tracks),
		Notes:         len(notes),
		DurationTicks: endTime,
		LowestNote:    lowest,
		HighestNote:   highest,
		AveragePitch:  float64(total) / float64(len(notes)),
		NoteEvents:    notes,
		TimeFormat:    midiFile.TimeFormat,
	}, nil
}

func extractNotes(track smf.Track) []NoteInfo {
	var notes []NoteInfo

	active := make(map[uint8][]NoteInfo)

	var currentTime uint64

	for _, event := range track {
		currentTime += uint64(event.Delta)

		var (
			channel  uint8
			key      uint8
			velocity uint8
		)

		// A note start means NoteOn with velocity > 0.
		if event.Message.GetNoteStart(
			&channel,
			&key,
			&velocity,
		) {
			active[key] = append(
				active[key],
				NoteInfo{
					Pitch:    key,
					Velocity: velocity,
					Start:    currentTime,
				},
			)

			continue
		}

		// A note end means either a real NoteOff or
		// a NoteOn with velocity 0.
		if event.Message.GetNoteEnd(
			&channel,
			&key,
		) {
			notes = closeNote(
				active,
				notes,
				key,
				currentTime,
			)
		}
	}

	return notes
}

func closeNote(
	active map[uint8][]NoteInfo,
	notes []NoteInfo,
	pitch uint8,
	endTime uint64,
) []NoteInfo {
	activeNotes, ok := active[pitch]

	if !ok || len(activeNotes) == 0 {
		return notes
	}

	last := len(activeNotes) - 1

	note := activeNotes[last]

	active[pitch] = activeNotes[:last]

	note.End = endTime

	return append(notes, note)
}

func NoteName(note uint8) string {
	names := []string{
		"C", "C#", "D", "D#",
		"E", "F", "F#", "G",
		"G#", "A", "A#", "B",
	}

	octave := int(note)/12 - 1
	name := names[int(note)%12]

	return fmt.Sprintf("%s%d", name, octave)
}

func sortedPitches(notes []NoteInfo) []uint8 {
	pitches := make([]uint8, 0, len(notes))

	for _, note := range notes {
		pitches = append(pitches, note.Pitch)
	}

	sort.Slice(pitches, func(i, j int) bool {
		return pitches[i] < pitches[j]
	})

	return pitches
}

func pitchRange(low, high uint8) float64 {
	return math.Abs(float64(high) - float64(low))
}
