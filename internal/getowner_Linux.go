//go:build !windows

package internal

import (
        "io/fs"
        "os/user"
        "strconv"
        "syscall"
)

func Getowners(info fs.FileInfo) []string {
        if info == nil {
                return []string{"Unavailable (No File Metadata)"}
        }

        stat, ok := info.Sys().(*syscall.Stat_t)
        if !ok || stat == nil {
                return []string{"Unresolved Owner (Unsupported Filesystem)"}
        }

        uidStr := strconv.FormatUint(uint64(stat.Uid), 10)
        gidStr := strconv.FormatUint(uint64(stat.Gid), 10)

        // Resolve User Name
//      ownerName := fmt.Sprintf("Unresolved User (UID: %s)", uidStr)
        ownerName := uidStr
        if u, err := user.LookupId(uidStr); err == nil && u.Username != "" {
                ownerName = u.Username
        }

        // Resolve Group Name
//      groupName := fmt.Sprintf("Unresolved Group (GID: %s)", gidStr)
        groupName := gidStr
        if g, err := user.LookupGroupId(gidStr); err == nil && g.Name != "" {
                groupName = g.Name
        }

        return []string{ownerName, groupName}
}
