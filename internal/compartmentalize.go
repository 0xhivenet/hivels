package internal

import (
	"slices"
	"cmp"
)

func FilterData(d *[]ItemMeta, sortperm []string, sortZ, sortMT bool) *[]ItemMeta {
    out		:= make([]ItemMeta, 0, len((*d)))
    sR, sW, sE	:= slices.Contains(sortperm, "readable"), slices.Contains(sortperm, "writable"), slices.Contains(sortperm, "executable")
    for _, entry := range (*d) {
        if (sR || sW || sE) &&
            !(sR && entry.Attributes.Readable) &&
            !(sW && entry.Attributes.Writable) &&
            !(sE && entry.Attributes.Executable) {
            continue
        }
        out = append(out, entry)
    }

    switch {
        case sortZ && sortMT:
            slices.SortFunc(out, func(a, b ItemMeta) int {
                return cmp.Or(
                    cmp.Compare(a.Size, b.Size),
                    a.LastMDate.Compare(b.LastMDate),
                )
            })
        case sortZ:
            slices.SortFunc(out, func(a, b ItemMeta) int {
                return cmp.Compare(a.Size, b.Size)
            })
        case sortMT:
            slices.SortFunc(out, func(a, b ItemMeta) int {
                return a.LastMDate.Compare(b.LastMDate)
            })
    }

    return &out
}
