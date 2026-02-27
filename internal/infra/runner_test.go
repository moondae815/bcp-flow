package infra_test

import (
	"bcp-flow/internal/infra"
	"strings"
	"testing"
	"time"
)

// BCP가 설치되지 않은 환경에서도 테스트할 수 있도록
// Windows 기본 명령어인 'cmd.exe /c echo Hello World'를 통해
// OS 커맨드의 stdout 실시간 스트리밍 동작을 검증합니다.
func TestCommandRunner(t *testing.T) {
	// 모킹을 위해 BCP 커맨드 자체를 감싼 래퍼나
	// OS 의존성을 주입하는 방식이 더 견고하지만, 현재는 하드코딩된 'bcp'
	// 대신 범용 'cmd'로 인터페이스를 테스트하는 것이 목적입니다.
	// 실제 환경을 위한 BCP runner 대신, cmd 프로세스를 테스트하는 mock runner 구현
	args := []string{"/c", "echo", "Hello", "BCP", "Flow"}

	// *주의*: 본 테스트 모듈 내부에서만 사용되는 임시러너
	// infra.bcpRunner 구현체와 거의 동일하나, exec.Command의 첫 인자만 "cmd" 로 변경된 구조체
	runner := infra.NewMockRunnerForTest("cmd") // 내부 구현 추가 필요

	logCh, resCh := runner.RunCommand(args)

	// 채널에서 결과를 대기 (타임아웃 적용)
	var outputLogs []string
	timeout := time.After(2 * time.Second)

	done := false
	for !done {
		select {
		case line, ok := <-logCh:
			if !ok {
				logCh = nil // 채널 닫힘
			} else {
				outputLogs = append(outputLogs, line)
			}
		case res, ok := <-resCh:
			if !ok {
				resCh = nil
			} else {
				if !res.Success {
					t.Fatalf("기대하지 않은 에러 발생: %v", res.Error)
				}
				done = true
			}
		case <-timeout:
			t.Fatal("스트리밍 테스트가 타임아웃되었습니다.")
		}
	}

	resultStr := strings.Join(outputLogs, " ")
	if !strings.Contains(resultStr, "Hello BCP Flow") {
		t.Errorf("예상되는 출력 문자열 'Hello BCP Flow' 를 찾지 못했습니다. 출력: %v", resultStr)
	}
}
