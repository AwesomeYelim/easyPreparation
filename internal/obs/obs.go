package obs

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/andreykaipov/goobs"
	"github.com/andreykaipov/goobs/api/requests/config"
	"github.com/andreykaipov/goobs/api/requests/inputs"
	"github.com/andreykaipov/goobs/api/requests/sceneitems"
	"github.com/andreykaipov/goobs/api/requests/scenes"
	"github.com/andreykaipov/goobs/api/requests/transitions"
	"github.com/andreykaipov/goobs/api/typedefs"
	"github.com/gorilla/websocket"
)

// Config — config/obs.json 구조
type Config struct {
	Host         string            `json:"host"` // "localhost:4455"
	Password     string            `json:"password"`
	Scenes       map[string]string `json:"scenes"`       // "찬송" → "camera"
	Presets      map[string]int    `json:"presets"`      // "찬송" → PTZ 프리셋 번호 (1~9)
	CameraScene  string            `json:"cameraScene"`  // fade-back 복귀 씬 (기본: "camera")
	DisplayScene string            `json:"displayScene"` // fade-back 시 표시할 씬 (기본: "monitor")
	FadeMs       int               `json:"fadeMs"`       // fade 트랜지션 길이 ms (기본: 800)
	FadeDelaySec int               `json:"fadeDelaySec"` // display 표시 후 camera 복귀까지 초 (기본: 3)
}

// Status — OBS 연결 상태
type Status struct {
	Connected    bool   `json:"connected"`
	CurrentScene string `json:"currentScene"`
	CameraScene  string `json:"cameraScene,omitempty"` // 사이드바 카메라/슬라이드 토글이 현재 씬과 비교하는 기준
	Host         string `json:"host,omitempty"`        // 저장된 연결 주소 (host:port) — 연결 폼에 채워 넣는 용도
}

// StreamStatus — OBS 스트리밍 상태
type StreamStatus struct {
	Active       bool    `json:"active"`
	Reconnecting bool    `json:"reconnecting"`
	Timecode     string  `json:"timecode"`
	BytesSent    float64 `json:"bytesSent"`
}

// Manager — OBS WebSocket 매니저 (싱글턴)
type Manager struct {
	mu           sync.RWMutex
	client       *goobs.Client
	config       Config
	configPath   string // obs.json 경로 (UpdateScenesMapping용)
	enabled      bool
	connected    bool
	currentScene string
	transitionMs int // OBS 에 설정된 현재 전환 길이 (선전환 때 읽어 둔 값)
	stopCh       chan struct{}
	fadeCancel   chan struct{} // 현재 fadeBack 타이머 취소용
	loopStarted  bool          // connectLoop 고루틴 실행 여부
	onConnect    func()        // OBS 연결 성공 시 호출되는 훅
	refreshOnce  sync.Once     // 앱 실행 후 첫 연결 때 브라우저 소스를 한 번 새로고침
}

// SetOnConnectHook — OBS 연결 성공 직후 실행될 콜백 등록 (YouTube 스트림 키 동기화 등)
func (m *Manager) SetOnConnectHook(fn func()) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.onConnect = fn
	m.mu.Unlock()
}

var (
	instance *Manager
	once     sync.Once
)

// Init — config 파일 로드 + 연결 시작
func Init(configPath string) {
	once.Do(func() {
		instance = &Manager{stopCh: make(chan struct{}), configPath: configPath}

		data, err := os.ReadFile(configPath)
		if err != nil {
			// 파일 없으면 기본값으로 자동 생성
			defaultCfg := Config{
				Host:         "localhost:4455",
				Password:     "",
				Scenes:       map[string]string{},
				CameraScene:  "camera",
				DisplayScene: "monitor",
				FadeMs:       800,
				FadeDelaySec: 3,
			}
			if b, err2 := json.MarshalIndent(defaultCfg, "", "  "); err2 == nil {
				if err3 := os.MkdirAll(filepath.Dir(configPath), 0755); err3 == nil {
					_ = os.WriteFile(configPath, b, 0644)
					log.Printf("[obs] 기본 config 생성: %s — OBS WebSocket 비밀번호 설정 후 재시작하세요", configPath)
				}
			}
			log.Printf("[obs] config 파일 없음 (%s) — OBS 연동 비활성", configPath)
			return
		}

		var cfg Config
		if err := json.Unmarshal(data, &cfg); err != nil {
			log.Printf("[obs] config 파싱 실패: %v — OBS 연동 비활성", err)
			return
		}
		if cfg.Host == "" {
			cfg.Host = "localhost:4455"
		}
		if cfg.CameraScene == "" {
			cfg.CameraScene = "camera"
		}
		if cfg.DisplayScene == "" {
			cfg.DisplayScene = "monitor"
		}
		if cfg.FadeMs <= 0 {
			cfg.FadeMs = 800
		}
		if cfg.FadeDelaySec <= 0 {
			cfg.FadeDelaySec = 3
		}

		instance.config = cfg
		instance.enabled = true
		instance.loopStarted = true
		log.Printf("[obs] OBS 연동 활성 (host=%s)", cfg.Host)

		go instance.connectLoop()
	})
}

// Get — 싱글턴 접근
func Get() *Manager {
	return instance
}

// SwitchScene — title → OBS 씬 매핑 → 씬 전환 (비차단, 에러 로그만)
func (m *Manager) SwitchScene(title string) {
	if m == nil || !m.enabled {
		return
	}

	m.mu.RLock()
	client := m.client
	connected := m.connected
	m.mu.RUnlock()

	if !connected || client == nil {
		return
	}

	sceneName, ok := m.resolveScene(title)
	if !ok {
		return // 매핑 없는 항목은 씬 전환 안 함
	}

	// 이미 같은 씬이면 스킵. OBS 응답(느리면 1초 넘게)을 기다리지 않고 전환 중 상태를 먼저 적어 두어,
	// 응답 전에 들어오는 다음 전환이 같은 씬으로 또 요청하지 않게 한다 (실패하면 되돌림)
	prev, ok := m.claimScene(sceneName)
	if !ok {
		return
	}

	go func() {
		if err := m.setProgramScene(client, sceneName); err != nil {
			log.Printf("[obs] 씬 전환 실패 (%s → %s): %v", title, sceneName, err)
			m.revertScene(sceneName, prev)
			return
		}
		log.Printf("[obs] 씬 전환: %s → %s", title, sceneName)
	}()
}

// setProgramScene — 씬 전환 요청. 응답이 없거나(타임아웃) 실패하면 한 번 더 보낸다.
// 한 번 놓친 전환은 다음 순서 이동 전까지 아무도 다시 보내지 않으므로 여기서 바로 재시도한다.
func (m *Manager) setProgramScene(client *goobs.Client, sceneName string) error {
	params := scenes.NewSetCurrentProgramSceneParams().WithSceneName(sceneName)
	_, err := client.Scenes.SetCurrentProgramScene(params)
	if err == nil {
		return nil
	}
	m.mu.RLock()
	wanted := m.currentScene == sceneName
	m.mu.RUnlock()
	if !wanted {
		return err // 기다리는 사이 다른 씬으로 전환이 잡혔다 — 옛 전환을 다시 보내 덮지 않는다
	}
	log.Printf("[obs] 씬 전환 재시도 (%s): %v", sceneName, err)
	_, err = client.Scenes.SetCurrentProgramScene(params)
	return err
}

