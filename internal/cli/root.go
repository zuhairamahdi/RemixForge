package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "remixforge",
	Short: "Reimagine game music in new genres and styles",
	Long: `RemixForge analyzes existing music and helps create
new arrangements in different genres and styles.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(
		analyzeCmd,
		prepareCmd,
		extractCmd,
		midiCmd,
		renderCmd,
	)
	extractCmd.AddCommand(
		extractMelodyCmd,
	)
	midiCmd.AddCommand(
		midiInspectCmd,
		midiStatsCmd,
		midiCleanCmd,
		midiTransformCmd,
		midiArrangeCmd,
	)
	rootCmd.SetOut(os.Stdout)
	rootCmd.SetErr(os.Stderr)

	rootCmd.SilenceUsage = true

	rootCmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return fmt.Errorf("invalid command options: %w", err)
	})
}
