# internal/handlers — HTTP 핸들러

## 주요 파일

| 파일 | 역할 |
|------|------|
| `display.go` | `/display` 예배 슬라이드 HTML + `/display/overlay` 가사 오버레이 + 비디오 배경 `<video>` 요소 |
| `hymnPages.go` | 찬송가 그림 쪽마다 붙일 가사(`lyricsMap`) — 균등 분배로 어긋나는 127곡은 `hymn_pages.json` 표, 나머지는 `mapLyricsToPages` |
| `displayConfigHandlers.go` | `/api/display-config` GET/PUT — 폰트·오버레이·비디오 배경 설정 |
| `displayStageHandlers.go` | `/display/stage` 무대 모니터 HTML (현재 슬라이드 + 다음 항목 + 경과 타이머) |
| `videoBgHandlers.go` | 비디오 배경 업로드·목록·삭제·서빙 (`data/video-bg/`) |
| `apiHandlers.go` | `/submit`, `/api/user`, `/api/worship-order` 등 REST API |
| `websocket.go` | `/ws` WebSocket — 진행상황, display 상태, 스케줄 카운트다운 |
| `scheduler.go` | 예배 시간 자동 감지 → 카운트다운 → 순서 로드 → OBS 스트리밍 |
| `mobileRemote.go` | `/mobile` 리모컨의 PWA 파일(manifest·sw.js)·QR 서빙 — 화면 자체는 Next `ui/app/components/remote/MobileRemote.tsx` |
| `obsSourceHandlers.go` | OBS 소스 관리 API  |
| `templateHandlers.go` | 예배 템플릿 관리 API |
| `materialHandlers.go` | 자료 이미지 업로드·서빙 (`data/materials/`) — 순서 항목 `info: "material"` 로 Display 에 표시 |
| `logoHandlers.go` | 교회 로고 업로드·서빙·삭제 (`data/logo.*`) — PNG/JPG/SVG 지원 |
| `download.go` | PDF 다운로드·Desktop 저장·시스템 브라우저 열기 핸들러 (`open-display`, `open-mobile`) |

## 로고 (`logoHandlers.go`)

- 저장 경로: `data/logo.{png|jpg|jpeg|svg}` (확장자별 1파일)
- 업로드 시 기존 로고 모든 확장자 삭제 후 새 파일 저장
- `GET /api/logo` — 서빙 (`Cache-Control: no-cache`)
- `POST /api/logo` — 업로드 (최대 5MB, PNG/JPG/SVG)
- `DELETE /api/logo` — 삭제
- Display HTML은 시작 시 `/api/logo` 로드 → `logoUrl` 전역 변수에 저장
- **로고 크기**: `height: Xvh` 기반 스케일링 (`logoSizePercent * 0.5`vh), 최소 3vh
  - `max-width: logoSizePercent * 2.5 vw` 로 가로 방향 과다 확장 방지
  - width 기반 → height 기반으로 변경 이유: 와이드 로고에서 크기 조절 시 옆으로만 늘어나는 현상 수정

## Desktop 브라우저 열기 (`download.go`)

| 핸들러 | 엔드포인트 | 설명 |
|--------|-----------|------|
| `OpenDisplayInBrowserHandler` | `GET /api/open-display` | Display 페이지를 시스템 브라우저로 열기 |
| `OpenMobileInBrowserHandler` | `GET /api/open-mobile` | 모바일 리모컨을 시스템 브라우저로 열기 |

- `desktopDownloadDir == ""` 이면 403 (서버 모드에서 호출 불가)
- Wails WebView에서 `<a target="_blank">` 가 동작하지 않으므로 fetch로 이 API 호출

## Display 시스템

