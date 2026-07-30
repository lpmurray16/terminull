package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lpmurray16/terminull/internal/fileopen"
	"github.com/lpmurray16/terminull/internal/fsbrowser"
	"github.com/lpmurray16/terminull/internal/runner"
)

const (
	orange  = lipgloss.Color("#ff6b1a")
	cyan    = lipgloss.Color("#00ffff")
	black   = lipgloss.Color("#000000")
	white   = lipgloss.Color("#f5f5f5")
	muted   = lipgloss.Color("#777777")
	red     = lipgloss.Color("#ff3b30")
	green   = lipgloss.Color("#39ff88")
	surface = lipgloss.Color("#080808")
)

type commandFinishedMsg runner.Result

type fileOpenedMsg struct {
	name string
	err  error
}

type Model struct {
	cwd        string
	allEntries []fsbrowser.Entry
	entries    []fsbrowser.Entry
	cursor     int
	showHidden bool
	width      int
	height     int
	output     string
	status     string
	busy       bool
	commanding bool
	filtering  bool
	input      textinput.Model
	filter     textinput.Model
	viewport   viewport.Model
	history    []string
	historyPos int
}

var (
	navStyle     = lipgloss.NewStyle().Background(surface)
	brandStyle   = lipgloss.NewStyle().Background(orange).Foreground(black).Bold(true).Padding(0, 1)
	panelStyle   = lipgloss.NewStyle().Background(black).Border(lipgloss.RoundedBorder()).BorderForeground(orange)
	outputStyle  = lipgloss.NewStyle().Background(black).Border(lipgloss.RoundedBorder()).BorderForeground(cyan)
	commandStyle = lipgloss.NewStyle().Background(surface).Border(lipgloss.RoundedBorder()).BorderForeground(orange).Padding(0, 1)
	footerStyle  = lipgloss.NewStyle().Background(surface).Foreground(muted)
	errorStyle   = lipgloss.NewStyle().Foreground(red)
)

func New(start string) (Model, error) {
	if strings.TrimSpace(start) == "" {
		current, err := os.Getwd()
		if err != nil {
			return Model{}, err
		}
		start = current
	}
	resolved, err := fsbrowser.ResolveDirectory(".", start)
	if err != nil {
		return Model{}, err
	}
	cwd, entries, err := fsbrowser.ReadDirectory(resolved, false)
	if err != nil {
		return Model{}, err
	}

	input := textinput.New()
	input.Prompt = ": "
	input.PromptStyle = lipgloss.NewStyle().Foreground(orange).Bold(true)
	input.TextStyle = lipgloss.NewStyle().Foreground(white)
	input.Placeholder = "press : then type a command"
	input.PlaceholderStyle = lipgloss.NewStyle().Foreground(muted)

	filter := textinput.New()
	filter.Prompt = "/ "
	filter.PromptStyle = lipgloss.NewStyle().Foreground(cyan).Bold(true)
	filter.TextStyle = lipgloss.NewStyle().Foreground(white).Bold(true)
	filter.Placeholder = "filter folders and files"
	filter.PlaceholderStyle = lipgloss.NewStyle().Foreground(muted)

	vp := viewport.New(40, 10)
	initial := "terminull ready\n\nBrowse with ↑/↓ and Enter. Press : to run a command in the displayed directory."
	vp.SetContent(initial)

	return Model{
		cwd:        cwd,
		allEntries: entries,
		entries:    entries,
		output:     initial,
		status:     fmt.Sprintf("%d items", len(entries)),
		input:      input,
		filter:     filter,
		viewport:   vp,
		historyPos: -1,
	}, nil
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := message.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeWidgets()
		return m, nil
	case commandFinishedMsg:
		m.busy = false
		m.status = "command finished"
		if msg.Err != nil {
			m.status = "command failed"
		}
		m.setOutput(fmt.Sprintf("%s  %s\n\n%s", m.cwd, cyanText("$ "+msg.Command), msg.Output))
		return m, nil
	case fileOpenedMsg:
		if msg.err != nil {
			m.fail(msg.err)
			return m, nil
		}
		m.status = "opened " + msg.name
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.commanding {
			return m.updateCommand(msg)
		}
		if m.filtering {
			return m.updateFilter(msg)
		}
		return m.updateNormal(msg)
	}
	return m, nil
}

