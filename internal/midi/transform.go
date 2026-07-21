package midi

import (
	"fmt"
	"os"
	"sort"

	midiapi "gitlab.com/gomidi/midi/v2"
	"gitlab.com/gomidi/midi/v2/smf"
)

type TransformOptions struct {
	Transpose int
	Tempo     float64
	Quantize  uint64
}

type TransformResult struct {
	OriginalNotes int
	Transformed   int
	Skipped       int
}

func Transform(
	inputPath string,
	outputPath string,
	options TransformOptions,
) (TransformResult, error) {
	if options.Tempo < 0 {
		return TransformResult{}, fmt.Errorf(
			"tempo must be greater than zero",
		)
	}
	analysis, err := Inspect(inputPath)
	if err != nil {
		return TransformResult{}, err
	}

	notes := analysis.NoteEvents

	result := TransformResult{
		OriginalNotes: len(notes),
	}

	transformed := transformNotes(
		notes,
		options,
	)

	result.Transformed = len(transformed)
	result.Skipped = len(notes) - len(transformed)

	if err := writeTransformedMIDI(
		outputPath,
		transformed,
		analysis.TimeFormat,
		options.Tempo,
	); err != nil {
		return TransformResult{}, err
	}

	return result, nil
}

func transformNotes(
	notes []NoteInfo,
	options TransformOptions,
) []NoteInfo {
	result := make([]NoteInfo, 0, len(notes))

	for _, note := range notes {
		transformed := note

		// Transpose pitch.
		pitch := int(transformed.Pitch)
		pitch += options.Transpose

		// Keep MIDI pitch within the valid range.
		if pitch < 0 || pitch > 127 {
			continue
		}

		transformed.Pitch = uint8(pitch)

		// Quantize timing.
		if options.Quantize > 0 {
			transformed.Start = quantizeTick(
				transformed.Start,
				options.Quantize,
			)

			transformed.End = quantizeTick(
				transformed.End,
				options.Quantize,
			)

			// Prevent zero-length notes after quantization.
			if transformed.End <= transformed.Start {
				transformed.End =
					transformed.Start + options.Quantize
			}
		}

		result = append(result, transformed)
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

func quantizeTick(
	tick uint64,
	grid uint64,
) uint64 {
	if grid == 0 {
		return tick
	}

	remainder := tick % grid

	if remainder < grid/2 {
		return tick - remainder
	}

	return tick + (grid - remainder)
}

func writeTransformedMIDI(
	outputPath string,
	notes []NoteInfo,
	timeFormat smf.TimeFormat,
	tempo float64,
) error {
	output := smf.New()
	output.TimeFormat = timeFormat

	type midiEvent struct {
		time uint64
		msg  smf.Message
	}

	var events []midiEvent
	if tempo > 0 {
		events = append(
			events,
			midiEvent{
				time: 0,
				msg:  smf.MetaTempo(tempo),
			},
		)
	}

	for _, note := range notes {
		events = append(
			events,
			midiEvent{
				time: note.Start,
				msg: smf.Message(
					midiapi.NoteOn(
						0,
						note.Pitch,
						note.Velocity,
					),
				),
			},
			midiEvent{
				time: note.End,
				msg: smf.Message(
					midiapi.NoteOff(
						0,
						note.Pitch,
					),
				),
			},
		)
	}
	// sort.Slice(
	// 	events,
	// 	func(i, j int) bool {
	// 		return events[i].time < events[j].time
	// 	},
	// )
	sort.Slice(
		events,
		func(i, j int) bool {
			if events[i].time == events[j].time {
				return i < j
			}

			return events[i].time < events[j].time
		},
	)

	track := smf.Track{}

	if tempo > 0 {
		track.Add(
			0,
			smf.MetaTempo(tempo),
		)
	}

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

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf(
			"could not create transformed MIDI: %w",
			err,
		)
	}

	defer file.Close()

	if _, err := output.WriteTo(file); err != nil {
		return fmt.Errorf(
			"could not write transformed MIDI: %w",
			err,
		)
	}

	return nil
}
