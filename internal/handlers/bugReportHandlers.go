package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"easyPreparation_1.0/internal/httpx"
	"easyPreparation_1.0/internal/license"
	"easyPreparation_1.0/internal/obs"
	"easyPreparation_1.0/internal/path"
	"easyPreparation_1.0/internal/version"
)

// 문제 신고 — 사용자는 한 줄만 적고, 원인을 찾는 데 필요한 것(버전·OS·상태·최근 로그)은 앱이 붙인다.
// 신고는 먼저 data/bug-reports/ 에 저장하고, 라이선스 서버(config/license.json 의 server_url)로 보낸다.
// 서버 주소가 없거나 보내기에 실패하면 파일에 남겨 두었다가 다음 신고·다음 실행 때 다시 보낸다.

const (
	bugReportLogLines   = 200
	bugReportMaxMessage = 500
	bugReportMaxLogSize = 60 * 1024 // 라이선스 서버가 받는 로그 크기 상한과 같다
)

// BugReport — 앱 ↔ 라이선스 서버(POST /api/bug-report)가 주고받는 형식
type BugReport struct {
	ID          string         `json:"id"`          // 신고 시각 기반 ID (파일 이름과 같음)
	Message     string         `json:"message"`     // 사용자가 적은 한 줄
	ClientError string         `json:"clientError"` // 화면에서 마지막으로 난 오류 (없으면 빈 값)
	Page        string         `json:"page"`        // 신고할 때 보던 화면 경로
	Version     string         `json:"version"`
	Commit      string         `json:"commit"`
	OS          string         `json:"os"`   // windows | darwin | linux
	Arch        string         `json:"arch"` // amd64 | arm64
	Mode        string         `json:"mode"` // dev | release
	Plan        string         `json:"plan"`
	DeviceID    string         `json:"deviceId"`
	State       map[string]any `json:"state"` // 순서 개수·위치·OBS·방송 상태
	Log         string         `json:"log"`   // 오늘 로그의 마지막 200줄 (개인 정보 지움)
	CreatedAt   string         `json:"createdAt"`
}

var (
	bugReportMu    sync.Mutex
	reEmail        = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	reSecretKV     = regexp.MustCompile(`(?i)(password|passwd|secret|token|api[_-]?key|stream[_-]?key|licenseKey|signature)("?\s*[:=]\s*"?)[^\s",}]+`)
	reIPv4         = regexp.MustCompile(`\b(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})\b`)
	reWindowsUser  = regexp.MustCompile(`(?i)([A-Z]:\\Users\\)[^\\\s"]+`)
	reUnixUserHome = regexp.MustCompile(`(/Users/|/home/)[^/\s"]+`)
)

// redactBugReportText — 신고에 실어 보내기 전에 개인 정보를 지운다 (교회 이름·이메일·비밀값·IP·사용자 폴더)
func redactBugReportText(s string, churchName string) string {
	if name := strings.TrimSpace(churchName); name != "" {
		s = strings.ReplaceAll(s, name, "[church]")
	}
	s = reSecretKV.ReplaceAllString(s, "${1}${2}[redacted]")
	s = reEmail.ReplaceAllString(s, "[email]")
	s = reIPv4.ReplaceAllStringFunc(s, func(ip string) string {
		if ip == "127.0.0.1" || ip == "0.0.0.0" {
			return ip
		}
		return "[ip]"
	})
	s = reWindowsUser.ReplaceAllString(s, "${1}[user]")
	s = reUnixUserHome.ReplaceAllString(s, "${1}[user]")
	return s
}

