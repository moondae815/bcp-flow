# Task List

본 문서는 TUI 기반 bcp 실행 애플리케이션 개발에 필요한 작업 목록 및 현재 진행 상황을 추적합니다.

## 프로젝트 초기화 및 기획

- [x] 프로젝트 디렉토리 초기화 및 문서 폴더(`docs`) 기본 파일 구성 (`chat.md`, `tasks.md`, `prd.md`)
- [x] `docs/prd.md` 파일 내에 PRD 작성을 위한 질문 목록 도출
- [x] PRD 질문에 대한 답변 확인 및 요구사항 최종 확정 (단일 정적 빌드를 통한 Bubbletea 생태계 활용 확정)
- [x] Clean Architecture 및 SOLID 원칙 기반의 `docs/design.md` 설계 문서 작성

## 애플리케이션 코어 기능 도출 (TDD 권장)

- [x] bcp 커맨드라인 빌더 로직 구현 (SP 쿼리, 파라미터 조합 등)
- [x] bcp 실행 및 프로세스 제어(I/O, 로그 파이핑) 인터페이스 구현 및 테스트
- [x] 대상 DB 연결 정보 관리에 대한 CRUD 로직 구현 (JSON 파일 기반 로컬 저장소 생성/읽기, 비밀번호 제외)

## TUI 화면 구성 (Bubbletea 프레임워크 활용)

- [x] Bubbletea 인터페이스를 활용한 기본 TUI 모델/업데이트/뷰어 전체 흐름 제어(AppModel) 구현
- [x] 접속 정보 확인 및 수정 메뉴 폼(ConfigModel) 구성
- [x] SP용 매개변수 / 비밀번호 입력 폼(ParamModel) 구성
- [x] 실시간 텍스트 수신 기반 실행 진행 상태 및 스피너(ExecModel) 화면 구성

## 문서 및 배포

- [x] README.md 및 사용 설명서 작성
- [x] 윈도우 환경 실행 가이드 작성

---
