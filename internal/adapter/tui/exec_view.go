package tui

import (
	"bcp-flow/internal/domain"
	"bcp-flow/internal/infra"
	"bcp-flow/internal/usecase"
	"log"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	execTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#43BF6D")).
			Padding(0, 1).
			MarginBottom(1).
			MarginTop(1)

	execLogBoxStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#43BF6D")).
			Padding(1, 2).
			MarginTop(1).
			Width(60)

	execLogLineStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#A3A3A3"))

	execDoneStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#43BF6D")).
			Bold(true)
)

type streamingLogMsg string
type completeMsg struct {
	Result infra.CommandResult
}

type ExecModel struct {
	runner  infra.CommandRunner
	builder usecase.BcpBuilder
	config  domain.ConnectionInfo
	params  domain.BCPParams

	spinner spinner.Model
	logs    []string
	done    bool
	success bool
	err     error

	logCh <-chan string
	resCh <-chan infra.CommandResult
}

func NewExecModel(
	runner infra.CommandRunner,
	builder usecase.BcpBuilder,
	config domain.ConnectionInfo,
	params domain.BCPParams,
) *ExecModel {
	s := spinner.New()
	s.Spinner = spinner.Dot

	return &ExecModel{
		runner:  runner,
		builder: builder,
		config:  config,
		params:  params,
		spinner: s,
	}
}

func (m *ExecModel) Init() tea.Cmd {
	// 1. 빌더를 통해 커맨드 인자 구성
	args := m.builder.BuildQueryoutCmd(m.config, m.params)

	// 로깅용으로 비밀번호 마스킹 처리
	logArgs := make([]string, len(args))
	copy(logArgs, args)
	for i := 0; i < len(logArgs); i++ {
		if logArgs[i] == "-P" && i+1 < len(logArgs) {
			logArgs[i+1] = "********"
			break
		}
	}
	log.Printf("BCP 명령어 조합 결과: %v\n", logArgs)

	// 2. 비동기 실행 및 채널 확보
	m.logCh, m.resCh = m.runner.RunCommand(args)

	// 3. 스피너 틱, 로그 대기, 결과 대기를 시작
	return tea.Batch(
		m.spinner.Tick,
		m.waitForLog(),
		m.waitForResult(),
	)
}

func (m *ExecModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case streamingLogMsg:
		m.logs = append(m.logs, string(msg))
		log.Printf("[BCP Log]: %s\n", string(msg))
		// 로그 보관 개수 제한 (성능 고려)
		if len(m.logs) > 20 {
			m.logs = m.logs[1:]
		}
		// 다음 로그 대기 커맨드 발행
		return m, m.waitForLog()

	case completeMsg:
		m.done = true
		m.success = msg.Result.Success
		m.err = msg.Result.Error
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		if !m.done {
			m.spinner, cmd = m.spinner.Update(msg)
		}
		return m, cmd
	}

	return m, nil
}

func (m *ExecModel) View() string {
	var b strings.Builder

	b.WriteString(execTitleStyle.Render("BCP 실행 중"))
	b.WriteString("\n")

	// 스피너
	if m.done {
		b.WriteString(execDoneStyle.Render("✔ 완료!"))
		b.WriteString("\n")
	} else {
		b.WriteString(m.spinner.View() + " 데이터를 추출하고 있습니다...\n")
	}

	// 로그 박스
	var logBuilder strings.Builder
	logBuilder.WriteString(lipgloss.NewStyle().Bold(true).Render("[최근 출력 로그]") + "\n\n")
	for _, l := range m.logs {
		logBuilder.WriteString(execLogLineStyle.Render(l) + "\n")
	}

	b.WriteString(execLogBoxStyle.Render(logBuilder.String()))

	return b.String()
}

// waitForLog 채널에서 로그 스트림을 가져와 버블티 메시지로 래핑합니다.
func (m *ExecModel) waitForLog() tea.Cmd {
	return func() tea.Msg {
		line, ok := <-m.logCh
		if !ok {
			// 채널이 닫히면 더 이상 이 커맨드를 발행하지 않음 (nil 리턴 처리)
			return nil
		}
		return streamingLogMsg(line)
	}
}

// waitForResult 종료 결과 채널 대기
func (m *ExecModel) waitForResult() tea.Cmd {
	return func() tea.Msg {
		res, ok := <-m.resCh
		if !ok {
			return nil
		}
		return completeMsg{Result: res}
	}
}