// tailLogLines — 오늘 로그 파일의 마지막 n줄
func tailLogLines(n int) string {
	logPath := filepath.Join(path.ExecutePath("easyPreparation"), "logs", "app_"+time.Now().Format("2006-01-02")+".log")
	data, err := os.ReadFile(logPath)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func bugReportDir() string {
	return filepath.Join(path.ExecutePath("easyPreparation"), "data", "bug-reports")
}

// buildBugReport — 신고 내용 조립 (보내기 전 미리보기와 실제 전송이 같이 쓴다)
func buildBugReport(message, clientError, page string) BugReport {
	info := version.Get()

	orderMu.RLock()
	church := displayChurchName
	state := map[string]any{
		"orderCount":  len(currentOrder),
		"idx":         currentIdx,
		"subPageIdx":  currentSubPageIdx,
		"worshipType": currentWorshipType,
	}
	orderMu.RUnlock()
	state["obsConnected"] = obs.Get().GetStatus().Connected
	state["streamActive"] = obs.Get().GetStreamStatus().Active

	mode := "release"
	if os.Getenv("EASYPREP_DEV") == "true" {
		mode = "dev"
	}

	logText := redactBugReportText(tailLogLines(bugReportLogLines), church)
	if len(logText) > bugReportMaxLogSize {
		logText = logText[len(logText)-bugReportMaxLogSize:]
	}
	if len([]rune(message)) > bugReportMaxMessage {
		message = string([]rune(message)[:bugReportMaxMessage])
	}

	now := time.Now()
	return BugReport{
		ID:          now.Format("20060102-150405"),
		Message:     redactBugReportText(strings.TrimSpace(message), church),
		ClientError: redactBugReportText(clientError, church),
		Page:        page,
		Version:     info.Version,
		Commit:      info.Commit,
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		Mode:        mode,
		Plan:        string(license.Get().GetPlan()),
		DeviceID:    license.Get().GetDeviceID(),
		State:       state,
		Log:         logText,
		CreatedAt:   now.Format(time.RFC3339),
	}
}

// sendBugReport — 라이선스 서버로 전송. 서버 주소가 없으면 에러.
func sendBugReport(report BugReport) error {
	cfg := license.GetServerConfig()
	if cfg == nil || cfg.ServerURL == "" {
		return fmt.Errorf("license server is not configured")
	}
	body, err := json.Marshal(report)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Post(strings.TrimRight(cfg.ServerURL, "/")+"/api/bug-report", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("license server returned HTTP %d", resp.StatusCode)
	}
	return nil
}

// RetryPendingBugReports — 보내지 못하고 남아 있는 신고를 다시 보낸다 (실행 직후와 새 신고 뒤에 호출)
func RetryPendingBugReports() {
	bugReportMu.Lock()
	defer bugReportMu.Unlock()

	entries, err := os.ReadDir(bugReportDir())
	if err != nil {
		return
	}
	var pending []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".pending.json") {
			pending = append(pending, e.Name())
		}
	}
	sort.Strings(pending)
	for _, name := range pending {
		full := filepath.Join(bugReportDir(), name)
		data, err := os.ReadFile(full)
		if err != nil {
			continue
		}
		var report BugReport
		if err := json.Unmarshal(data, &report); err != nil {
			continue
		}
		if err := sendBugReport(report); err != nil {
			log.Printf("[bug-report] retry failed, kept for later: %s (%v)", name, err)
			return // 서버에 닿지 않으면 나머지도 다음 기회에
		}
		_ = os.Rename(full, strings.TrimSuffix(full, ".pending.json")+".sent.json")
		log.Printf("[bug-report] sent pending report: %s", report.ID)
	}
}

// BugReportHandler — POST /api/bug-report
// body: {message, clientError, page}. ?preview=1 이면 보내지 않고 보낼 내용만 돌려준다.
func BugReportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		httpx.Error(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	var body struct {
		Message     string `json:"message"`
		ClientError string `json:"clientError"`
		Page        string `json:"page"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	report := buildBugReport(body.Message, body.ClientError, body.Page)

	w.Header().Set("Content-Type", "application/json")
	if r.URL.Query().Get("preview") == "1" {
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "report": report})
		return
	}
	if report.Message == "" {
		httpx.Error(w, http.StatusBadRequest, "Message is required")
		return
	}

	// 먼저 파일로 남긴다 — 전송이 실패해도 신고는 잃지 않는다
	if err := os.MkdirAll(bugReportDir(), 0755); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Failed to save report")
		return
	}
	data, _ := json.MarshalIndent(report, "", "  ")
	pendingPath := filepath.Join(bugReportDir(), report.ID+".pending.json")
	if err := os.WriteFile(pendingPath, data, 0644); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Failed to save report")
		return
	}
	log.Printf("[bug-report] saved: %s", report.ID)

	sent := false
	if err := sendBugReport(report); err != nil {
		log.Printf("[bug-report] send failed, kept for later: %v", err)
	} else {
		sent = true
		_ = os.Rename(pendingPath, filepath.Join(bugReportDir(), report.ID+".sent.json"))
		go RetryPendingBugReports() // 닿는 김에 밀린 것도 보낸다
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "sent": sent, "id": report.ID})
}
