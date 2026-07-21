package midi

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type BasicPitch struct {
	Command string
}

func NewBasicPitch() *BasicPitch {
	return &BasicPitch{
		Command: "basic-pitch",
	}
}

func (b *BasicPitch) Check() error {
	_, err := exec.LookPath(b.Command)

	if err != nil {
		return fmt.Errorf(
			"basic-pitch was not found in PATH: %w",
			err,
		)
	}

	return nil
}

func (b *BasicPitch) Extract(
	inputPath string,
	outputDir string,
) (string, error) {
	if err := b.Check(); err != nil {
		return "", err
	}

	if _, err := os.Stat(inputPath); err != nil {
		return "", fmt.Errorf(
			"input audio file does not exist: %w",
			err,
		)
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf(
			"could not create MIDI output directory: %w",
			err,
		)
	}

	cmd := exec.Command(
		b.Command,
		outputDir,
		inputPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf(
			"basic-pitch failed: %w\n%s",
			err,
			string(output),
		)
	}

	// Basic Pitch normally generates a MIDI file based on
	// the input filename.
	midiPath, err := findMIDIFile(outputDir)
	if err != nil {
		return "", err
	}

	return midiPath, nil
}

func findMIDIFile(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf(
			"could not read MIDI output directory: %w",
			err,
		)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := filepath.Ext(entry.Name())

		if ext == ".mid" || ext == ".midi" {
			return filepath.Join(
				dir,
				entry.Name(),
			), nil
		}
	}

	return "", fmt.Errorf(
		"Basic Pitch completed but no MIDI file was found",
	)
}
