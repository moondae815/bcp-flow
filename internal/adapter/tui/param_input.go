package tui

import (
	"bcp-flow/internal/domain"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	paramTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#EE6FF8")).
			Padding(0, 1).
			MarginBottom(1)

	paramLabelStyle = lipgloss.NewStyle().
			Width(14).
			Align(lipgloss.Right).
			Foreground(lipgloss.Color("#A3A3A3"))

	paramFocusedLabelStyle = lipgloss.NewStyle().
				Width(14).
				Align(lipgloss.Right).
				Foreground(lipgloss.Color("#EE6FF8")).
				Bold(true)

	paramFocusedInputStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder(), false, false, false, true).
				BorderForeground(lipgloss.Color("#EE6FF8")).
				Padding(0, 1).
				Width(60)

	paramBlurredInputStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder(), false, false, false, true).
				BorderForeground(lipgloss.Color("#2B2B2B")).
				Padding(0, 1).
				Width(60)

	selectedOptionStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#EE6FF8")).
				Bold(true).
				Padding(0, 1)

	unselectedOptionStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#A3A3A3")).
				Padding(0, 1)

	paramHelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			MarginTop(2)
)

type ParamModel struct {
	focusIndex int
	serviceIdx int
	presetIdx  int
	year       int
	monthIdx   int
	quarterIdx int
	halfIdx    int

	startInput    textinput.Model
	endInput      textinput.Model
	passwordInput textinput.Model
	done          bool

	services []string
	presets  []string
	months   []string
	quarters []string
	halves   []string
}

func NewParamModel(initPassword string) *ParamModel {
	startInput := textinput.New()
	startInput.Placeholder = "YYYYMMDD"
	startInput.CharLimit = 8

	endInput := textinput.New()
	endInput.Placeholder = "YYYYMMDD"
	endInput.CharLimit = 8

	passwordInput := textinput.New()
	passwordInput.Placeholder = "DB 비밀번호 입력"
	passwordInput.EchoMode = textinput.EchoPassword
	passwordInput.EchoCharacter = '*'
	if initPassword != "" {
		passwordInput.SetValue(initPassword)
	}

	now := time.Now()

	m := &ParamModel{
		services:      []string{"POQ", "GPOQ"},
		presets:       []string{"월", "분기", "반기", "년", "직접입력"},
		months:        []string{"1월", "2월", "3월", "4월", "5월", "6월", "7월", "8월", "9월", "10월", "11월", "12월"},
		quarters:      []string{"1분기(1~3월)", "2분기(4~6월)", "3분기(7~9월)", "4분기(10~12월)"},
		halves:        []string{"상반기(1~6월)", "하반기(7~12월)"},
		year:          now.Year(),
		monthIdx:      int(now.Month()) - 1, // 0-based
		quarterIdx:    (int(now.Month()) - 1) / 3,
		halfIdx:       (int(now.Month()) - 1) / 6,
		startInput:    startInput,
		endInput:      endInput,
		passwordInput: passwordInput,
	}

	m.applyPreset()
	return m
}

func (m *ParamModel) applyPreset() {
	if m.presets[m.presetIdx] == "직접입력" {
		return
	}

	var startMonth, endMonth time.Month

	switch m.presets[m.presetIdx] {
	case "월":
		startMonth = time.Month(m.monthIdx + 1)
		endMonth = startMonth
	case "분기":
		startMonth = time.Month(m.quarterIdx*3 + 1)
		endMonth = startMonth + 2
	case "반기":
		startMonth = time.Month(m.halfIdx*6 + 1)
		endMonth = startMonth + 5
	case "년":
		startMonth = 1
		endMonth = 12
	}

	start := time.Date(m.year, startMonth, 1, 0, 0, 0, 0, time.Local)
	// 종료일은 마지막 달의 다음 단 1일에서 하루를 뺌
	end := time.Date(m.year, endMonth+1, 1, 0, 0, 0, 0, time.Local).AddDate(0, 0, -1)

	m.startInput.SetValue(start.Format("20060102"))
	m.endInput.SetValue(end.Format("20060102"))
}

