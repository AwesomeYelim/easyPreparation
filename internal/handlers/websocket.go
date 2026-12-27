package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"easyPreparation_1.0/internal/obs"
	"easyPreparation_1.0/internal/ptz"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // CORS 허용
}

// 커넥션별 write mutex — gorilla/websocket은 동시 쓰기 불가
type wsClient struct {
	conn     *websocket.Conn
	mu       sync.Mutex
	display  bool // 따로 띄운 /display 창 (OBS 소스·미리보기 iframe 은 제외, 접속 주소 ?client=display)
	reported bool // position 을 한 번이라도 보고한 /display 화면
}

var clients = make(map[*websocket.Conn]*wsClient)
var clientsMu sync.Mutex

// OBS 씬 전환 중복 방지 + 디바운스 (빠른 이동 시 마지막 항목에서만 전환)
var (
	globalObsIdx       = -1
	globalObsIdxMu     sync.Mutex
	sceneDebounceTimer *time.Timer
)

func addClient(conn *websocket.Conn, display bool) *wsClient {
	c := &wsClient{conn: conn, display: display}
	clientsMu.Lock()
	clients[conn] = c
	clientsMu.Unlock()
	return c
}

// DisplayWindowOpen — 따로 띄운 /display 창이 하나라도 접속해 있으면 true
func DisplayWindowOpen() bool {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	for _, c := range clients {
		if c.display {
			return true
		}
	}
	return false
}

// positionAuthoritative — 이 화면의 position 보고를 서버 위치로 쓸지.
// /display 화면이 여럿(OBS 소스 + 따로 띄운 창)이면 교회소식처럼 창 높이에 따라 쪽 수가 달라지는 항목에서
// 서로 다른 위치를 보고해 OBS 씬 전환이 두 번 나가거나 한 박자 밀린다. 방송 화면인 OBS 소스가 있으면 그것만 따른다.
// 따로 띄운 창은 OBS 소스(display=false 인 보고 화면)가 하나도 없을 때만 위치를 정한다.
func positionAuthoritative(c *wsClient) bool {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	c.reported = true
	if !c.display {
		return true
	}
	for _, o := range clients {
		if o != c && o.reported && !o.display {
			return false
		}
	}
	return true
}

func removeClient(conn *websocket.Conn) {
	clientsMu.Lock()
	delete(clients, conn)
	clientsMu.Unlock()
}

// safeWrite — 커넥션별 mutex로 동시 쓰기 방지
func (c *wsClient) safeWrite(msg []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.conn.SetWriteDeadline(time.Now().Add(2 * time.Second)) // 막힌 화면은 2초 뒤 끊는다 (끊긴 화면은 스스로 다시 붙는다)
	return c.conn.WriteMessage(websocket.TextMessage, msg)
}

// WebSocket 핸들러
func WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[ws] upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	wsc := addClient(conn, r.URL.Query().Get("client") == "display")
	log.Printf("[ws] client connected: %s", r.RemoteAddr)

	// 새 클라이언트에게 현재 order + idx + churchName 전송
	orderMu.RLock()
	if len(currentOrder) > 0 {
		msg, _ := json.Marshal(map[string]interface{}{
			"type":       "order",
			"items":      currentOrder,
			"idx":        currentIdx,
			"churchName": displayChurchName,
		})
		_ = wsc.safeWrite(msg)
	}
	orderMu.RUnlock()

	// 새 클라이언트에게 현재 timer_state 전송
	timerMu.Lock()
	timerMsg, _ := json.Marshal(map[string]interface{}{
		"type":        "timer_state",
		"enabled":     timerEnabled,
		"countdown":   timerCountdown,
		"idx":         timerCurIdx,
		"subPageIdx":  timerCurSubPage,
		"speedFactor": timerSpeedFactor,
	})
	timerMu.Unlock()
	_ = wsc.safeWrite(timerMsg)

	// Keep the connection open + handle incoming messages
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			removeClient(conn)
			log.Printf("[ws] client disconnected: %s (%v)", r.RemoteAddr, err)
			break
		}
		// Display HTML이 보고하는 position 처리
		var data map[string]interface{}
		if json.Unmarshal(msg, &data) == nil {
			msgType, _ := data["type"].(string)
			if msgType == "position" && positionAuthoritative(wsc) {
				if idxFloat, ok := data["idx"].(float64); ok {
					newIdx := int(idxFloat)
					subPage := 0
					if sp, ok := data["subPageIdx"].(float64); ok {
						subPage = int(sp)
					}
					posPayload := map[string]interface{}{"idx": newIdx, "subPageIdx": subPage}
					subTotal := 0
					if spt, ok := data["subPageTotal"].(float64); ok {
						subTotal = int(spt)
						posPayload["subPageTotal"] = subTotal
					}
					UpdateDisplayIdx(newIdx, subPage, subTotal)
					// Display 본인 제외, 제어판에만 전달
					BroadcastMessageExcept("position", posPayload, conn)
					// OBS 씬 전환 — 디바운스 300ms (빠른 이동 시 마지막 항목에서만 전환)
					globalObsIdxMu.Lock()
					if newIdx != globalObsIdx {
						globalObsIdx = newIdx
						if sceneDebounceTimer != nil {
							sceneDebounceTimer.Stop()
						}
						capturedIdx := newIdx
						sceneDebounceTimer = time.AfterFunc(300*time.Millisecond, func() {
							globalObsIdxMu.Lock()
							currentIdx := globalObsIdx
							globalObsIdxMu.Unlock()
							if currentIdx == capturedIdx {
								title := GetCurrentTitle()
								// lyrics_display 항목은 항상 "찬양" 매핑 기준으로 씬 전환
								sceneTitle := title
								if info := GetCurrentInfo(); info == "lyrics_display" {
									sceneTitle = "찬양"
								}
								if sceneTitle != "" {
									obs.Get().SwitchScene(sceneTitle)
								}

								// PTZ 프리셋 자동 이동 — camera 씬으로 전환된 항목에서만
								// (monitor 씬은 카메라가 화면에 안 보이므로 프리셋을 건드리지 않는다)
								// 프리셋은 항목(셀) 단위 ptzPreset 필드 — 미설정이면 이동 없음
								if title != "" {
									cfg := obs.Get().GetConfig()
									if preset := GetCurrentPtzPreset(); preset > 0 && cfg.Scenes[sceneTitle] == cfg.CameraScene {
										go func(p int) {
											if err := ptz.GotoPreset(p); err != nil {
												log.Printf("[ptz] GotoPreset(%d) 실패 (navigate): %v", p, err)
											}
										}(preset)
									}
									// monitor 항목에 있는 동안은 카메라가 방송에 안 잡히므로, 다음 camera 항목의 프리셋으로 미리 옮겨 둔다
									// (monitor → camera 선전환 뒤에 옮기면 카메라 이동이 그대로 송출된다)
									if cfg.Scenes[sceneTitle] == cfg.DisplayScene {
										if preset, nextTitle := NextPtzPreset(); preset > 0 && cfg.Scenes[nextTitle] == cfg.CameraScene {
											go func(p int) {
												if err := ptz.GotoPreset(p); err != nil {
													log.Printf("[ptz] GotoPreset(%d) 실패 (pre-move): %v", p, err)
												}
											}(preset)
										}
									}
								}
							}
						})
					}
					globalObsIdxMu.Unlock()
					// 서버 타이머 업데이트
					OnPositionUpdate(newIdx, subPage)
				}
			}
		}
	}
}

