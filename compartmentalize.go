package hivels

import (
	"slices"
)
/*

                        data := hivels.FilterData(
                                filesdata,
                                dirsdata,
                                sort-readable,
                                sort-writeable,
                                sort-executable,
                                sort-size,
                                sort-mtime,

type Attribute struct {
        Writeable, Readable, Executable bool
}

type File struct {
        FilePath        string
        LastMDate       time.Time
        Icon            string
        OwnerNames      []string
//      Hidden          bool
        Permission      string
        Size            int64
        Attributes      Attribute
}

type Dir struct {
        DirPath        string
        OwnerNames     []string
//        Hidden         bool
        Permission     string
        Size           int64
        Attributes     Attribute
}
*/

var (
	pool = hivels.Pool
)

func FilterData(fdata *[]hivels.File, dirdata *[]hivels.Dir, sR, sW, sE, sZ, sMT bool) {
	pool.Submit(func() {
		sortFiles(fdata, sr, sw, se, sz, sortMT)
	})
}


func sortDirs(d *hivels.Dirs, sortR, sortW, sortE, sortZ, sortMT bool) {
	output := []hivels.Dir{}

	var sortSize = func(f *[]hivels.Dir) {
		sort.Slice((*f), func(i, j int) bool {
			return (*f)[i].Size < (*f)[j].Size // ascending
		})
	}

	var sortTime = func(f *[]hivels.Dir) {
		sort.Slice((*f), func(i, j int) bool {
			return (*f)[i].LastMDate.Before((*f)[j].LastMDate)
		})
	}

	for _, entry := range (*d) {
		if sortR || sortW || sortE {
			if sortR {
				if entry.Attributes.Readable {
					output = append(output, entry)
				}
			}
			if sortW {
	                        if entry.Attributes.Writeable {
                        	        output = append(output, entry)
                	        }
        	        }
			if sortE {
                	        if entry.Attributes.Executable {
        	                        output = append(output, entry)
	                        }
	                }
		} else {
			*output = d
		}
	}

	if sortZ {
		sortSize(&output)
	}

	if sortMT {
		sortTime(&output
	}
}

func sortFiles(d *hivels.Files, sortR, sortW, sortE, sortZ, sortMT bool) {
        output := []hivels.File{}

        for _, entry := range (*d) {
                if sortR {
                        if entry.Attributes.Readable {
                                output = append(output, entry)
                        }
                }
                if sortW {
                        if entry.Attributes.Writeable {
                                output = append(output, entry)
                        }
                }
                if sortE {
                        if entry.Attributes.Executable {
                                output = append(output, entry)
                        }
                }
        }
}