func (m *ParamModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m *ParamModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter, tea.KeyDown:
			if msg.Type == tea.KeyEnter && m.focusIndex == 6 {
				m.done = true
				return m, nil
			}
			m.focusIndex++
			if m.focusIndex > 6 {
				m.focusIndex = 0
			}
			m.skipDisabledFocus(1)
			return m, m.updateFocus()

		case tea.KeyUp, tea.KeyShiftTab:
			m.focusIndex--
			if m.focusIndex < 0 {
				m.focusIndex = 6
			}
			m.skipDisabledFocus(-1)
			return m, m.updateFocus()

		case tea.KeyLeft, tea.KeyRight:
			delta := 1
			if msg.Type == tea.KeyLeft {
				delta = -1
			}

			switch m.focusIndex {
			case 0: // 서비스
				m.serviceIdx = (m.serviceIdx + delta + len(m.services)) % len(m.services)
			case 1: // 프리셋
				m.presetIdx = (m.presetIdx + delta + len(m.presets)) % len(m.presets)
				m.applyPreset()
			case 2: // 연도
				m.year += delta
				m.applyPreset()
			case 3: // 하위옵션
				preset := m.presets[m.presetIdx]
				if preset == "월" {
					m.monthIdx = (m.monthIdx + delta + len(m.months)) % len(m.months)
				} else if preset == "분기" {
					m.quarterIdx = (m.quarterIdx + delta + len(m.quarters)) % len(m.quarters)
				} else if preset == "반기" {
					m.halfIdx = (m.halfIdx + delta + len(m.halves)) % len(m.halves)
				}
				m.applyPreset()
			}
			if m.focusIndex < 4 {
				return m, nil // 텍스트 입력 무시
			}

		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		}
	}

	cmd := m.updateInputs(msg)
	return m, cmd
}

func (m *ParamModel) skipDisabledFocus(direction int) {
	for {
		if m.focusIndex > 6 {
			m.focusIndex = 0
		} else if m.focusIndex < 0 {
			m.focusIndex = 6
		}

		disabled := false

		// "년", "직접입력"일 때는 하위옵션(index 3) 비활성화
		if m.focusIndex == 3 {
			p := m.presets[m.presetIdx]
			if p == "년" || p == "직접입력" {
				disabled = true
			}
		}

		// "직접입력"일 때는 연도(index 2) 비활성화
		if m.focusIndex == 2 && m.presets[m.presetIdx] == "직접입력" {
			disabled = true
		}

		// "직접입력"이 아닐 때는 시작일(4), 종료일(5) 비활성화 (자동 계산되므로)
		if (m.focusIndex == 4 || m.focusIndex == 5) && m.presets[m.presetIdx] != "직접입력" {
			disabled = true
		}

		if !disabled {
			break
		}

		m.focusIndex += direction
	}
}

func (m *ParamModel) updateFocus() tea.Cmd {
	m.startInput.Blur()
	m.endInput.Blur()
	m.passwordInput.Blur()

	switch m.focusIndex {
	case 4:
		return m.startInput.Focus()
	case 5:
		return m.endInput.Focus()
	case 6:
		return m.passwordInput.Focus()
	}
	return nil
}

func (m *ParamModel) updateInputs(msg tea.Msg) tea.Cmd {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	if m.focusIndex == 4 {
		m.startInput, cmd = m.startInput.Update(msg)
		cmds = append(cmds, cmd)
	} else if m.focusIndex == 5 {
		m.endInput, cmd = m.endInput.Update(msg)
		cmds = append(cmds, cmd)
	} else if m.focusIndex == 6 {
		m.passwordInput, cmd = m.passwordInput.Update(msg)
		cmds = append(cmds, cmd)
	}

	return tea.Batch(cmds...)
}

