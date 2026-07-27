package arrangement

import (
	"fmt"
	"os"
	"sort"

	midiapi "gitlab.com/gomidi/midi/v2"
	"gitlab.com/gomidi/midi/v2/smf"
)

// WriteMIDI writes an arrangement as a multi-track MIDI file.
func WriteMIDI(
	outputPath string,
	arrangement Arrangement,
	timeFormat smf.TimeFormat,
	tempo float64,
) error {
	output := smf.New()
	output.TimeFormat = timeFormat

	for index, arrangementTrack := range arrangement.Tracks {
		trackTempo := float64(0)

		if index == 0 {
			trackTempo = tempo
		}

		track := buildMIDITrack(
			arrangementTrack,
			trackTempo,
		)

		output.Add(track)
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf(
			"could not create arrangement MIDI: %w",
			err,
		)
	}

	defer file.Close()

	if _, err := output.WriteTo(file); err != nil {
		return fmt.Errorf(
			"could not write arrangement MIDI: %w",
			err,
		)
	}

	return nil
}

func buildMIDITrack(
	arrangementTrack Track,
	tempo float64,
) smf.Track {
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

	// Program change event.
	events = append(
		events,
		midiEvent{
			time: 0,
			msg: smf.Message(
				midiapi.ProgramChange(
					arrangementTrack.Instrument.Channel,
					arrangementTrack.Instrument.Program,
				),
			),
		},
	)

	for _, note := range arrangementTrack.Notes {
		events = append(
			events,
			midiEvent{
				time: note.Start,
				msg: smf.Message(
					midiapi.NoteOn(
						arrangementTrack.Instrument.Channel,
						note.Pitch,
						note.Velocity,
					),
				),
			},
			midiEvent{
				time: note.End,
				msg: smf.Message(
					midiapi.NoteOff(
						arrangementTrack.Instrument.Channel,
						note.Pitch,
					),
				),
			},
		)
	}

	sort.SliceStable(
		events,
		func(i, j int) bool {
			return events[i].time < events[j].time
		},
	)

	track := smf.Track{}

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

	return track
}