- `/display` — 프로젝터용 (찬송 이미지, 성경 3절 페이징, 교독 이미지)
- `/display/overlay` — 방송 자막용 (반투명 배경, `lyricsMap` 가사 매핑, 오버레이 커스터마이징 CSS 변수 적용)
- `/display/stage` — 무대 모니터용 (현재 슬라이드 대형 표시 + 우측 다음 항목 패널 + 하단 경과 타이머)
- 상태 영속화: `data/display_state.json`
- 위치 보고(`position`)는 새 슬라이드가 화면에 뜬 뒤(페이드가 끝난 뒤)에 보낸다 — 서버가 그 보고로 OBS 를 모니터 씬으로 돌리므로, 먼저 보내면 이전 슬라이드가 방송에 잡힌다. 쪽 넘김·쪽 지정 이동도 `renderItem` 이 새 쪽을 띄운 뒤에만 보고한다(12-13)
- 위치 보고는 OBS 소스 화면 하나만 서버 위치로 쓴다(`positionAuthoritative`). 따로 띄운 창(`?client=display`)은 OBS 소스가 없을 때만, iframe 미리보기(폰 리모컨)는 보고하지 않는다 — 화면마다 교회소식 쪽 수가 달라 위치가 엇갈리던 문제
- 현재 씬에 없는 브라우저 소스는 OBS 가 그리지도 깨우지도 않는다(rAF 정지, 타이머 1초 지연, 프레임 전달 없음). 그래서 교체·보고 경로에 rAF·타이머를 쓰지 않고(12-20), `EP_Display`·`EP_Overlay` 를 양쪽 씬에 둔다(`internal/obs/CLAUDE.md`). 숨김 판정 코드(document.hidden·obsSourceVisibleChanged·rAF 하트비트)는 OBS 안에서 하나도 안 잡혀 삭제함. OBS 안의 화면 코드는 OBS 재시작 또는 앱 첫 연결의 새로고침 때만 바뀐다
- 주보 시안 PDF(`bulletin-print.html`): 넘치는 칸(overflow:hidden)만 `zoom` 으로 5% 씩 줄인다(최저 60%). 시안 글자가 px 라 상위 font-size 축소는 먹지 않는다. 장식용 absolute 요소는 넘침 판정에서 뺀다
- 교회소식은 `/display` 가 실제로 그려 본 높이로 쪽을 나눈다(`paginateNotice`). preview·stage 화면은 나누지 않는다

## DisplayConfig (`displayConfigHandlers.go`)

`data/display_config.json`에 저장. 모든 Display 시각 설정을 단일 구조체로 관리:

| 필드 | 타입 | 기본값 | 설명 |
|------|------|--------|------|
| `font` | string | `"default"` | Display 폰트 (Google Fonts 로드) |
| `overlayBgOpacity` | float64 | `0.75` | 오버레이 배경 투명도 (0.0~1.0) |
| `overlayTextColor` | string | `"#ffffff"` | 오버레이 텍스트 색상 |
| `overlayPosition` | string | `"flex-end"` | 오버레이 위치 (flex-end/center/flex-start) |
| `overlayFontScale` | float64 | `1.0` | 오버레이 폰트 크기 배율 (0.5~2.0) |
| `globalVideoBg` | string | `"lent.mp4"` | 전역 비디오 배경 파일명. 빈 값은 "영상 안 씀"으로 그대로 저장된다. 파일에 키가 없을 때만 기본 영상 |
| `globalImageBgDisabled` | bool | `false` | 배경 탭에서 "없음"을 고르면 true |

## 비디오 배경 (`videoBgHandlers.go`)

| 엔드포인트 | 메서드 | 설명 |
|-----------|--------|------|
| `/api/video-bg/upload` | POST | MP4/WebM/MOV 업로드 (최대 300MB) |
| `/api/video-bg/list` | GET | 업로드된 파일 목록 `[{filename, url}]` |
| `/api/video-bg/delete` | DELETE | `?filename=xxx` 파일 삭제 |
| `/display/video-bg/{name}` | GET | 파일 서빙 |

- 저장 경로: `data/video-bg/`
- Display HTML이 시작 시 `/api/display-config`에서 `globalVideoBg` 읽어 `<video>` 요소에 적용

## 스케줄러