// broadcastTo — 공통 브로드캐스트 (except가 nil이면 전체 전송)
func broadcastTo(msgBytes []byte, except *websocket.Conn) {
	clientsMu.Lock()
	snapshot := make([]*wsClient, 0, len(clients))
	for _, c := range clients {
		snapshot = append(snapshot, c)
	}
	clientsMu.Unlock()

	// 화면마다 동시에 쓴다. 차례로 쓰면 한 화면(편집 중이라 바쁜 앱 창 등)이 막혔을 때 그 뒤 화면들 — OBS 의 Display 포함 — 이
	// 쓰기 제한 시간만큼 통째로 늦어진다 (12-20 실측: 순서 이동이 OBS 화면에 5초 늦게 닿음). 같은 화면 안의 순서는 safeWrite 의 뮤텍스가 지킨다
	var (
		failed   []*websocket.Conn
		failedMu sync.Mutex
		wg       sync.WaitGroup
	)
	for _, c := range snapshot {
		if c.conn == except {
			continue
		}
		wg.Add(1)
		go func(c *wsClient) {
			defer wg.Done()
			if err := c.safeWrite(msgBytes); err != nil {
				c.conn.Close()
				failedMu.Lock()
				failed = append(failed, c.conn)
				failedMu.Unlock()
			}
		}(c)
	}
	wg.Wait()

	if len(failed) > 0 {
		clientsMu.Lock()
		for _, conn := range failed {
			delete(clients, conn)
		}
		clientsMu.Unlock()
	}
}

// 특정 conn 제외하고 브로드캐스트 (메시지 발신자에게 다시 보내지 않기 위해)
func BroadcastMessageExcept(messageType string, payload map[string]interface{}, except *websocket.Conn) {
	message := map[string]interface{}{
		"type": messageType,
	}
	for k, v := range payload {
		message[k] = v
	}
	msgBytes, _ := json.Marshal(message)
	broadcastTo(msgBytes, except)
}

func BroadcastMessage(messageType string, payload map[string]interface{}) {
	message := map[string]interface{}{
		"type": messageType,
	}
	for k, v := range payload {
		message[k] = v
	}
	if messageType == "navigate" {
		log.Printf("[broadcast] navigate to %d clients", len(clients))
		// monitor→camera 전환이면 OBS 를 지금 바로 전환하고, Display 에는 전환이 끝날 때까지 화면 교체를 미루라고 알린다.
		// (overlay·제어판은 holdMs 를 무시하므로 씬 전환과 동시에 바뀐다)
		if title := navigateTargetTitle(payload); title != "" {
			if hold := obs.Get().SwitchSceneEarly(title); hold > 0 {
				message["holdMs"] = hold
			}
		}
	}
	msgBytes, _ := json.Marshal(message)
	broadcastTo(msgBytes, nil)
}

var keepAliveStop chan struct{}

func StartKeepAliveBroadcast() {
	keepAliveStop = make(chan struct{})
	ticker := time.NewTicker(50 * time.Second)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				BroadcastMessage("keepalive", map[string]interface{}{})
			case <-keepAliveStop:
				return
			}
		}
	}()
}

func StopKeepAliveBroadcast() {
	if keepAliveStop != nil {
		close(keepAliveStop)
		keepAliveStop = nil
	}
}

func BroadcastProcessDone(target, fileName, pdfType string) {
	BroadcastMessage("done", map[string]interface{}{
		"target":   target,
		"fileName": fileName,
		"pdfType":  pdfType,
	})
}

func BroadcastProgress(target string, code int, message string) {
	BroadcastMessage("progress", map[string]interface{}{
		"target":  target,
		"code":    code,
		"message": message,
	})
	log.Print(message)
}
