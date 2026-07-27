package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/zuhairamahdi/remixforge/internal/arrangement"
	"github.com/zuhairamahdi/remixforge/internal/midi"
)

var midiCmd = &cobra.Command{
	Use:   "midi",
	Short: "Work with MIDI files",
}
var showNotes bool
var noteLimit int

var (
	cleanMinDuration uint64
	cleanMinVelocity uint8
	cleanMinPitch    uint8
	cleanMaxPitch    uint8
)

var (
	transformTranspose int
	transformTempo     float64
	transformQuantize  uint64
)

var midiInspectCmd = &cobra.Command{
	Use:   "inspect <midi-file>",
	Short: "Inspect a MIDI file",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		return inspectMIDI(args[0])
	},
}
var midiStatsCmd = &cobra.Command{
	Use:   "stats <midi-file>",
	Short: "Show statistics about a MIDI file",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		return statsMIDI(args[0])
	},
}

var midiTransformCmd = &cobra.Command{
	Use:   "transform <midi-file>",
	Short: "Transform a MIDI file",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		return transformMIDI(args[0])
	},
}

var midiCleanCmd = &cobra.Command{
	Use:   "clean <midi-file>",
	Short: "Clean a MIDI file",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		return cleanMIDI(args[0])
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
	midiCleanCmd.Flags().Uint8Var(
		&cleanMinPitch,
		"min-pitch",
		36,
		"minimum MIDI pitch",
	)

	midiCleanCmd.Flags().Uint8Var(
		&cleanMaxPitch,
		"max-pitch",
		96,
		"maximum MIDI pitch",
	)

	midiTransformCmd.Flags().IntVar(
		&transformTranspose,
		"transpose",
		0,
		"transpose notes by semitones",
	)

	midiTransformCmd.Flags().Float64Var(
		&transformTempo,
		"tempo",
		0,
		"target tempo in BPM",
	)

	midiTransformCmd.Flags().Uint64Var(
		&transformQuantize,
		"quantize",
		0,
		"quantize note timing to this tick grid",
	)
}

func statsMIDI(path string) error {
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

	fmt.Println("Calculating MIDI statistics...")
	fmt.Println("Input:", absolutePath)
	fmt.Println()

	analysis, err := midi.Inspect(absolutePath)
	if err != nil {
		return err
	}

	stats := midi.CalculateStats(
		analysis.NoteEvents,
	)

	printMIDIStats(
		analysis,
		stats,
	)

	return nil
}

func cleanMIDI(inputPath string) error {
	absolutePath, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf(
			"could not resolve MIDI path: %w",
			err,
		)
	}

	outputPath := filepath.Join(
		filepath.Dir(absolutePath),
		"melody-clean.mid",
	)

	fmt.Println("Cleaning MIDI...")
	fmt.Println("Input:", absolutePath)
	fmt.Println("Output:", outputPath)
	fmt.Println()

	result, err := midi.Clean(
		absolutePath,
		outputPath,
		midi.CleanOptions{
			MinDuration: cleanMinDuration,
			MinVelocity: cleanMinVelocity,
			MinPitch:    cleanMinPitch,
			MaxPitch:    cleanMaxPitch,
		},
	)

	if err != nil {
		return err
	}

	fmt.Println("MIDI cleaning complete")
	fmt.Println("----------------------")
	fmt.Printf(
		"Original notes: %d\n",
		result.OriginalNotes,
	)
	fmt.Printf(
		"Removed notes:  %d\n",
		result.RemovedNotes,
	)
	fmt.Printf(
		"Kept notes:     %d\n",
		result.KeptNotes,
	)

	return nil
}

