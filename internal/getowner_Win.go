//go:build windows

package internal

import "golang.org/x/sys/windows"

func Getowners(path string) []string {
    absPath, err := windows.UTF16PtrFromString(path)
    if err != nil {
        return []string{"No Metadata"}
    }

    var sd *windows.SECURITY_DESCRIPTOR
    err = windows.GetFileSecurity(
        absPath,
        windows.OWNER_SECURITY_INFORMATION,
        &sd,
    )
    if err != nil {
        return []string{"No Metadata"}
    }

    ownerSID, _, err := sd.Owner()
    if err != nil {
        return []string{"No Metadata"}
    }

    account, domain, _, err := ownerSID.LookupAccount("")
    if err != nil {
        // Return the SID when it cannot be resolved to an account name.
        return []string{ownerSID.String()}
    }

    name := account
    if domain != "" {
        name = domain + `\` + account
    }
    return []string{name}
}
