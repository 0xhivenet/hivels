# 🐝 hivels

A blazing-fast, cross-platform file listing utility written in Go. **hivels** delivers a consistent CLI experience across Linux, macOS, and Windows—organizing your directories as cleanly as a honeycomb.

No matter which OS or shell you are jumping between, your flags and output behave identically.
![hivels terminal preview](./.display.jpg)
## ✨ Features

* **Unified Cross-Platform CLI:** Uses consistent short (`-`) and long (`--`) flags across Windows, macOS, and Linux.
* **Deep Hive Sizing:** Calculates actual recursive directory sizes on the fly.
* **Rich Visual Formatting:** Supports colorized file types, human-readable sizes, owner/group resolution, and bare output mode for scripting.
* **Zero External Dependencies:** Built purely with the Go standard library and Cobra.

## 🚀 Installation

### From Source (Requires Go 1.21+)
```bash
go install ://github.com
```

### Pre-built Binaries
Download the latest executable for Windows, macOS, or Linux from the [Releases](https://github.com) page.

## ⚙️ Configuration & Aliasing

To use `hivels` as a drop-in replacement for native listing commands, add the following aliases to your shell profile:

**Bash / Zsh (`~/.bashrc` or `~/.zshrc`):**
```bash
alias ls="hivels"
alias dir="hivels"
```

**PowerShell (`$PROFILE`):**
```powershell
Set-Alias -Name ls -Value hivels.exe
Set-Alias -Name dir -Value hivels.exe
```

## 💻 Usage

```bash
hivels [path] [flags]
```

**Examples:**
```bash
# List current directory with colors and human-readable sizes
hivels -c -Z

# Recursively list files in /var/log, sorted by largest size first
hivels /var/log -R -S

# List entries ignoring .git and node_modules
hivels -G ".git,node_modules"

# Output bare file paths only (ideal for piping to other commands)
hivels -B
```

## 🗺️ Parameter Reference

### Scan Controls

| Short | Long | Description |
| :--- | :--- | :--- |
| `-a` | `--almost-all` | Include hidden files and directories (excluding `.` and `..`) |
| `-d` | `--directory` | List directories themselves rather than their contents |
| `-R` | `--recursive` | Recurse into nested subdirectories |
| `-G` | `--ignore` | Comma-separated list of file or directory patterns to ignore |

### Sorting & Filtering

| Short | Long | Description |
| :--- | :--- | :--- |
| `-x` | `--sort-by-permission` | Filter or sort entries by specific permission modes (e.g., `rwx`, `755`) |
| `-S` | `--sort-size` | Sort entries by file size, largest first |
| `-T` | `--sort-mtime` | Sort entries by modification time, newest first |

### Visuals & Output

| Short | Long | Description |
| :--- | :--- | :--- |
| `-c` | `--colour` | Enable colorized output based on file type |
| `-Z` | `--readable-size` | Print file sizes in human-readable format (e.g., `1K`, `234M`, `2G`) |
| `-B` | `--bare` | Print only file and directory paths without metadata |

### General

| Short | Long | Description |
| :--- | :--- | :--- |
| `-h` | `--help` | Display help information |
| `-V` | `--version` | Display the current version of `hivels` |

## 🤝 Contributing

Contributions, bug reports, and feature requests are welcome! Check out the [issues page](https://github.com) to get started.

## 📄 License

Licensed under the MIT License.
