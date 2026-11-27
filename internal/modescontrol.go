package internal

import (
	"os"
	"io"
	"io/fs"
	"sync"
	"slices"
	"strings"
	"time"
	"runtime"
	"path/filepath"
	"github.com/alitto/pond/v2"
)

type Iconmap map[string]string

type Attribute struct {
        Writable, Readable, Executable bool
}

type ItemMeta struct {
        Path		string
        Icon            string
        Permission      string

        OwnerNames      []string

	IsDir		bool

        LastMDate       time.Time

        Size            int64

        Attributes      Attribute
}

var (
	mux		sync.Mutex
	ignoredItems = map[string][]string{
		"files":	[]string{".git", "__pycache__"},
		"dirs":		[]string{".gitignore", ".ignore"},
	}
)

var fileiconmap = Iconmap{
        // --- Documents & Text ---
        ".txt":  "📄", // Plain Text
        ".md":   "📝", // Markdown Document
        ".pdf":  "📕", // PDF Document
        ".docx": "🟦", // Word Document (PC)
        ".odt":  "📜", // OpenDocument Text (Linux standard)
        ".xlsx": "🟩", // Excel Spreadsheet
        ".pptx": "🟧", // PowerPoint Presentation

        // Native Preview Focus) ---
        ".html":  "🌐", // HTML Web Page
        ".htm":   "🌐", // HTML Web Page (Alternative)
        ".css":   "🎨", // Cascading Style Sheets
        ".js":    "🟨", // JavaScript Source (Native System Code)
        ".mjs":   "🟨", // ES Module JavaScript File
        ".ts":    "🔷", // TypeScript File

        // --- Web Layout Frameworks & 

        // Preprocessors ---
        ".jsx":   "⚛️", // React JSX File
        ".tsx":   "⚛️", // React TSX File
        ".vue":   "🟢", // Vue.js Single File Component
        ".svelte":"🧡", // Svelte Component File
        ".scss":  "💅", // Sassy CSS Preprocessor
        ".sass":  "💅", // Syntactically Awesome Style Sheets
        ".less":  "📉", // LESS Style Sheet File

        // --- System Programming & Heavy Back-End (LSP Enabled) ---
        ".go":    "🐹", // Go Source Code
        ".py":    "🐍", // Python Script (LSP Supported)
        ".pyw":   "🐍", // Python GUI Script
        ".c":     "🟪", // C Source Code
        ".cpp":   "🟦", // C++ Source Code
        ".h":     "📁", // C/C++ Header File
        ".rs":    "🦀", // Rust Source Code
        ".java":  "☕", // Java Source File
        ".kt":    "🔮", // Kotlin Source Code
        ".swift": "🐦", // Swift Source Code
        ".php":   "🐘", // PHP Hypertext Preprocessor Script
        ".rb":    "💎", // Ruby Script
        ".dart":  "🎯", // Dart Language File

        // --- Shell Scripting & Automated Terminals (Alpine Terminal Sync) ---
        ".sh":    "🐚", // Shell Script (Linux Bash/Zsh)
        ".bash":  "🐚", // GNU Bash Script
        ".bat":   "⚙️", // Batch File (Windows Legacy Script)
        ".ps1":   "🛡️", // PowerShell Script 

        // --- Serialization, Data Transfer & Configs ---
        ".json":  "🗂️", // JSON Data File
        ".json5": "🗂️", // JSON5 Data File (Extended JSON)
        ".yaml":  "📝", // YAML Ain't Markup Language File
        ".yml":   "📝", // Alternative YAML Structure
        ".xml":   "🪵", // Extensible Markup Language
        ".toml":  "📌", // Tom's Obvious Minimal Language Config File

        // --- System & Executables ---
        ".exe":  "💿", // Executable Application (Windows)
        ".msi":  "📦", // Installer Package (Windows)
        ".deb":  "🍥", // Debian Package (Linux Ubuntu/Debian)
        ".rpm":  "📦", // Red Hat Package (Linux Fedora/RHEL)
        ".bin":  "🤖", // Binary Executable (Linux/Unix)
        ".sys":  "🛠️", // System File
        ".dll":  "⚙️", // Dynamic Link Library (Windows)
        ".so":   "🔗", // Shared Object Library (Linux)

        // --- Media (Images, Video, Audio) ---
        ".png":  "🖼️", // Portable Network Graphics
        ".jpg":  "📸", // JPEG Image
        ".svg":  "🎨", // Scalable Vector Graphics
        ".mp4":  "🎬", // MPEG-4 Video
        ".mkv":  "🎞️", // Matroska Video (Common on Linux/PC)
        ".mp3":  "🎵", // MP3 Audio File
        ".wav":  "🔊", // Waveform Audio

        // --- Archives & Compression ---
        ".zip":  "🤐", // Zip Compressed Archive
        ".rar":  "📦", // WinRAR Archive (PC)
        ".tar":  "📦", // Tarball Archive (Linux)
        ".gz":   "🗜️", // Gzip Compressed File (Linux)
        ".7z":   "🗄️", // 7-Zip Archive

        // --- Specialized/Linux Specific ---
        ".desktop": "🖥️", // Linux Application Shortcut
        ".conf":    "🔧", // Configuration File (Linux /etc)
        ".log":     "📋", // System Log File
        ".iso":     "💿", // Disc Image

        // --- Package Management & Build Assets ---
        ".lock":  "🔒", // Lock File (package-lock.json / yarn.lock)
        ".ini":   "🔧", // Initialization Configuration File
 }

