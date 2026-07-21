package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zuhairamahdi/remixforge/internal/audio"
)

var prepareCmd = &cobra.Command{
	Use:   "prepare <audio-file>",
	Short: "Prepare an audio file for processing",
	Long: `Converts an audio file into a standardized WAV format
for further audio analysis and music processing.`,
	Args: cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		return prepareAudio(args[0])
	},
}

func prepareAudio(path string) error {
	// 1. Validate input file
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf(
			"could not access input file: %w",
			err,
		)
	}

	if info.IsDir() {
		return fmt.Errorf(
			"input path is a directory, expected an audio file",
		)
	}

	// 2. Resolve absolute path
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf(
			"could not resolve input path: %w",
			err,
		)
	}

	// 3. Create project name
	fileName := filepath.Base(absolutePath)

	projectName := strings.TrimSuffix(
		fileName,
		filepath.Ext(fileName),
	)

	// 4. Create audio directory
	audioDir := filepath.Join(
		"projects",
		projectName,
		"audio",
	)

	if err := os.MkdirAll(audioDir, 0755); err != nil {
		return fmt.Errorf(
			"could not create audio directory: %w",
			err,
		)
	}

	// 5. Define output path
	outputPath := filepath.Join(
		audioDir,
		"source.wav",
	)

	fmt.Println("Preparing audio...")
	fmt.Println("Input: ", absolutePath)
	fmt.Println("Output:", outputPath)

	// 6. Convert using FFmpeg
	if err := audio.ConvertToWAV(
		absolutePath,
		outputPath,
	); err != nil {
		return err
	}

	fmt.Println()
	fmt.Println("Preparation complete")
	fmt.Println("--------------------")
	fmt.Println("Format:      WAV")
	fmt.Println("Sample rate: 44100 Hz")
	fmt.Println("Channels:    2")
	fmt.Println("Bit depth:   16-bit")
	fmt.Println("Output:      ", outputPath)

	return nil
}