func (m Model) updateCommand(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.commanding = false
		m.input.Blur()
		m.input.SetValue("")
		m.historyPos = -1
		m.status = "command cancelled"
		return m, nil
	case "enter":
		command := strings.TrimSpace(m.input.Value())
		m.commanding = false
		m.input.Blur()
		m.input.SetValue("")
		m.historyPos = -1
		if command == "" {
			return m, nil
		}
		m.history = append(m.history, command)
		return m.execute(command)
	case "up":
		m.historyOlder()
		return m, nil
	case "down":
		m.historyNewer()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.clearFilter()
		m.status = fmt.Sprintf("%d items", len(m.entries))
		return m, nil
	case "enter":
		return m.openSelected()
	case "up":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil
	case "down":
		if m.cursor < len(m.entries)-1 {
			m.cursor++
		}
		return m, nil
	case "ctrl+u":
		m.filter.SetValue("")
		m.applyFilter()
		return m, nil
	}
	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	m.applyFilter()
	return m, cmd
}

func (m Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.entries)-1 {
			m.cursor++
		}
	case "g":
		m.cursor = 0
	case "G":
		if len(m.entries) > 0 {
			m.cursor = len(m.entries) - 1
		}
	case "enter", "l":
		return m.openSelected()
	case "left", "h", "backspace":
		m.changeDirectory(fsbrowser.Parent(m.cwd))
	case "~":
		home, err := fsbrowser.HomeDirectory()
		if err != nil {
			m.fail(err)
		} else {
			m.changeDirectory(home)
		}
	case ".":
		m.showHidden = !m.showHidden
		m.reload()
	case "r":
		m.reload()
	case "/":
		if !m.busy {
			m.filtering = true
			m.filter.Focus()
			m.cursor = 0
			m.status = "filtering — type to narrow the explorer"
			return m, textinput.Blink
		}
	case ":", ">":
		if !m.busy {
			m.commanding = true
			m.input.Focus()
			m.status = "command mode — Enter runs, Esc cancels"
			return m, textinput.Blink
		}
	case "pgup":
		m.viewport.PageUp()
	case "pgdown":
		m.viewport.PageDown()
	case "ctrl+u":
		m.viewport.LineUp(max(1, m.viewport.Height/2))
	case "ctrl+d":
		m.viewport.LineDown(max(1, m.viewport.Height/2))
	}
	return m, nil
}

func (m Model) execute(command string) (tea.Model, tea.Cmd) {
	fields := strings.Fields(command)
	if len(fields) > 0 && strings.EqualFold(fields[0], "cd") {
		requested := "~"
		if len(command) > len(fields[0]) {
			requested = strings.TrimSpace(command[len(fields[0]):])
		}
		resolved, err := fsbrowser.ResolveDirectory(m.cwd, requested)
		if err != nil {
			m.fail(err)
			return m, nil
		}
		m.changeDirectory(resolved)
		m.setOutput(m.cwd)
		return m, nil
	}
	if strings.EqualFold(command, "clear") || strings.EqualFold(command, "cls") {
		m.setOutput("")
		m.status = "output cleared"
		return m, nil
	}
	if strings.EqualFold(command, "pwd") {
		m.setOutput(m.cwd)
		m.status = "current directory"
		return m, nil
	}

	m.busy = true
	m.status = "running: " + command
	m.setOutput(fmt.Sprintf("%s  %s\n\nRunning…", m.cwd, cyanText("$ "+command)))
	directory := m.cwd
	return m, func() tea.Msg {
		return commandFinishedMsg(runner.Run(directory, command))
	}
}

func (m Model) openSelected() (tea.Model, tea.Cmd) {
	if len(m.entries) == 0 || m.cursor >= len(m.entries) {
		return m, nil
	}
	entry := m.entries[m.cursor]
	if entry.IsDir {
		m.changeDirectory(entry.Path)
		return m, nil
	}
	if shouldOpenExternally(entry.Path) {
		return m.launchFile(entry)
	}
	preview, err := fsbrowser.Preview(entry.Path, 128*1024)
	if errors.Is(err, fsbrowser.ErrBinaryFile) {
		return m.launchFile(entry)
	}
	if err != nil {
		m.fail(err)
		return m, nil
	}
	m.setOutput(fmt.Sprintf("%s\n%s · %s\n\n%s", entry.Path, formatBytes(entry.Size), entry.ModTime.Format("2006-01-02 15:04"), preview))
	m.status = "previewing " + entry.Name
	return m, nil
}

