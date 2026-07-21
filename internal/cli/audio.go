package cli

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zuhairamahdi/remixforge/internal/audio"
)

var renderSoundFont string
var renderSampleRate int

var renderCmd = &cobra.Command{
	Use:   "render <midi-file>",
	Short: "Render MIDI to WAV",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		return renderMIDI(args[0])
	},
}

func init() {
	renderCmd.Flags().StringVar(
		&renderSoundFont,
		"soundfont",
		"/usr/share/soundfonts/FluidR3_GM.sf2",
		"path to SoundFont",
	)

	renderCmd.Flags().IntVar(
		&renderSampleRate,
		"sample-rate",
		44100,
		"output sample rate",
	)
}

func renderMIDI(inputPath string) error {
	absolutePath, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf(
			"could not resolve MIDI path: %w",
			err,
		)
	}

	baseName := strings.TrimSuffix(
		filepath.Base(absolutePath),
		filepath.Ext(absolutePath),
	)

	outputPath := filepath.Join(
		filepath.Dir(absolutePath),
		baseName+".wav",
	)

	fmt.Println("Rendering MIDI...")
	fmt.Println("Input:", absolutePath)
	fmt.Println("Output:", outputPath)
	fmt.Println()

	err = audio.RenderMIDI(
		absolutePath,
		outputPath,
		audio.RenderOptions{
			SoundFont:  renderSoundFont,
			SampleRate: renderSampleRate,
		},
	)

	if err != nil {
		return err
	}

	fmt.Println("Rendering complete")
	fmt.Println("------------------")
	fmt.Println("Output:", outputPath)

	return nil
}
