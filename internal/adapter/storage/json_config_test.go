package storage_test

import (
	"bcp-flow/internal/adapter/storage"
	"bcp-flow/internal/domain"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestJSONConfigRepository(t *testing.T) {
	// 임시 테스트 파일 (테스트 종료 후 삭제)
	tempFile := "test_config.json"
	defer os.Remove(tempFile)

	repo := storage.NewJSONConfigRepository(tempFile)

	// 1: 처음 로드 시 빈 값 반환 확인 (파일이 없을 때 오류를 내지 않아야 함)
	t.Run("초기값 로드 (파일 없음)", func(t *testing.T) {
		info, err := repo.Load()
		if err != nil {
			t.Fatalf("파일이 없을 때 에러가 발생하면 안됨: %v", err)
		}
		if info.Server != "" || info.Database != "" {
			t.Errorf("빈 값이 반환되어야 함. got: %+v", info)
		}
	})

	// 2: 세팅 정보 저장 확인
	testInfo := domain.ConnectionInfo{
		Server:   "127.0.0.1",
		Database: "MyDb",
		Username: "sa",
	}

	t.Run("설정 저장", func(t *testing.T) {
		err := repo.Save(testInfo)
		if err != nil {
			t.Fatalf("설정 저장 실패: %v", err)
		}

		// 파일이 실제로 기록되었는지 읽어서 확인
		data, err := os.ReadFile(tempFile)
		if err != nil {
			t.Fatalf("저장 후 파일 읽기 실패: %v", err)
		}

		var parsedInfo map[string]interface{}
		json.Unmarshal(data, &parsedInfo)

		// Password 필드가 노출되지 않는 구조체(JSON)임을 확인 (struct에 Password 프로퍼티 자체가 없음)
		if _, exists := parsedInfo["Password"]; exists {
			t.Error("Password 필드가 JSON 파일에 노출되었습니다!")
		}
	})

	// 3: 저장된 정보 로드 확인
	t.Run("저장된 설정 로드", func(t *testing.T) {
		loadedInfo, err := repo.Load()
		if err != nil {
			t.Fatalf("저장된 설정 로드 실패: %v", err)
		}

		if !reflect.DeepEqual(loadedInfo, testInfo) {
			t.Errorf("\nexpected: %+v\nloaded:   %+v", testInfo, loadedInfo)
		}
	})
}
