package internal

import (
	"slices"
	"cmp"
	"time"
)
/*
type Attribute struct {
        Writeable, Readable, Executable bool
}

type ItemMeta struct {
        Path            string
        IsDir           bool
        LastMDate       time.Time
        Icon            string
        OwnerNames      []string
        Permission      string
        Size            int64
        Attributes      Attribute
}
*/
var (
	out []ItemMeta
)

func FilterData(d *[]ItemMeta, sortR, sortW, sortE, sortZ, sortMT bool) (*[]ItemMeta) {
        for _, entry := range (*d) {
                if sortR || sortW || sortE {
                        if sortR {
                                if entry.Attributes.Readable {
                                        out = append(out, entry)
                                }
                        }
                        if sortW {
                                if entry.Attributes.Writeable {
                                        out = append(out, entry)
                                }
                        }
                        if sortE {
                                if entry.Attributes.Executable {
                                        out = append(out, entry)
                                }
                        }
                } else {
                        out = (*d)
                }
        }

	if sortZ && sortMT {
	        slices.SortFunc(out, func(a, b ItemMeta) int {
	                return cmp.Or(
				cmp.Compare(a.Size, b.Size),
				func() int {
					atimestr, _ := time.Parse("Nov 2 2026, 03:04:06", a.LastMDate)
					btimestr, _ := time.Parse("Nov 2 2026, 03:04:06", b.LastMDate)
					return atimestr.Compare(btimestr)
				}(),
			)
        	})
	} else if sortZ {
                slices.SortFunc(out, func(a, b ItemMeta) int {
                        return cmp.Compare(a.Size, b.Size)
                })
	} else if sortMT {
                slices.SortFunc(out, func(a, b ItemMeta) int {
                        return func() int {
				atimestr, _ := time.Parse("Nov 2 2026, 03:04:06", a.LastMDate)
				btimestr, _ := time.Parse("Nov 2 2026, 03:04:06", b.LastMDate)
				return atimestr.Compare(btimestr)
//				a.LastMDate.Compare(b.LastMDate)
			}()
                })
	}

        return &out
}
