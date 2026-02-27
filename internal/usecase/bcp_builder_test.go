package usecase_test

import (
	"bcp-flow/internal/domain"
	"bcp-flow/internal/usecase"
	"reflect"
	"testing"
)

// bcp 명령어 문자열 배열 조립 테스트
func TestBuildQueryoutCmd(t *testing.T) {
	conn := domain.ConnectionInfo{
		Server:   "192.168.0.100",
		Database: "MyTestDB",
		Username: "adminUser",
	}

	params := domain.BCPParams{
		SPName:     "dbo.GetMyData",
		Parameters: []string{"'2026-01-01'", "1"},
		OutputPath: "C:\\out.csv",
		Password:   "MySecret123!",
	}

	builder := usecase.NewBcpBuilder()
	args := builder.BuildQueryoutCmd(conn, params)

	// 예상 결과:
	// EXEC 쿼리 문자열은 반드시 쌍따옴표(") 등으로 묶이는 것을 기대합니다.
	// os/exec로 실행할 때는 명령어가 배열로 분리되어 넘어갑니다.
	expected := []string{
		`"EXEC MyTestDB.dbo.GetMyData '2026-01-01', 1"`,
		"queryout",
		`C:\out.csv`,
		"-c", // 시스템 디폴트 문자 환경 저장 방식을 위한 bcp 옵션
		"-t\\t",
		"-S", "192.168.0.100",
		"-U", "adminUser",
		"-P", "MySecret123!",
	}

	if !reflect.DeepEqual(args, expected) {
		t.Errorf("\nexpected: %v\ngot:      %v", expected, args)
	}
}

// 매개변수가 없는 SP 호출 테스트
func TestBuildQueryoutCmd_NoParams(t *testing.T) {
	conn := domain.ConnectionInfo{
		Server:   "local",
		Database: "DB",
		Username: "sa",
	}

	params := domain.BCPParams{
		SPName:     "dbo.RunOnly",
		Parameters: []string{}, // 파라미터가 없음
		OutputPath: "out.csv",
		Password:   "pw",
	}

	builder := usecase.NewBcpBuilder()
	args := builder.BuildQueryoutCmd(conn, params)

	// 파라미터가 없으므로 뒤에 공백이 붙지 않아야 함.
	if args[0] != `"EXEC DB.dbo.RunOnly"` {
		t.Errorf("expected %s, got %s", `"EXEC DB.dbo.RunOnly"`, args[0])
	}
}