func (p Iconmap) isIcon(d fs.FileInfo) string {
	if !d.IsDir() {
		//ext := filepath.Ext(d.Name())
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if icon, ok := p[ext]; ok {
			return icon
		}
		return "[❓]"
	}
	return "📂"
}

func ModesControl(xal, dir, resur bool, ignoredfps []string, targetp []string) (*[]ItemMeta, error) {
	// Determines root path..and usual shit😒..I suck at UI
	itemsdata :=	[]ItemMeta{}
	pool :=		pond.NewPool(1000, pond.WithQueueSize(0))

	rootp := func() string {
		if len(targetp) == 1 {
			abs, err := filepath.Abs(targetp[0])
			if err == nil {
				return abs
			}
		}

		wd, err := os.Getwd()
		if err != nil {
			return "."
		}

		return wd
	}()

	ignoredfps = func() []string {
		data := []string{}
		for _, v := range ignoredfps {
			absFP, err := filepath.Abs(v)
			if err != nil {
				continue
			}
			data = append(data, absFP)
		}
		return data
	}()

	walkerr := filepath.WalkDir(rootp, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		dd, dderr := os.Lstat(path)
                if dderr != nil {
                        return nil
                }

		validDir := dd.IsDir()

                if (!resur && path != rootp) && (filepath.Dir(path) != rootp) {
                        return filepath.SkipDir
                }

		if xal {
			if validDir && slices.Contains(ignoredItems["dirs"], dd.Name()) {
				return filepath.SkipDir
			}

			if !validDir && slices.Contains(ignoredItems["files"], dd.Name()) {
				return nil
			}
		}

                if dd.Name() == "." {
                        return nil
                }

		if len(ignoredfps) != 0 && slices.Contains(ignoredfps, path) {
			if validDir {
				return filepath.SkipDir
			}
			return nil
		}

		if validDir && dir { // If "Directories only, No content" argu is True
			pool.Submit(func() {
				worker(path, dd, &itemsdata)
			})
			return nil
		}

		if !dir {
			pool.Submit(func() {
				worker(path, dd, &itemsdata)
			})
		}
		return nil
	})

	if walkerr != nil {
		return &[]ItemMeta{}, walkerr
	}

	pool.StopAndWait()
	return &itemsdata, nil
}

func getUid(dd fs.FileInfo) []string {
	return []string{"tester1", "tester2"}
}

func isReadable(path string) bool {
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

func isWritable(path string) bool {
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

func isExecutable(path string) bool {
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

func worker(path string, d fs.FileInfo, data *[]ItemMeta) {
	mode := d.Mode()
	itemInfo := ItemMeta{
		Path:		path,
		IsDir:		d.IsDir(),
		LastMDate:      d.ModTime(),
		Icon:           fileiconmap.isIcon(d),
		OwnerNames:	getUid(d),
		Permission:	mode.String(),
		Size:           func() int64 {
			if d.IsDir() {
				return int64(0)
			}
			return d.Size()
		}(),
                Attributes: Attribute{
			Writable:	isWritable(path),
			Readable:	isReadable(path),
			Executable:	isExecutable(path),
		},
	}

	mux.Lock()
	(*data) = append((*data), itemInfo)
	mux.Unlock()

}
