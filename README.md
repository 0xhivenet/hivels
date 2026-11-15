# 🐝 HiveLS

A blazing-fast, cross-platform file listing utility written in Go. **HiveLS** bridges the gap between Unix (`ls`) and Windows (`dir`) by accepting parameters from both ecosystems, organizing your directories as cleanly as a honeycomb. 

No matter which OS or shell you are jumping between, your muscle memory just works.

## ✨ Features

* **Dual-Syntax Flag Engine:** Seamlessly handles Unix flags (`-l`, `-a`, `-R`) and Windows switches (`/B`, `/A`, `/S`) simultaneously.
* **Git Swarm Status:** Color-codes files and adds status markers (`M`, `A`, `?`) based on live local Git states.
* **Modern UI Elements:** Built-in support for Nerd Font icons, human-readable file sizes, and clean permission mapping.
* **Deep Hive Sizing:** Calculates actual recursive folder sizes on the fly, unlike native tools.

## 🚀 Installation

### From Source (Requires Go 1.21+)
```bash
go install ://github.com
```

### Pre-built Binaries
Download the latest executable for Windows, macOS, or Linux from our [Releases](https://github.com) page.

## ⚙️ Configuration & Aliasing

To completely replace your native, fragmented utilities, add the following to your shell profile configurations:

**For Bash/Zsh (`~/.bashrc` or `~/.zshrc`):**
```bash
alias ls="hivels"
alias dir="hivels"
```

**For PowerShell Profile (`$PROFILE`):**
```powershell
Set-Alias -Name ls -Value hivels.exe
Set-Alias -Name dir -Value hivels.exe
```

## 🗺️ Parameter Reference

HiveLS maps both paradigms onto a unified system logic. You can use any of these flags interchangeably:

### Display Modes & Filtering

| Long Option | Unix Flag | Windows Switch | Description |
| :--- | :--- | :--- | :--- |
| `--all` | `-a` | `/A` | Include hidden files and system elements |
| `--almost-all` | `-A` | *N/A* | Show hidden files, but omit `.` and `..` |
| `--directory` | `-d` | *N/A* | List directories themselves, not their contents |
| `--recursive`| `-R` | `/S` | Recurse into nested subdirectories |
| `--ignore-git` | `-g` | *N/A* | Ignore git objects, directories, files |

### Sorting Options

| Long Option | Unix Flag | Windows Switch | Description |
| :--- | :--- | :--- | :--- |
| `--sort-time`| `-t` | `/O:D` | Order elements by modification time (newest first) |
| `--sort-size`| `-S` | `/O:S` | Order elements by file size (largest first) |
| `--sort-readable` | `-X` | `/O:E` | Order elements alphabetically by file extension |
| `--sort-writeable` | `-r` | `/O:-` | Reverse the sorted results layout |
| `--sort-executable` | `-f` | `/O:N` | Do not sort; list entries in directory order |

### Visuals & Power-ups

| Long Option | Value Choices | Description |
| :--- | :--- | :--- |
| `--bare` | `-1` | `/B` | Output names only,  one per line (bare format) |
| `--color` | `always`, `auto`, `never` | Control terminal colorization |
| `--human` | *Boolean* (`-h`) | Print sizes in human-readable formats (e.g., 1K, 234M) |
| `--display-hidden` | *Boolean* | Enables real-time repository file-status tracking |
| `--icons` | *Boolean* | Toggles rich Nerd Font glyph layouts for file types |
| `--quotepath` | *Boolean* | Calculate actual recursive folder sizes on disk |
| `--escapepath` | *Boolean* | Calculate actual recursive folder sizes on disk |
| `--directory-first` | *Boolean* | Calculate actual recursive folder sizes on disk |

## 🤝 Contributing

Contributions, bug reports, and feature requests are highly welcome! Feel free to check the [issues page](https://github.com).

Licensed under the MIT License.
