package internal

import (
	"log"
	"os"
	"io/fs"
	"sync"
	"path/filepath"
	"github.com/alitto/pond/v2"
)

type Iconmap map[string]string

type Attribute struct {
        Writeable, Readable, Executable bool
}

type ItemMeta struct {
        Path		string
	IsDir		bool
        LastMDate       string
        Icon            string
        OwnerNames      []string
        Permission      string
        Size            int64
        Attributes      Attribute
}

var (
	Pool = pond.NewPool(1000, pond.WithQueueSize(0))
	mux sync.Mutex
	Data       []ItemMeta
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
		ext := filepath.Ext(d.Name())
		if icon, ok := p[ext]; ok {
			return icon
		}
		return "[icon]"
	}
	return "📂"
}

func ModesControl(all, xal, dir, resur, igit bool, targetp []string) (*[]ItemMeta, error) {
	rootp := func() string {
		if len(targetp) == 1 {
			abs, err := filepath.Abs(targetp[0])
			if err != nil {
				log.Panic(err)
			}
			return abs
		}

		wd, err := os.Getwd()
		if err != nil {
			log.Panic(err)
		}

		return wd
	}()

	walkerr := filepath.WalkDir(rootp, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !resur {
			if filepath.Dir(path) != rootp {
				return nil
			}
		}

		if igit {
			if ok := filepath.HasPrefix(path, ".git"); ok {
				return filepath.SkipDir
			}
		}


		dd, _ := d.Info()

		if dd.Name() == "." {
			return nil
		}

		if d.IsDir() {
			if dir { // If "Directories only, No content" argu is True
				Pool.Submit(func() {
					worker(path, dd, &Data)
				})
				return nil
			}
		}

		Pool.Submit(func() {
			worker(path, dd, &Data)
		})
		return nil
	})

	if walkerr != nil {
		return &[]ItemMeta{}, walkerr
	}

	Pool.StopAndWait()
	return &Data, nil
}

func worker(path string, d fs.FileInfo, data *[]ItemMeta) {
	var (
		idGet = func(dd fs.FileInfo) []string {
/*
			uid := dd.Sys().(os.FileInfo).Uid()
		   	gid := dd.Sys().(os.FileInfo).Gid()

	    		return []string(string(uid), string(gid))
*/
			return []string{"tester1", "tester2"}
		}

		PermGet = func(dd fs.FileInfo, r, w, x bool) bool {
			perm := dd.Mode().Perm() // e.g. 0664
			readable   := perm&0444 != 0 // any read bit set
			writable   := perm&0222 != 0 // any write bit set
			executable := perm&0111 != 0 // any execute bit set

			if r {
				return readable
			} else if w {
				return writable
			} else if x {
				return executable
			}

			return false
		}
	)


//	info, err := os.Lstat(path)
//	if err != nil {
//		return
//	}

	mode := d.Mode()
	itemInfo := ItemMeta{
		Path:		path,
		IsDir:		d.IsDir(),
		LastMDate:      (d.ModTime()).Format("Nov 2 2006, 03:04:05"),
		Icon:           fileiconmap.isIcon(d),
		OwnerNames:	idGet(d),
		Permission:	mode.String(),
		Size:           d.Size(),
                Attributes: Attribute{
			Writeable:        PermGet(d, false, true, false),
			Readable:         PermGet(d, true, false, false),
			Executable:       PermGet(d, false, false, true),
		},
	}
	mux.Lock()
	(*data) = append((*data), itemInfo)
	mux.Unlock()

}
