package domain

// ConfigRepository 앱 설정(DB 연결 정보 등)을 저장소(JSON 등)에 저장하고 불러오는 인터페이스
type ConfigRepository interface {
	Load() (ConnectionInfo, error)
	Save(info ConnectionInfo) error
}
