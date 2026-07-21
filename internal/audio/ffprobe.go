package audio

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
)

type FFProbeResult struct {
	Format  FFProbeFormat   `json:"format"`
	Streams []FFProbeStream `json:"streams"`
}

type FFProbeFormat struct {
	Filename   string `json:"filename"`
	FormatName string `json:"format_name"`
	Duration   string `json:"duration"`
	BitRate    string `json:"bit_rate"`
}

type FFProbeStream struct {
	CodecName  string `json:"codec_name"`
	CodecType  string `json:"codec_type"`
	SampleRate string `json:"sample_rate"`
	Channels   int    `json:"channels"`
}

func AnalyzeFile(path string) (FFProbeResult, error) {
	cmd := exec.Command(
		"ffprobe",
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		path,
	)

	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return FFProbeResult{}, fmt.Errorf(
				"ffprobe failed: %s",
				string(exitErr.Stderr),
			)
		}

		return FFProbeResult{}, fmt.Errorf(
			"could not execute ffprobe: %w",
			err,
		)
	}

	var result FFProbeResult

	if err := json.Unmarshal(output, &result); err != nil {
		return FFProbeResult{}, fmt.Errorf(
			"could not parse ffprobe output: %w",
			err,
		)
	}

	return result, nil
}

func (r FFProbeResult) AudioStream() (FFProbeStream, error) {
	for _, stream := range r.Streams {
		if stream.CodecType == "audio" {
			return stream, nil
		}
	}

	return FFProbeStream{}, fmt.Errorf("no audio stream found")
}

func (r FFProbeResult) Duration() (float64, error) {
	return strconv.ParseFloat(r.Format.Duration, 64)
}

func (r FFProbeResult) BitRate() int64 {
	bitrate, _ := strconv.ParseInt(r.Format.BitRate, 10, 64)
	return bitrate
}

func (s FFProbeStream) SampleRateInt() int {
	rate, _ := strconv.Atoi(s.SampleRate)
	return rate
}
