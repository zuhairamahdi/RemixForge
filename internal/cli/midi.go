package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/zuhairamahdi/remixforge/internal/midi"
)

var midiCmd = &cobra.Command{
	Use:   "midi",
	Short: "Work with MIDI files",
}
var showNotes bool
var noteLimit int

var midiInspectCmd = &cobra.Command{
	Use:   "inspect <midi-file>",
	Short: "Inspect a MIDI file",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		return inspectMIDI(args[0])
	},
}

func init() {
	midiInspectCmd.Flags().BoolVar(
		&showNotes,
		"notes",
		false,
		"show individual MIDI notes",
	)
	midiInspectCmd.Flags().IntVar(
		&noteLimit,
		"limit",
		100,
		"maximum number of notes to display",
	)
}

func printNotes(notes []midi.NoteInfo, limit int) {
	fmt.Println()
	fmt.Println("Notes")
	fmt.Println("-----")

	fmt.Printf(
		"%-8s %-8s %-12s %-12s %-12s %-8s\n",
		"Index",
		"Note",
		"Start",
		"End",
		"Duration",
		"Velocity",
	)

	fmt.Println(
		"----------------------------------------------------------------",
	)
	if limit > 0 && len(notes) > limit {
		notes = notes[:limit]
	}
	for index, note := range notes {
		duration := note.End - note.Start

		fmt.Printf(
			"%-8d %-8s %-12d %-12d %-12d %-8d\n",
			index+1,
			midi.NoteName(note.Pitch),
			note.Start,
			note.End,
			duration,
			note.Velocity,
		)
	}
}

func inspectMIDI(path string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf(
			"could not access MIDI file: %w",
			err,
		)
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf(
			"could not resolve MIDI path: %w",
			err,
		)
	}

	fmt.Println("Inspecting MIDI...")
	fmt.Println("Input:", absolutePath)
	fmt.Println()

	result, err := midi.Inspect(absolutePath)
	if err != nil {
		return err
	}

	fmt.Println("MIDI Analysis")
	fmt.Println("-------------")
	fmt.Printf("Tracks:        %d\n", result.Tracks)
	fmt.Printf("Notes:         %d\n", result.Notes)
	fmt.Printf(
		"Lowest note:   %s\n",
		midi.NoteName(result.LowestNote),
	)
	fmt.Printf(
		"Highest note:  %s\n",
		midi.NoteName(result.HighestNote),
	)
	fmt.Printf(
		"Average pitch: %.2f\n",
		result.AveragePitch,
	)
	fmt.Printf(
		"Duration ticks: %d\n",
		result.DurationTicks,
	)
	if showNotes {
		printNotes(
			result.NoteEvents,
			noteLimit,
		)
	}

	return nil
}
