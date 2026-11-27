package internal

import (
    "fmt"
    "strings"
    "path/filepath"

    "charm.land/lipgloss/v2"
    "charm.land/lipgloss/v2/table"
    easetime "github.com/dustin/go-humanize"
)

func PTT(d *[]ItemMeta, clr, readable, b bool) {
    items := (*d)
    rows := make([][]string, 0, len(items))

    for _, item := range items {
        size := func() string {
            if readable {
                return readableSize(item.Size)
            }
            return fmt.Sprintf("%d", item.Size)
        }()

        path := func() string {
            if item.IsDir {
		if clr {
                    return "\x1b[94m"+item.Path+"\x1b[0m"
                }
                return item.Path
            }
            if clr {
                return filepath.Join("\x1b[94m"+filepath.Dir(item.Path)+"\x1b[0m", "\x1b[92m"+filepath.Base(item.Path)+"\x1b[0m")
	    }
            return item.Path
        }()

        if b {
            rows = append(rows, []string{
                path,
            })
            continue
        }

        rows = append(rows, []string{
            item.Permission,
            strings.Join(item.OwnerNames, " "),
            size,
            easetime.Time(item.LastMDate),
            item.Icon+ " " +path,
        })
    }
// drwx------ tester1 tester2   -      2 minutes ago  📂 /d
/*    permStyle
    ownerStyle*/
    pathStyle	:= lipgloss.NewStyle().Bold(false).Padding(0, 1)
    sizeStyle	:= lipgloss.NewStyle().Bold(true).Padding(0,2)

// "Perm", "Owner", "Size", "Modified", "Path").
    t := table.New().
        Border(lipgloss.HiddenBorder()).
        StyleFunc(func(row, col int) lipgloss.Style {
            if col == 4  {
                return pathStyle
            } else if col == 2 {
                return sizeStyle
            }
            return lipgloss.NewStyle().Bold(true)//.Padding(0,1)
        }).
        Rows(rows...)

    lipgloss.Println(t.Render())
}

func readableSize(n int64) string {
    const (
        kb = 1024
        mb = kb * 1024
        gb = mb * 1024
    )

    switch {
	    case n >= gb:
        	return fmt.Sprintf("%.1f GB", float64(n)/float64(gb))
	    case n >= mb:
	        return fmt.Sprintf("%.1f MB", float64(n)/float64(mb))
	    case n >= kb:
	        return fmt.Sprintf("%.1f KB", float64(n)/float64(kb))
	    default:
	        return fmt.Sprintf("%d B", n)
    }
}