func (m Model) launchFile(entry fsbrowser.Entry) (tea.Model, tea.Cmd) {
	m.status = "opening " + entry.Name
	m.setOutput(fmt.Sprintf("%s\n%s · %s\n\nOpening with the Windows default action…", entry.Path, formatBytes(entry.Size), entry.ModTime.Format("2006-01-02 15:04")))
	return m, func() tea.Msg {
		return fileOpenedMsg{name: entry.Name, err: fileopen.Open(entry.Path)}
	}
}

func shouldOpenExternally(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".exe", ".lnk", ".url":
		return true
	default:
		return false
	}
}

func (m *Model) changeDirectory(path string) {
	cwd, entries, err := fsbrowser.ReadDirectory(path, m.showHidden)
	if err != nil {
		m.fail(err)
		return
	}
	m.cwd = cwd
	m.allEntries = entries
	m.entries = entries
	m.cursor = 0
	m.filtering = false
	m.filter.Blur()
	m.filter.SetValue("")
	m.status = fmt.Sprintf("%d items", len(entries))
}

func (m *Model) reload() {
	selected := ""
	if len(m.entries) > 0 && m.cursor < len(m.entries) {
		selected = m.entries[m.cursor].Name
	}
	cwd, entries, err := fsbrowser.ReadDirectory(m.cwd, m.showHidden)
	if err != nil {
		m.fail(err)
		return
	}
	m.cwd = cwd
	m.allEntries = entries
	m.entries = entries
	if m.filtering {
		m.applyFilter()
	}
	m.cursor = 0
	for i, entry := range m.entries {
		if entry.Name == selected {
			m.cursor = i
			break
		}
	}
	if !m.filtering {
		m.status = fmt.Sprintf("%d items", len(entries))
	}
}

func (m *Model) applyFilter() {
	query := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	if query == "" {
		m.entries = append([]fsbrowser.Entry(nil), m.allEntries...)
	} else {
		terms := strings.Fields(query)
		filtered := make([]fsbrowser.Entry, 0, len(m.allEntries))
		for _, entry := range m.allEntries {
			name := strings.ToLower(entry.Name)
			matched := true
			for _, term := range terms {
				if !strings.Contains(name, term) {
					matched = false
					break
				}
			}
			if matched {
				filtered = append(filtered, entry)
			}
		}
		m.entries = filtered
	}
	if len(m.entries) == 0 {
		m.cursor = 0
	} else if m.cursor >= len(m.entries) {
		m.cursor = len(m.entries) - 1
	}
	m.status = fmt.Sprintf("FILTER  %d / %d matches", len(m.entries), len(m.allEntries))
}

func (m *Model) clearFilter() {
	m.filtering = false
	m.filter.Blur()
	m.filter.SetValue("")
	m.entries = append([]fsbrowser.Entry(nil), m.allEntries...)
	m.cursor = 0
}

func (m *Model) fail(err error) {
	m.status = err.Error()
	m.setOutput(errorStyle.Render(err.Error()))
}

func (m *Model) setOutput(content string) {
	m.output = content
	m.viewport.SetContent(content)
	m.viewport.GotoTop()
}

func (m *Model) historyOlder() {
	if len(m.history) == 0 {
		return
	}
	if m.historyPos == -1 {
		m.historyPos = len(m.history) - 1
	} else if m.historyPos > 0 {
		m.historyPos--
	}
	m.input.SetValue(m.history[m.historyPos])
	m.input.CursorEnd()
}

func (m *Model) historyNewer() {
	if m.historyPos == -1 {
		return
	}
	if m.historyPos < len(m.history)-1 {
		m.historyPos++
		m.input.SetValue(m.history[m.historyPos])
	} else {
		m.historyPos = -1
		m.input.SetValue("")
	}
	m.input.CursorEnd()
}

