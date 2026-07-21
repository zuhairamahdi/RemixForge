package analysis

import "time"

type AudioAnalysis struct {
	Version  string    `json:"version"`
	Source   Source    `json:"source"`
	Audio    AudioInfo `json:"audio"`
	Analyzed time.Time `json:"analyzed_at"`
}

type Source struct {
	FileName string `json:"file_name"`
	FilePath string `json:"file_path"`
	Format   string `json:"format"`
}

type AudioInfo struct {
	DurationSeconds float64 `json:"duration_seconds"`
	BitRate         int64   `json:"bit_rate"`
	SampleRate      int     `json:"sample_rate"`
	Channels        int     `json:"channels"`
	Codec           string  `json:"codec"`
}
