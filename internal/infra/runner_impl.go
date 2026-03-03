package infra

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"

	"golang.org/x/text/encoding/korean"
)

// bcpRunner BCP 프로세스 실행 구현체
type bcpRunner struct {
	baseCmd string
}

// NewBcpRunner 실행자 생성 (기본은 "bcp" 명령어)
func NewBcpRunner() CommandRunner {
	return &bcpRunner{baseCmd: "bcp"}
}

// NewMockRunnerForTest 테스트를 위해 기본 커맨드를 교체할 수 있는 생성자 (예: cmd)
func NewMockRunnerForTest(baseCmd string) CommandRunner {
	return &bcpRunner{baseCmd: baseCmd}
}

func (r *bcpRunner) RunCommand(args []string) (<-chan string, <-chan CommandResult) {
	logCh := make(chan string)
	resCh := make(chan CommandResult, 1)

	// Dependency Injection된 명령어와 파라미터 조합
	cmd := exec.Command(r.baseCmd, args...)

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		go sendError(logCh, resCh, fmt.Errorf("failed to get stdout pipe: %v", err))
		return logCh, resCh
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		go sendError(logCh, resCh, fmt.Errorf("failed to get stderr pipe: %v", err))
		return logCh, resCh
	}

	combinedOutput := io.MultiReader(stdoutPipe, stderrPipe)

	// bcp.exe 의 CP949(EUC-KR) 출력을 UTF-8 로 디코딩하여 Go 스트림으로 읽음
	decoderReader := korean.EUCKR.NewDecoder().Reader(combinedOutput)

	// Start 이후에 Pipe를 읽으면 블로킹되는 문제가 있을 수 있어, Scanner는 Start 전에 준비
	scanner := bufio.NewScanner(decoderReader)

	if err := cmd.Start(); err != nil {
		go sendError(logCh, resCh, fmt.Errorf("failed to start command: %v", err))
		return logCh, resCh
	}

	go func() {
		defer close(logCh)

		for scanner.Scan() {
			text := scanner.Text()
			logCh <- text
		}

		if err := scanner.Err(); err != nil {
			logCh <- fmt.Sprintf("Error reading output: %v", err)
		}

		err := cmd.Wait()
		if err != nil {
			resCh <- CommandResult{Success: false, Error: err}
		} else {
			resCh <- CommandResult{Success: true, Error: nil}
		}
		close(resCh)
	}()

	return logCh, resCh
}

func sendError(logCh chan string, resCh chan CommandResult, err error) {
	logCh <- err.Error()
	resCh <- CommandResult{Success: false, Error: err}
	close(logCh)
	close(resCh)
}
