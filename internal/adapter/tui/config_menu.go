package tui

import (
	"bcp-flow/internal/domain"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1).
			MarginBottom(1)

	labelStyle = lipgloss.NewStyle().
			Width(12).
			Align(lipgloss.Right).
			Foreground(lipgloss.Color("#A3A3A3"))

	focusedLabelStyle = lipgloss.NewStyle().
				Width(12).
				Align(lipgloss.Right).
				Foreground(lipgloss.Color("#7D56F4")).
				Bold(true)

	focusedInputStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder(), false, false, false, true).
				BorderForeground(lipgloss.Color("#7D56F4")).
				Padding(0, 1)

	blurredInputStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder(), false, false, false, true).
				BorderForeground(lipgloss.Color("#2B2B2B")).
				Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			MarginTop(2)
)

type ConfigModel struct {
	inputs     []textinput.Model
	focusIndex int
	done       bool
}

func NewConfigModel(initial domain.ConnectionInfo) *ConfigModel {
	inputs := make([]textinput.Model, 3)

	for i := range inputs {
		t := textinput.New()
		t.CharLimit = 100
		switch i {
		case 0:
			t.Placeholder = "Server IP 또는 Hostname"
			t.SetValue(initial.Server)
			t.Focus()
		case 1:
			t.Placeholder = "Database 이름"
			t.SetValue(initial.Database)
		case 2:
			t.Placeholder = "계정명 (Username)"
			t.SetValue(initial.Username)
		}
		inputs[i] = t
	}

	return &ConfigModel{
		inputs:     inputs,
		focusIndex: 0,
	}
}

func (m *ConfigModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m *ConfigModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter, tea.KeyDown:
			if msg.Type == tea.KeyEnter && m.focusIndex == len(m.inputs)-1 {
				m.done = true
				return m, nil
			}
			m.focusIndex++
			if m.focusIndex > len(m.inputs)-1 {
				m.focusIndex = 0
			}
			return m, m.updateFocus()

		case tea.KeyUp, tea.KeyShiftTab:
			m.focusIndex--
			if m.focusIndex < 0 {
				m.focusIndex = len(m.inputs) - 1
			}
			return m, m.updateFocus()
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		}
	}

	cmd := m.updateInputs(msg)
	return m, cmd
}

func (m *ConfigModel) updateFocus() tea.Cmd {
	var cmds []tea.Cmd
	for i := 0; i < len(m.inputs); i++ {
		if i == m.focusIndex {
			cmds = append(cmds, m.inputs[i].Focus())
			continue
		}
		m.inputs[i].Blur()
	}
	return tea.Batch(cmds...)
}

func (m *ConfigModel) updateInputs(msg tea.Msg) tea.Cmd {
	var cmds []tea.Cmd
	for i := range m.inputs {
		var cmd tea.Cmd
		m.inputs[i], cmd = m.inputs[i].Update(msg)
		cmds = append(cmds, cmd)
	}
	return tea.Batch(cmds...)
}

func (m *ConfigModel) View() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("DB 접속 정보 설정") + "\n\n")

	for i, input := range m.inputs {
		label := ""
		switch i {
		case 0:
			label = "Server "
		case 1:
			label = "Database "
		case 2:
			label = "Username "
		}

		if i == m.focusIndex {
			tRender := focusedInputStyle.Render(input.View())
			lRender := focusedLabelStyle.Render(label)
			b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, lRender, tRender) + "\n\n")
		} else {
			tRender := blurredInputStyle.Render(input.View())
			lRender := labelStyle.Render(label)
			b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, lRender, tRender) + "\n\n")
		}
	}

	b.WriteString(helpStyle.Render("↑/↓: 이동 • Enter(마지막칸): 다음 • Esc: 종료"))
	return b.String()
}

func (m *ConfigModel) getConfig() domain.ConnectionInfo {
	return domain.ConnectionInfo{
		Server:   m.inputs[0].Value(),
		Database: m.inputs[1].Value(),
		Username: m.inputs[2].Value(),
	}
}
