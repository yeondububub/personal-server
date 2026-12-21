# Personal Server

Ubuntu 개인 서버용 통합 웹 관리 도구입니다. Vue 3 프론트엔드를 Go `embed`로 묶은 단일 바이너리로 동작하며, 파일 관리, 미디어 스트리밍, 시스템 모니터링, 백업 및 자동화를 한곳에서 제공합니다.

## 주요 기능

- **파일 · 공유**
  - 마운트 폴더 탐색(목록 · 썸네일 그리드 뷰, 숨김 파일 토글, 휴지통 `#recycle`)
  - 대용량 청크 파일 업로드 및 폴더 통째로 업로드(드래그 앤 드롭 지원)
  - 외부 공유 링크(`/s/:token`, 폴더 탐색·미리보기) 및 파일 업로드 요청 링크(`/r/:token`)
- **미디어 · 뷰어**
  - 영상 플레이어(Direct Play · Intel VAAPI HLS 하드웨어 가속, `.srt`/`.smi`/`.vtt`/`.ass` 자막, 이어보기)
  - 백그라운드 MP4(H.264/AAC) 영상 변환, 이미지 연속 뷰어·슬라이드쇼, 오디오·PDF 뷰어, 코드 편집기
- **시스템 · 운영**
  - 실시간 CPU · 메모리 · 네트워크 · 디스크 모니터 및 저장소 S.M.A.R.T. 조회
  - Docker 컨테이너·스택 관리, 웹 터미널, 작업 스케줄러, 폴더 스냅샷 백업·복원
  - Notes(개인 메모·링크), 외부 셀프호스팅 서비스 런처, 모바일 전용 레이아웃
- **보안 · 알림**
  - Public(외부 공개) / Private(Tailscale 내부망) 이중 리스너 분리
  - Argon2id 해싱, TOTP 2단계 인증, 계정별 공유 폴더 권한(`rw`/`ro`/`none`), 로그인·공유 링크 시도 횟수 제한
  - UFW 방화벽 · systemd 서비스 제어, 감사 로그, Discord · Telegram 외부 푸시 알림

## 기술 스택

- **Backend**: Go, Chi, SQLite (`modernc.org/sqlite`), Gorilla WebSocket, `gopsutil`
- **Frontend**: Vue 3, TypeScript, Vite, Tailwind CSS, Pinia, CodeMirror 6, xterm.js, hls.js
- **Media**: FFmpeg / FFprobe (Intel VAAPI 지원)

## 로컬 빌드 및 실행

```bash
# 프론트엔드 및 Go 단일 바이너리 빌드
make build

# 실행 (초기 계정: admin / admin1234!)
./bin/personal-server

# 테스트
make test
```

기본 리스너 주소:
- Public: `http://127.0.0.1:8080`
- Private: `http://127.0.0.1:8081`

## Ubuntu 서버 배포

1. `deploy/config.example.yaml`을 `/opt/personal-server/config.yaml`로 복사해 마운트 경로와 `private_addr`(Tailscale IP)을 설정합니다.
2. Linux `amd64` 바이너리를 빌드합니다.
   ```bash
   npm --prefix web run build
   GOOS=linux GOARCH=amd64 go build -o bin/personal-server-linux-amd64 ./cmd/server
   ```
3. 바이너리를 `/opt/personal-server/personal-server`에 배치하고 `deploy/personal-server.service`를 systemd에 등록해 실행합니다.
   ```bash
   sudo systemctl enable --now personal-server
   ```
4. 리버스 프록시(Nginx Proxy Manager 등)는 `public_addr`로만 연결하고, 관리 기능은 Tailscale로 `private_addr`에 직접 접속해 사용합니다.