func (m *ParamModel) View() string {
	var b strings.Builder
	b.WriteString(paramTitleStyle.Render("DB 데이터 추출 설정") + "\n\n")

	// 헬퍼 렌더 함수
	renderRow := func(index int, label string, content string) {
		lRender := paramLabelStyle.Render(label)
		cRender := paramBlurredInputStyle.Render(content)

		if m.focusIndex == index {
			lRender = paramFocusedLabelStyle.Render(label)
			cRender = paramFocusedInputStyle.Render(content)
		}
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, lRender, cRender) + "\n\n")
	}

	renderOptionsRow := func(index int, label string, options []string, selectedIdx int) {
		var opts []string
		for i, opt := range options {
			if i == selectedIdx {
				opts = append(opts, selectedOptionStyle.Render(fmt.Sprintf("[%s]", opt)))
			} else {
				opts = append(opts, unselectedOptionStyle.Render(fmt.Sprintf(" %s ", opt)))
			}
		}

		content := strings.Join(opts, " ")
		renderRow(index, label, content)
	}

	renderToggleRow := func(index int, label string, val string, disabled bool) {
		content := unselectedOptionStyle.Render("(비활성화)")
		if !disabled {
			content = selectedOptionStyle.Render(fmt.Sprintf("< %s >", val))
		}
		renderRow(index, label, content)
	}

	// 0. 서비스 선택
	renderOptionsRow(0, "서비스 선택 ", m.services, m.serviceIdx)

	// 1. 기간종류 (프리셋)
	renderOptionsRow(1, "기간 종류 ", m.presets, m.presetIdx)

	// 2. 연도
	preset := m.presets[m.presetIdx]
	renderToggleRow(2, "연도 선택 ", fmt.Sprintf("%d년", m.year), preset == "직접입력")

	// 3. 하위옵션
	optStr := ""
	if preset == "월" {
		optStr = m.months[m.monthIdx]
	} else if preset == "분기" {
		optStr = m.quarters[m.quarterIdx]
	} else if preset == "반기" {
		optStr = m.halves[m.halfIdx]
	}
	renderToggleRow(3, "상세 옵션 ", optStr, preset == "년" || preset == "직접입력")

	// 4. 시작일
	startStyle := ""
	if preset != "직접입력" && m.focusIndex != 4 {
		startStyle = " (자동)"
	}
	renderRow(4, "시작일 ", m.startInput.View()+startStyle)

	// 5. 종료일
	endStyle := ""
	if preset != "직접입력" && m.focusIndex != 5 {
		endStyle = " (자동)"
	}
	renderRow(5, "종료일 ", m.endInput.View()+endStyle)

	// 6. DB 비밀번호
	renderRow(6, "DB 비밀번호 ", m.passwordInput.View())

	b.WriteString(paramHelpStyle.Render("↑/↓: 이동 • ←/→: 변경 • Enter(마지막칸): 실행 • Esc: 종료"))
	return b.String()
}

func (m *ParamModel) getParams() domain.BCPParams {
	svc := m.services[m.serviceIdx]
	spName := fmt.Sprintf("dbo.UP_Sales_Results_Fee_Raw_Lst4%s", svc)

	startStr := m.startInput.Value()
	endStr := m.endInput.Value()

	// SP 파라미터는 작은따옴표로 감싸서 문자열 처리
	paramsArray := []string{
		fmt.Sprintf("'%s'", startStr),
		fmt.Sprintf("'%s'", endStr),
	}

	// 파일 경로: %UserProfile%\Downloads\[시작일]~[종료일] 건별데이터([서비스]).txt
	homeDir, _ := os.UserHomeDir()
	fileName := fmt.Sprintf("%s~%s 건별데이터(%s).txt", startStr, endStr, svc)
	outPath := filepath.Join(homeDir, "Downloads", fileName)

	return domain.BCPParams{
		SPName:     spName,
		Parameters: paramsArray,
		OutputPath: outPath,
		Password:   m.passwordInput.Value(),
	}
}
