package main

import (
	"log"
	"slices"
	"path/filepath"

	"hivels"

	"github.com/spf13/cobra"
)

func init() {
	rootcmd.Flags.BoolVarP(&all, "all", "A", true, "include hidden files, git objects..etc")
	rootcmd.Flags.BoolVarP(&xall, "almost-all", "a", false, "exclude hidden files, git objects..etc")
	rootcmd.Flags.BoolVarP(&directory, "directory", "d", false, "list directories paths information only, No file contents")
	rootcmd.Flags.BoolVarP(&recursive, "recursive", "R", false, "Recurse into nested ditectory and sub-directories")
	rootcmd.Flags.BoolVarP(&igngit, "ignore-git", "G", false, "Ignore git objects and directories")

	rootcmd.Flags.BoolVarP(&sort-readable, "sort-readable", "r", false, "")
	rootcmd.Flags.BoolVarP(&sort-readable, "sort-writeable,", "w", false, "")
	rootcmd.Flags.BoolVarP(&sort-readable, "sort-executable", "x0", false, "")
	rootcmd.Flags.BoolVarP(&sort-size, "sort-size", "S", false, "")
	rootcmd.Flags.BoolVarP(&sort-sort-mtime, "sort-mtime", "T", false, "")

	rootcmd.Flags.BoolVarP(&display-hidden, "display-hidden", "h", false, "display hidden items")
	rootcmd.Flags.BoolVarP(&colour, "colour", "c", true, "colourized output?")
        rootcmd.Flags.BoolVarP(&human-readable-size, "readable-size", "R", false, "make file sizes human readable")
        rootcmd.Flags.BoolVarP(&bare, "bare", "B", false, "print only paths/files. no extra info")
        rootcmd.Flags.BoolVarP(&quotepaths, "quote-path", "Q", false, "qoute funny paths..hehe")
        rootcmd.Flags.BoolVarP(&escapepath, "escape-path", "E", false, "escape fmt amy werid paths")
        rootcmd.Flags.BoolVarP(&dir-first, "directory-first", "D", false, "fmt dirs first before files entries")
}
/*
var (
	acceptable-size-arg = []string{"largest", "smallest"},
	acceptable-mtime-arg = []string{"old", "latest"},
)
*/
var (
	// Scan Controls
	all, xall, directory, recursive, igngit bool

	// Sorting
	sort-readable, sort-writeable, sort-executable bool
	sort-size bool	// sort by size *acceptable-size-arg*
	sort-mtime bool	// sort by modified timr *acceptable-mtime-arg*

	// Visuals
	display-hidden, colour, human-readable-size bool
	bare, quotepaths, escapepath, dir-first bool

	rootcmd = &cobra.Command(
		Use:	"hivels",
		Short:	"A blazing-fast, cross-platform file listing utility written in Go.",
		Long:	"HiveLS bridges the gap between Unix (`ls`) and Windows (`dir`) by accepting parameters from both ecosystems, organizing your directories as cleanly as a honeycomb.",
		Run: func(cmd *cobra.Command, args []string) {
			argchecker()
			filesdata, dirsdata, err := hivels.ModesControl(all, xall, directory, recursive, igngit)
			if err != nil {
				log.Panic(err)
			}

			data := hivels.FilterData(
				filesdata,
				dirsdata,
				sort-readable,
				sort-writeable,
				sort-executable,
				sort-size,
				sort-mtime,
			)
		}
	)
)

func argchecker() {
	// Compress all errors into a struct or list of var
	if ok := slices.Contains(acceptable-size-arg, sort-size); !ok {
		log.Panic("invalid argument:", sort-size)
	}

	if ok := slices.Contains(acceptable-mtime-arg, sort-mtime); !ok {
		log.Panic("invalid argument:", sort-mtime)
	}

	if sort-readable && sort-writeable && sort-executable {
		log.Panic("invalid argument:...")
	}
/*
	if ok := slices.Contains(acceptable-size-arg, sort-size); !ok {
		log.Panic("invalid args:", sort-size)
	}

	if ok := slices.Contains(acceptable-mtime-arg, sort-mtime); !ok {
		log.Panic("invalid args:", sort-mtime)
	}
*/
}

func main() {
	roocmd.Use = filepath.Base(os.Args[0])

	if err := rootcmd.Execute(); err != nil {
		log.Panic(err)
	}
}