func transformMIDI(inputPath string) error {
	absolutePath, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf(
			"could not resolve MIDI path: %w",
			err,
		)
	}

	inputFileName := filepath.Base(
		absolutePath,
	)

	extension := filepath.Ext(
		inputFileName,
	)

	baseName := inputFileName[:len(inputFileName)-len(extension)]

	outputPath := filepath.Join(
		filepath.Dir(absolutePath),
		baseName+"-transformed.mid",
	)

	fmt.Println("Transforming MIDI...")
	fmt.Println("Input:", absolutePath)
	fmt.Println("Output:", outputPath)
	fmt.Println()

	result, err := midi.Transform(
		absolutePath,
		outputPath,
		midi.TransformOptions{
			Transpose: transformTranspose,
			Tempo:     transformTempo,
			Quantize:  transformQuantize,
		},
	)

	if err != nil {
		return err
	}

	fmt.Println("MIDI transformation complete")
	fmt.Println("-----------------------------")

	fmt.Printf(
		"Original notes: %d\n",
		result.OriginalNotes,
	)

	fmt.Printf(
		"Transformed:    %d\n",
		result.Transformed,
	)

	fmt.Printf(
		"Skipped:        %d\n",
		result.Skipped,
	)

	return nil
}
func printMIDIStats(
	analysis midi.MIDIAnalysis,
	stats midi.MIDIStats,
) {
	fmt.Println("MIDI Statistics")
	fmt.Println("---------------")

	fmt.Printf(
		"Total notes:   %d\n",
		stats.TotalNotes,
	)

	fmt.Printf(
		"Pitch range:   %s - %s\n",
		midi.NoteName(analysis.LowestNote),
		midi.NoteName(analysis.HighestNote),
	)

	fmt.Printf(
		"Duration:      %d - %d ticks\n",
		stats.MinDuration,
		stats.MaxDuration,
	)

	fmt.Printf(
		"Average dur.:  %.2f ticks\n",
		stats.AvgDuration,
	)

	fmt.Printf(
		"Velocity:      %d - %d\n",
		stats.MinVelocity,
		stats.MaxVelocity,
	)

	fmt.Printf(
		"Average vel.:  %.2f\n",
		stats.AvgVelocity,
	)

	fmt.Println()
	fmt.Println("Most common notes")
	fmt.Println("-----------------")

	limit := 10

	if len(stats.PitchCounts) < limit {
		limit = len(stats.PitchCounts)
	}

	for _, pitch := range stats.PitchCounts[:limit] {
		fmt.Printf(
			"%-5s %d notes\n",
			midi.NoteName(pitch.Pitch),
			pitch.Count,
		)
	}

	fmt.Println()
	fmt.Println("Duration distribution")
	fmt.Println("---------------------")

	for _, bucket := range stats.DurationBuckets {
		fmt.Printf(
			"%-15s %d notes\n",
			bucket.Name,
			bucket.Count,
		)
	}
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

var midiArrangeCmd = &cobra.Command{
	Use:   "arrange <midi-file>",
	Short: "Generate a basic multi-track arrangement",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		inputPath, err := filepath.Abs(args[0])
		if err != nil {
			return err
		}

		fmt.Println("Creating arrangement...")
		fmt.Println("Input:", inputPath)

		analysis, err := midi.Inspect(inputPath)
		if err != nil {
			return fmt.Errorf(
				"could not inspect MIDI: %w",
				err,
			)
		}

		fmt.Println(
			"Detected key:",
			midi.NoteName(analysis.LowestNote),
		)

		notes := arrangement.ConvertNotes(
			analysis.NoteEvents,
		)

		if len(notes) == 0 {
			return fmt.Errorf(
				"no notes found in MIDI file",
			)
		}

		result := arrangement.BuildBasicArrangementFromNotes(
			notes,
			1920,
		)

		outputPath := filepath.Join(
			filepath.Dir(inputPath),
			"arrangement-basic.mid",
		)

		err = arrangement.WriteMIDI(
			outputPath,
			result,
			analysis.TimeFormat,
			analysis.Tempo,
		)
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println("Arrangement complete")
		fmt.Println("--------------------")
		fmt.Println("Tracks:", len(result.Tracks))
		fmt.Println("Output:", outputPath)

		return nil
	},
}
