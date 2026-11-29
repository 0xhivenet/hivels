//go:build windows

package internal

import "io/fs"

func Getowners(info fs.FileInfo) []string {
        if info == nil {
                return []string{"Unavailable (No File Metadata)"}
        }

        return []string{"Owner Metadata Unavailable (Windows ACL)"}
}
