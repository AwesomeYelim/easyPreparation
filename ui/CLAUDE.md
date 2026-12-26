# ui — Next.js 프론트엔드

Next.js 14 + Tailwind CSS v3 + Recoil. `output: "export"` 정적 빌드.

## 디자인 시스템 (Stitch)

| 토큰 | 값 |
|------|-----|
| 폰트 | Inter (Google Fonts) |
| 아이콘 | Material Symbols Outlined |
| 액센트 | electric-blue `#3B82F6` |
| 카드 | `bg-white rounded-2xl border-slate-100 shadow-sm` |
| Pro 배경 | `bg-pro-bg` (`#111`) |
| Pro 텍스트 | `text-pro-text` (`#ccc`) |

## 레이아웃 (Pro Shell — v1.3.0~)

```
ProShell (CSS Grid: 48px | seqPanel | 1fr | inspPanel  ×  44px | 1fr | 90px)
├── ProTopBar       — 탭 네비게이션 + 교회명 + 인스펙터 토글 (row 1, col 1-4)
├── ProIconBar      — 아이콘 사이드바 (48px, row 2-3, col 1)
├── ProSequencePanel — 예배 순서 패널 (280px, row 2, col 2) — seqOpen 토글
├── ProMainArea     — 페이지 콘텐츠 영역 (row 2, col 3)
├── ProInspectorPanel — 세부 속성 패널 (280px, row 2, col 4) — inspOpen 토글
└── ProTimeline     — 씬 타임라인 + 자동 진행 타이머 (90px, row 3, col 2-4)
```

> `GlobalDisplayPanel` — ProShell 외부, 조건부 렌더링 (OBS 전용)

> 좁은 창 배치(12-25): 순서 패널과 Studio 를 다 열면 가운데 칸은 창 폭 − 608px 이다. 그래서 두 칸 배치(성경·찬송가·내 찬양)를 위아래로 바꾸는 기준은 창 폭(`lg:`)이 아니라 칸 폭이다 — 감싸는 칸에 `[container-type:inline-size]`, 안쪽에 `[@container(max-width:400px)]:…`. `fixed` 요소(확인 창·로딩 덮개)를 품은 칸에는 `container-type` 을 두지 않는다(그 칸 안에 갇힐 수 있다)

## 화면 검사 (`e2e/layout.spec.ts`)

화면 12개 상태를 창 크기 14가지(Studio 를 닫은 창, 휴대폰 포함)로 띄워 잘림·가려짐·겹침을 찾고, 고치기 전 그림과 비교한다. 화면 파일을 고치기 전에 `/layout-check` 를 열고 그 순서를 따른다.
- `npm run test:layout:before`(고치기 전) → 고침 → `npm run test:layout`. 개발 서버(:3000)만 있으면 된다 — Go 서버 응답은 `e2e/layoutData.ts` 의 시험용 자료
- 화면을 새로 만들면 `e2e/layout.spec.ts` 의 `SCREENS` 에 한 줄 넣는다. 화면이 새 주소를 부르면 `layoutData.ts` 의 `RESPONSES` 에도 넣는다

## 주요 파일

| 파일 | 역할 |
|------|------|
| `tailwind.config.ts` | Stitch + Pro 디자인 토큰 |
| `postcss.config.mjs` | Tailwind PostCSS |
| `app/globals.css` | `@import` (폰트) → `@tailwind` directives → CSS 변수 |
| `app/layout.tsx` | Provider 계층 + ProShell 래핑 |
| `app/recoilState.ts` | Recoil atoms (worshipOrder, displayItems, itemTimers 등) |
| `app/lib/apiClient.ts` | Go 서버 API 호출 중앙화 |
| `app/components/ProTimeline.tsx` | 씬 타임라인 — 타이머(초 단위), 드래그 리사이즈, 자동 진행 |
| `app/components/ProSequencePanel.tsx` | 예배 순서 목록 + OBS 방송 제어 |
| `app/components/ProInspectorPanel.tsx` | 현재 씬 세부 정보 |
| `app/components/remote/MobileRemote.tsx` | 폰 리모컨 (/mobile) — 좁은 화면은 위아래, 넓은 화면은 좌우 배치 |

## 예배 순서 규칙

