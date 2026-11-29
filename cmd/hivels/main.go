package main

import (
//	"fmt"
	"os"
	"path/filepath"

	"hivels/internal"

	"github.com/spf13/cobra"
)

const version = "0.1.0"

var (
	// Scan Controls
	almostAll  bool
	directory  bool
	recursive  bool
	ignoredFPs []string

	// Sorting
	sortByPerm []string
	sortSize   bool
	sortMtime  bool

	// Visuals
	colour            bool
	humanReadableSize bool
	bare              bool
	iconDisplay	  bool
)

var rootCmd = &cobra.Command{
	Use:     "hivels [path]",
	Short:   "A cross-platform file listing utility written in Go.",
	Long:    "HiveLS bridges the gap between Unix (ls) and Windows (dir) by accepting parameters from both ecosystems, organizing your directories as cleanly as a honeycomb.",
	Version: version,
	Args:    cobra.MaximumNArgs(1),
	// Prevents Cobra from printing usage text on runtime errors
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		data, err := internal.ModesControl(almostAll, directory, recursive, ignoredFPs, args)
		if err != nil {
			return err
		}

		sortedData := internal.FilterData(
			data,
			sortByPerm,
			sortSize,
			sortMtime,
		)

		internal.PTT(
			sortedData,
			colour,
			humanReadableSize,
			bare,
			iconDisplay,
		)

		return nil
	},
}

func init() {
	// Scan Controls
	rootCmd.Flags().BoolVarP(&almostAll, "almost-all", "a", false, "include hidden files and directories (excluding . and ..)")
	rootCmd.Flags().BoolVarP(&directory, "directory", "d", false, "list directories themselves, not their contents")
	rootCmd.Flags().BoolVarP(&recursive, "recursive", "R", false, "list subdirectories recursively")
	rootCmd.Flags().StringSliceVarP(&ignoredFPs, "ignore", "G", []string{}, "comma-separated list of file or directory patterns to ignore")

	// Sorting & Filtering
	rootCmd.Flags().StringSliceVarP(&sortByPerm, "sort-by-permission", "x", []string{}, "filter or sort entries by specific permission modes (e.g., rwx, 755)")
	rootCmd.Flags().BoolVarP(&sortSize, "sort-size", "S", false, "sort entries by file size, largest first")
	rootCmd.Flags().BoolVarP(&sortMtime, "sort-mtime", "T", false, "sort entries by modification time, newest first")

	// Visuals
	rootCmd.Flags().BoolVarP(&colour, "colour", "c", false, "enable colorized output based on file type")
	rootCmd.Flags().BoolVarP(&humanReadableSize, "readable-size", "Z", false, "print file sizes in human-readable format (e.g., 1K, 234M, 2G)")
	rootCmd.Flags().BoolVarP(&bare, "bare", "B", false, "display only file and directory names without metadata")
	rootCmd.Flags().BoolVarP(&iconDisplay, "icons", "i", false, "allow icon display along side path.")

	// Customize the built-in --version flag shorthand to -V (Cobra defaults to -v)
	rootCmd.Flags().BoolP("version", "V", false, "display the current version of hivels")
}

func main() {
	rootCmd.Use = filepath.Base(os.Args[0]) + " [path]"

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
