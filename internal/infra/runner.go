package infra

// CommandResult BCP 프로세스 실행 후의 요약 정보
type CommandResult struct {
	Success bool
	Error   error
}

// CommandRunner OS 프로세스를 실행하고 stdout, stderr를 채널로 스트리밍하는 인터페이스
type CommandRunner interface {
	// RunCommand는 명령어 문자열 배열을 받아 프로세스를 시작하고,
	// 로그 등을 스트리밍받을 문자열 채널과, 최종 결과를 받을 결과 채널을 반환합니다.
	RunCommand(args []string) (<-chan string, <-chan CommandResult)
}
