package tui

import (
	"bcp-flow/internal/domain"
	"bcp-flow/internal/infra"
	"bcp-flow/internal/usecase"
	"log"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var appLogoStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#7D56F4")).
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("#7D56F4")).
	Padding(0, 2).
	MarginBottom(1)

const appLogo = `
  ____     ____   _____   _____  _       ____  __          __
 |  _ \   / ___| |  __ \ |  ___|| |     / __ \ \ \        / /
 | |_) | | |     | |__) || |__  | |    | |  | | \ \  /\  / / 
 |  _ <  | |     |  ___/ |  __| | |    | |  | |  \ \/  \/ /  
 | |_) | | |___  | |     | |    | |___ | |__| |   \  /\  /   
 |____/   \____| |_|     |_|    |_____| \____/     \/  \/    
`

// AppState 애플리케이션 화면 전이 상태
type AppState int

const (
	StateLoading AppState = iota
	StateConfigMenu
	StateInputParams
	StateExecuting
	StateResult
)

// AppModel Bubbletea 단일 앱 모델
type AppModel struct {
	state AppState

	// 의존성 주입된 로직
	configRepo domain.ConfigRepository
	bcpBuilder usecase.BcpBuilder
	runner     infra.CommandRunner

	// 전역 상태 데이터
	config  domain.ConnectionInfo
	params  domain.BCPParams
	err     error
	success bool

	// 화면별 하위 모델
	configModel *ConfigModel
	paramModel  *ParamModel
	execModel   *ExecModel
}

// NewAppModel 앱 모델 생성자
func NewAppModel(repo domain.ConfigRepository, builder usecase.BcpBuilder, runner infra.CommandRunner) *AppModel {
	return &AppModel{
		state:      StateLoading,
		configRepo: repo,
		bcpBuilder: builder,
		runner:     runner,
	}
}

func (m *AppModel) Init() tea.Cmd {
	// 초기 상태: 설정 로딩
	return m.loadConfigCmd
}

func (m *AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// 전역 종료 단축키 방어
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMsg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
	}

	switch m.state {
	case StateLoading:
		return m.updateLoading(msg)
	case StateConfigMenu:
		return m.updateConfigMenu(msg)
	case StateInputParams:
		return m.updateInputParams(msg)
	case StateExecuting:
		return m.updateExecuting(msg)
	case StateResult:
		return m.updateResult(msg)
	}
	return m, nil
}

func (m *AppModel) View() string {
	var b strings.Builder
	b.WriteString(appLogoStyle.Render(strings.TrimPrefix(appLogo, "\n")))
	b.WriteString("\n")

	switch m.state {
	case StateLoading:
		b.WriteString("설정 파일을 불러오는 중입니다...")
	case StateConfigMenu:
		if m.configModel != nil {
			b.WriteString(m.configModel.View())
		} else {
			b.WriteString("설정 메뉴 로드 중...")
		}
	case StateInputParams:
		if m.paramModel != nil {
			b.WriteString(m.paramModel.View())
		} else {
			b.WriteString("파라미터 폼 로드 중...")
		}
	case StateExecuting:
		if m.execModel != nil {
			b.WriteString(m.execModel.View())
		} else {
			b.WriteString("실행 중...")
		}
	case StateResult:
		if m.err != nil {
			b.WriteString("오류 발생: " + m.err.Error() + "\n\n")
		} else if m.success {
			b.WriteString("명령 수행이 성공적으로 완료되었습니다!\n\n")
		} else {
			b.WriteString("명령 실패!\n\n")
		}
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#A3A3A3")).Render("Enter: 새로운 추출 시작 • Esc: 프로그램 종료"))
	}
	return b.String()
}

// --- 상태 전이 메시지 ---

type configLoadedMsg struct {
	config domain.ConnectionInfo
	err    error
}

type goToParamInputMsg struct{}
type startExecutionMsg struct{}
type resultMsg struct {
	success bool
	err     error
}

// --- Loading State Update ---

func (m *AppModel) loadConfigCmd() tea.Msg {
	config, err := m.configRepo.Load()
	return configLoadedMsg{config: config, err: err}
}

func (m *AppModel) updateLoading(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case configLoadedMsg:
		if msg.err != nil {
			m.err = msg.err
			m.state = StateResult
			return m, nil
		}
		m.config = msg.config

		// 하위 모델 초기화
		m.configModel = NewConfigModel(m.config)
		m.state = StateConfigMenu
		return m, m.configModel.Init()
	}
	return m, nil
}

// 하위 단계로 메시지 및 제어 넘기기
func (m *AppModel) updateConfigMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case goToParamInputMsg:
		// config 저장 및 다음 상태
		_ = m.configRepo.Save(m.config)
		log.Printf("DB 접속 정보 저장: %s@%s\n", m.config.Username, m.config.Server)
		m.paramModel = NewParamModel(m.params.Password)
		m.state = StateInputParams
		return m, m.paramModel.Init()
	}

	// 하위 모델 위임
	if m.configModel != nil {
		newModel, cmd := m.configModel.Update(msg)
		m.configModel = newModel.(*ConfigModel)

		if m.configModel.done {
			m.config = m.configModel.getConfig()
			return m, func() tea.Msg { return goToParamInputMsg{} }
		}
		return m, cmd
	}
	return m, nil
}

func (m *AppModel) updateInputParams(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case startExecutionMsg:
		log.Printf("추출 시작 - 프로시저: %s, 파라미터: %v, 출력경로: %s\n", m.params.SPName, m.params.Parameters, m.params.OutputPath)
		m.execModel = NewExecModel(m.runner, m.bcpBuilder, m.config, m.params)
		m.state = StateExecuting
		return m, m.execModel.Init()
	}

	if m.paramModel != nil {
		newModel, cmd := m.paramModel.Update(msg)
		m.paramModel = newModel.(*ParamModel)

		if m.paramModel.done {
			m.params = m.paramModel.getParams()
			return m, func() tea.Msg { return startExecutionMsg{} }
		}
		return m, cmd
	}
	return m, nil
}

func (m *AppModel) updateExecuting(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case resultMsg:
		m.success = msg.success
		m.err = msg.err
		if m.success {
			log.Println("BCP 추출 작업 완료: 성공")
		} else {
			log.Printf("BCP 추출 작업 완료: 실패 (%v)\n", m.err)
		}
		m.state = StateResult
		return m, nil
	}

	if m.execModel != nil {
		newModel, cmd := m.execModel.Update(msg)
		m.execModel = newModel.(*ExecModel)
		if m.execModel.done {
			return m, func() tea.Msg { return resultMsg{success: m.execModel.success, err: m.execModel.err} }
		}
		return m, cmd
	}
	return m, nil
}

func (m *AppModel) updateResult(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			log.Println("--- 반복 실행 선택 (입력 폼으로 복귀) ---")
			m.paramModel = NewParamModel(m.params.Password)
			m.state = StateInputParams
			return m, m.paramModel.Init()
		case tea.KeyEsc, tea.KeyCtrlC:
			log.Println("--- BCP FLOW 프로그램 종료 ---")
			return m, tea.Quit
		}
	}
	return m, nil
}
