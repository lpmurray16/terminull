# terminull

A keyboard-driven file explorer and command terminal built with Go, Bubble Tea, Bubbles, and Lip Gloss.

`terminull` keeps directory navigation visual: move through folders in the explorer, then run commands directly in the selected directory without repeatedly typing `cd` and `ls`.

## MVP features

- Browse directories with arrow keys or Vim-style keys
- Filter the current folder by filename without leaving the explorer
- Enter folders and jump to the parent or home directory
- Toggle dotfiles
- Preview text files in the output pane
- Launch `.exe`, `.lnk`, and `.url` files, and open other binary files with the Windows default action
- Run shell commands in the currently displayed directory
- Preserve command history for the current session
- Scroll long command output
- Start in the current directory or an optional directory argument
- Responsive AMOLED black/orange/cyan two-pane layout

On Windows, commands run through `%COMSPEC%` (normally `cmd.exe`). On macOS/Linux, they run through `sh -lc`.

## Build and run

```sh
go build -o terminull.exe .
./terminull.exe
```

Start in a specific directory:

```sh
./terminull.exe "C:\\Users\\sk8in\\Desktop\\CodeStuff"
```

## Keys

| Key | Action |
| --- | --- |
| `↑` / `k` | Move selection up |
| `↓` / `j` | Move selection down |
| `Enter` / `l` | Enter a directory, preview text, or launch/open binary files |
| `←` / `h` / `Backspace` | Go to the parent directory |
| `~` | Go to the home directory |
| `.` | Toggle dotfiles |
| `/` | Start filtering the current folder |
| `r` | Refresh the current directory |
| `g` / `G` | Jump to first / last entry |
| `:` or `>` | Focus the command bar |
| `↑` / `↓` in command mode | Browse command history |
| `Enter` in command mode | Run the command |
| `Esc` in command mode | Cancel command entry |
| `PgUp` / `PgDn` | Scroll output |
| `Ctrl+U` / `Ctrl+D` | Scroll output half a page |
| `q` / `Ctrl+C` | Quit |

### Filter mode

Press `/` and start typing to narrow the left-hand explorer to matching folder and file names. Matching is case-insensitive, and multiple words must all appear in the name. Use `↑` / `↓` to select a result, `Enter` to open it, `Backspace` to edit, `Ctrl+U` to clear the query, and `Esc` to close the filter and restore the full directory.

### Built-in commands

- `cd <path>` changes the explorer directory, including `cd ..` and `cd ~`.
- `clear` or `cls` clears the output pane.
- `pwd` prints the explorer's current directory.

Commands are non-interactive in this MVP. Full-screen or prompt-driven programs should still be launched from a normal terminal.
