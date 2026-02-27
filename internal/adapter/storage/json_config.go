package storage

import (
	"bcp-flow/internal/domain"
	"encoding/json"
	"errors"
	"os"
)

// jsonConfigRepo JSON 파일 기반 Config 레포지토리
type jsonConfigRepo struct {
	filePath string
}

// NewJSONConfigRepository 새로운 JSON Config Repository 생성
func NewJSONConfigRepository(filePath string) domain.ConfigRepository {
	return &jsonConfigRepo{
		filePath: filePath,
	}
}

// Load JSON 파일에서 설정 값을 읽어옵니다. 파일이 없을 경우 빈 값을 반환합니다.
func (r *jsonConfigRepo) Load() (domain.ConnectionInfo, error) {
	var info domain.ConnectionInfo

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// 파일이 아예 없는 경우는 처음 사용자로 간주, 빈 정보를 에러 없이 반환
			return info, nil
		}
		return info, err
	}

	// 파싱 에러
	if err := json.Unmarshal(data, &info); err != nil {
		return info, err
	}

	return info, nil
}

// Save ConnectionInfo 구조체를 JSON 파일로 저장합니다.
func (r *jsonConfigRepo) Save(info domain.ConnectionInfo) error {
	// 들여쓰기를 적용해 사람이 읽기 편하게 포맷팅
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}

	// 0644 권한으로 파일 생성 및 쓰기 (기존 내용 덮어쓰기)
	return os.WriteFile(r.filePath, data, 0644)
}
