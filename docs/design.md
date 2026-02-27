# System Design Document (설계 문서)

## 1. 아키텍처 개요 (Architecture Overview)

본 애플리케이션은 **Clean Architecture** 원칙과 **SOLID** 원칙을 준수하여, 외부 프레임워크나 도구의 변경에 영향을 받지 않는 유지보수성과 TDD(테스트 주도 개발) 용이성을 극대화합니다.

### 1.1 계층 구조 설계

- **Domain (Entities):** 도메인 엔티티 및 비즈니스 규칙 인터페이스. (`DB Config`, `BCP Options`)
- **Use Cases (Application):** 애플리케이션 특화 비즈니스 규칙 및 흐름 제어. (설정 조회/저장, BCP 파라미터 조합, BCP 실행 파이프라인 제어)
- **Interface Adapters:** 터미널과 비즈니스 로직 간의 데이터 변환. (`Bubbletea` 기반 TUI 모델/컨트롤러)
- **Infrastructure:** OS 기능 사용, 콘솔 I/O, 파일 I/O 및 외부 유틸리티(`bcp.exe`) 실행 구현체.

---

## 2. 모듈 및 패키지 구조 (Directory Structure)

```text
bcp-flow/
├── cmd/
│   └── bcp-flow/           # 애플리케이션 진입점 (main.go)
├── internal/
│   ├── domain/             # (Domain) 데이터 구조체 및 시스템 인터페이스 (Port) 정의
│   ├── usecase/            # (Use Case) ConfigManager, BcpExecutor 등의 흐름 제어
│   ├── adapter/
│   │   ├── tui/            # (Adapter) Bubbletea 상태 전이 모델 및 UI 컴포넌트 (View, Update)
│   │   └── storage/        # (Adapter) JSON 파일 기반 상태 저장소 (ConfigRepository 구현체)
│   └── infra/
│       └── process/          # (Infra) os/exec Command 래퍼 및 파이프(stdout/stderr) 스트리밍 처리
├── docs/                   # 기획 및 설계 문서 (prd.md, design.md 등)
└── config.json             # 로컬에 저장될 DB 설정 (앱 실행 시 생성됨)
```

---

## 3. 핵심 컴포넌트 설계

### 3.1 Domain Models & Ports (인터페이스)

**Models:**

- `ConnectionInfo`: DB 접속 정보 (Server, Database, Username). **비밀번호는 포함되지 않습니다.**
- `BcpCommand`: 실행할 bcp 프로그램의 옵션을 조립하기 위한 구조체.

**Ports (Interfaces):**

- `ConfigRepository`: 설정을 읽고(`Load`) 쓰는(`Save`) 인터페이스.
- `CommandRunner`: 빌드된 bcp 명령을 OS 환경에서 실행하고, 결과물을 채널(Channel)이나 Reader로 스트리밍하는 기능 명세.

### 3.2 TUI 화면 전이 흐름 (Bubbletea 모델)

애플리케이션은 Bubbletea 프레임워크의 단일 앱 내부에서 상태(State) 값에 따라 화면이 렌더링 됩니다.

1. **`StateLoading`**: 구동 시 설정 파일(`config.json`)을 조회합니다.
2. **`StateConfigMenu`**: 로드된 접속 정보를 보여주며 변경/확정 여부를 입력받습니다.
3. **`StateInputParams`**: SP 수행에 필요한 매개변수들과 DB 비밀번호를 순차적으로 입력(`Text Input`) 받습니다.
4. **`StateExecuting`**: 비즈니스 로직에서 조합한 `bcp queryout` 명령을 비동기로 실행합니다. 화면에는 로딩 스피너와 실시간 `stdout/stderr` 로그 버퍼가 표출됩니다.
5. **`StateResult`**: bcp 실행 완료 상태(성공 또는 에러 요약)를 노출하며, 아무 키나 누르면 종료됩니다.

### 3.3 로깅 및 스트리밍 (Infra)

bcp 유틸리티는 대용량 작업이므로 실행이 오래 걸릴 수 있습니다.

- `infra/process` 모듈에서 `stdout`과 `stderr` 발생 이벤트를 캡처하여 스트링 채널(`chan string`)로 전달합니다.
- TUI 계층은 이 채널에서 모델을 업데이트하는 `tea.Msg`를 발생시켜 화면을 블로킹하지 않고 실시간 갱신합니다.

---

## 4. TDD (Test-Driven Development) 전략

UI 계층(`tui`)보다는 코어 비즈니스 로직을 우선적으로 테스트하여 안정성을 확보합니다.

- **bcp 명령어 빌더 테스트:** SP 구문과 패스워드 등의 파라미터가 정확하게 이스케이핑되어 Windows Cmd 상의 bcp 파라미터 문법에 맞게 조합되는지 검증(`usecase` 단위 텍스트 검증).
- **Storage(저장소) 로직 테스트:** JSON 읽기/쓰기 오류에 따른 Default Config 생성 처리 동작 확인.
- **모의 객체(Mock) 활용:** 실제 `bcp.exe`를 실행하지 않고서도 가상의 프로세스로 성공/실패 코드를 반환하는 Mock Runner를 생성하여 파이프라인이 정상 동작하는지 테스트합니다.
