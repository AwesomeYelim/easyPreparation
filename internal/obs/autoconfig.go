package obs

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type wsConfig struct {
	AlertsEnabled  bool   `json:"alerts_enabled"`
	AuthRequired   bool   `json:"auth_required"`
	FirstLoad      bool   `json:"first_load"`
	ServerEnabled  bool   `json:"server_enabled"`
	ServerPassword string `json:"server_password"`
	ServerPort     int    `json:"server_port"`
}

// obsWebSocketConfigPath — OS별 OBS WebSocket 설정 파일 경로
// os.UserConfigDir: Windows %APPDATA%, macOS ~/Library/Application Support, Linux ~/.config
func obsWebSocketConfigPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		return "", fmt.Errorf("설정 디렉토리를 찾을 수 없습니다: %v", err)
	}
	return filepath.Join(base, "obs-studio", "plugin_config", "obs-websocket", "config.json"), nil
}

// AutoConfigureWebSocket — OBS WebSocket 서버 활성화 + 비밀번호 동기화
// OBS 가 꺼져 있을 때 호출한다 (StopOBS → 이 함수 → StartOBS). 켜져 있으면 OBS 가 종료하면서 덮어쓴다.
func AutoConfigureWebSocket(password string) error {
	cfgPath, err := obsWebSocketConfigPath()
	if err != nil {
		return err
	}

	var cfg wsConfig
	data, err := os.ReadFile(cfgPath)
	if err == nil {
		_ = json.Unmarshal(data, &cfg)
	}

	if cfg.ServerPort == 0 {
		cfg.ServerPort = 4455
	}
	cfg.ServerEnabled = true
	cfg.AuthRequired = password != ""
	if password != "" {
		cfg.ServerPassword = password
	}

	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("설정 직렬화 실패: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0755); err != nil {
		return fmt.Errorf("디렉토리 생성 실패: %w", err)
	}
	if err := os.WriteFile(cfgPath, out, 0644); err != nil {
		return fmt.Errorf("설정 파일 저장 실패: %w", err)
	}
	return nil
}

// StopOBS — 실행 중인 OBS 를 정상 종료한다. 강제 종료하지 않는다.
// OBS 는 종료할 때 WebSocket 설정 파일을 자기 값으로 덮어쓰므로, 설정 파일은 종료가 끝난 뒤에 고쳐야 한다.
// 방송·녹화 중이면 OBS 가 종료 확인 창을 띄우고 닫히지 않는다 — 그때는 에러를 돌려준다.
func StopOBS() error {
	switch runtime.GOOS {
	case "windows":
		return stopOBSWindows()
	case "darwin":
		_ = exec.Command("osascript", "-e", `quit app "OBS"`).Run()
	default:
		_ = exec.Command("pkill", "-f", "obs").Run()
	}
	time.Sleep(1500 * time.Millisecond)
	return nil
}

// StartOBS — OBS 실행
func StartOBS() error {
	switch runtime.GOOS {
	case "windows":
		return startOBSWindows()
	case "darwin":
		return exec.Command("open", "-a", "OBS").Start()
	default:
		return exec.Command("obs").Start()
	}
}

func obsRunningWindows() bool {
	for _, name := range []string{"obs64.exe", "obs32.exe"} {
		out, _ := exec.Command("tasklist", "/FI", "IMAGENAME eq "+name, "/NH").Output()
		if strings.Contains(string(out), name) {
			return true
		}
	}
	return false
}

func stopOBSWindows() error {
	if !obsRunningWindows() {
		return nil
	}
	// /F 없이 — 창 닫기 요청(정상 종료)
	_ = exec.Command("taskkill", "/IM", "obs64.exe").Run()
	_ = exec.Command("taskkill", "/IM", "obs32.exe").Run()
	for i := 0; i < 20; i++ {
		time.Sleep(500 * time.Millisecond)
		if !obsRunningWindows() {
			return nil
		}
	}
	return fmt.Errorf("OBS 가 닫히지 않았습니다 (방송·녹화 중이면 종료 확인 창이 떠 있습니다). OBS 를 직접 종료한 뒤 다시 눌러 주세요")
}

func startOBSWindows() error {
	// 일반적인 OBS 설치 경로 탐색
	candidates := []string{
		`C:\Program Files\obs-studio\bin\64bit\obs64.exe`,
		`C:\Program Files (x86)\obs-studio\bin\64bit\obs64.exe`,
		filepath.Join(os.Getenv("LOCALAPPDATA"), `Programs\obs-studio\bin\64bit\obs64.exe`),
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			// --disable-shutdown-check: "비정상 종료 — 안전 모드?" 창이 떠서 멈추는 것을 막는다
			cmd := exec.Command(p, "--disable-shutdown-check")
			cmd.Dir = filepath.Dir(p)
			return cmd.Start()
		}
	}
	return fmt.Errorf("OBS 실행 파일을 찾을 수 없습니다 (수동으로 시작해주세요)")
}
