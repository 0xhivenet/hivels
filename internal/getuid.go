package internal

import (
        "io/fs"
        "os/user"
        "strconv"
        "syscall"
	"runtime"
)

func GetUid(dd fs.FileInfo) []string {
        if runtime.GOOS != "windows" {
		return getownerLinux(dd)
	}

	return getownerWindows(dd)
}

func getownerWindows(info fs.FileInfo) []string {
	if info == nil {
		return []string{"Unavailable (No File Metadata)"}
	}

	return []string{"Owner Metadata Unavailable (Windows ACL)"}
}


func getownerLinux(info fs.FileInfo) []string {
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
//	ownerName := fmt.Sprintf("Unresolved User (UID: %s)", uidStr)
	ownerName := uidStr
	if u, err := user.LookupId(uidStr); err == nil && u.Username != "" {
		ownerName = u.Username
	}

	// Resolve Group Name
//	groupName := fmt.Sprintf("Unresolved Group (GID: %s)", gidStr)
	groupName := gidStr
	if g, err := user.LookupGroupId(gidStr); err == nil && g.Name != "" {
		groupName = g.Name
	}

	return []string{ownerName, groupName}
}

