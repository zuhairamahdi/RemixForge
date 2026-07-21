package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zuhairamahdi/remixforge/internal/analysis"
	"github.com/zuhairamahdi/remixforge/internal/audio"
	"github.com/zuhairamahdi/remixforge/internal/project"

	"github.com/spf13/cobra"
)

var analyzeCmd = &cobra.Command{
	Use:   "analyze <audio-file>",
	Short: "Analyze an audio file",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		return analyzeAudio(args[0])
	},
}

func analyzeAudio(path string) error {
	// 1. Check that the file exists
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

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf(
			"could not resolve input path: %w",
			err,
		)
	}

	fmt.Println("Analyzing:", absolutePath)

	// 2. Ask FFprobe to inspect the file
	probe, err := audio.AnalyzeFile(absolutePath)
	if err != nil {
		return err
	}

	// 3. Find the audio stream
	stream, err := probe.AudioStream()
	if err != nil {
		return err
	}

	// 4. Extract metadata
	duration, err := probe.Duration()
	if err != nil {
		return fmt.Errorf(
			"invalid duration returned by ffprobe: %w",
			err,
		)
	}

	// 5. Build our internal analysis model
	analysisResult := analysis.AudioAnalysis{
		Version: "0.1.0",

		Source: analysis.Source{
			FileName: filepath.Base(absolutePath),
			FilePath: absolutePath,
			Format:   probe.Format.FormatName,
		},

		Audio: analysis.AudioInfo{
			DurationSeconds: duration,
			BitRate:         probe.BitRate(),
			SampleRate:      stream.SampleRateInt(),
			Channels:        stream.Channels,
			Codec:           stream.CodecName,
		},

		Analyzed: time.Now().UTC(),
	}

	// 6. Create a project name
	projectName := strings.TrimSuffix(
		filepath.Base(absolutePath),
		filepath.Ext(absolutePath),
	)

	// 7. Save the project
	projectDir, err := project.Create(
		"projects",
		projectName,
		analysisResult,
	)

	if err != nil {
		return err
	}

	// 8. Show result
	fmt.Println()
	fmt.Println("Analysis complete")
	fmt.Println("-----------------")
	fmt.Printf("Format:      %s\n", analysisResult.Source.Format)
	fmt.Printf("Codec:       %s\n", analysisResult.Audio.Codec)
	fmt.Printf("Duration:    %.2f seconds\n", analysisResult.Audio.DurationSeconds)
	fmt.Printf("Sample rate: %d Hz\n", analysisResult.Audio.SampleRate)
	fmt.Printf("Channels:    %d\n", analysisResult.Audio.Channels)
	fmt.Printf("Project:     %s\n", projectDir)

	return nil
}
