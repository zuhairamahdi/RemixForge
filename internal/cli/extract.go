package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/zuhairamahdi/remixforge/internal/midi"
)

var extractCmd = &cobra.Command{
	Use:   "extract",
	Short: "Extract musical information from audio",
}

var extractMelodyCmd = &cobra.Command{
	Use:   "melody <audio-file>",
	Short: "Extract a melody from an audio file",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		return extractMelody(args[0])
	},
}

func extractMelody(inputPath string) error {
	// 1. Validate input
	info, err := os.Stat(inputPath)
	if err != nil {
		return fmt.Errorf(
			"could not access input audio: %w",
			err,
		)
	}

	if info.IsDir() {
		return fmt.Errorf(
			"input path is a directory",
		)
	}

	absolutePath, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf(
			"could not resolve input path: %w",
			err,
		)
	}

	// 2. Determine project name
	//
	// Expected input:
	//
	// projects/
	// └── 1-02.PalletTownTheme/
	//     └── audio/
	//         └── source.wav
	//
	// Therefore:
	//
	// inputPath
	//     parent: audio
	//     parent: project
	projectDir := filepath.Dir(
		filepath.Dir(absolutePath),
	)

	projectName := filepath.Base(projectDir)

	midiDir := filepath.Join(
		projectDir,
		"midi",
	)

	fmt.Println("Extracting melody...")
	fmt.Println("Input: ", absolutePath)
	fmt.Println("Project:", projectName)
	fmt.Println("Output:", midiDir)

	// 3. Run Basic Pitch
	extractor := midi.NewBasicPitch()

	midiPath, err := extractor.Extract(
		absolutePath,
		midiDir,
	)

	if err != nil {
		return err
	}

	// 4. Rename generated MIDI file
	finalPath := filepath.Join(
		midiDir,
		"melody.mid",
	)

	if midiPath != finalPath {
		if err := os.Rename(
			midiPath,
			finalPath,
		); err != nil {
			return fmt.Errorf(
				"could not rename MIDI file: %w",
				err,
			)
		}
	}

	fmt.Println()
	fmt.Println("Melody extraction complete")
	fmt.Println("--------------------------")
	fmt.Println("MIDI:", finalPath)

	return nil
}
