# hivels

> A cross-platform file listing utility written in Go

A cross-platform file listing utility written in Go. **hivels** delivers a consistent CLI experience across Linux, macOS, and Windows—organizing your directories as cleanly as a honeycomb.                                                
No matter which OS or shell you are jumping between, your flags and output behave identically.

[Repository](https://github.com/0xhivenet/hivels)

## Overview

### The problem

Cross-platform file listing complications

### The solution

Unified Cross-Platform listening binary tool which do not depends on any specific OS or shell. The output is always behave identically irregardless.

### Who is it for?

Modern age developers who want a more hybrid way of solving file-listing cross-platform tool complication issues with similar syntax, irregardless of the OS nor Shell.

### Key features

- **Unified Cross-Platform CLI:** Uses consistent short (`-`) and long (`--`) flags across Windows, macOS, and Linux.
- **Deep Hive Sizing:** Calculates actual recursive directory sizes on the fly.
- **Rich Visual Formatting:** Supports colorized file types, human-readable sizes, owner/group resolution, and bare output mode for scripting.
- **Zero External Dependencies:** Built purely with the Go standard library and Cobra.

## Screenshots & demo

![List current directory with icons, colors and human-readable sizes](https://github.com/0xhivenet/hivels/display01.jpg)

*List current directory with icons, colors and human-readable sizes*

![Recursively list files in /var/log, sorted by largest size first](https://github.com/0xhivenet/hivels/display02.jpg)

*Recursively list files in /var/log, sorted by largest size first*

![Output bare file paths only](https://github.com/0xhivenet/hivels/display03.jpg)

*Output bare file paths only*

## Getting started

### Prerequisites

shell terminal, golang and git

### Installation

git clone https://github.com/0xhivenet/hivels

cd hivels/cmd/hivels

go build -o hivels . // "go build -o hivels.exe ." if windows

### Quick start

```bash
# hivels.exe if windows.

# List current directory with icons, colors and human-readable sizes
hivels -c -i -Z


# Recursively list files in /var/log, sorted by largest size first
hivels /var/log -R -S

# List entries ignoring .git and node_modules
hivels -G ".git,node_modules"

# Output bare file paths only (ideal for piping to other commands)
hivels -B
```

## Usage

### Examples

```bash
hivels [path] [flags]
```

### Configuration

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

### CLI commands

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