- 설정: `data/schedule.json`
- 기본: 주일 11:00 / 오후 14:00 / 수요 19:30 / 금요 20:30
- T-N분: WS `schedule_countdown` → T-0초: 순서 로드 + OBS 시작
- 수동 "방송 시작"의 예배 종류(제목·썸네일용)는 오늘 요일의 예약표로 정한다(`resolveCurrentWorshipType`). 예외: 프로젝터에 올라가 있는 순서가 기념 예배(`special_worship`)이고 오늘 보낸 것이거나 오늘 날짜로 기념 예배가 등록돼 있으면 기념 예배로 본다(12-24). 기념 예배는 예약표에 없다(자동 시작 대상 아님)
- 예배 순서 파일(`config/{type}.json`)을 읽는 곳은 `worshipOrderReadPath` 를 쓴다(12-24). 기념 예배 순서를 아직 저장한 적이 없으면 주일예배 순서 파일을 가리켜, 편집 화면(GET)·주보 시안·썸네일이 같은 순서를 본다. 저장(PUT)·ptzPreset 반영·예약 자동 시작은 자기 파일 경로를 그대로 쓴다

## 썸네일 (`thumbnailHandlers.go`)

- 한 장을 그리는 값은 `newThumbnailJob` 한 곳에서 모은다 — 수동 생성·방송 시작 자동 생성·미리보기(`/api/thumbnail/preview`)가 같은 값을 쓴다
- 틀은 설정의 `layout`(`EffectiveLayout`: 없으면 틀 1). 틀 1·2·3 은 `thumbnail.GenerateLayout`, "직접 꾸미기"(`classic`)는 `thumbnail.Generate` 가 그린다. 새 틀이 그리지 못하면 `Generate` 로 다시 그린다(방송 시작 때 썸네일이 빠지지 않게)
- 틀 1·2·3 은 글자가 로고에 닿거나 로고를 피하느라 "…" 으로 잘리면, 글자 전체를 로고 옆 빈 자리로 옮겨 다시 그린다(`layoutInput.column`, 12-25). 깨지면 `TestLayoutTextClearsLogo` 가 잡는다
- `thumbnail.Generate` 는 틀을 모른다(`cmd/upload/regen_thumbnail.go` 가 직접 부른다). 이 그림이 바뀌면 `TestGenerateClassicUnchanged` 가 잡는다
- 배경 값은 올린 파일 경로이거나 `builtin:<이름>`(기본 제공 배경 — `internal/thumbnail/backgrounds` 를 embed 로 읽는다. `data/` 로 풀지 않는다). 비었거나 파일이 없으면 예배별 기본 제공 배경(`DefaultBuiltinFor`)

## 모바일 리모컨

- `/mobile` — Stitch 디자인, Inter 폰트, WS 동기화
- `/mobile/qr.png` — 로컬 IP 자동 감지 QR 코드
- PWA 설치 지원 (manifest.json, sw.js)

## 자료 (materialHandlers.go)

사진·유인물을 예배 순서 항목으로 끼워 `/display` 에 띄운다. 별도 화면·별도 넘김 상태 없음.

| 엔드포인트 | 메서드 | 설명 |
|-----------|--------|------|
| `/api/material/upload` | POST | 이미지(PNG/JPG) 업로드 — 필드 `file` 여러 개, 최대 50MB. 응답 `{ok, images: [주소]}` |
| `/display/materials/{업로드ID}/{NNN}.{ext}` | GET | 업로드된 이미지 서빙 |

- 순서 항목 형태: `{title: "자료", obj: 파일명, info: "material", images: [주소], source: "material"}` — `/display/append` 로 추가
- 화면 4종(display·preview·stage·overlay)은 `info === 'material'` 을 성시교독과 같은 "이미지만, 표지 없음" 분기로 처리한다. 오버레이는 아무것도 그리지 않는다
- PDF 는 순서 패널(`MaterialAddButton.tsx`)이 올리기 전에 pdf.js(`ui/public/pdfjs`)로 쪽마다 JPG 로 바꾼다 — 서버·Display 는 이미지만 다룬다
- `프로젝터에 보내기`(`/display/order`)로 순서를 다시 보내도 `source: "material"` 항목은 보존된다(맨 뒤로 붙음). 스케줄러 자동 시작은 보존하지 않는다
- 저장 경로: `data/materials/{업로드ID}/`. 항목을 지워도 파일은 남는다(자동 정리 없음)
