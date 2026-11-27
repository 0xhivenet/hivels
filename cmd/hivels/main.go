package main

import (
	"log"
	"os"
	"path/filepath"

	internal "hivels/internal"
	"github.com/spf13/cobra"
)

func init() {
	rootcmd.Flags().BoolVarP(&xall, "almost-all", "a", false, "exclude hidden files, git objects..etc")
	rootcmd.Flags().BoolVarP(&directory, "directory", "d", false, "list directories paths information only, No file contents")
	rootcmd.Flags().BoolVarP(&recursive, "recursive", "R", false, "Recurse into nested directory and sub-directories")

	rootcmd.Flags().StringSliceVarP(&ignoredfps, "ignore", "G", []string{}, "Ignore stated files objects and directories")

	rootcmd.Flags().StringSliceVarP(&sort_by_perm, "sort-by-permission", "x", []string{}, "")

	rootcmd.Flags().BoolVarP(&sort_size, "sort-size", "S", false, "")
	rootcmd.Flags().BoolVarP(&sort_mtime, "sort-mtime", "T", false, "")
	rootcmd.Flags().BoolVarP(&colour, "colour", "c", false, "colourized output?")
	rootcmd.Flags().BoolVarP(&human_readable_size, "readable-size", "Z", false, "make file sizes human readable")
	rootcmd.Flags().BoolVarP(&bare, "bare", "B", false, "print only paths/files. no extra info")
}

var (
	// Scan Controls
	xall		bool
	directory	bool
	recursive	bool
	ignoredfps	[]string

	// Sorting
        sort_by_perm	[]string
	sort_size	bool // sort by size *acceptable_size_arg*
	sort_mtime	bool // sort by modified timr *acceptable_mtime_arg*

	// Visuals
	colour		bool
	human_readable_size	bool
	bare		bool

	rootcmd = &cobra.Command{
		Use:   "hivels",
		Short: "A blazing-fast, cross-platform file listing utility written in Go.",
		Long:  "HiveLS bridges the gap between Unix (`ls`) and Windows (`dir`) by accepting parameters from both ecosystems, organizing your directories as cleanly as a honeycomb.",
		Args: cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			data, err := internal.ModesControl(xall, directory, recursive, ignoredfps, args)
			if err != nil {
				log.Panic(err)
			}

			sorted_data := internal.FilterData(
				data,
				sort_by_perm,
				sort_size,
				sort_mtime,
			)

			internal.PTT(
				sorted_data,
				colour,
				human_readable_size,
				bare,
			)
		},
	}
)

func main() {
	rootcmd.Use = filepath.Base(os.Args[0])
	if err := rootcmd.Execute(); err != nil {
		log.Panic(err)
	}
}
