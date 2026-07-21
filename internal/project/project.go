package project

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/zuhairamahdi/remixforge/internal/analysis"
)

func Create(
	baseDir string,
	name string,
	data analysis.AudioAnalysis,
) (string, error) {
	projectDir := filepath.Join(baseDir, name)

	if err := os.MkdirAll(projectDir, 0755); err != nil {
		return "", fmt.Errorf(
			"could not create project directory: %w",
			err,
		)
	}

	analysisPath := filepath.Join(
		projectDir,
		"analysis.json",
	)

	file, err := os.Create(analysisPath)
	if err != nil {
		return "", fmt.Errorf(
			"could not create analysis file: %w",
			err,
		)
	}

	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(data); err != nil {
		return "", fmt.Errorf(
			"could not write analysis file: %w",
			err,
		)
	}

	return projectDir, nil
}
