package usecase

import (
	"bcp-flow/internal/domain"
	"fmt"
	"strings"
)

// BcpBuilder bcp 명령 실행 인자 조합을 담당하는 인터페이스
type BcpBuilder interface {
	BuildQueryoutCmd(conn domain.ConnectionInfo, params domain.BCPParams) []string
}

type bcpBuilder struct{}

// NewBcpBuilder 빌더 인스턴스 생성
func NewBcpBuilder() BcpBuilder {
	return &bcpBuilder{}
}

// BuildQueryoutCmd bcp queryout 커맨드라인 매개변수 배열을 구성합니다.
func (b *bcpBuilder) BuildQueryoutCmd(conn domain.ConnectionInfo, params domain.BCPParams) []string {

	// 파라미터가 있을 경우 띄어쓰기 후 파라미터 조합
	var paramStr string
	if len(params.Parameters) > 0 {
		paramStr = " " + strings.Join(params.Parameters, ", ")
	}

	// EXEC 구문 문자열 생성
	spCall := fmt.Sprintf(`"EXEC %s.%s%s"`, conn.Database, params.SPName, paramStr)

	// Command 배열 구성
	args := []string{
		spCall,
		"queryout",
		params.OutputPath,
		"-c",
		"-t\\t",
		"-S", conn.Server,
		"-U", conn.Username,
		"-P", params.Password,
	}

	return args
}
