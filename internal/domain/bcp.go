package domain

// ConnectionInfo 데이터베이스 접속 정보
// 비밀번호 정보는 설정에 남기지 않고 동적으로 주입받으므로 제외합니다.
type ConnectionInfo struct {
	Server   string // 서버 IP 또는 Hostname
	Database string // 대상 데이터베이스명
	Username string // 계정명
}

// BCPParams bcp queryout 실행에 필요한 파라미터 묶음
type BCPParams struct {
	SPName     string   // 호출할 SP 이름 (예: dbo.sp_export)
	Parameters []string // 프로시저 파라미터 값 시퀀스
	OutputPath string   // 출력 파일 전체 경로
	Password   string   // DB 비밀번호 (동적 주입되어 사용됨)
}