// claimScene — 전환 요청을 보내기 전에 currentScene 을 목표 씬으로 바꾼다. 이미 그 씬이면 false.
func (m *Manager) claimScene(sceneName string) (prev string, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.currentScene == sceneName {
		return "", false
	}
	prev = m.currentScene
	m.currentScene = sceneName
	return prev, true
}

// revertScene — 전환 요청이 실패했을 때, 그 사이 다른 전환이 없었다면 이전 씬으로 되돌린다
func (m *Manager) revertScene(sceneName, prev string) {
	m.mu.Lock()
	if m.currentScene == sceneName {
		m.currentScene = prev
	}
	m.mu.Unlock()
}

// SwitchSceneEarly — 지금 방송 중인 display 씬을 벗어나는 전환이면 OBS 를 바로 전환하고, Display 가 화면 교체를 미뤄야 할
// 시간(ms)을 반환한다 (전환이 아니면 0). OBS 응답을 기다리지 않고 즉시 반환한다.
// 전환 방식·길이는 앱이 정하지 않는다(OBS 설정). 대기 시간은 마지막으로 읽은 OBS 전환 길이, 아직 모르면 500ms. 여유 200ms 는 OBS 요청 지연·프레임 간격 때문에 전환이 끝나기 전에 Display 가 바뀌지 않게 하려는 것.
func (m *Manager) SwitchSceneEarly(title string) int {
	if m == nil || !m.enabled {
		return 0
	}
	sceneName, ok := m.resolveScene(title)
	if !ok {
		return 0
	}
	m.mu.RLock()
	current, connected, client, hold := m.currentScene, m.connected, m.client, m.transitionMs
	m.mu.RUnlock()
	if !connected || client == nil || current != m.config.DisplayScene || sceneName == current {
		return 0
	}
	prev, ok := m.claimScene(sceneName)
	if !ok {
		return 0
	}

	go func() {
		if err := m.setProgramScene(client, sceneName); err != nil {
			log.Printf("[obs] 선전환 실패 (%s → %s): %v", title, sceneName, err)
			m.revertScene(sceneName, prev)
			return
		}
		log.Printf("[obs] 선전환: %s → %s (display 갱신 전)", title, sceneName)
		// 다음 전환의 대기 시간용으로 OBS 의 현재 전환 길이를 읽어 둔다
		if t, err := client.Transitions.GetCurrentSceneTransition(); err == nil && t.TransitionDuration > 0 {
			m.mu.Lock()
			m.transitionMs = int(t.TransitionDuration)
			m.mu.Unlock()
		}
	}()

	if hold <= 0 {
		return 500
	}
	return hold + 200
}

// SetSceneDirect — 씬 이름 그대로 전환 (config 매핑 없이 직접 지정)
// cameraView 필드 등 per-item 오버라이드용
func (m *Manager) SetSceneDirect(sceneName string) {
	if m == nil || !m.enabled || sceneName == "" {
		return
	}

	m.mu.RLock()
	client := m.client
	connected := m.connected
	m.mu.RUnlock()

	if !connected || client == nil {
		return
	}
	prev, ok := m.claimScene(sceneName)
	if !ok {
		return
	}

	go func() {
		if err := m.setProgramScene(client, sceneName); err != nil {
			log.Printf("[obs] SetSceneDirect 실패 (%s): %v", sceneName, err)
			m.revertScene(sceneName, prev)
			return
		}
		log.Printf("[obs] SetSceneDirect → %s", sceneName)
	}()
}

// CancelFadeBack — 진행 중인 fadeBack 타이머 취소
func (m *Manager) CancelFadeBack() {
	if m == nil {
		return
	}
	m.mu.Lock()
	if m.fadeCancel != nil {
		select {
		case <-m.fadeCancel:
		default:
			close(m.fadeCancel)
		}
		m.fadeCancel = nil
	}
	m.mu.Unlock()
}

// SwitchSceneWithFadeBack — displayScene으로 전환 후 N초 뒤 fade로 camera 복귀
// 찬양/찬송 항목용: display(가사/악보) 보여줬다가 fade out → camera
func (m *Manager) SwitchSceneWithFadeBack(title string) {
	if m == nil || !m.enabled {
		return
	}

	m.mu.RLock()
	client := m.client
	connected := m.connected
	m.mu.RUnlock()

	if !connected || client == nil {
		return
	}

	// 기존 fadeBack 타이머 취소
	m.CancelFadeBack()

	// displayScene (monitor)으로 즉시 전환
	displayScene := m.config.DisplayScene
	m.mu.RLock()
	current := m.currentScene
	m.mu.RUnlock()

	if current != displayScene {
		params := scenes.NewSetCurrentProgramSceneParams().WithSceneName(displayScene)
		_, err := client.Scenes.SetCurrentProgramScene(params)
		if err != nil {
			log.Printf("[obs] 씬 전환 실패 (%s → %s): %v", title, displayScene, err)
			return
		}
		m.mu.Lock()
		m.currentScene = displayScene
		m.mu.Unlock()
		log.Printf("[obs] 씬 전환: %s → %s (fade-back 예약)", title, displayScene)
	}

	// N초 후 fade로 camera 복귀
	cancel := make(chan struct{})
	m.mu.Lock()
	m.fadeCancel = cancel
	m.mu.Unlock()

	go func() {
		delay := time.Duration(m.config.FadeDelaySec) * time.Second
		select {
		case <-cancel:
			return
		case <-time.After(delay):
		}

		m.mu.RLock()
		c := m.client
		conn := m.connected
		m.mu.RUnlock()
		if !conn || c == nil {
			return
		}

		// Fade 트랜지션 설정
		tParams := transitions.NewSetCurrentSceneTransitionParams().WithTransitionName("Fade")
		_, _ = c.Transitions.SetCurrentSceneTransition(tParams)
		dParams := transitions.NewSetCurrentSceneTransitionDurationParams().WithTransitionDuration(float64(m.config.FadeMs))
		_, _ = c.Transitions.SetCurrentSceneTransitionDuration(dParams)

		// camera 씬으로 전환
		cameraScene := m.config.CameraScene
		sParams := scenes.NewSetCurrentProgramSceneParams().WithSceneName(cameraScene)
		_, err := c.Scenes.SetCurrentProgramScene(sParams)
		if err != nil {
			log.Printf("[obs] fade-back 실패 → %s: %v", cameraScene, err)
			return
		}
		m.mu.Lock()
		m.currentScene = cameraScene
		m.mu.Unlock()
		log.Printf("[obs] fade-back: %s → %s (%dms)", displayScene, cameraScene, m.config.FadeMs)
	}()
}

