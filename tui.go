package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type UpdateMsg struct {
	file     string
	fileSize int64 // in bytes
	progress float32
}

type ProgressMsg struct {
	fileProg float32
}

type tickMsg struct{}

type model struct {
	progress    progress.Model
	percent     float64
	currentFile UpdateMsg

	totalBytes  int64
	totalFiles  int
	copiedBytes int64
	copiedFiles int

	copyFinished bool
	stats        *RobocopyStats
	numTimes     int
	numMsgs      int

	totalWidth int
	ForceQuit bool
}

func (m model) Init() tea.Cmd {
	// logger.Infof("To complete: %v bytes", m.totalBytes)
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
		case "q":
			m.ForceQuit = true
			return m, tea.Quit
			// TODO: make robocopy quit also
		}
		return m, nil

	case tea.WindowSizeMsg:
		m.progress.Width = msg.Width - 1*2 - 8*2
		m.totalWidth = msg.Width - 1*2
		if !config.ShowProgress {
			m.totalWidth -= 17 // size of bytes
		}
		return m, nil

	case UpdateMsg:
		m.numMsgs += 1
		if msg.file != "" {
			m.currentFile = msg
			m.copiedFiles += 1
		}

		// m.copiedBytes += msg.fileSize
		// logger.Infof("Received UpdateMsg %v, Copied = %v bytes", msg, m.copiedBytes)
		return m, m.UpdatePercent()

	case ProgressMsg:
		if msg.fileProg < m.currentFile.progress {
			logger.Errorf("received a progress less than previous, please report this issue on github")
			return m, nil
		}
		m.copiedBytes += int64(float32(m.currentFile.fileSize) * (msg.fileProg - m.currentFile.progress) / 100.0)
		// if msg.fileProg == 100 {
		// 	m.currentFile.progress = 0
		// } else {
		m.currentFile.progress = msg.fileProg
		// }
		return m, m.UpdatePercent()

	case tickMsg:
		// logger.Printf("Received tickMsg and about to quit.")
		m.copyFinished = true
		return m, tea.Quit

	// FrameMsg is sent when the progress bar wants to animate itself
	case progress.FrameMsg:
		progressModel, cmd := m.progress.Update(msg)
		m.progress = progressModel.(progress.Model)
		m.numTimes += 1
		return m, cmd

	default:
		return m, nil
	}
}

func (m model) View() string {
	// return ""
	// summary := ""
	currentFile := helpStyle.Render(
		"Currently copying",
		m.currentFile.file,
		fmt.Sprintf("[%.f%% of %v]",
			m.currentFile.progress,
			formatByteValue(m.currentFile.fileSize),
		),
	)
	if m.copyFinished {
		// summary = fmt.Sprintf("\nProcessed %v msgs and animated %v times\n\n", m.numMsgs, m.numTimes)
		currentFile = helpStyle.Render("Copying completed")
	}
	pbar := ""
	if config.ShowProgress {
		pbar = " " + m.progress.ViewAs(m.percent) + " \n"
	}
	files := strconv.Itoa(m.copiedFiles) + "/" + strconv.Itoa(m.totalFiles)
	totalLen := lipgloss.Width(currentFile) + lipgloss.Width(files)
	if totalLen > m.totalWidth {
		// Currently this is the only way, we need to calculate the text to find its width because of the formatting
		currentFile = helpStyle.Render(
			"Currently copying",
			Truncate(m.currentFile.file, totalLen - m.totalWidth),
			fmt.Sprintf("[%.f%% of %v]",
				m.currentFile.progress,
				formatByteValue(m.currentFile.fileSize),
			),
		)
		totalLen = m.totalWidth
	}
	bytes := fixedWidth.Render(formatByteValue(m.copiedBytes)) + "/" + fixedWidth.Render(formatByteValue(m.totalBytes))
	// return bytes + " " + m.progress.View() + " \n" +
	return bytes + pbar + " " + JustifyText(m.totalWidth, totalLen, currentFile, files) + " \n"
	// + summary + "\n"
}

func (m *model) UpdatePercent() tea.Cmd {
	m.percent = float64(m.copiedBytes) / float64(m.totalBytes)
	// logger.Printf("Update percent with %v", m.percent)
	return nil
}

func JustifyText(width int, totalLen int, texts ...string) string {
	if len(texts) == 1 {
		return texts[0] + strings.Repeat(" ", (width-totalLen))
	}
	gapSize := (width - totalLen) / (len(texts) - 1)
	remainder := strings.Repeat(" ", (width-totalLen)%(len(texts)-1))
	texts[0] += remainder
	// logger.Debug("laying out", "len(texts)", len(texts), "gapSize", gapSize)
	return strings.Join(texts, strings.Repeat(" ", gapSize))
}


// Truncate removes 'numToTrim' characters from the middle of the string
func Truncate(text string, numToTrim int) string {
	runes := []rune(text)
	totalLength := len(runes)
	if numToTrim <= 0 || numToTrim >= totalLength {
		logger.Fatal("Truncate called with bad numToTrim.", "numToTrim", numToTrim, "len(text)", len(text))
	}
	// 3 for the ellipsis
	keepCount := totalLength - 3 - numToTrim
	leftKeep := keepCount / 2
	return string(runes[:leftKeep]) + "..." + string(runes[totalLength - (keepCount - leftKeep):])
}