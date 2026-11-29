package internal

import (
    "fmt"
    "path/filepath"
    "strings"

    "charm.land/lipgloss/v2"
    "charm.land/lipgloss/v2/table"
    easetime "github.com/dustin/go-humanize"
)

func PTT(d *[]ItemMeta, clr, readable, b, icon bool) {
    if d == nil {
        return
    }

    items := *d
    rows := make([][]string, 0, len(items))

    for _, item := range items {
        path := displayPath(item.Path, item.IsDir, clr)

        // Compact mode: show paths only.
        if b {
            rows = append(rows, []string{path})
            continue
        }

        if icon && item.Icon != "" {
            path = item.Icon + " " + path
        }

        size := fmt.Sprintf("%d B", item.Size)
        if readable {
            size = readableSize(item.Size)
        }

        rows = append(rows, []string{
            item.Permission,
            strings.Join(item.OwnerNames, " "),
            size,
            easetime.Time(item.LastMDate),
            path,
        })
    }

    if b {
        t := table.New().
            Border(lipgloss.HiddenBorder()).
            StyleFunc(func(row, col int) lipgloss.Style {
                return lipgloss.NewStyle().
                    Foreground(lipgloss.Color("252")).
                    Padding(0, 1)
            }).
            Rows(rows...)

        lipgloss.Println(t.Render())
        return
    }

    t := table.New().
        Border(lipgloss.HiddenBorder()).
        StyleFunc(func(row, col int) lipgloss.Style {
            switch col {
            case 0: // Permissions
                return lipgloss.NewStyle().
                    Foreground(lipgloss.Color("141")).
                    Padding(0, 1)
            case 1: // Owner
                return lipgloss.NewStyle().
                    Foreground(lipgloss.Color("109")).
                    Padding(0, 1)
            case 2: // Size
                return lipgloss.NewStyle().
                    Foreground(lipgloss.Color("221")).
                    Align(lipgloss.Right).
                    Padding(0, 1)
            case 3: // Modified
                return lipgloss.NewStyle().
                    Foreground(lipgloss.Color("245")).
                    Padding(0, 1)
            case 4: // Name / path
                return lipgloss.NewStyle().
                    Foreground(lipgloss.Color("252")).
                    Padding(0, 1)
            default:
                return lipgloss.NewStyle()
            }
        }).
        Rows(rows...)

    lipgloss.Println(t.Render())
}

func displayPath(path string, isDir, color bool) string {
    if !color {
        return path
    }

    if isDir {
        return lipgloss.NewStyle().
            Foreground(lipgloss.Color("39")).
            Bold(true).
            Render(path)
    }

    dir := filepath.Dir(path)
    name := filepath.Base(path)

    return lipgloss.NewStyle().
        Foreground(lipgloss.Color("245")).
        Render(filepath.Join(dir, lipgloss.NewStyle().
            Foreground(lipgloss.Color("252")).
            Render(name)))
}

func readableSize(n int64) string {
    const (
        kb = 1024
        mb = kb * 1024
        gb = mb * 1024
    )

    switch {
    case n >= gb:
        return fmt.Sprintf("%.1f GB", float64(n)/gb)
    case n >= mb:
        return fmt.Sprintf("%.1f MB", float64(n)/mb)
    case n >= kb:
        return fmt.Sprintf("%.1f KB", float64(n)/kb)
    default:
        return fmt.Sprintf("%d B", n)
    }
}