// GetStatus — 현재 OBS 연결 상태
func (m *Manager) GetStatus() Status {
	if m == nil || !m.enabled {
		return Status{}
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return Status{
		Connected:    m.connected,
		CurrentScene: m.currentScene,
		CameraScene:  m.config.CameraScene,
		Host:         m.config.Host,
	}
}

// StartStreaming — OBS 스트리밍 시작 (미연결 시 no-op, 이미 스트리밍 중이면 스킵)
func (m *Manager) StartStreaming() error {
	if m == nil || !m.enabled {
		return nil
	}
	m.mu.RLock()
	client := m.client
	connected := m.connected
	m.mu.RUnlock()
	if !connected || client == nil {
		return nil
	}

	// 이미 스트리밍 중이면 스킵
	status, err := client.Stream.GetStreamStatus()
	if err == nil && status.OutputActive {
		log.Println("[obs] 이미 스트리밍 중 — 스킵")
		return nil
	}

	_, err = client.Stream.StartStream()
	if err != nil {
		log.Printf("[obs] 스트리밍 시작 실패: %v", err)
		return err
	}
	log.Println("[obs] 스트리밍 시작")
	return nil
}

// StopStreaming — OBS 스트리밍 중지 (미연결 시 no-op)
func (m *Manager) StopStreaming() error {
	if m == nil || !m.enabled {
		return nil
	}
	m.mu.RLock()
	client := m.client
	connected := m.connected
	m.mu.RUnlock()
	if !connected || client == nil {
		return nil
	}
	_, err := client.Stream.StopStream()
	if err != nil {
		log.Printf("[obs] 스트리밍 중지 실패: %v", err)
		return err
	}
	log.Println("[obs] 스트리밍 중지")
	return nil
}

// GetStreamStatus — OBS 스트리밍 상태 조회
func (m *Manager) GetStreamStatus() StreamStatus {
	if m == nil || !m.enabled {
		return StreamStatus{}
	}
	m.mu.RLock()
	client := m.client
	connected := m.connected
	m.mu.RUnlock()
	if !connected || client == nil {
		return StreamStatus{}
	}
	resp, err := client.Stream.GetStreamStatus()
	if err != nil {
		log.Printf("[obs] 스트리밍 상태 조회 실패: %v", err)
		return StreamStatus{}
	}
	return StreamStatus{
		Active:       resp.OutputActive,
		Reconnecting: resp.OutputReconnecting,
		Timecode:     resp.OutputTimecode,
		BytesSent:    resp.OutputBytes,
	}
}

// rawWSDial — OBS WebSocket에 연결하고 Hello→Identify→Identified 인증을 완료한 conn 반환.
// 실패 시 conn.Close()를 내부에서 호출하므로, 성공한 conn에만 defer conn.Close() 필요.
func (m *Manager) rawWSDial() (*websocket.Conn, error) {
	m.mu.RLock()
	host := m.config.Host
	password := m.config.Password
	m.mu.RUnlock()

	host = strings.Replace(host, "localhost", "127.0.0.1", 1)
	conn, _, err := websocket.DefaultDialer.Dial("ws://"+host, nil)
	if err != nil {
		return nil, fmt.Errorf("OBS WebSocket 연결 실패: %w", err)
	}

	var hello struct {
		Op int `json:"op"`
		D  struct {
			Auth *struct {
				Challenge string `json:"challenge"`
				Salt      string `json:"salt"`
			} `json:"authentication"`
		} `json:"d"`
	}
	if err := conn.ReadJSON(&hello); err != nil {
		conn.Close()
		return nil, fmt.Errorf("Hello 수신 실패: %w", err)
	}

	identify := map[string]interface{}{"op": 1, "d": map[string]interface{}{"rpcVersion": 1}}
	if hello.D.Auth != nil && password != "" {
		h1 := sha256.Sum256([]byte(password + hello.D.Auth.Salt))
		secret := base64.StdEncoding.EncodeToString(h1[:])
		h2 := sha256.Sum256([]byte(secret + hello.D.Auth.Challenge))
		identify["d"].(map[string]interface{})["authentication"] = base64.StdEncoding.EncodeToString(h2[:])
	}
	if err := conn.WriteJSON(identify); err != nil {
		conn.Close()
		return nil, fmt.Errorf("Identify 전송 실패: %w", err)
	}

	var identified struct {
		Op int `json:"op"`
	}
	if err := conn.ReadJSON(&identified); err != nil || identified.Op != 2 {
		conn.Close()
		return nil, fmt.Errorf("OBS 인증 실패")
	}

	return conn, nil
}

// GetStreamServiceInfo — OBS 스트림 서비스 타입과 broadcast_id 조회
func (m *Manager) GetStreamServiceInfo() (serviceType, broadcastID string, err error) {
	if m == nil || !m.enabled {
		return "", "", fmt.Errorf("OBS 미연결")
	}
	m.mu.RLock()
	connected := m.connected
	m.mu.RUnlock()
	if !connected {
		return "", "", fmt.Errorf("OBS 미연결")
	}

	conn, err := m.rawWSDial()
	if err != nil {
		return "", "", err
	}
	defer conn.Close()

	reqID := fmt.Sprintf("ep-info-%d", time.Now().UnixMilli())
	if err := conn.WriteJSON(map[string]interface{}{
		"op": 6,
		"d": map[string]interface{}{
			"requestType": "GetStreamServiceSettings",
			"requestId":   reqID,
			"requestData": map[string]interface{}{},
		},
	}); err != nil {
		return "", "", fmt.Errorf("GetStreamServiceSettings 전송 실패: %w", err)
	}
	var resp struct {
		Op int `json:"op"`
		D  struct {
			ResponseData struct {
				StreamServiceType     string                 `json:"streamServiceType"`
				StreamServiceSettings map[string]interface{} `json:"streamServiceSettings"`
			} `json:"responseData"`
		} `json:"d"`
	}
	if err := conn.ReadJSON(&resp); err != nil {
		return "", "", fmt.Errorf("GetStreamServiceSettings 응답 실패: %w", err)
	}
	serviceType = resp.D.ResponseData.StreamServiceType
	if s := resp.D.ResponseData.StreamServiceSettings; s != nil {
		if v, ok := s["broadcast_id"].(string); ok {
			broadcastID = v
		}
	}
	return serviceType, broadcastID, nil
}

// GetStreamServiceSettings — 현재 OBS 스트림 서비스 설정 조회 (서버 URL, 스트림 키)
func (m *Manager) GetStreamServiceSettings() (server, key string, err error) {
	client, e := m.getClient()
	if e != nil {
		return "", "", e
	}
	resp, e := client.Config.GetStreamServiceSettings()
	if e != nil {
		return "", "", fmt.Errorf("OBS 스트림 설정 조회 실패: %w", e)
	}
	if resp.StreamServiceSettings != nil {
		server = resp.StreamServiceSettings.Server
		key = resp.StreamServiceSettings.Key
	}
	return server, key, nil
}

// SetStreamSettings — OBS 스트림 서비스를 커스텀 RTMP로 설정
func (m *Manager) SetStreamSettings(server, key string) error {
	if m == nil || !m.enabled {
		return fmt.Errorf("OBS 미연결")
	}
	m.mu.RLock()
	client := m.client
	connected := m.connected
	m.mu.RUnlock()
	if !connected || client == nil {
		return fmt.Errorf("OBS 미연결")
	}

	params := config.NewSetStreamServiceSettingsParams().
		WithStreamServiceType("rtmp_custom").
		WithStreamServiceSettings(&typedefs.StreamServiceSettings{
			Server: server,
			Key:    key,
		})

	_, err := client.Config.SetStreamServiceSettings(params)
	if err != nil {
		return fmt.Errorf("OBS 스트림 설정 실패: %w", err)
	}

	log.Printf("[obs] 스트림 설정 완료: server=%s", server)
	return nil
}

// SetStreamSettingsWithBroadcastID — OBS 스트림을 rtmp_custom으로 설정
// broadcast_id는 OBS 30+ YouTube 팝업을 유발하므로 설정하지 않음.
// YouTube 라우팅은 스트림 키만으로 충분. broadcastID 파라미터는 시그니처 호환을 위해 유지.
func (m *Manager) SetStreamSettingsWithBroadcastID(server, key, broadcastID string) error {
	if m == nil || !m.enabled {
		return fmt.Errorf("OBS 미연결")
	}
	m.mu.RLock()
	connected := m.connected
	m.mu.RUnlock()
	if !connected {
		return fmt.Errorf("OBS 미연결")
	}

	conn, err := m.rawWSDial()
	if err != nil {
		return err
	}
	defer conn.Close()

	// GetStreamServiceSettings → 현재 타입 확인
	getReqID := fmt.Sprintf("ep-get-%d", time.Now().UnixMilli())
	if err := conn.WriteJSON(map[string]interface{}{
		"op": 6,
		"d": map[string]interface{}{
			"requestType": "GetStreamServiceSettings",
			"requestId":   getReqID,
			"requestData": map[string]interface{}{},
		},
	}); err != nil {
		return fmt.Errorf("GetStreamServiceSettings 전송 실패: %w", err)
	}
	var getResp struct {
		Op int `json:"op"`
		D  struct {
			ResponseData struct {
				StreamServiceType string `json:"streamServiceType"`
			} `json:"responseData"`
		} `json:"d"`
	}
	if err := conn.ReadJSON(&getResp); err != nil {
		return fmt.Errorf("GetStreamServiceSettings 응답 수신 실패: %w", err)
	}
	// rtmp_youtube 타입은 WebSocket SetStreamServiceSettings를 거부(code=700)하므로 스킵
	if getResp.D.ResponseData.StreamServiceType == "rtmp_youtube" {
		log.Printf("[obs] OBS 서비스 타입 rtmp_youtube — 스트림 설정 스킵")
		return nil
	}

	// op=6 SetStreamServiceSettings (rtmp_custom)
	// broadcast_id를 설정하지 않음 — OBS 30+ Windows에서 YouTube 팝업을 유발
	settings := map[string]interface{}{
		"server":   server,
		"key":      key,
		"use_auth": false,
		"username": "",
		"password": "",
		"bwtest":   false,
	}
	reqID := fmt.Sprintf("ep-stream-%d", time.Now().UnixMilli())
	req := map[string]interface{}{
		"op": 6,
		"d": map[string]interface{}{
			"requestType": "SetStreamServiceSettings",
			"requestId":   reqID,
			"requestData": map[string]interface{}{
				"streamServiceType":     "rtmp_custom",
				"streamServiceSettings": settings,
			},
		},
	}
	if err := conn.WriteJSON(req); err != nil {
		return fmt.Errorf("OBS SetStreamServiceSettings 전송 실패: %w", err)
	}

	// op=7 응답 수신
	var resp struct {
		Op int `json:"op"`
		D  struct {
			RequestStatus struct {
				Result  bool   `json:"result"`
				Code    int    `json:"code"`
				Comment string `json:"comment"`
			} `json:"requestStatus"`
		} `json:"d"`
	}
	if err := conn.ReadJSON(&resp); err != nil {
		return fmt.Errorf("OBS 응답 수신 실패: %w", err)
	}
	if !resp.D.RequestStatus.Result {
		return fmt.Errorf("OBS SetStreamServiceSettings 실패: code=%d, %s", resp.D.RequestStatus.Code, resp.D.RequestStatus.Comment)
	}

	keyPrefix := key
	if len(keyPrefix) > 8 {
		keyPrefix = keyPrefix[:8]
	}
	log.Printf("[obs] 스트림 설정 완료: server=%s, key=%s...", server, keyPrefix)
	return nil
}

// SyncStreamSettingsKeepBroadcastID — OBS 스트림 서버/키를 rtmp_custom으로 업데이트
// broadcast_id는 OBS 30+ YouTube 팝업 방지를 위해 설정하지 않음
func (m *Manager) SyncStreamSettingsKeepBroadcastID(server, key string) error {
	if m == nil || !m.enabled {
		return fmt.Errorf("OBS 미연결")
	}
	m.mu.RLock()
	connected := m.connected
	m.mu.RUnlock()
	if !connected {
		return fmt.Errorf("OBS 미연결")
	}

	conn, err := m.rawWSDial()
	if err != nil {
		return err
	}
	defer conn.Close()

	// GetStreamServiceSettings → 기존 broadcast_id 추출
	getReqID := fmt.Sprintf("ep-get-%d", time.Now().UnixMilli())
	if err := conn.WriteJSON(map[string]interface{}{
		"op": 6,
		"d": map[string]interface{}{
			"requestType": "GetStreamServiceSettings",
			"requestId":   getReqID,
			"requestData": map[string]interface{}{},
		},
	}); err != nil {
		return fmt.Errorf("GetStreamServiceSettings 전송 실패: %w", err)
	}

	var getResp struct {
		Op int `json:"op"`
		D  struct {
			ResponseData struct {
				StreamServiceType     string                 `json:"streamServiceType"`
				StreamServiceSettings map[string]interface{} `json:"streamServiceSettings"`
			} `json:"responseData"`
		} `json:"d"`
	}
	if err := conn.ReadJSON(&getResp); err != nil {
		return fmt.Errorf("GetStreamServiceSettings 응답 수신 실패: %w", err)
	}

	if getResp.D.ResponseData.StreamServiceType == "rtmp_youtube" {
		log.Printf("[obs] OBS 서비스 타입 rtmp_youtube — YouTube Dock 관리 중, 키 동기화 스킵")
		return nil
	}

	settings := map[string]interface{}{
		"server":   server,
		"key":      key,
		"use_auth": false,
		"username": "",
		"password": "",
		"bwtest":   false,
	}

	setReqID := fmt.Sprintf("ep-set-%d", time.Now().UnixMilli())
	if err := conn.WriteJSON(map[string]interface{}{
		"op": 6,
		"d": map[string]interface{}{
			"requestType": "SetStreamServiceSettings",
			"requestId":   setReqID,
			"requestData": map[string]interface{}{
				"streamServiceType":     "rtmp_custom",
				"streamServiceSettings": settings,
			},
		},
	}); err != nil {
		return fmt.Errorf("SetStreamServiceSettings 전송 실패: %w", err)
	}

	var setResp struct {
		Op int `json:"op"`
		D  struct {
			RequestStatus struct {
				Result  bool   `json:"result"`
				Code    int    `json:"code"`
				Comment string `json:"comment"`
			} `json:"requestStatus"`
		} `json:"d"`
	}
	if err := conn.ReadJSON(&setResp); err != nil {
		return fmt.Errorf("SetStreamServiceSettings 응답 수신 실패: %w", err)
	}
	if !setResp.D.RequestStatus.Result {
		return fmt.Errorf("OBS SetStreamServiceSettings 실패: code=%d, %s", setResp.D.RequestStatus.Code, setResp.D.RequestStatus.Comment)
	}

	log.Printf("[obs] 스트림 설정 완료: server=%s", server)
	return nil
}

// Connect — 연결 설정 업데이트 + 재연결 (config 파일 저장 포함)
func (m *Manager) Connect(host, password, configPath string) {
	m.mu.Lock()
	// 같은 주소로 다시 연결하면서 비밀번호 칸을 비워 두면 저장된 비밀번호를 그대로 쓴다.
	// (연결 폼은 저장된 비밀번호를 보여 주지 않는다 — 빈 값으로 덮어쓰면 "재연결" 한 번에 비밀번호가 지워진다)
	if password != "" || host != m.config.Host {
		m.config.Password = password
	}
	m.config.Host = host
	m.enabled = true
	if m.client != nil {
		_ = m.client.Disconnect()
		m.client = nil
	}
	m.connected = false
	wasLoopStarted := m.loopStarted
	if !wasLoopStarted {
		m.loopStarted = true
	}
	cfg := m.config
	m.mu.Unlock()

	// 설정 파일 저장
	if configPath != "" {
		if b, err := json.MarshalIndent(cfg, "", "  "); err == nil {
			_ = os.MkdirAll(filepath.Dir(configPath), 0755)
			_ = os.WriteFile(configPath, b, 0644)
		}
	}

	if wasLoopStarted {
		// 루프가 이미 실행 중 — 연결 끊으면 루프가 자동 재연결
		go m.tryConnect()
	} else {
		// 처음 연결 — connectLoop 시작
		go m.connectLoop()
	}
	log.Printf("[obs] 연결 설정 업데이트: host=%s", host)
}

// Disconnect — 종료 시 정리
func (m *Manager) Disconnect() {
	if m == nil || !m.enabled {
		return
	}
	close(m.stopCh)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.client != nil {
		_ = m.client.Disconnect()
		m.client = nil
	}
	m.connected = false
	log.Println("[obs] 연결 해제")
}

// SceneItemInfo — 씬 내 소스 정보
type SceneItemInfo struct {
	SceneItemID int     `json:"sceneItemId"`
	SourceName  string  `json:"sourceName"`
	InputKind   string  `json:"inputKind"`
	Enabled     bool    `json:"enabled"`
	PositionX   float64 `json:"positionX"`
	PositionY   float64 `json:"positionY"`
	ScaleX      float64 `json:"scaleX"`
	ScaleY      float64 `json:"scaleY"`
}

// DeviceInfo — 카메라 디바이스 정보
type DeviceInfo struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// getClient — 연결 상태 확인 + client 반환 헬퍼
func (m *Manager) getClient() (*goobs.Client, error) {
	if m == nil || !m.enabled {
		return nil, fmt.Errorf("OBS 미연결")
	}
	m.mu.RLock()
	client := m.client
	connected := m.connected
	m.mu.RUnlock()
	if !connected || client == nil {
		return nil, fmt.Errorf("OBS 미연결")
	}
	return client, nil
}

// GetScenes — 씬 목록 조회
func (m *Manager) GetScenes() ([]string, error) {
	client, err := m.getClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.Scenes.GetSceneList(scenes.NewGetSceneListParams())
	if err != nil {
		return nil, fmt.Errorf("씬 목록 조회 실패: %w", err)
	}
	var names []string
	for _, s := range resp.Scenes {
		names = append(names, s.SceneName)
	}
	return names, nil
}

// GetSceneItems — 씬 내 소스 목록 조회
func (m *Manager) GetSceneItems(sceneName string) ([]SceneItemInfo, error) {
	client, err := m.getClient()
	if err != nil {
		return nil, err
	}
	params := sceneitems.NewGetSceneItemListParams().WithSceneName(sceneName)
	resp, err := client.SceneItems.GetSceneItemList(params)
	if err != nil {
		return nil, fmt.Errorf("소스 목록 조회 실패: %w", err)
	}
	var items []SceneItemInfo
	for _, si := range resp.SceneItems {
		items = append(items, SceneItemInfo{
			SceneItemID: si.SceneItemID,
			SourceName:  si.SourceName,
			InputKind:   si.InputKind,
			Enabled:     si.SceneItemEnabled,
			PositionX:   si.SceneItemTransform.PositionX,
			PositionY:   si.SceneItemTransform.PositionY,
			ScaleX:      si.SceneItemTransform.ScaleX,
			ScaleY:      si.SceneItemTransform.ScaleY,
		})
	}
	return items, nil
}

// CreateImageSource — image_source 생성, sceneItemId 반환
func (m *Manager) CreateImageSource(sceneName, name, filePath string, enabled bool) (int, error) {
	client, err := m.getClient()
	if err != nil {
		return 0, err
	}
	params := inputs.NewCreateInputParams().
		WithInputKind("image_source").
		WithInputName(name).
		WithSceneName(sceneName).
		WithSceneItemEnabled(enabled).
		WithInputSettings(map[string]any{"file": filePath})
	resp, err := client.Inputs.CreateInput(params)
	if err != nil {
		return 0, fmt.Errorf("이미지 소스 생성 실패: %w", err)
	}
	log.Printf("[obs] 이미지 소스 생성: %s (sceneItemId=%d)", name, resp.SceneItemId)
	return resp.SceneItemId, nil
}

// GetCanvasSize — OBS 캔버스(Base) 해상도를 반환합니다. 실패 시 1920×1080 기본값.
func (m *Manager) GetCanvasSize() (int, int) {
	client, err := m.getClient()
	if err != nil {
		return 1920, 1080
	}
	resp, err := client.Config.GetVideoSettings()
	if err != nil {
		log.Printf("[obs] 캔버스 해상도 조회 실패 (기본값 사용): %v", err)
		return 1920, 1080
	}
	w, h := int(resp.BaseWidth), int(resp.BaseHeight)
	if w <= 0 || h <= 0 {
		return 1920, 1080
	}
	log.Printf("[obs] 캔버스 해상도: %dx%d", w, h)
	return w, h
}

// CreateBrowserSource — browser_source 생성 (width/height ≤ 0이면 캔버스 해상도 사용)
func (m *Manager) CreateBrowserSource(sceneName, name, url string, width, height int, opts ...map[string]any) (int, error) {
	client, err := m.getClient()
	if err != nil {
		return 0, err
	}
	if width <= 0 || height <= 0 {
		width, height = m.GetCanvasSize()
	}
	settings := map[string]any{
		"url":           url,
		"width":         width,
		"height":        height,
		"fps":           30,
		"reroute_audio": false,
	}
	// 추가 옵션 머지 (css 등)
	if len(opts) > 0 && opts[0] != nil {
		for k, v := range opts[0] {
			settings[k] = v
		}
	}
	params := inputs.NewCreateInputParams().
		WithInputKind("browser_source").
		WithInputName(name).
		WithSceneName(sceneName).
		WithSceneItemEnabled(true).
		WithInputSettings(settings)
	resp, err := client.Inputs.CreateInput(params)
	if err != nil {
		return 0, fmt.Errorf("브라우저 소스 생성 실패: %w", err)
	}
	log.Printf("[obs] 브라우저 소스 생성: %s (url=%s, sceneItemId=%d)", name, url, resp.SceneItemId)
	return resp.SceneItemId, nil
}

// GetConfig — 현재 OBS 설정 반환
func (m *Manager) GetConfig() Config {
	if m == nil {
		return Config{}
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config
}

// UpdateScenesMapping — obs.json scenes 맵에서 단일 항목 추가/수정/삭제
// scene == "" 이면 해당 title 항목 삭제 (매핑 없음)
func (m *Manager) UpdateScenesMapping(title, scene string) error {
	if m == nil {
		return fmt.Errorf("OBS 연동 비활성")
	}
	m.mu.Lock()
	if m.config.Scenes == nil {
		m.config.Scenes = map[string]string{}
	}
	if scene == "" {
		delete(m.config.Scenes, title)
	} else {
		m.config.Scenes[title] = scene
	}
	cfg := m.config
	path := m.configPath
	m.mu.Unlock()

	if path == "" {
		return nil // configPath 미설정 — 메모리만 업데이트
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

// UpdatePresetMapping — obs.json presets 맵에서 단일 항목 추가/수정/삭제
// preset <= 0 이면 해당 title 항목 삭제
func (m *Manager) UpdatePresetMapping(title string, preset int) error {
	if m == nil {
		return fmt.Errorf("OBS 연동 비활성")
	}
	m.mu.Lock()
	if m.config.Presets == nil {
		m.config.Presets = map[string]int{}
	}
	if preset <= 0 {
		delete(m.config.Presets, title)
	} else {
		m.config.Presets[title] = preset
	}
	cfg := m.config
	path := m.configPath
	m.mu.Unlock()

	if path == "" {
		return nil
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

// CreateCameraSource — 카메라 소스 생성 (macOS: av_capture_input_v2, Windows: dshow_input)
// Windows에서는 캡처 해상도를 1080p/30fps로 고정한다. res_type을 지정하지 않으면
// OBS가 장치 기본값(대개 640×480 등 저해상도)으로 잡아 송출 화질이 떨어진다.
func (m *Manager) CreateCameraSource(sceneName, name, deviceID string) (int, error) {
	client, err := m.getClient()
	if err != nil {
		return 0, err
	}

	var inputKind string
	var settings map[string]any
	if runtime.GOOS == "windows" {
		inputKind = "dshow_input"
		settings = map[string]any{
			"video_device_id": deviceID,
			"res_type":        1,           // 1 = 사용자 지정 (0 = 장치 기본값 → 저해상도)
			"resolution":      "1920x1080", // 캡처 해상도 고정
			"frame_interval":  333333,      // 30fps (10,000,000 ÷ 30, 단위 100ns)
			// video_format은 기본값(Any) 유지 → OBS가 1080p30 지원 포맷(MJPEG 등)을 자동 선택.
			// 카메라가 1080p를 지원하지 않으면 OBS가 가장 가까운 해상도로 폴백한다.
		}
	} else {
		inputKind = "av_capture_input_v2"
		settings = map[string]any{"device": deviceID}
	}

	params := inputs.NewCreateInputParams().
		WithInputKind(inputKind).
		WithInputName(name).
		WithSceneName(sceneName).
		WithSceneItemEnabled(true).
		WithInputSettings(settings)
	resp, err := client.Inputs.CreateInput(params)
	if err != nil {
		return 0, fmt.Errorf("카메라 소스 생성 실패: %w", err)
	}
	log.Printf("[obs] 카메라 소스 생성: %s (device=%s, sceneItemId=%d)", name, deviceID, resp.SceneItemId)
	return resp.SceneItemId, nil
}

// SetItemTransform — 소스 위치/크기 변경
func (m *Manager) SetItemTransform(sceneName string, itemID int, x, y, scaleX, scaleY float64) error {
	client, err := m.getClient()
	if err != nil {
		return err
	}
	transform := &typedefs.SceneItemTransform{
		PositionX: x,
		PositionY: y,
		ScaleX:    scaleX,
		ScaleY:    scaleY,
	}
	params := sceneitems.NewSetSceneItemTransformParams().
		WithSceneItemId(itemID).
		WithSceneName(sceneName).
		WithSceneItemTransform(transform)
	_, err = client.SceneItems.SetSceneItemTransform(params)
	if err != nil {
		return fmt.Errorf("소스 트랜스폼 설정 실패: %w", err)
	}
	return nil
}

// SetItemEnabled — 소스 표시/숨김
func (m *Manager) SetItemEnabled(sceneName string, itemID int, enabled bool) error {
	client, err := m.getClient()
	if err != nil {
		return err
	}
	params := sceneitems.NewSetSceneItemEnabledParams().
		WithSceneItemId(itemID).
		WithSceneName(sceneName).
		WithSceneItemEnabled(enabled)
	_, err = client.SceneItems.SetSceneItemEnabled(params)
	if err != nil {
		return fmt.Errorf("소스 표시 설정 실패: %w", err)
	}
	return nil
}

// RemoveInput — 소스 제거 (모든 씬에서 자동 제거)
func (m *Manager) RemoveInput(name string) error {
	client, err := m.getClient()
	if err != nil {
		return err
	}
	params := inputs.NewRemoveInputParams().WithInputName(name)
	_, err = client.Inputs.RemoveInput(params)
	if err != nil {
		return fmt.Errorf("소스 제거 실패: %w", err)
	}
	log.Printf("[obs] 소스 제거: %s", name)
	// OBS 는 제거를 늦게 끝낸다 — 바로 같은 이름으로 다시 만들면 "이미 있는 이름" 에러가 난다.
	// 이름이 실제로 사라질 때까지 기다린다 (최대 2초).
	for i := 0; i < 20; i++ {
		if _, err := client.Inputs.GetInputSettings(inputs.NewGetInputSettingsParams().WithInputName(name)); err != nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}

// ListCameraDevices — 임시 입력 생성 → 디바이스 목록 → 정리
// sceneHint: 탐지에 사용할 씬 이름 (생략 시 현재 씬 사용)
func (m *Manager) ListCameraDevices(sceneHint ...string) ([]DeviceInfo, error) {
	client, err := m.getClient()
	if err != nil {
		return nil, err
	}

	// 씬 이름 결정 (락으로 currentScene 안전하게 읽기)
	m.mu.RLock()
	sceneName := m.currentScene
	m.mu.RUnlock()
	if len(sceneHint) > 0 && sceneHint[0] != "" {
		sceneName = sceneHint[0]
	}

	inputKind := "av_capture_input_v2"
	propertyName := "device"
	if runtime.GOOS == "windows" {
		inputKind = "dshow_input"
		propertyName = "video_device_id"
	}

	tmpName := "_ep_tmp_cam_probe"
	// 임시 입력 생성
	createParams := inputs.NewCreateInputParams().
		WithInputKind(inputKind).
		WithInputName(tmpName).
		WithSceneName(sceneName).
		WithSceneItemEnabled(false)
	_, err = client.Inputs.CreateInput(createParams)
	if err != nil {
		return nil, fmt.Errorf("카메라 탐지용 임시 입력 생성 실패: %w", err)
	}

	// 반드시 정리
	defer func() {
		rmParams := inputs.NewRemoveInputParams().WithInputName(tmpName)
		client.Inputs.RemoveInput(rmParams)
	}()

	// 디바이스 목록 조회
	propParams := inputs.NewGetInputPropertiesListPropertyItemsParams().
		WithInputName(tmpName).
		WithPropertyName(propertyName)
	resp, err := client.Inputs.GetInputPropertiesListPropertyItems(propParams)
	if err != nil {
		return nil, fmt.Errorf("카메라 디바이스 목록 조회 실패: %w", err)
	}

	var devices []DeviceInfo
	for _, item := range resp.PropertyItems {
		val, _ := item.ItemValue.(string)
		if val == "" {
			continue
		}
		devices = append(devices, DeviceInfo{
			Name:  item.ItemName,
			Value: val,
		})
	}
	return devices, nil
}

// InitialSetupResult — SetupInitial 결과
type InitialSetupResult struct {
	Success        bool     `json:"success"`
	ScenesCreated  []string `json:"scenes_created"`
	SourcesCreated []string `json:"sources_created"`
	Warnings       []string `json:"warnings"`
}

// CreateScene — OBS에 새 씬 생성
func (m *Manager) CreateScene(name string) error {
	client, err := m.getClient()
	if err != nil {
		return err
	}
	params := scenes.NewCreateSceneParams().WithSceneName(name)
	_, err = client.Scenes.CreateScene(params)
	if err != nil {
		return fmt.Errorf("씬 생성 실패 (%s): %w", name, err)
	}
	log.Printf("[obs] 씬 생성: %s", name)
	return nil
}

// CreateMonitorCaptureSource — 모니터 캡처 소스 생성
// Windows: monitor_capture / macOS: display_capture / Linux: monitor_capture
func (m *Manager) CreateMonitorCaptureSource(sceneName, name string, monitorIndex int) (int, error) {
	client, err := m.getClient()
	if err != nil {
		return 0, err
	}

	inputKind := "monitor_capture"
	settingsKey := "monitor"
	if runtime.GOOS == "darwin" {
		inputKind = "display_capture"
		settingsKey = "display"
	}

	params := inputs.NewCreateInputParams().
		WithInputKind(inputKind).
		WithInputName(name).
		WithSceneName(sceneName).
		WithSceneItemEnabled(true).
		WithInputSettings(map[string]any{settingsKey: monitorIndex})
	resp, err := client.Inputs.CreateInput(params)
	if err != nil {
		return 0, fmt.Errorf("모니터 캡처 소스 생성 실패: %w", err)
	}
	log.Printf("[obs] 모니터 캡처 소스 생성: %s (monitorIndex=%d, sceneItemId=%d)", name, monitorIndex, resp.SceneItemId)
	return resp.SceneItemId, nil
}

// SetupInitial — OBS 초기 설정 전체 흐름 조율
// 1) camera / monitor 씬이 없으면 생성
// 2) camera 씬에 카메라 소스 추가 (첫 번째 디바이스 자동 탐지)
// 3) camera 씬에 EP_Overlay 브라우저 소스 추가
// 4) camera 씬에 EP_Logo 이미지 소스 추가 (logoPath가 있고 파일이 존재할 때)
// 5) monitor 씬에 모니터 캡처 소스 추가 (주 모니터)
// 6) monitor 씬에 EP_Display 브라우저 소스 추가 (캔버스 해상도 자동 감지)
func (m *Manager) SetupInitial(cameraDeviceID string, logoPath ...string) (*InitialSetupResult, error) {
	result := &InitialSetupResult{
		Success:        false,
		ScenesCreated:  []string{},
		SourcesCreated: []string{},
		Warnings:       []string{},
	}

	cfg := m.GetConfig()
	cameraScene := cfg.CameraScene
	if cameraScene == "" {
		cameraScene = "camera"
	}
	displayScene := cfg.DisplayScene
	if displayScene == "" {
		displayScene = "monitor"
	}

	// 기존 씬 목록 조회
	existingScenes, err := m.GetScenes()
	if err != nil {
		return nil, fmt.Errorf("씬 목록 조회 실패: %w", err)
	}
	sceneSet := make(map[string]bool, len(existingScenes))
	for _, s := range existingScenes {
		sceneSet[s] = true
	}

	// camera 씬 생성 (없을 때만)
	if !sceneSet[cameraScene] {
		if err := m.CreateScene(cameraScene); err != nil {
			return nil, err
		}
		result.ScenesCreated = append(result.ScenesCreated, cameraScene)
	}

	// monitor 씬 생성 (없을 때만)
	if !sceneSet[displayScene] {
		if err := m.CreateScene(displayScene); err != nil {
			return nil, err
		}
		result.ScenesCreated = append(result.ScenesCreated, displayScene)
	}

	// 카메라 디바이스 탐지 — cameraDeviceID가 비어있으면 자동 탐지
	if cameraDeviceID == "" {
		devices, devErr := m.ListCameraDevices(cameraScene)
		if devErr != nil || len(devices) == 0 {
			result.Warnings = append(result.Warnings, "카메라 디바이스를 찾을 수 없습니다. 카메라 소스를 건너뜁니다.")
		} else {
			cameraDeviceID = devices[0].Value
		}
	}

	// 기존 소스 목록 조회 (중복 생성 방지)
	cameraItems, _ := m.GetSceneItems(cameraScene)
	cameraSourceNames := make(map[string]bool, len(cameraItems))
	for _, item := range cameraItems {
		cameraSourceNames[item.SourceName] = true
	}
	displayItems, _ := m.GetSceneItems(displayScene)
	displaySourceNames := make(map[string]bool, len(displayItems))
	for _, item := range displayItems {
		displaySourceNames[item.SourceName] = true
	}

	// camera 씬에 카메라 소스 추가 (이미 있으면 스킵)
	if cameraDeviceID != "" {
		if cameraSourceNames["카메라"] {
			result.Warnings = append(result.Warnings, "카메라 소스가 이미 존재합니다. 건너뜁니다.")
		} else {
			_, camErr := m.CreateCameraSource(cameraScene, "카메라", cameraDeviceID)
			if camErr != nil {
				result.Warnings = append(result.Warnings, "카메라 소스 추가 실패: "+camErr.Error())
			} else {
				result.SourcesCreated = append(result.SourcesCreated, cameraScene+"/카메라")
			}
		}
	}

	// monitor 씬에 모니터 캡처 소스 추가 (이미 있으면 스킵)
	if displaySourceNames["화면캡처"] {
		result.Warnings = append(result.Warnings, "모니터 캡처 소스가 이미 존재합니다. 건너뜁니다.")
	} else {
		_, monErr := m.CreateMonitorCaptureSource(displayScene, "화면캡처", 0)
		if monErr != nil {
			result.Warnings = append(result.Warnings, "모니터 캡처 소스 추가 실패: "+monErr.Error())
		} else {
			result.SourcesCreated = append(result.SourcesCreated, displayScene+"/화면캡처")
		}
	}

	// monitor 씬에 EP_Display 브라우저 소스 추가 (이미 있으면 스킵)
	if displaySourceNames["EP_Display"] {
		result.Warnings = append(result.Warnings, "EP_Display 소스가 이미 존재합니다. 건너뜁니다.")
	} else {
		_, dispErr := m.CreateBrowserSource(displayScene, "EP_Display", "http://localhost:8080/display", 0, 0)
		if dispErr != nil {
			result.Warnings = append(result.Warnings, "EP_Display 소스 추가 실패: "+dispErr.Error())
		} else {
			result.SourcesCreated = append(result.SourcesCreated, displayScene+"/EP_Display")
		}
	}

	// camera 씬에 EP_Overlay 브라우저 소스 추가 (이미 있으면 스킵)
	if cameraSourceNames["EP_Overlay"] {
		result.Warnings = append(result.Warnings, "EP_Overlay 소스가 이미 존재합니다. 건너뜁니다.")
	} else {
		_, overlayErr := m.CreateBrowserSource(cameraScene, "EP_Overlay", "http://localhost:8080/display/overlay", 0, 0, map[string]any{
			"css": "body { background: transparent !important; }",
		})
		if overlayErr != nil {
			result.Warnings = append(result.Warnings, "EP_Overlay 소스 추가 실패: "+overlayErr.Error())
		} else {
			result.SourcesCreated = append(result.SourcesCreated, cameraScene+"/EP_Overlay")
		}
	}

	// camera 씬에 EP_Logo 이미지 소스 추가 (로고 파일이 있을 때)
	if len(logoPath) > 0 && logoPath[0] != "" {
		if _, err := os.Stat(logoPath[0]); err == nil {
			if cameraSourceNames["EP_Logo"] {
				result.Warnings = append(result.Warnings, "EP_Logo 소스가 이미 존재합니다. 건너뜁니다.")
			} else {
				sceneItemID, logoErr := m.CreateImageSource(cameraScene, "EP_Logo", logoPath[0], true)
				if logoErr != nil {
					result.Warnings = append(result.Warnings, "로고 소스 추가 실패: "+logoErr.Error())
				} else {
					// 우상단 기본 위치 (scale 0.15, margin 30) — 캔버스 해상도 기반
					canvasW, _ := m.GetCanvasSize()
					scale := 0.15
					logoSize := 200.0 * scale
					margin := 30.0
					x := float64(canvasW) - logoSize - margin
					y := margin
					_ = m.SetItemTransform(cameraScene, sceneItemID, x, y, scale, scale)
					result.SourcesCreated = append(result.SourcesCreated, cameraScene+"/EP_Logo")
				}
			}
		}
	}

	result.Success = true
	return result, nil
}

// resolveScene — title → OBS 씬 이름 매핑 (매핑 없으면 false)
func (m *Manager) resolveScene(title string) (string, bool) {
	m.mu.RLock() // UpdateScenesMapping 이 같은 map 을 쓴다 — 락 없이 읽으면 설정 탭에서 매핑을 바꾸는 순간 crash
	defer m.mu.RUnlock()
	if scene, ok := m.config.Scenes[title]; ok {
		return scene, true
	}
	return "", false
}

// connectLoop — 연결 유지 루프 (5초마다 재연결 시도)
func (m *Manager) connectLoop() {
	for {
		select {
		case <-m.stopCh:
			return
		default:
		}

		m.tryConnect()

		// 연결 상태면 끊길 때까지 대기
		m.mu.RLock()
		connected := m.connected
		m.mu.RUnlock()

		if connected {
			// 연결 유지 확인 루프
			for {
				select {
				case <-m.stopCh:
					return
				case <-time.After(5 * time.Second):
				}

				m.mu.RLock()
				c := m.client
				m.mu.RUnlock()
				if c == nil {
					break
				}

				// 연결 상태 확인 (간단한 요청). 응답의 씬으로 currentScene 을 맞춘다 — OBS 에서 손으로 바꾼 씬을 앱이 따라가게
				resp, err := c.Scenes.GetCurrentProgramScene()
				if err == nil && resp.CurrentProgramSceneName != "" {
					m.mu.Lock()
					m.currentScene = resp.CurrentProgramSceneName
					m.mu.Unlock()
				}
				if err != nil {
					log.Printf("[obs] 연결 끊김: %v — 재연결 시도", err)
					m.mu.Lock()
					m.connected = false
					m.client = nil
					m.mu.Unlock()
					break
				}
			}
		}

		select {
		case <-m.stopCh:
			return
		case <-time.After(5 * time.Second):
		}
	}
}

// refreshBrowserSources — 앱이 만든 브라우저 소스(EP_Display·EP_Overlay)를 캐시 없이 다시 불러온다 (OBS 속성 창의 "새로고침" 버튼)
func (m *Manager) refreshBrowserSources(client *goobs.Client) {
	for _, name := range []string{"EP_Display", "EP_Overlay"} {
		params := inputs.NewPressInputPropertiesButtonParams().WithInputName(name).WithPropertyName("refreshnocache")
		if _, err := client.Inputs.PressInputPropertiesButton(params); err != nil {
			log.Printf("[obs] 브라우저 소스 새로고침 실패 (%s): %v", name, err)
			continue
		}
		log.Printf("[obs] 브라우저 소스 새로고침: %s", name)
	}
}

// tryConnect — OBS WebSocket 연결 시도
func (m *Manager) tryConnect() {
	var opts []goobs.Option
	if m.config.Password != "" {
		opts = append(opts, goobs.WithPassword(m.config.Password))
	}
	// 응답 없는 요청이 기본 10초를 기다리며 전환 상태를 붙들지 않게 — 3초 뒤 실패로 돌려 재시도·되돌리기가 돌게 한다
	opts = append(opts, goobs.WithResponseTimeout(3*time.Second))

	// Windows에서 localhost가 [::1](IPv6)로 resolve되어 OBS(IPv4) 연결 실패하는 문제 방지
	host := strings.Replace(m.config.Host, "localhost", "127.0.0.1", 1)
	client, err := goobs.New(host, opts...)
	if err != nil {
		log.Printf("[obs] 연결 실패 (%s): %v", m.config.Host, err)
		return
	}

	// 현재 씬 조회
	resp, err := client.Scenes.GetCurrentProgramScene()
	if err != nil {
		log.Printf("[obs] 씬 조회 실패: %v", err)
		_ = client.Disconnect()
		return
	}

	m.mu.Lock()
	m.client = client
	m.connected = true
	m.currentScene = resp.CurrentProgramSceneName
	hook := m.onConnect
	m.mu.Unlock()

	log.Printf("[obs] OBS 연결 성공 (현재 씬: %s)", resp.CurrentProgramSceneName)

	// OBS 의 브라우저 소스는 OBS 를 다시 켜기 전까지 처음 받은 화면 코드를 그대로 쓴다. 앱을 새 코드로 다시 켰을 때
	// 화면도 같이 새 코드가 되도록, 앱 실행 후 첫 연결에서 한 번만 새로고침한다 (OBS 재연결마다 하지는 않는다)
	m.refreshOnce.Do(func() { go m.refreshBrowserSources(client) })

	if hook != nil {
		go hook()
	}
}
