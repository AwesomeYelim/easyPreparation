# internal/obs — OBS WebSocket 매니저

싱글턴 매니저. `config/obs.json` 없으면 전체 no-op.

## 동작

- goobs 라이브러리로 OBS WebSocket 연결
- 자동 재연결 (5초 간격)
- 씬 매핑: `config/obs.json`의 `scenes` 맵 → 항목 title → OBS 씬 전환
- 매핑 없는 항목은 씬 전환 스킵
- `currentScene` 은 전환 요청을 보내기 전에 목표 씬으로 바꾼다(`claimScene`, 실패하면 `revertScene`). OBS 응답이 1초 넘게 늦을 때 응답 전에 온 다음 전환이 같은 씬을 또 요청하던 중복을 막는다. OBS 에서 사람이 직접 씬을 바꾼 것은 추적하지 않는다
- OBS 는 현재 씬에 없는 브라우저 소스를 그리지 않는다. `EP_Display` 가 monitor 씬에만 있으면 camera 씬 동안 프레임이 멈춰 monitor 로 돌아올 때 옛 화면으로 페이드가 시작된다(`EP_Overlay` 도 반대로 같음). 그래서 `EP_Display` 는 camera 씬 맨 아래에도, `EP_Overlay` 는 monitor 씬 맨 아래에도 둔다(12-20, 교회 OBS 에 obs-websocket 으로 넣음. 자동 설정은 아직 한쪽만)
- 요청 응답 타임아웃 3초(`WithResponseTimeout`), 전환 실패 시 한 번 재시도(`setProgramScene`). 앱 실행 후 첫 연결 때 `EP_Display`·`EP_Overlay` 를 캐시 없이 새로고침(`refreshBrowserSources`) — OBS 브라우저 소스는 OBS 를 다시 켜기 전까지 처음 받은 화면 코드를 쓰므로

## 주요 메서드

- `Init(configPath)` — 설정 로드 + 연결
- `Get()` — 싱글턴 인스턴스
- `resolveScene(title)` → `(sceneName, ok)`
- `StartStreaming()` / `StopStreaming()` / `GetStreamStatus()`
