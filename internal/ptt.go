package internal

import (
	"fmt"
	"os"
	"strings"
	"path/filepath"
)
/*
type Attribute struct {
        Writeable, Readable, Executable bool
}

type ItemMeta struct {
        Path            string
        IsDir           bool
        LastMDate       string
        Icon            string
        OwnerNames      []string
        Permission      string
        Size            int64
        Attributes      Attribute
}
-rw-------. [u0_a669 u0_a669]  132mb Nov 19 20:32 ptt.go
*/

func PTT(d *[]ItemMeta, clr, readable, b, q, esfp bool) {
	entries := (*d)
	fmt.Println("total", len(entries))
	for _, each := range entries {
		if b {
			output := fmt.Sprintf(
				"%v",
				func() string {
					if clr {
						return colourizefp(each.Path)
					}
					return each.Path
				}(),
			)
			fmt.Println(output)
			continue
		}
		output := fmt.Sprintf(
			"%s %v %s %s %s",
			each.Permission,
			each.OwnerNames,
			func() string {
				if readable {
					return readableSize(int(each.Size))
				}
				return string(each.Size)
			}(),
			each.LastMDate,
			func() string {
				if clr {
					return colourizefp(each.Path)
				}
				return each.Path
			}(),
		)
		fmt.Println(output)
	}
}

func readableSize(n int) string {
	mb := 1024*1024 // 1mb
	kb := 1024
	if n >= mb {
		return fmt.Sprintf("%5d MB", n)
	} else if n >= kb && n <= (mb-1) {
		return fmt.Sprintf("%5d KB", n)
	}
	return fmt.Sprintf("%5d B", n)
}

func colourizefp(s string) string {
	resetA		:=	"\x1b[0m"
	cyan		:=	"\x1b[36m"
	magenta		:=	"\x1b[35m"
	info, _ := os.Lstat(s) // Likely future bug. err's should be treated
	if n := info.IsDir(); n {
		return fmt.Sprintf("%v%s%v", cyan, s, resetA)
	}

	fp := fmt.Sprintf("%v%s%v", magenta, info.Name(), resetA)
	dir := fmt.Sprintf("%v%s%v", cyan, filepath.Dir(s), resetA)
	news := strings.Replace(s, info.Name(), fp, -1)
	news = strings.Replace(news, filepath.Dir(s), dir, -1)

	return news
}
