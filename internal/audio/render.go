package audio

import (
	"fmt"
	"os/exec"
)

type RenderOptions struct {
	SoundFont  string
	SampleRate int
}

func RenderMIDI(
	midiPath string,
	outputPath string,
	options RenderOptions,
) error {
	if options.SampleRate == 0 {
		options.SampleRate = 44100
	}

	args := []string{
		"-ni",
		"-F",
		outputPath,
		"-r",
		fmt.Sprintf("%d", options.SampleRate),
	}

	if options.SoundFont != "" {
		args = append(
			args,
			options.SoundFont,
			midiPath,
		)
	} else {
		return fmt.Errorf(
			"soundfont is required",
		)
	}

	cmd := exec.Command(
		"fluidsynth",
		args...,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"fluidsynth failed: %w\n%s",
			err,
			output,
		)
	}

	return nil
}
