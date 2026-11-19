package main

import (
//	"fmt"
	"log"
	"os"
	//	"slices"
	"path/filepath"

	internal "hivels/internal"
	"github.com/spf13/cobra"
)

func init() {
	rootcmd.Flags().BoolVarP(&all, "all", "A", true, "include hidden files, git objects..etc")
	rootcmd.Flags().BoolVarP(&xall, "almost-all", "a", false, "exclude hidden files, git objects..etc")
	rootcmd.Flags().BoolVarP(&directory, "directory", "d", false, "list directories paths information only, No file contents")
	rootcmd.Flags().BoolVarP(&recursive, "recursive", "R", false, "Recurse into nested ditectory and sub-directories")

	rootcmd.Flags().BoolVarP(&igngit, "ignore-git", "G", false, "Ignore git objects and directories")

	rootcmd.Flags().BoolVarP(&sort_readable, "sort-readable", "r", false, "")
	rootcmd.Flags().BoolVarP(&sort_readable, "sort-writeable,", "w", false, "")
	rootcmd.Flags().BoolVarP(&sort_readable, "sort-executable", "x", false, "")
	rootcmd.Flags().BoolVarP(&sort_size, "sort-size", "S", false, "")
	rootcmd.Flags().BoolVarP(&sort_mtime, "sort-mtime", "T", false, "")

//	rootcmd.Flags().BoolVarP(&display_hidden, "display-hidden", "H", false, "display hidden items")
	rootcmd.Flags().BoolVarP(&colour, "colour", "c", true, "colourized output?")
	rootcmd.Flags().BoolVarP(&human_readable_size, "readable-size", "Z", false, "make file sizes human readable")
	rootcmd.Flags().BoolVarP(&bare, "bare", "B", false, "print only paths/files. no extra info")
	rootcmd.Flags().BoolVarP(&quotepaths, "quote-path", "Q", false, "qoute funny paths..hehe")
	rootcmd.Flags().BoolVarP(&escapepath, "escape-path", "E", false, "escape fmt amy werid paths")
//	rootcmd.Flags().BoolVarP(&dir_first, "directory-first", "D", false, "fmt dirs first before files entries")
}

/*
var (

	acceptable_size_arg = []string{"largest", "smallest"},
	acceptable_mtime_arg = []string{"old", "latest"},

)
*/
var (
	// Scan Controls
	all, xall, directory, recursive, igngit bool

	// Sorting
	sort_readable, sort_writeable, sort_executable bool
	sort_size                                      bool // sort by size *acceptable_size_arg*
	sort_mtime                                     bool // sort by modified timr *acceptable_mtime_arg*

	// Visuals
	colour, human_readable_size	bool
	bare, quotepaths, escapepath	bool

	rootcmd = &cobra.Command{
		Use:   "hivels",
		Short: "A blazing-fast, cross-platform file listing utility written in Go.",
		Long:  "HiveLS bridges the gap between Unix (`ls`) and Windows (`dir`) by accepting parameters from both ecosystems, organizing your directories as cleanly as a honeycomb.",
		Args: cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			//			argchecker()
			data, err := internal.ModesControl(all, xall, directory, recursive, igngit, args)
			if err != nil {
				log.Panic(err)
			}

			sorted_data := internal.FilterData(
				data,
				sort_readable,
				sort_writeable,
				sort_executable,
				sort_size,
				sort_mtime,
			)

			internal.PTT(
				sorted_data,
				colour,
				human_readable_size,
				bare,
				quotepaths,
				escapepath,
//				dir_first,
			)
/*			for _, v := range (*sorted_data) {
				fmt.Println(v)
			}
*/
		},
	}
)

/*
func argchecker() {
	// Compress all errors into a struct or list of var
	if ok := slices.Contains(acceptable_size_arg, sort_size); !ok {
		log.Panic("invalid argument:", sort_size)
	}
7
	if ok := slices.Contains(acceptable_mtime_arg, sort_mtime); !ok {
		log.Panic("invalid argument:", sort_mtime)
	}

	if sort_readable && sort_writeable && sort_executable {
		log.Panic("invalid argument:...")
	}
/*
	if ok := slices.Contains(acceptable_size_arg, sort_size); !ok {
		log.Panic("invalid args:", sort_size)
	}

	if ok := slices.Contains(acceptable_mtime_arg, sort_mtime); !ok {
		log.Panic("invalid args:", sort_mtime)
	}
}
*/

func main() {
	rootcmd.Use = filepath.Base(os.Args[0])

	if err := rootcmd.Execute(); err != nil {
		log.Panic(err)
	}
}
