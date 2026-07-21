package audio

import (
	"fmt"
	"os"
	"os/exec"
)

func ConvertToWAV(inputPath string, outputPath string) error {
	if _, err := os.Stat(inputPath); err != nil {
		return fmt.Errorf("input file does not exist: %w", err)
	}

	cmd := exec.Command(
		"ffmpeg",
		"-y",
		"-i", inputPath,

		// Standard format for our processing pipeline.
		"-ar", "44100",
		"-ac", "2",
		"-sample_fmt", "s16",

		outputPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"ffmpeg conversion failed: %w\n%s",
			err,
			string(output),
		)
	}

	return nil
}