func (m *Model) resizeWidgets() {
	m.input.Width = max(10, m.width-8)
	m.filter.Width = max(10, m.width-8)
	if m.width < 70 {
		bodyHeight := max(6, m.height-6)
		explorerHeight := bodyHeight / 2
		m.viewport.Width = max(10, m.width-4)
		m.viewport.Height = max(2, bodyHeight-explorerHeight-2)
		return
	}
	leftWidth := max(26, m.width*34/100)
	rightWidth := max(30, m.width-leftWidth)
	m.viewport.Width = max(10, rightWidth-4)
	m.viewport.Height = max(3, m.height-8)
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "terminull"
	}
	header := m.renderNavbar()
	commandDock := m.renderCommandDock()
	footer := m.renderShortcutBar()

	bodyHeight := max(6, m.height-6)
	var body string
	if m.width < 70 {
		explorerHeight := bodyHeight / 2
		explorer := m.renderExplorer(m.width, explorerHeight)
		output := outputStyle.Width(max(1, m.width-2)).Height(max(1, bodyHeight-explorerHeight-2)).Render(m.viewport.View())
		body = lipgloss.JoinVertical(lipgloss.Left, explorer, output)
	} else {
		leftWidth := max(26, m.width*34/100)
		rightWidth := max(30, m.width-leftWidth)
		explorer := m.renderExplorer(leftWidth, bodyHeight)
		output := outputStyle.Width(max(1, rightWidth-2)).Height(max(1, bodyHeight-2)).Render(m.viewport.View())
		body = lipgloss.JoinHorizontal(lipgloss.Top, explorer, output)
	}

	screen := lipgloss.JoinVertical(lipgloss.Left, header, body, commandDock, footer)
	return lipgloss.NewStyle().Background(black).Width(m.width).Height(m.height).Render(screen)
}

func (m Model) renderNavbar() string {
	folders, files := 0, 0
	for _, entry := range m.entries {
		if entry.IsDir {
			folders++
		} else {
			files++
		}
	}

	brand := brandStyle.Render("TERMINULL //")
	pathLabel := lipgloss.NewStyle().Background(surface).Foreground(muted).Render("  WORKSPACE ")
	pathValue := lipgloss.NewStyle().Background(surface).Foreground(cyan).Bold(true).Render(compactPath(m.cwd, max(12, m.width-lipgloss.Width(brand)-32)))
	stateText, stateColor := "READY", green
	if m.busy {
		stateText, stateColor = "RUNNING", orange
	} else if m.filtering {
		stateText, stateColor = "FILTERING", cyan
	} else if strings.Contains(strings.ToLower(m.status), "fail") || strings.Contains(strings.ToLower(m.status), "error") {
		stateText, stateColor = "ERROR", red
	}
	state := lipgloss.NewStyle().Background(surface).Foreground(stateColor).Bold(true).Render("● " + stateText)
	firstLeft := lipgloss.JoinHorizontal(lipgloss.Top, brand, pathLabel, pathValue)
	first := joinEdges(firstLeft, state, m.width)

	hidden := "OFF"
	if m.showHidden {
		hidden = "ON"
	}
	meta := "  " + navMetric("FOLDERS", fmt.Sprintf("%d", folders)) + "   " + navMetric("FILES", fmt.Sprintf("%d", files)) + "   " + navMetric("HIDDEN", hidden) + "   " + navMetric("SHELL", "CMD.EXE")
	status := lipgloss.NewStyle().Foreground(muted).Background(surface).Render("STATUS  ") + lipgloss.NewStyle().Foreground(white).Background(surface).Render(truncate(m.status, max(12, m.width/3)))
	second := joinEdges(meta, status, m.width)
	return navStyle.Width(m.width).Render(first + "\n" + second)
}

func (m Model) renderCommandDock() string {
	content := m.input.View()
	label := lipgloss.NewStyle().Foreground(orange).Bold(true).Render("COMMAND")
	borderColor := orange
	if m.filtering {
		content = m.filter.View()
		label = lipgloss.NewStyle().Foreground(cyan).Bold(true).Render("FILTER")
		borderColor = cyan
	}
	location := lipgloss.NewStyle().Foreground(muted).Render("  in ") + lipgloss.NewStyle().Foreground(cyan).Render(compactPath(m.cwd, max(10, m.width-34)))
	if m.busy {
		content = orangeText("running command…")
	}
	line := lipgloss.JoinHorizontal(lipgloss.Top, label, location, "  ", content)
	return commandStyle.BorderForeground(borderColor).Width(max(1, m.width-4)).Height(1).Render(line)
}