- 편집 상태 → `worshipOrderState` Recoil atom 직접 저장 (`useState` 복사 금지)
- `info` 필드: `c_edit`(찬송), `b_edit`(성경), `edit`(기도자), `"-"`(고정)
- 새 예배 타입 → `recoilState.ts` WorshipType·`WORSHIP_TYPES`(이 목록에 없으면 저장해 둔 선택이 주일예배로 돌아간다) + config JSON + Go validWorshipTypes
- 편집 화면에서 고른 예배 종류는 `selectedWorshipTypeState`(recoilState, 저장 키 `ep_selected_worship_type` — 따옴표 없는 글자) — 썸네일 탭이 이 값을 따라간다
- 기념 예배(`special_worship`, 12-24): 저장본이 없으면 서버가 주일예배 순서를 돌려준다(거기서 고치면 따로 저장). 썸네일·방송 제목은 그 날짜로 등록된 기념 예배(썸네일 탭 목록, 저장 키는 `specials` 그대로)의 이름·배경을 쓴다. 브라우저에 저장된 예전 `ep_worship_order` 에는 이 칸이 없으므로 `worshipOrder[type] ?? []` 로 읽는다. 썸네일 탭 미리보기는 기념 예배 순서가 비어 있으면 서버와 같이 주일예배 순서의 말씀 제목을 쓴다

## 주보 편집 화면 (`app/bulletin/components`)

- **성경 구절** (`BibleSelect.tsx`): 빠른 입력칸(`요 1:9-14` + Enter)과 책/장/절 목록. 한 줄 해석은 `lib/bibleUtils.ts` 의 `parseBibleInput` — 저장 형식(`책_번호/장:절-장:절`)은 `formatBibleRanges` 가 만든다
- **교회소식** (`ChurchNews.tsx`): 칩 바로 아래에서 제목·내용 수정(`treeUtils.updateNode`), 추가는 그 자리에 "새 소식" 생성, 같은 묶음 안에서 끌어 순서 변경. 옮기면 key 를 다시 매기므로 편집 중인 key·펼침 key 도 같이 옮긴다
- **확인 창**: 되돌릴 수 있는 동작(순서 항목 삭제, 방송 시작)은 바로 실행한다. 확인은 되돌릴 수 없는 것만 — 방송 종료, 추가 항목(가사·성경·자료) 삭제, OBS 소스 삭제·자동 설정, 파일·소식 삭제
- **방송 제목 미리보기** (`lib/broadcastTitle.ts`): 유튜브 탭과 썸네일 탭이 같이 쓴다. 치환·정리 규칙은 서버 `internal/thumbnail/config.go` 의 `FormatTitle`·`tidyTitle` 과 같게 유지한다
- **썸네일 탭 미리보기** (`inspector/InspectorSpecialTab.tsx`): 틀 1·2·3 은 서버가 그린 그림(`/api/thumbnail/preview`)을 그대로 보여 준다 — 화면에서 따로 그리지 않는다(화면에서 따라 그리면 결과와 어긋난다). "직접 꾸미기"(`layout: "classic"`)만 예전처럼 HTML 로 그려 글꼴·크기·색을 고친다. 설정에 `layout` 이 없으면 서버가 틀 1 로 그린다. 배경 칸의 `builtin:<이름>` 은 기본 제공 배경이고, 빈 값은 그 예배의 기본 제공 배경이다

## ProTimeline 타이머 규칙

- 타이머 값은 **초(seconds)** 단위로 저장 (`itemTimersState`)
- 더블클릭 시 초 값 입력 (예: `120` = 2분), 최소 30초
- 표시 형식: `1:30` (1분 이상), `45s` (1분 미만)
- 드래그로 타일 너비 조정 → 비율 기반 초 재계산

## Display 설정 (v1.4+)

- **로고**: `SettingsPanel > DisplayTab` 에서 업로드 → `/api/logo` 서빙 → Display 우하단 `<img>`
- **폰트**: `SettingsPanel > DisplayTab` 에서 선택 → `/api/display-config` 저장 → Display HTML Google Fonts CDN 로드
- 지원 폰트: `default` (맑은 고딕) / `noto-sans-kr` / `gowun-dodum` / `nanum-myeongjo` / `black-han-sans`
- **오버레이 커스터마이징**: 배경 투명도·텍스트 색상·위치·폰트 배율 → `/api/display-config` 저장 → overlay HTML이 시작 시 적용
- **비디오 배경**: MP4/WebM/MOV 업로드 → `data/video-bg/` 저장 → 전역 배경 선택 → `/api/display-config`의 `globalVideoBg` → Display `<video>` 요소에 루프 재생
- **Stage Display**: `/display/stage` — 예배팀/설교자용 무대 모니터 (현재 슬라이드 대형 + 다음 항목 + 경과 타이머), 기존 WebSocket 재활용

## CSS 주의

- `globals.css`에서 `@import`는 반드시 `@tailwind` 보다 위에 위치 (Turbo dev 서버 스펙 준수)
