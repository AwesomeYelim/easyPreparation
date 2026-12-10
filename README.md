<div align="center">

<img src="landing/public/ep-logo-192.png" width="88" alt="easyPreparation" />

# easyPreparation

**주보부터 송출까지, 예배 준비를 한 화면에서.**

주보 PDF · 찬송/성경 슬라이드 · 프로젝터 · OBS/YouTube 송출 · 폰 리모컨

[![CI](https://github.com/AwesomeYelim/easyPreparation/actions/workflows/test.yml/badge.svg?branch=master)](https://github.com/AwesomeYelim/easyPreparation/actions/workflows/test.yml) [![Release](https://img.shields.io/github/v/release/AwesomeYelim/easyPreparation?logo=github&color=brightgreen)](https://github.com/AwesomeYelim/easyPreparation/releases/latest) [![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev) [![Next.js](https://img.shields.io/badge/Next.js-14-black?logo=next.js)](https://nextjs.org) [![TypeScript](https://img.shields.io/badge/TypeScript-5-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org) [![SQLite](https://img.shields.io/badge/SQLite-modernc-003B57?logo=sqlite&logoColor=white)](https://pkg.go.dev/modernc.org/sqlite) [![Wails](https://img.shields.io/badge/Wails-v3-red?logo=go)](https://wails.io) [![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-3-06B6D4?logo=tailwindcss&logoColor=white)](https://tailwindcss.com)

[홈페이지](https://easy-preparation.vercel.app) · [다운로드](https://easy-preparation.vercel.app/download) · [요금제](https://easy-preparation.vercel.app/pricing) · [릴리즈](https://github.com/AwesomeYelim/easyPreparation/releases/latest)

<br/>

<img src="docs/images/readme/console.png" width="100%" alt="easyPreparation 진행 콘솔 — 왼쪽 예배 순서, 가운데 주보 편집, 오른쪽 Display 미리보기, 아래 타임라인" />

</div>

---

## <img src="docs/images/icons/smart_display.svg" width="18" height="18" align="absmiddle" alt="" /> 데모

**찬송가 검색 → 가사 보기** — 진행 콘솔의 Hymns 탭에서 번호·제목으로 찾고, 곡을 누르면 가사가 나옵니다(오른쪽 `Display 전송` 으로 프로젝터에 띄움).

![진행 콘솔: 주보 화면에서 Hymns 탭으로 옮겨 '주 하나님' 을 검색하고 79장 가사를 여는 모습](docs/readme/console.gif)

**성경 찾기 · 번역판 비교** — 신약 → 요한복음 3장을 열고 `비교` 를 눌러 개역개정과 개역한글을 나란히 봅니다.

![Scripture 탭: 요한복음 3장을 열고 비교 모드로 두 번역판을 나란히 보는 모습](docs/readme/bible.gif)

<details>
<summary><b>홈페이지 (easy-preparation.vercel.app)</b></summary>

![홈페이지 첫 화면을 아래로 스크롤하는 모습](docs/readme/landing.gif)

</details>

## <img src="docs/images/icons/auto_awesome.svg" width="18" height="18" align="absmiddle" alt="" /> 무엇을 해 주나요

<table>
<tr>
<td width="33%" valign="top">

### <img src="docs/images/icons/description.svg" width="18" height="18" align="absmiddle" alt="" /> 준비
- 예배 순서만 고르면 **주보 PDF**(인쇄용 A4 + 발표용) 완성
- 찬송 **645곡** · 성경 **7개 번역판** 내장
- 가사 검색 → **가사 슬라이드** 자동 생성

</td>
<td width="33%" valign="top">

### <img src="docs/images/icons/desktop_windows.svg" width="18" height="18" align="absmiddle" alt="" /> 진행
- 순서대로 **프로젝터 화면**(Display)이 넘어감
- 항목마다 **자동 타이머** · 타임라인
- 순서 패널을 **떼어서 다른 모니터로**

</td>
<td width="33%" valign="top">

### <img src="docs/images/icons/cell_tower.svg" width="18" height="18" align="absmiddle" alt="" /> 송출
- 항목마다 **OBS 씬 · PTZ 카메라** 자동 전환
- 예배 시간에 **카운트다운 → 송출 시작**
- **YouTube 방송 · 썸네일** 자동 생성

</td>
</tr>
</table>

## <img src="docs/images/icons/movie.svg" width="18" height="18" align="absmiddle" alt="" /> 주일 아침, 이렇게 흘러갑니다

```mermaid
flowchart LR
    A["예배 순서 고르기<br/>찬송·성경·기도자"] --> B["주보 PDF<br/>인쇄 · 발표용"]
    A --> C["프로젝터<br/>슬라이드 자동 구성"]
    C --> D["예배 시간<br/>카운트다운 → 송출 시작"]
    D --> E["OBS · YouTube<br/>씬 · 카메라 자동 전환"]
    C <--> F["폰 리모컨<br/>이전 · 다음 · LIVE"]
```

## <img src="docs/images/icons/picture_in_picture.svg" width="18" height="18" align="absmiddle" alt="" /> 어디서든 진행

<table>
<tr>
<td width="50%" align="center" valign="top">
<img src="docs/images/readme/panel.png" width="300" alt="떼어낸 순서 패널 창" /><br/>
<b>순서 패널, 떼어서 원하는 모니터로</b><br/>
<sub>OBS 독처럼 제목줄을 잡고 끌면 별도 창으로 떨어지고, 다시 끌어다 놓으면 제자리로.<br/>위쪽에 Display 미리보기 · 항상 위 고정 · 위치 기억 (데스크톱 앱)</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="docs/images/readme/mobile.png" width="300" alt="폰 리모컨" /><br/>
<b>폰이 리모컨이 됩니다. 앱 설치 없이</b><br/>
<sub>제어판의 QR 을 찍으면 끝. 미리보기 · LIVE 버튼 위쪽 고정,<br/>탭해서 점프 · 손잡이로 순서 바꾸기 · 좌우 스와이프</sub>
</td>
</tr>
</table>

<details>
<summary><b><img src="docs/images/icons/smartphone.svg" width="18" height="18" align="absmiddle" alt="" /> 폰 리모컨 자세히</b></summary>

```
같은 WiFi:  http://{로컬IP}:8080/mobile
QR 코드:    http://{로컬IP}:8080/mobile/qr.png
```

제어판 UI → QR 아이콘 클릭 → 스마트폰으로 스캔 → 리모컨 화면

- 위쪽 고정: Display 미리보기 + STAGE · TIMER · LIVE(방송 시작/종료 — 종료는 확인 창)
- 순서 목록: 현재/다음 표시, 탭해서 점프, 펼쳐서 섹션 점프, 손잡이로 순서 바꾸기
- 이전/다음 버튼 · 좌우 스와이프 · 예약 송출 카운트다운
- 서버 주소는 접속한 주소를 그대로 쓰므로 별도 설정이 필요 없음
- 같은 와이파이가 아니면 cloudflared 터널(`/api/tunnel/start`)로 외부 주소를 받아 QR 로 접속

iOS/Android Chrome에서 홈 화면에 추가하면 전체화면 앱으로 실행됩니다.

</details>

## <img src="docs/images/icons/download.svg" width="18" height="18" align="absmiddle" alt="" /> 설치

| 운영체제 | 방법 |
|:--|:--|
| **Windows** | [`easyPreparation_desktop_windows_amd64_setup.exe`](https://github.com/AwesomeYelim/easyPreparation/releases/latest/download/easyPreparation_desktop_windows_amd64_setup.exe) 내려받아 실행 · 또는 PowerShell `irm https://github.com/AwesomeYelim/easyPreparation/releases/latest/download/install-windows.ps1 \| iex` |
| **macOS** (Apple Silicon) | 터미널 `curl -fsSL https://github.com/AwesomeYelim/easyPreparation/releases/latest/download/install-mac.sh \| bash` |
| **Linux · 서버** | [릴리즈](https://github.com/AwesomeYelim/easyPreparation/releases/latest) 의 `easyPreparation_server_linux_amd64` 실행 → 브라우저로 `http://<IP>:8080` |

새 버전이 나오면 앱 위쪽에 **업데이트 배너**가 뜹니다.

### 소스에서 실행하기

Go 1.26+, Node.js 22, Ghostscript 가 필요합니다.

```shell
git clone https://github.com/AwesomeYelim/easyPreparation.git
cd easyPreparation
cd ui && npm install && cd ..
make dev          # Go 서버 :8080 + Next.js 개발 서버 :3000 을 함께 띄움
```

브라우저로 `http://localhost:3000` 을 엽니다. 설정 파일·환경변수(`EASYPREP_DATA_DIR`, `NEXT_PUBLIC_API_BASE_URL` 등)·빌드 명령은 아래 **개발자 문서 → 개발 환경 · 실행** 에 있습니다. OBS·YouTube 연동은 각각 `config/obs.json`, `config/google_oauth.json` 이 있어야 동작합니다.

## <img src="docs/images/icons/checklist.svg" width="18" height="18" align="absmiddle" alt="" /> 기능과 플랜

| 기능 | 설명 | 플랜 |
|------|------|:----:|
| <img src="docs/images/icons/description.svg" width="18" height="18" align="absmiddle" alt="" /> **주보 생성** | 인쇄용(A4) + 프레젠테이션용 PDF 자동 생성 | Free |
| <img src="docs/images/icons/edit.svg" width="18" height="18" align="absmiddle" alt="" /> **주보 편집** | 예배 순서 드래그 앤 드롭, 성경 구절 한 줄 입력(`요 1:9-14`)·목록 선택, 교회 소식 트리 편집(끌어서 순서 변경) | Free |
| <img src="docs/images/icons/music_note.svg" width="18" height="18" align="absmiddle" alt="" /> **가사 PPT 생성** | 곡명 입력 → 가사 자동 검색(gasazip.com) → 중복 제거 → ZIP | Free |
| <img src="docs/images/icons/library_music.svg" width="18" height="18" align="absmiddle" alt="" /> **찬송가 검색** | 645곡 새찬송가 번호/제목/가사 검색, Display 전송 | Free |
| <img src="docs/images/icons/menu_book.svg" width="18" height="18" align="absmiddle" alt="" /> **성경 검색** | 구약/신약 탭, 장/절 선택, 7개 번역판, 비교 모드(2컬럼) | Free |
| <img src="docs/images/icons/desktop_windows.svg" width="18" height="18" align="absmiddle" alt="" /> **예배 화면** | OBS Browser Source 연동, 성경/찬송/교독/가사 슬라이드 | Free |
| <img src="docs/images/icons/tune.svg" width="18" height="18" align="absmiddle" alt="" /> **Display 제어** | append 방식 항목 추가, 제어판에서 삭제/점프/자동 넘김 | Free |
| <img src="docs/images/icons/bolt.svg" width="18" height="18" align="absmiddle" alt="" /> **실시간 상태** | WebSocket 파일 생성 진행 + Display 위치 브로드캐스트 | Free |
| <img src="docs/images/icons/install_desktop.svg" width="18" height="18" align="absmiddle" alt="" /> **Desktop 앱** | Wails v3 — 서버 내장, 별도 설치 없이 실행 | Free |
| <img src="docs/images/icons/picture_in_picture.svg" width="18" height="18" align="absmiddle" alt="" /> **순서 패널 분리** | OBS 독처럼 예배 순서 패널을 끌어서 떼고 붙임 — 분리 창에 Display 미리보기, 다른 모니터·항상 위 고정, 위치 기억 (데스크톱 앱, 끌어서 떼기는 Windows) | Free |
| <img src="docs/images/icons/smartphone.svg" width="18" height="18" align="absmiddle" alt="" /> **모바일 리모컨** | `/mobile` — 같은 와이파이의 폰으로 QR 접속(외부망은 cloudflared 터널). 미리보기·이전/다음·점프·섹션 점프·자동 타이머·방송 시작/종료·순서 바꾸기 | Free |
| <img src="docs/images/icons/auto_fix_high.svg" width="18" height="18" align="absmiddle" alt="" /> **초기 설정 위저드** | 첫 실행 시 교회명(한글/영문) 입력, 간편 온보딩 | Free |
| <img src="docs/images/icons/notifications.svg" width="18" height="18" align="absmiddle" alt="" /> **자동 업데이트 알림** | GitHub Releases → 새 버전 발견 시 헤더 배너 표시 | Free |
| <img src="docs/images/icons/videocam.svg" width="18" height="18" align="absmiddle" alt="" /> **PTZ 카메라 제어** | 예배 순서 항목마다 프리셋 지정(항목의 `ptzPreset` 필드, `config/{예배타입}.json` 에 저장) → Display 점프 시 자동 이동, 스트림 프리뷰·수동 이동 (`/api/ptz/*`) | Free |
| <img src="docs/images/icons/key.svg" width="18" height="18" align="absmiddle" alt="" /> **라이선스 시스템** | Free / Pro / Enterprise, `FeatureGate`로 기능 게이팅 | — |
| <img src="docs/images/icons/cell_tower.svg" width="18" height="18" align="absmiddle" alt="" /> **OBS 통합 제어** | 항목별 씬 자동 전환 + 스트리밍 시작/종료 + 상태 모니터링 + 초기 설정(씬·소스 자동 생성)·로고 넣기 | **Pro** |
| <img src="docs/images/icons/schedule.svg" width="18" height="18" align="absmiddle" alt="" /> **자동 스케줄러** | 예배 시간 자동 감지 → 카운트다운 → OBS 스트리밍 시작 | **Pro** |
| <img src="docs/images/icons/smart_display.svg" width="18" height="18" align="absmiddle" alt="" /> **YouTube 연동** | OAuth → 라이브 방송 자동 생성 → OBS 스트림 키 자동 설정 | **Pro** |
| <img src="docs/images/icons/image.svg" width="18" height="18" align="absmiddle" alt="" /> **썸네일 자동 생성** | 예배 유형 + 날짜 기반 YouTube 썸네일 생성 + 업로드 | **Pro** |

## <img src="docs/images/icons/cell_tower.svg" width="18" height="18" align="absmiddle" alt="" /> OBS 와 함께 쓰기

> easyPreparation은 **콘텐츠 · 타이밍 · 제어**를 담당하고, OBS는 **인코딩 · 합성 · 송출**만 담당합니다.

```mermaid
flowchart LR
    subgraph EP["easyPreparation — 콘텐츠 · 타이밍 · 제어"]
        SCH["스케줄러<br/>예배 시간 감지 · 카운트다운"]
        DSP["Display 렌더링<br/>/display · /display/overlay"]
        CTL["제어판 · 폰 리모컨<br/>항목 점프 · LIVE"]
    end
    subgraph OBS["OBS Studio — 인코딩 · 합성 · 송출"]
        SCN["씬 전환"]
        BRS["Browser Source"]
        ENC["카메라 · 오디오 · RTMP 송출"]
    end
    SCH -- "WebSocket (goobs)" --> SCN
    SCH -- "스트리밍 시작/종료" --> ENC
    CTL -- "항목별 씬 · PTZ" --> SCN
    DSP -- "http" --> BRS
```

| 자체 구현 시 | OBS 활용 시 |
|:------------|:------------|
| RTMP 인코딩, 오디오 믹싱, 하드웨어 가속 직접 구현 | 10년+ 검증된 인코딩 파이프라인 |
| 카메라 + 마이크 + 화면 합성 = 수개월 작업 | 이미 완성된 씬 합성 시스템 |
| 실시간 방송 안정성 보장 어려움 | 전 세계 방송에서 검증됨 |

**어디서 무엇을 하나** — EP 는 예배 순서와 묶여 움직이는 것만 맡고, OBS 화면을 그대로 옮긴 기능은 두지 않습니다(v1.6.1 에서 정리).

| EP 에서 | OBS 에서 직접 |
|:--|:--|
| 항목별 씬 자동 전환(+자동 복귀) · 항목별 PTZ 프리셋 | 소스 목록 관리(켜기/끄기·삭제) |
| 예약 송출(카운트다운 → 시작) · 송출 시작/종료(PC·폰) | 카메라 소스 추가 |
| YouTube 방송 생성 + 스트림 키 자동 적용 | 스트림 키 직접 입력(YouTube 미사용 시: 설정 → 방송) |
| 초기 설정(camera·monitor 씬, 카메라·모니터 캡처·EP_Display 소스 생성) | 로고 크기·세부 위치(변형) |
| 로고 넣기(네 모서리, 15%) · EP_Display 소스 다시 만들기 | 오디오 믹싱 · 트랜지션 · 인코딩 설정 |

<details>
<summary><b><img src="docs/images/icons/timer.svg" width="18" height="18" align="absmiddle" alt="" /> 예약 송출이 동작하는 순서</b></summary>

```mermaid
sequenceDiagram
    participant S as 스케줄러
    participant D as Display / Overlay
    participant C as 제어판
    participant O as OBS

    Note over S: 예배 시간 N분 전
    loop 매초 카운트다운
        S->>D: schedule_countdown (WS)
        S->>C: schedule_countdown (WS)
        D-->>D: 카운트다운 오버레이 표시
        C-->>C: 빨간 배너 MM:SS
    end

    Note over S: 예배 시간 도달 (T-0)
    S->>S: config/{worshipType}.json 로드
    S->>D: order (WS) — 예배 순서 교체
    S->>O: StartStream (goobs)
    S->>O: SwitchScene (goobs)
    S->>C: schedule_started (WS)
    D-->>D: 카운트다운 해제 → 첫 슬라이드
    C-->>C: 카운트다운 해제 → LIVE 뱃지
```

</details>

<details>
<summary><b><img src="docs/images/icons/build.svg" width="18" height="18" align="absmiddle" alt="" /> OBS 직접 설정하기 (앱의 "초기 설정"·"자동 설정"을 쓰지 않을 때)</b></summary>

#### 1. OBS Studio 설치

[https://obsproject.com](https://obsproject.com) 에서 운영체제에 맞는 버전을 다운로드합니다.

> **OBS 28 이상 권장** — WebSocket 서버가 내장되어 별도 플러그인 불필요

#### 2. WebSocket 서버 활성화

OBS 메뉴 → **도구(Tools) → WebSocket 서버 설정**

| 항목 | 값 |
|------|-----|
| WebSocket 서버 활성화 | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> 체크 |
| 서버 포트 | `4455` (기본값) |
| 인증 활성화 | 선택 — 활성화 시 비밀번호 설정 |

#### 3. `config/obs.json` 작성

```json
{
  "host": "localhost:4455",
  "password": "your_password_here",
  "scenes": {
    "찬송": "camera",
    "기도": "camera",
    "말씀": "camera",
    "성경": "monitor",
    "교독문": "monitor"
  },
  "cameraScene": "camera",
  "displayScene": "monitor",
  "fadeMs": 800,
  "fadeDelaySec": 3
}
```

> `config/obs.json`이 없으면 OBS 연동 전체 비활성(에러 없음)

#### 4. Browser Source 추가

| Source | URL | 용도 |
|--------|-----|------|
| Browser Source #1 | `http://localhost:8080/display` | 프로젝터 출력 (악보 이미지 포함) |
| Browser Source #2 | `http://localhost:8080/display/overlay` | 방송 자막 (반투명 배경, 가사/성경) |

</details>

---

## <img src="docs/images/icons/code.svg" width="18" height="18" align="absmiddle" alt="" /> 개발자 문서

<details>
<summary><b><img src="docs/images/icons/account_tree.svg" width="18" height="18" align="absmiddle" alt="" /> 아키텍처</b></summary>

```mermaid
flowchart TD
    subgraph Client["Client — 단일 Next.js 앱 (ui/) 의 페이지들"]
        UI_B["/bulletin\n주보 편집"]
        UI_L["/lyrics\n가사 PPT · 찬송가"]
        UI_BIBLE["/bible\n성경 검색"]
        DISPLAY["Display\n(OBS Browser Source / 별도 창)"]
        MOBILE["Mobile PWA\n(스마트폰 리모컨)"]
    end

    subgraph Desktop["Desktop App (Wails v3)"]
        WAILS["Wails WebView\n→ localhost:8080"]
    end

    subgraph Server["Go API Server :8080"]
        WS["/ws\nWebSocket"]
        SUB["/submit"]
        SUB_L["/submitLyrics"]
        SEARCH["/searchLyrics"]
        DL["/download"]
        DISP["/display/*\nDisplay API"]
        SCHED["Scheduler\n자동 스케줄러"]
        LICENSE["License\n기능 게이팅"]
        VERSION["Version\n자동 업데이트 체크"]
    end

    subgraph Bulletin["Bulletin Pipeline"]
        B_QUOTE["Quote\n성경 구절 조회"]
        B_PRINT["bulletin.go\n인쇄용 PDF"]
        B_PRES["forPresentation\n프레젠테이션 PDF"]
    end

    subgraph Lyrics["Lyrics Pipeline"]
        L_CRAWL["Parser\n가사 크롤링"]
        L_PDF["Lyrics PDF\n슬라이드 생성"]
    end

    subgraph Ext["External Services"]
        R2["Oracle Cloud nginx\n찬송가 · 성시교독 PDF/PNG (로컬 캐시)"]
        GASAZIP["gasazip.com\n가사 검색"]
        OBS["OBS WebSocket\n씬 전환 + 스트리밍"]
        PTZ["PTZ 카메라\n프리셋 이동 (HTTP)"]
        SQLITE[("SQLite\n성경 DB + 찬송가 + 설정")]
        YOUTUBE["YouTube API\n라이브 방송 + 썸네일"]
        GITHUB["GitHub Releases\n자동 업데이트 체크"]
    end

    subgraph Output["output/"]
        OUT_BP["bulletin/print/*.pdf"]
        OUT_BPR["bulletin/presentation/*.pdf"]
        OUT_L["lyrics/*.pdf"]
    end

    UI_B -->|POST| SUB
    UI_L -->|POST| SUB_L
    UI_L -->|POST| SEARCH
    UI_B -->|GET| DL
    UI_B -->|POST /display/order| DISP
    UI_L -->|POST /display/append| DISP
    UI_BIBLE -->|POST /display/append| DISP
    MOBILE -->|WS + REST| Server
    WAILS -->|WebView| Server
    Server -->|progress| WS
    WS -.->|실시간 알림| Client
    DISP -.->|슬라이드 제어| DISPLAY
    SCHED -->|T-0 순서 로드| DISP
    SCHED -->|스트리밍 시작| OBS
    SCHED -.->|카운트다운| WS
    LICENSE -->|기능 차단 403| Server
    VERSION -->|최신 버전 조회| GITHUB

    SUB --> B_QUOTE
    B_QUOTE --> SQLITE
    SUB --> B_PRINT
    SUB --> B_PRES
    B_PRINT --> R2
    B_PRES --> R2
    B_PRINT --> OUT_BP
    B_PRES --> OUT_BPR
    SEARCH --> L_CRAWL
    L_CRAWL --> GASAZIP
    SUB_L --> L_PDF
    L_PDF --> OUT_L
    DL -->|ZIP| OUT_BP
    DL -->|ZIP| OUT_BPR
    DISP --> OBS
    DISP -->|항목 점프 시 프리셋| PTZ
    Server --> YOUTUBE
```

</details>
<details>
<summary><b><img src="docs/images/icons/folder.svg" width="18" height="18" align="absmiddle" alt="" /> 프로젝트 구조</b></summary>

```
easyPreparation/
├── cmd/
│   ├── server/              # Go 서버 진입점 (:8080) — app.Initialize() 호출
│   │   └── main.go
│   └── desktop/             # Wails v3 Desktop 앱 진입점 — 같은 app.Initialize() 공유
│       ├── main.go          # Wails 생명주기 + 헬스체크/롤백 다이얼로그 + 창 표시
│       ├── panel_window.go  # 순서 패널 분리 창 (미리 띄운 숨김 창 · 끌어서 떼기/붙이기 · 위치 기억)
│       ├── panel_window_windows.go  # Win32: 소유 창 · 커서 · 창 끌기 넘김 · 도킹 영역 판정
│       ├── uibase_dev.go    # //go:build dev  → WebView 가 Next.js dev(:3000) 로
│       ├── uibase_prod.go   # //go:build !dev → WebView 가 내장 서버(:8080) 로
│       └── build/           # 아이콘 · Windows NSIS/매니페스트 · macOS Info.plist
│
├── scripts/                 # build-desktop.sh (데스크톱 빌드, Makefile·release.yml 공용) · 설치 스크립트
│
├── internal/                # Go 백엔드 패키지
│   ├── api/                 # HTTP 라우터 (StartServer, StopServer)
│   ├── app/                 # 서버·데스크톱 공통 초기화 (DB, 라이선스, OBS, YouTube, 스케줄러, 헬스체크)
│   ├── embedded/            # 서버·데스크톱 공용 embed 자산 — frontend/ (ui/out) + data/ (bible.db, schema.sql, defaults/)
│   │                        #   `make embed-assets` 가 채움. //go:build dev 에서는 nil (로컬 파일 사용)
│   ├── httpx/               # HTTP 응답 헬퍼 — 모든 API 에러는 {"error": "..."} JSON
│   ├── safefile/            # 설정 JSON 원자적 저장 (임시파일 → 검증 → .backup → rename) + 손상 시 자동 복구
│   ├── path/                # 데이터 루트 결정 (EASYPREP_DATA_DIR → 저장소(dev) → 포터블 → OS 사용자 디렉터리)
│   ├── bulletin/            # 주보 PDF 생성
│   │   ├── bulletin.go      # 인쇄용 PDF
│   │   ├── forPresentation/ # 프레젠테이션용 PDF
│   │   ├── define/          # 예배 순서 정의
│   │   └── templates/       # 주보 시안 JSX 템플릿 (브라우저 인쇄)
│   ├── handlers/            # HTTP + WebSocket + Display + 스케줄러 + 방송 시작(broadcast.go) + 순서 패널(panelDock.go) + 터널 핸들러
│   ├── ptz/                 # PTZ 카메라 제어 (프리셋 이동, 스트림 프록시)
│   ├── license/             # 라이선스 매니저 (Plan/Feature/오프라인 캐시)
│   │   ├── types.go         # Plan/Feature 상수, PlanFeatures 맵
│   │   ├── manager.go       # 싱글턴 (DB + 파일 캐시 이중 저장)
│   │   ├── offline.go       # data/license.json 캐시, 디바이스 ID
│   │   └── keygen.go        # 라이선스 키 서명 검증
│   ├── lyrics/              # 가사 PDF 생성
│   ├── middleware/          # CORS + FeatureGate 미들웨어
│   ├── obs/                 # OBS WebSocket 매니저 (goobs, 자동 재연결)
│   ├── presentation/        # gofpdf PDF 렌더러 (NFC 정규화)
│   ├── quote/               # 성경 구절 DB 조회 (SQLite, 다중 버전)
│   ├── selfupdate/          # GitHub Releases API 업데이트 체커 + 내려받아 교체
│   ├── version/             # 빌드 버전 정보 (-ldflags 로 주입)
│   ├── thumbnail/           # YouTube 썸네일 생성
│   ├── assets/              # PDF/PNG 에셋 다운로더 (Oracle Cloud nginx `AssetBaseURL` + data/cache 로컬 캐시)
│   └── youtube/             # YouTube OAuth + 라이브 방송 + 썸네일 업로드
│
├── ui/                      # Next.js 프론트엔드 (Tailwind CSS v3)
│   ├── tailwind.config.ts   # Stitch 디자인 토큰
│   └── app/
│       ├── bulletin/        # 주보 편집 페이지
│       │   └── components/
│       │       ├── WorshipOrder.tsx
│       │       ├── SelectedOrder.tsx
│       │       ├── Detail.tsx, BibleSelect.tsx
│       │       └── ResultPage.tsx
│       ├── lyrics/          # 가사 PPT 생성 + 찬송가 검색
│       │   └── components/
│       │       ├── LyricsManager.tsx
│       │       └── HymnSearch.tsx
│       ├── bible/           # 성경 검색 (7개 번역판, 비교 모드)
│       ├── remote/          # 분리된 순서 패널 창 (데스크톱 앱이 띄움) — 미리보기 + 예배 순서
│       ├── mobile/          # 폰 리모컨 (QR 접속, PWA)
│       ├── components/      # 전역 컴포넌트
│       │   ├── AppChrome.tsx        # 루트 — /remote·/mobile 은 화면 틀 없이, 나머지는 ProShell
│       │   ├── ProShell.tsx         # CSS Grid 진행 콘솔 (아이콘 바 · 순서 패널 · 작업 영역 · Studio · 타임라인)
│       │   ├── ProTopBar.tsx · ProIconBar.tsx · ProTimeline.tsx
│       │   ├── ProSequencePanel.tsx # 예배 순서 패널 (메인·분리 창 공용, 떼기/붙이기)
│       │   ├── ProInspectorPanel.tsx# 오른쪽 Studio — 미리보기·화면·배경·썸네일·유튜브·스케줄·OBS·스타일
│       │   ├── inspector/           # Studio 탭들
│       │   ├── remote/MobileRemote.tsx # 폰 리모컨 화면
│       │   ├── OBSSourcePanel.tsx   # OBS 초기 설정 · 로고 · PTZ · Display 소스
│       │   ├── SetupWizard.tsx      # 첫 실행 교회 정보 입력
│       │   ├── LicensePanel.tsx     # 라이선스 키 입력 + 상태
│       │   ├── YouTubePanel.tsx     # YouTube 연동 + 방송 생성
│       │   └── UpdateChecker.tsx    # 자동 업데이트 배너
│       └── lib/
│           ├── apiClient.ts         # Go 서버 API 호출 중앙화
│           ├── useDisplaySession.ts # Display 진행 상태·조작 (순서 패널·폰 리모컨 공용)
│           ├── LocalAuthContext.tsx # 로컬 인증 Context
│           └── LicenseContext.tsx   # 라이선스 상태 전역 Context
│
├── landing/                 # 홍보 랜딩 페이지 (Next.js 14, Vercel 배포)
├── workers/license-api/     # CF Workers 라이선스 API 서버 (Hono + 토스페이먼츠) — 에셋 서빙 아님
├── tools/                   # Go 유틸 스크립트 (찬송 크롤러, DB 마이그레이션) — PostgreSQL 접속은 PG_DSN 또는 config/db.json "dsn"
├── config/                  # 설정 파일 (gitignore) + 예배 순서 config/{type}.json
├── data/                    # SQLite DB, PDF/PNG 캐시, 상태 파일 (*.backup = safefile 롤백 사본, gitignore)
│   ├── schema.sql           # 앱 DB 자동 초기화 스키마 (embed 에 포함, 첫 실행 시 적용)
│   ├── easyprep.db          # 앱 DB (churches, licenses, custom_songs …) — 첫 실행 시 생성
│   ├── bible.db             # 성경·찬송가 DB (embed 에서 추출)
│   ├── church_info.json     # 교회 정보 (설정 화면에서 저장, 런타임 데이터 — git 미추적)
│   ├── display_state.json   # Display 상태 영속화
│   ├── schedule.json        # 스케줄 설정 영속화
│   └── license.json         # 라이선스 캐시 (권한 0600)
├── output/                  # 생성된 PDF 출력
└── Makefile
```

</details>
<details>
<summary><b><img src="docs/images/icons/desktop_windows.svg" width="18" height="18" align="absmiddle" alt="" /> 프론트엔드 아키텍처</b></summary>

### Provider 계층

```
RecoilProvider
  └─ LocalAuthProvider        (교회 설정 상태, SetupWizard 트리거)
       └─ LicenseProvider     (라이선스 플랜, FeatureGate)
            └─ AppChrome
                 ├─ /remote · /mobile → WebSocketProvider → { children }   (화면 틀 없음)
                 └─ 그 밖의 경로 → SetupWizard + WebSocketProvider
                      ├─ ProShell (CSS Grid)
                      │    ├─ ProTopBar · ProIconBar
                      │    ├─ ProSequencePanel (예배 순서, 떼었다 붙임)
                      │    ├─ ProMainArea { children }
                      │    ├─ ProInspectorPanel (Studio)
                      │    └─ ProTimeline
                      ├─ GlobalDisplayPanel
                      └─ LicensePanelMount
```

### 스타일링: Tailwind CSS v3 — Stitch 디자인 시스템

| 토큰 | 값 |
|------|----|
| 폰트 | Inter (Google Fonts) + Material Symbols Outlined |
| 액센트 | electric-blue `#3B82F6` |
| 카드 | `bg-white rounded-2xl border-slate-100 shadow-sm` |

### 전역 상태 (Recoil)

```ts
worshipOrderState      // Record<WorshipType, WorshipOrderItem[]>  예배 순서 전체
selectedDetailState    // WorshipOrderItem                         현재 편집 항목
userInfoState          // UserChurchInfo                           교회 정보
userSettingsState      // UserSettings                             선호 설정
displayPanelOpenState  // boolean                                  제어판 열림 여부
displayItemsState      // WorshipOrderItem[]                       Display 항목 목록
lyricsSongsState       // LyricsSong[]                            가사 곡 목록
```

### 주요 API 함수

```ts
apiClient.startDisplay(items)             // POST /display/order  (전체 교체)
apiClient.appendToDisplay(items)          // POST /display/append (추가)
apiClient.removeFromDisplay(index)        // POST /display/remove (삭제)
apiClient.jumpDisplay(index, subPage?)    // POST /display/jump
apiClient.navigateDisplay(direction)      // POST /display/navigate
apiClient.getDisplayStatus()              // GET  /display/status
apiClient.getSchedule()                   // GET  /api/schedule
apiClient.saveSchedule(config)            // POST /api/schedule
openDisplayWindow()                       // Display 창 열기 (중복 reload 방지)
```

</details>
<details>
<summary><b><img src="docs/images/icons/rocket_launch.svg" width="18" height="18" align="absmiddle" alt="" /> 개발 환경 · 실행</b></summary>

### 사전 요구사항

```shell
# Go 1.26+ (go.mod 기준 — 낮은 버전이면 GOTOOLCHAIN=auto 로 자동 설치)
# Node.js 22+ (npm)
# Ghostscript (PDF → PNG 변환)

# macOS
brew install ghostscript

# Ubuntu / Debian
apt install ghostscript
```

### 설정 파일

`config/` 디렉토리에 배치 (git 미포함):

| 파일 | 용도 | 필수 여부 |
|------|------|:---------:|
| `db.json` | `{"path": "..."}` 앱 SQLite 파일 경로 (없으면 `data/easyprep.db`). `"dsn"` 키는 `tools/` 스크립트 전용 PostgreSQL 접속 문자열 | 선택 |
| `google_oauth.json` | YouTube OAuth Client ID/Secret | Pro 전용 |
| `obs.json` | OBS WebSocket 씬 매핑 + PTZ 프리셋(`presets`) (없으면 OBS 비활성) | Pro 전용 |
| `custom.json` | PDF 크기 / 폰트 / 색상 설정 | 선택 |
| `{type}_worship.json` | 예배 순서 (`main/after/wed/fri`). 없으면 embed 기본 템플릿이 첫 실행 시 생성됨 | 자동 생성 |

> **SQLite 자동 초기화**: `config/db.json`이 없어도 서버 시작 시 `data/easyprep.db`에 자동 스키마 적용. 별도 DB 서버 없이 바로 실행 가능합니다.

### 환경변수 (선택)

```env
# ui/.env.development.local — 개발(make dev, Next :3000)에서만 Go 서버 주소 지정
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080
# 프로덕션 빌드(make build)는 이 값을 비워서 빌드한다 → 앱은 접속한 주소(origin)로 API·WS 를 호출.
# 그래서 같은 와이파이의 폰이 http://<PC IP>:8080/mobile 로 접속해도 그대로 동작한다.
# (ui/.env.local 에 넣으면 프로덕션 빌드에도 섞일 수 있으니 .env.development.local 을 쓸 것)

# Go 서버
EASYPREP_DATA_DIR=/path/to/data-root   # 데이터 루트 강제 지정 (config/, data/, logs/ 가 이 아래에 생성). 테스트·다중 인스턴스용
EASYPREP_DEV=true                       # 개발 모드 판정 강제 (make dev 가 설정) — 저장소 루트를 데이터 루트로 사용
DB_PATH=/path/to/easyprep.db            # 앱 DB 파일 경로 (config/db.json 보다 우선)

# tools/ 스크립트 (찬송 크롤러 등)
PG_DSN=postgres://user:pass@host:5432/bible_db?sslmode=disable   # 없으면 config/db.json 의 "dsn"
```

> 데이터 루트 결정 순서(`internal/path`): `EASYPREP_DATA_DIR` → 개발 모드(저장소 루트) → 포터블(실행 파일 옆 `easyPreparation/`) → OS 사용자 디렉터리(`%APPDATA%\easyPreparation`, `~/Library/Application Support/easyPreparation`, `~/.config/easyPreparation`).
> **빌드된 바이너리를 저장소 폴더 안에서 실행하면 개발 모드로 판정**되어 저장소 데이터를 쓰니, 배포 동작 테스트는 저장소 밖에서 실행할 것.

### 실행

```shell
# 개발 (Go + Next.js 동시)
make dev

# 개별 실행
go run -tags dev ./cmd/server/      # Go 서버 :8080
cd ui && npm install && npm run dev # Next.js :3000

# 프로덕션 빌드
make build        # bin/server (프론트엔드 내장 단독 실행 파일)

# Desktop 앱 빌드 (Wails v3 — 현재 OS 기준, scripts/build-desktop.sh)
# 사전: go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0  (Go 1.26+)
make build-desktop   # → cmd/desktop/bin/ (macOS easyPreparation.app · Windows .exe · Linux 바이너리)
NSIS=1 make build-desktop-windows   # Windows 설치 파일까지 (makensis 필요)
make dev-desktop     # Desktop 개발 모드 (Next.js :3000 + go run -tags dev ./cmd/desktop)
```

</details>
<details>
<summary><b><img src="docs/images/icons/api.svg" width="18" height="18" align="absmiddle" alt="" /> API 엔드포인트</b></summary>

서버는 `0.0.0.0:8080`에서 실행됩니다.

> **에러 응답 규칙**: 모든 API 에러는 상태코드와 함께 `{"error": "<message>"}` JSON 으로 반환됩니다(`internal/httpx`). 프론트는 상태코드와 무관하게 `body.error` 를 읽으면 됩니다. 기능 게이트 차단은 `403 {"error": "feature_locked", ...}`.

### 핵심 API

| Method | Path | 설명 |
|:------:|------|------|
| `WS` | `/ws` | WebSocket (진행 상황 + Display 제어 + 카운트다운) |
| `POST` | `/submit` | 주보 생성 요청 |
| `POST` | `/submitLyrics` | 가사 PDF 생성 → ZIP 응답 |
| `POST` | `/searchLyrics` | 가사 검색 (gasazip.com) |
| `GET` | `/download?target=<name>` | 주보 PDF ZIP 다운로드 |

### Display API

| Method | Path | 설명 |
|:------:|------|------|
| `GET` | `/display` | 예배 슬라이드 HTML (프로젝터용) |
| `GET` | `/display/overlay` | 텍스트 오버레이 HTML (방송용, 반투명 배경) |
| `POST` | `/display/order` | 예배 순서 전송 — 전체 교체 |
| `POST` | `/display/append` | 항목 추가 |
| `POST` | `/display/remove` | 항목 삭제 (인덱스 기반) |
| `POST` | `/display/reorder` | 드래그 앤 드롭 순서 변경 |
| `POST` | `/display/navigate` | 슬라이드 이동 (next/prev) |
| `POST` | `/display/jump` | 특정 항목으로 점프 (subPageIdx 지원) |
| `POST` | `/display/timer` | 자동 넘김 타이머 제어 |
| `GET` | `/display/status` | 현재 상태 (items, idx, OBS, stream) |

### 성경 + 찬송가 API

| Method | Path | 설명 |
|:------:|------|------|
| `GET` | `/api/bible/books` | 성경 구조 (책/장/절) |
| `GET` | `/api/bible/versions` | 성경 번역본 목록 |
| `GET` | `/api/bible/verses` | 성경 구절 조회 |
| `GET` | `/api/bible/search` | 성경 구절 검색 |
| `GET` | `/api/hymns/search` | 찬송가 검색 (번호/제목/가사) |
| `GET` | `/api/hymns/detail` | 찬송가 상세 (가사 포함) |

### 설정 + 사용자 API

| Method | Path | 설명 |
|:------:|------|------|
| `GET` | `/api/setup/status` | 초기 설정 여부 |
| `POST` | `/api/setup` | 교회 정보 저장 |
| `GET/POST` | `/api/user` | 교회/사용자 정보 조회/수정 |
| `GET/PUT` | `/api/settings` | 사용자 설정 조회/저장 |
| `GET` | `/api/history` | 생성 이력 조회 |
| `GET/PUT` | `/api/worship-order` | 예배 순서 조회/저장 |

### 라이선스 API

| Method | Path | 설명 |
|:------:|------|------|
| `GET` | `/api/license` | 현재 라이선스 상태 |
| `POST` | `/api/license/activate` | 라이선스 키 활성화 |
| `POST` | `/api/license/deactivate` | 라이선스 비활성화 (Free 복귀) |

### 스케줄러 API (Pro)

| Method | Path | 설명 |
|:------:|------|------|
| `GET/POST` | `/api/schedule` | 스케줄 설정 조회/저장 |
| `POST` | `/api/schedule/test` | 테스트 — `{action: "countdown"\|"trigger"}` |
| `POST` | `/api/schedule/stream` | OBS 스트리밍 수동 제어 |

### 버전 + YouTube + 썸네일

| Method | Path | 설명 |
|:------:|------|------|
| `GET` | `/api/version` | `{version, commit, buildTime}` |
| `GET` | `/api/update/check` | GitHub Releases 비교 |
| `GET` | `/api/youtube/auth` | YouTube OAuth 동의 화면 |
| `POST` | `/api/youtube/setup-obs` | 방송 생성 + 스트림 키 → OBS 자동 설정 |
| `POST` | `/api/thumbnail/generate` | 썸네일 생성 (Pro) |
| `GET` | `/api/panel/state` | 순서 패널 분리 상태 `{detached, pinned, native}` |
| `POST` | `/api/panel/detach` · `dock` · `focus` · `pin` | 순서 패널 떼기(`?drag=1` 끌어서) · 붙이기 · 앞으로 · 항상 위 (데스크톱 앱 전용) |
| `GET` | `/mobile` | 스마트폰 리모컨 (Next 페이지 `ui/app/mobile`) |
| `GET` | `/mobile/qr.png` | QR 코드 (로컬 IP 자동 감지) |
| `GET` | `/api/tunnel/status` · `POST` `start` · `stop` | 외부망 리모컨용 cloudflared 터널 |
| `GET` | `/api/update/status` · `POST` `download` · `apply` · `cancel` | 새 버전 내려받아 교체 |

### OBS API (Pro — `status`·`connect`·`auto-configure`·`sync-stream-key` 는 게이트 없음)

| Method | Path | 설명 |
|:------:|------|------|
| `GET` | `/api/obs/status` | 연결 상태 + 현재 씬 |
| `POST` | `/api/obs/connect` | WebSocket 연결 `{ip, port, password}` |
| `POST` | `/api/obs/auto-configure` | OBS WebSocket 서버 자동 활성화 + 재시작 |
| `POST` | `/api/obs/setup-initial` | camera·monitor 씬 + 카메라·모니터 캡처·EP_Display 소스 생성 |
| `POST` | `/api/obs/setup-display` | 선택 씬에 EP_Display 브라우저 소스 (다시) 만들기 |
| `GET/POST` | `/api/obs/scene-mapping` | 항목 → 씬 매핑 |
| `GET` | `/api/obs/scenes` · `sources?scene=` · `camera/devices` | 씬 · 씬의 소스 · 카메라 장치 목록 |
| `POST` | `/api/obs/sources/toggle` · `sources/remove` | EP 가 만든 소스(EP_Logo·EP_Display) 켜기/끄기 · 삭제 |
| `POST` | `/api/obs/logo/upload` · `logo/apply` | 로고 올리기 · 씬에 넣기(모서리 위치) |
| `GET` | `/api/obs/logo/history` · `logo/image` | 최근 로고 |
| `POST` | `/api/obs/sync-stream-key` | YouTube 스트림 키 → OBS 적용 |

### PTZ · 자료 · 찬양 · 썸네일 · 영상 배경

| Method | Path | 설명 |
|:------:|------|------|
| `GET/POST` | `/api/ptz/config` | PTZ 카메라 접속 설정 |
| `POST` | `/api/ptz/goto` | 프리셋 이동 `{"preset": 1}` |
| `GET` | `/api/ptz/ping` · `presets` · `stream` | 연결 확인 · 카메라 프리셋 목록 · MJPEG 스트림 프록시 |
| `POST` | `/api/ptz/source` | 송출 화면 전환 `{"mode": "camera"\|"slides"}` |
| `POST` | `/api/material/upload` | 자료 이미지(PNG/JPG 여러 장) 업로드 → Display 순서 항목용 주소 목록 (최대 50MB) |
| `GET/POST` | `/api/songs` | 직접 등록한 찬양 목록 · 추가 (`/api/songs/:id` GET·PUT·DELETE) |
| `GET` | `/api/songs/search?q=` | 찬양 검색 |
| `POST` | `/api/songs/import` | 찬양 가져오기 |
| `GET/POST` | `/api/thumbnail/config` | 썸네일 설정 |
| `GET` | `/api/thumbnail/preview` · `generated` | 미리보기 · 생성된 썸네일 목록 |
| `POST` | `/api/thumbnail/upload` | 배경 이미지 올리기 |
| `GET` | `/api/video-bg/list` · `POST` `upload` · `DELETE` `delete` | 영상 배경 |

</details>
<details>
<summary><b><img src="docs/images/icons/key.svg" width="18" height="18" align="absmiddle" alt="" /> 라이선스 시스템</b></summary>

### 플랜별 기능

| 기능 | Free | Pro | Enterprise |
|------|:----:|:---:|:----------:|
| 주보/가사 PDF 생성 | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> |
| 성경/찬송가 검색 | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> |
| 예배 화면 (Display) | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> |
| Desktop 앱 | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> |
| 모바일 PWA 리모컨 | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> |
| OBS 씬 전환 + 스트리밍 | | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> |
| 자동 스케줄러 | | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> |
| YouTube 라이브 연동 | | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> |
| 썸네일 자동 생성/업로드 | | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> |
| 다중 예배 유형 | | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> |
| 클라우드 백업 | | | <img src="docs/images/icons/check.svg" width="18" height="18" align="absmiddle" alt="" /> |

### Feature Gating

```go
// server.go — Pro 기능에 FeatureGate 미들웨어 적용
mux.Handle("/api/schedule", middleware.FeatureGate(license.FeatureAutoScheduler, handlers.ScheduleHandler))
```

기능이 잠긴 경우 HTTP 403:
```json
{"error": "feature_locked", "feature": "auto_scheduler", "plan": "free",
 "message": "이 기능은 Pro 플랜에서 사용할 수 있습니다."}
```

### 라이선스 활성화 방법

```
1. 제어판 → 라이선스 아이콘 → LicensePanel 모달
2. 라이선스 키 입력 → POST /api/license/activate
3. 키 서명 검증 통과 시 Pro 활성화
4. 활성화 정보 → data/license.json 캐시 (DB 없는 환경도 유지)
```

</details>
<details>
<summary><b><img src="docs/images/icons/publish.svg" width="18" height="18" align="absmiddle" alt="" /> CI/CD + 릴리즈</b></summary>

### GitHub Actions 워크플로우

| 파일 | 트리거 | 동작 |
|------|--------|------|
| `release.yml` | `v*` 태그 push | Server 4플랫폼 + Desktop 3플랫폼 빌드 → GitHub Release |
| `test.yml` | `master` push + Pull Request | 3 OS `go vet`/`go build`/`-race` 스모크 테스트, `integration`(dev 빌드 API 테스트), `fresh-install`(prod 빌드 신규 설치 기동 검증) |
| `landing.yml` | `landing/` 변경 PR | 랜딩 페이지 빌드 검증 |
| `deploy.yml` | `master` push | **꺼져 있음** (2026-11-02~). 운영 서버 반영은 아래 방식으로 바뀜 |

**운영 서버 반영**: 서버가 GitHub 정식 릴리스를 직접 받아 갑니다. 서버의 `~/bin/ep-update` 가 월~토 03:00(cron)에 최신 **정식** 릴리스(`releases/latest`, beta 제외)의 `easyPreparation_server_linux_amd64` 를 받아 `bulletin.service` 를 교체합니다. → 서버에 내보내려면 정식 태그(`vX.Y.Z`)를 붙이면 됩니다.

**Desktop 빌드**: `scripts/build-desktop.sh` — `wails3` CLI(v3.1.0)는 아이콘·버전 정보·WebView2 설치기 생성만 하고 빌드는 `go build -tags production`(Linux 는 `production,gtk3`). Windows 는 NSIS 설치 파일, macOS 는 .app → dmg.

### 빌드 아티팩트

| 아티팩트 | 플랫폼 |
|----------|--------|
| `easyPreparation_desktop_darwin_arm64.dmg` | macOS ARM Desktop (.dmg 안의 .app) |
| `easyPreparation_desktop_windows_amd64_setup.exe` | Windows Desktop |
| `easyPreparation_desktop_linux_amd64` | Linux Desktop |
| `easyPreparation_server_darwin_arm64` | macOS ARM Server |
| `easyPreparation_server_darwin_amd64` | macOS Intel Server |
| `easyPreparation_server_linux_amd64` | Linux Server |
| `easyPreparation_server_windows_amd64.exe` | Windows Server |
| `checksums.txt` | SHA256 체크섬 |

파이프라인: `build-frontend`(1회) → `build-server`(4플랫폼) + `build-desktop`(3플랫폼) → `release`

### 릴리즈 절차

```bash
# 변경사항 커밋 + push
git add -p && git commit -m "feat: ..." && git push

# 태그 생성 + push → GitHub Actions 자동 빌드 + Release 생성
git tag v1.2.0 && git push origin v1.2.0
```

### 베타 채널

| 태그 형식 | GitHub Release | 자동업데이트(`/api/update/check`) |
|---|---|---|
| `vX.Y.Z` | 정식 | **대상** — `releases/latest` 가 가리킴 → 모든 사용자에게 알림 |
| `vX.Y.Z-beta.N` | **prerelease** (`release.yml` 이 `-beta` 포함 태그를 자동 표시) | 대상 아님 — 릴리즈 페이지 링크로만 배포 |

```bash
# 베타 교회에만 배포 → 확인 후 정식 태그
git tag v1.2.0-beta.1 && git push origin v1.2.0-beta.1   # prerelease, latest 는 그대로
git tag v1.2.0        && git push origin v1.2.0          # 정식 → latest 갱신 → 자동업데이트
```

> `test.yml` 의 `fresh-install` 잡이 매 push 마다 "prod 빌드 → 빈 디렉터리 기동 → schema 적용 → `/api/health` 200 → graceful 종료" 를 검증하므로, 신규 설치 경로가 깨지면 CI 에서 먼저 실패합니다.

</details>
<details>
<summary><b><img src="docs/images/icons/install_desktop.svg" width="18" height="18" align="absmiddle" alt="" /> Desktop 앱 (Wails v3)</b></summary>

```
easyPreparation.app
└─ Wails WebView
   └─ http://localhost:8080  ←→  Go HTTP 서버 (내장)
                                  └─ cmd/desktop/main.go
                                     └─ internal/api/server.go (동일 라우터)
```

- **시작**: `ServiceStartup()` — DB/OBS/YouTube/스케줄러 초기화 → HTTP 서버 시작 → 메인 창 `Show()`
- **종료**: `shutdown()` — HTTP graceful shutdown(5초) → 스케줄러 중지 → OBS/DB 닫기

```bash
# 빌드 (wails3 CLI + go build — Taskfile 은 쓰지 않음)
make build-desktop                        # 현재 OS
./scripts/build-desktop.sh darwin|windows|linux
```

</details>
<details>
<summary><b><img src="docs/images/icons/list_alt.svg" width="18" height="18" align="absmiddle" alt="" /> data.info Field Reference</b></summary>

예배 순서 JSON의 `info` 필드 규칙:

| 값 | 설명 | Detail 컴포넌트 동작 |
|:--:|------|---------------------|
| `"c_edit"` | 찬송번호/제목 편집 | textarea + lead input |
| `"b_edit"` | 성경 구절 편집 | BibleSelect + lead input |
| `"edit"` | 자유 텍스트 편집 | textarea + lead input |
| `"r_edit"` | lead만 편집 (obj 자동) | lead input only |
| `"notice"` | 교회 소식 블록 | ChurchNews UI |
| `"-"` | 자동 처리 (편집 불가) | "이 항목은 자동으로 처리됩니다" |

</details>
<details>
<summary><b><img src="docs/images/icons/database.svg" width="18" height="18" align="absmiddle" alt="" /> DB 테이블</b></summary>

| 테이블 | 설명 |
|--------|------|
| `bible_versions` | 성경 번역판 목록 (7개) |
| `books` | 성경 책 정보 |
| `verses` | 성경 구절 (버전별 약 31,000절) |
| `hymns` | 찬송가 (645곡 새찬송가 메타데이터) |
| `churches` | 교회 정보 (name, english_name, email) |
| `user_settings` | 선호 버전, 테마, 폰트, BPM |
| `generation_history` | 생성 이력 + 예배 순서 데이터 |
| `licenses` | 라이선스 정보 (plan, device_id, expires_at, signature) |

**DB 엔진**: SQLite (`modernc.org/sqlite`, CGO 불필요). `data/schema.sql` 기반 자동 초기화.

</details>
<details>
<summary><b><img src="docs/images/icons/menu_book.svg" width="18" height="18" align="absmiddle" alt="" /> 성경 번역판</b></summary>

| ID | 이름 | 비고 |
|:--:|------|------|
| 1 | 개역개정 | 기본값 |
| 2 | 개역한글 | |
| 3 | 공동번역 | |
| 4 | 표준새번역 | |
| 5 | NIV | 영문 |
| 6 | KJV | 영문 |
| 7 | 우리말성경 | |

비교 모드: Bible 페이지에서 두 번역판을 나란히 비교 가능.

</details>
<details>
<summary><b><img src="docs/images/icons/public.svg" width="18" height="18" align="absmiddle" alt="" /> External Resources</b></summary>

| 리소스 | 용도 |
|--------|------|
| **Oracle Cloud nginx** | 찬송가 악보 · 성시교독 PDF/PNG 에셋 서빙 (`internal/assets`, 로컬 `data/cache` 캐시). `tools/upload-r2.sh` 는 과거 Cloudflare R2 업로드 스크립트로 현재 런타임 경로와 무관 |
| **SQLite** | 성경 구절 DB (7개 번역판), 찬송가, 사용자 설정/이력, 라이선스 |
| **OBS WebSocket** | 방송 씬 전환 + 스트리밍 + 상태 모니터링 (goobs) |
| **YouTube Data API v3** | 라이브 방송 생성/관리, 썸네일 업로드 (OAuth 2.0) |
| **GitHub Releases API** | 자동 업데이트 체크 (`AwesomeYelim/easyPreparation`) |
| **gasazip.com** | 가사 검색 크롤링 |

</details>
<details>
<summary><b><img src="docs/images/icons/straighten.svg" width="18" height="18" align="absmiddle" alt="" /> PDF Size Reference</b></summary>

코드 기본값 (`internal/extract/extract.go` `initConfig`). `config/custom.json` 으로 덮어쓸 수 있으며, 아래 수치는 OS 와 무관하게 동일합니다.

```
# 주보 인쇄용 (Bulletin.Print)
  width : 1409.0,  height : 996.0
  inner — width : 584,   height : 860        (본문 박스)
  font  : Nanum Gothic 45

# 주보 프레젠테이션용 (Bulletin.Presentation, 16:10)
  width : 1409.0,  height : 880.6
  inner — width : 1210,  height : 590
  font  : Nanum Gothic 100

# 가사 슬라이드 (Lyrics.Presentation)
  width : 1409.0,  height : 880.0
```

</details>