func (m Model) renderShortcutBar() string {
	var hints []string
	if m.commanding {
		hints = []string{keyHint("Enter", "run", orange), keyHint("Esc", "cancel", cyan), keyHint("↑↓", "history", cyan), keyHint("Ctrl+C", "quit", cyan)}
	} else if m.filtering {
		hints = []string{keyHint("type", "filter", cyan), keyHint("↑↓", "select", cyan), keyHint("Enter", "open", orange), keyHint("Backspace", "edit", cyan), keyHint("Ctrl+U", "clear", cyan), keyHint("Esc", "close", orange)}
	} else {
		hints = []string{keyHint("↑↓", "navigate", cyan), keyHint("Enter", "open", orange), keyHint("←", "parent", cyan), keyHint("/", "filter", cyan), keyHint(":", "command", orange), keyHint("PgUp/PgDn", "output", cyan), keyHint(".", "hidden", cyan), keyHint("q", "quit", cyan)}
	}
	return footerStyle.Width(m.width).Render(" " + strings.Join(hints, "   "))
}

func (m Model) renderExplorer(width, height int) string {
	innerHeight := max(1, height-2)
	start := 0
	if m.cursor >= innerHeight {
		start = m.cursor - innerHeight + 1
	}
	end := min(len(m.entries), start+innerHeight)
	lines := make([]string, 0, innerHeight)
	for i := start; i < end; i++ {
		entry := m.entries[i]
		marker := "   "
		nameStyle := lipgloss.NewStyle().Foreground(white)
		if entry.IsDir {
			marker = "[D]"
			nameStyle = nameStyle.Foreground(cyan).Bold(true)
		}
		line := fmt.Sprintf("%s %s", marker, entry.Name)
		line = truncate(line, max(1, width-4))
		if i == m.cursor {
			line = lipgloss.NewStyle().Background(orange).Foreground(black).Bold(true).Width(max(1, width-4)).Render(line)
		} else {
			line = nameStyle.Render(line)
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		emptyText := "(empty directory)"
		if m.filtering {
			emptyText = "NO MATCHES  press Esc to clear"
		}
		lines = append(lines, lipgloss.NewStyle().Foreground(muted).Render(emptyText))
	}
	return panelStyle.Width(max(1, width-2)).Height(max(1, height-2)).Render(strings.Join(lines, "\n"))
}

func formatBytes(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(size)/float64(div), "KMGTPE"[exp])
}

func compactPath(path string, width int) string {
	if width <= 0 || lipgloss.Width(path) <= width {
		return path
	}
	volume := filepath.VolumeName(path)
	tail := filepath.Base(path)
	result := volume + string(filepath.Separator) + "…" + string(filepath.Separator) + tail
	return truncate(result, width)
}

func truncate(value string, width int) string {
	if width <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= width {
		return value
	}
	if width == 1 {
		return "…"
	}
	return string(runes[:width-1]) + "…"
}

func cyanText(value string) string {
	return lipgloss.NewStyle().Foreground(cyan).Render(value)
}

func orangeText(value string) string {
	return lipgloss.NewStyle().Foreground(orange).Render(value)
}

func navMetric(label, value string) string {
	labelText := lipgloss.NewStyle().Background(surface).Foreground(orange).Bold(true).Render(label + " ")
	valueText := lipgloss.NewStyle().Background(surface).Foreground(cyan).Bold(true).Render(value)
	return labelText + valueText
}

func keyHint(key, label string, color lipgloss.Color) string {
	chip := lipgloss.NewStyle().Background(color).Foreground(black).Bold(true).Padding(0, 1).Render(key)
	text := lipgloss.NewStyle().Background(surface).Foreground(white).Render(" " + label)
	return chip + text
}

func joinEdges(left, right string, width int) string {
	gap := max(1, width-lipgloss.Width(left)-lipgloss.Width(right))
	return left + strings.Repeat(" ", gap) + right
}
