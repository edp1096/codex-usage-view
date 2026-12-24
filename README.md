# Usage View

Windows·Linux용 포터블 구독 잔여량 모니터 · 5분마다 자동 조회

| 서비스 | 인증 | 조회 항목 |
|---|---|---|
| [ChatGPT · Codex](https://chatgpt.com/codex/settings/usage) | 기존 로그인, 브라우저 로그인, `auth.json`, 액세스 토큰 | 구독 한도·크레딧 |
| [OpenCode Go](https://opencode.ai/console) | 워크스페이스 API 키 | 5시간·주간·월간 |
| [Command Code](https://commandcode.ai/usage) | 계정 API 키 | 5시간·주간·월간, 월 잔액·추가 크레딧 |

- **Codex** 브라우저 로그인에만 Codex CLI 필요. OpenAI API 키 미지원.
- **Command Code** 월 한도 미제공 시 결제 기간 사용액과 월 잔액의 합으로 추정. 추가 구매분 제외.

## 실행

1. 쓰기 가능한 폴더에 압축 해제 후 아래 실행 파일 시작
2. 마스터 비밀번호 설정 → **＋** → 서비스 선택 → 인증

| 플랫폼 | 실행 | 소스 빌드 (Go 1.27.5) |
|---|---|---|
| Windows x64 | `CodexUsageView.exe` | `.\build.ps1` |
| Linux x64 · ARM64 | `./CodexUsageView` | `bash build.sh` |

**Linux** · X11 또는 Wayland, EGL, 한글 글꼴 필요. 파일 선택은 Zenity 또는 KDialog 사용. 항상 위·자석은 X11 전용.

**백업** · 앱 종료 후 실행 파일과 `data/` 폴더 전체 복사. 인증 정보·이력 본문은 암호화 저장. **비밀번호 복구 불가.**

[GitHub Actions](.github/workflows/build.yml) · 플랫폼별 네이티브 빌드 및 테스트 · `v*` 태그 푸시 시 릴리즈 자동 게시
