# BCP FLOW

![Go Version](https://img.shields.io/badge/go-1.21%2B-blue)
![Platform](https://img.shields.io/badge/platform-windows-lightgray)

**BCP FLOW**는 Windows 환경에서 SQL Server의 `bcp` 유틸리티를 손쉽고 깔끔하게 실행할 수 있도록 도와주는 TUI(Terminal User Interface) 기반 애플리케이션입니다.

## 🌟 주요 특징

- **아름답고 직관적인 모던 TUI 환경**: [Bubbletea](https://github.com/charmbracelet/bubbletea)와 [Lipgloss](https://github.com/charmbracelet/lipgloss) 기반으로 제작되어, 투박한 CLI 환경에서도 프리미엄급 사용자 경험(UX)을 제공합니다.
- **날짜 프리셋 자동 계산**: 매번 복잡한 월/분기/반기/시작일/종료일 등을 계산할 필요 없이 방향키 조작 한 번으로 기간을 보정하고 정확한 파라미터를 완성해줍니다.
- **실시간 실행 스트리밍**: 하위 프로세스인 `bcp.exe`를 비동기 호출하고 표준 출력(STDOUT/STDERR) 로깅을 파이프라인으로 연결해, 추출 진행 결과를 둥근 테두리의 UI 박스 화면에서 쾌적하게 모니터링할 수 있습니다.
- **의존성 없는 단일 실행 파일**: 이 앱은 Go로 컴파일되어 단일 `.exe` 로 떨어집니다. 인터넷이 차단된 Windows 폐쇄망과 보안 규제가 강한 사내망 환경에서도 외부 패키지 설치 권한 없이 완벽히 구동됩니다.

## 🚀 시작하기

### 1. 전제 조건

이 프로그램이 정상 동작하기 위해서는 대상 윈도우 PC에 **SQL Server 명령줄 유틸리티(bcp.exe)** 가 설치되어 있고, 시스템 환경 변수(PATH)에 등록되어 있어야 합니다.

### 2. 빌드 방법

개발 PC에 Go가 설치되어 있다면 리포지토리 루트 권한 영역에서 아래 컴파일 명령을 실행합니다.

```sh
# 구동 환경이 Windows 이므로 GOOS를 지정하여 컴파일 (개발 환경이 맥/리눅스일 경우 필수)
GOOS=windows go build -o bcpflow.exe ./cmd/bcp-flow
```

### 3. 실행 방법 (배포 환경)

빌드된 `bcpflow.exe` 파일을 타겟 PC에 위치시키고 터미널(명령 프롬프트 혹은 PowerShell)을 열어 곧바로 실행합니다.

```powershell
./bcpflow.exe
```

## 💻 사용 가이드

1. **DB 접속 설정**: 화살표 키(`↑`/`↓`)를 이용해 Server, Database, Username을 지정합니다. (마지막 설정값은 `config.json`에 영구 저장됩니다).
2. **파라미터 조건 설정**: `←`/`→` 이동키를 사용해 SP에 전달될 `서비스 선택`, `기간 종류`(월/분기/반기/년), `연/월 단위`를 토글합니다. 시작일과 종료일은 선택에 따라 자동으로 보정됩니다. 직접 입력을 원하면 언제든지 `직접입력` 모드를 선택하세요.
3. **비밀번호 입력**: 마지막 항목에 커서를 맞추고 엔터 키(`Enter`)를 입력하면 `bcp` 백그라운드 추출 프로세스가 시작됩니다! 보안 상 DB 패스워드는 오직 이 화면상 메모리에서만 1회성으로 사용되고 디스크에 저장되지 않습니다.
4. **결과 확인**: 설정 기간의 파이프 문자가 탭(`\t`) 처리된 TSV 포맷의 파일이 윈도우 스탠다드 환경 변수인 `%UserProfile%\Downloads` 폴더 밑에 즉시 떨어집니다!

## 🛠 아키텍처 (Clean Architecture)

로직 분산도와 확장성을 감안해 프로젝트는 **Clean Architecture** (도메인 -> 유스케이스 -> 어댑터 -> 인프라) 계층 설계로 나누어져 있습니다:

- **`domain`**: BCP 프로세스를 감싸는 도메인 규칙 (`ConnectionInfo`, `BCPParams`)
- **`usecase`**: TDD 환경 기반의 BCP Command Builder 조합 모듈
- **`adapter`**:
  - `storage` : JSON 기반 로컬 스토리지 정보 저장 입출력 (Adapter)
  - `tui` : 화면상 메뉴와 상태, 테마 제어 Elm 아키텍처 레이어 (Adapter)
- **`infra`**: 실제 OS 환경의 커맨드를 비동기로 생성(`exec.Command`)하고 파이프(`StdoutPipe`)를 스캐닝(`CommandRunner` 인터페이스)하는 최하단 계층

---

_학습 및 바이브 코딩 프로세스를 위해 빌드된 Repository입니다._
