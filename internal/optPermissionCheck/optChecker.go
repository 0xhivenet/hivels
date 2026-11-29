package optPermissionCheck

import (
	"io"
	"os"
	"strings"
	"runtime"
	"path/filepath"
)

func IsReadable(path string) bool {
        f, err := os.Open(path)
        if err != nil {
                return false
        }
        defer f.Close()

        // On some systems, opening a directory succeeds even if listing fails.
        // ReadDir(1) ensures you can actually read its contents.
        info, err := f.Stat()
        if err == nil && info.IsDir() {
                _, err = f.ReadDir(1)
                return err == nil || err == io.EOF
        }
        return true
}

func IsWritable(path string) bool {
        info, err := os.Stat(path)
        if err != nil {
                return false
        }

        if info.IsDir() {
                // Create a temp file to verify actual write access on both Windows and Unix
                tmp, err := os.CreateTemp(path, ".permcheck-*")
                if err != nil {
                        return false
                }
                name := tmp.Name()
                tmp.Close()
                os.Remove(name)
                return true
        }

        // O_WRONLY without O_CREATE or O_TRUNC checks write access without modifying content
        f, err := os.OpenFile(path, os.O_WRONLY, 0)
        if err != nil {
                return false
        }
        f.Close()
        return true
}

func IsExecutable(path string) bool {
        info, err := os.Stat(path)
        if err != nil {
                return false
        }

        // For directories: check if traversable
        if info.IsDir() {
                _, err := os.ReadDir(path)
                return err == nil
        }

        if runtime.GOOS == "windows" {
                ext := strings.ToLower(filepath.Ext(path))
                if ext == "" {
                        return false
                }
                pathExt := os.Getenv("PATHEXT")
                if pathExt == "" {
                        pathExt = ".com;.exe;.bat;.cmd"
                }
                for _, allowed := range strings.Split(strings.ToLower(pathExt), ";") {
                        if ext == allowed {
                                return true
                        }
                }
                return false
        }

        // Unix-like systems: check if any execute bit (user, group, or other) is set
        return info.Mode().Perm()&0111 != 0
}
