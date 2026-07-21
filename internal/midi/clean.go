package midi

import (
	"fmt"
	"os"
	"sort"

	midiapi "gitlab.com/gomidi/midi/v2"
	"gitlab.com/gomidi/midi/v2/smf"
)

type CleanOptions struct {
	MinDuration uint64
	MinVelocity uint8
	MinPitch    uint8
	MaxPitch    uint8
}

type CleanResult struct {
	OriginalNotes int
	RemovedNotes  int
	KeptNotes     int
}

func Clean(
	inputPath string,
	outputPath string,
	options CleanOptions,
) (CleanResult, error) {
	analysis, err := Inspect(inputPath)
	if err != nil {
		return CleanResult{}, err
	}

	notes := analysis.NoteEvents

	result := CleanResult{
		OriginalNotes: len(notes),
	}

	filtered := filterNotes(notes, options)

	result.KeptNotes = len(filtered)
	result.RemovedNotes =
		result.OriginalNotes - result.KeptNotes

	if err := writeMIDI(
		inputPath,
		outputPath,
		filtered,
		analysis.TimeFormat,
		analysis.Tempo,
	); err != nil {
		return CleanResult{}, err
	}

	return result, nil
}

func filterNotes(
	notes []NoteInfo,
	options CleanOptions,
) []NoteInfo {
	var result []NoteInfo

	seen := make(map[string]bool)

	for _, note := range notes {
		duration := note.End - note.Start

		if duration < options.MinDuration {
			continue
		}

		if note.Velocity < options.MinVelocity {
			continue
		}

		if note.Pitch < options.MinPitch {
			continue
		}

		if note.Pitch > options.MaxPitch {
			continue
		}

		key := fmt.Sprintf(
			"%d:%d",
			note.Pitch,
			note.Start,
		)

		if seen[key] {
			continue
		}

		seen[key] = true

		result = append(result, note)
	}

	sort.Slice(
		result,
		func(i, j int) bool {
			if result[i].Start == result[j].Start {
				return result[i].Pitch < result[j].Pitch
			}

			return result[i].Start < result[j].Start
		},
	)

	return result
}

func writeMIDI(
	inputPath string,
	outputPath string,
	notes []NoteInfo,
	timeFormat smf.TimeFormat,
	tempo float64,

) error {
	file, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf(
			"could not open source MIDI: %w",
			err,
		)
	}

	defer file.Close()

	source, err := smf.ReadFrom(file)
	if err != nil {
		return fmt.Errorf(
			"could not parse source MIDI: %w",
			err,
		)
	}

	// Create a new MIDI file using the default SMF
	// configuration of the installed gomidi version.
	output := smf.New()
	output.TimeFormat = timeFormat

	track := smf.Track{}
	if tempo > 0 {
		track.Add(
			0,
			smf.MetaTempo(tempo),
		)
	}

	type midiEvent struct {
		time uint64
		msg  midiapi.Message
	}

	var events []midiEvent

	for _, note := range notes {
		events = append(
			events,
			midiEvent{
				time: note.Start,
				msg: midiapi.NoteOn(
					0,
					note.Pitch,
					note.Velocity,
				),
			},
			midiEvent{
				time: note.End,
				msg: midiapi.NoteOff(
					0,
					note.Pitch,
				),
			},
		)
	}

	sort.Slice(
		events,
		func(i, j int) bool {
			if events[i].time == events[j].time {
				return i < j
			}

			return events[i].time < events[j].time
		},
	)

	var previousTime uint64

	for _, event := range events {
		delta := event.time - previousTime

		track.Add(
			uint32(delta),
			event.msg,
		)

		previousTime = event.time
	}

	track.Close(0)

	output.Add(track)

	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf(
			"could not create output MIDI: %w",
			err,
		)
	}

	defer outFile.Close()

	if _, err := output.WriteTo(outFile); err != nil {
		return fmt.Errorf(
			"could not write output MIDI: %w",
			err,
		)
	}

	_ = source

	return nil
}
