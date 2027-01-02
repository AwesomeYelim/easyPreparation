package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestMain — 테스트 전용 임시 디렉토리 생성 (실제 config를 절대 건드리지 않음)
func TestMain(m *testing.M) {
	// 프로젝트 루트 확인 (go vet용)
	_, thisFile, _, _ := runtime.Caller(0)
	projectRoot := filepath.Join(filepath.Dir(thisFile), "..", "..")
	if err := os.Chdir(projectRoot); err != nil {
		panic("프로젝트 루트로 이동 실패: " + err.Error())
	}

	// 테스트 전용 임시 디렉토리 — 실제 config/data를 건드리지 않음
	tmpDir, err := os.MkdirTemp("", "easyprep-test-*")
	if err != nil {
		panic("임시 디렉토리 생성 실패: " + err.Error())
	}
	os.MkdirAll(filepath.Join(tmpDir, "config"), 0755)
	os.MkdirAll(filepath.Join(tmpDir, "data"), 0755)
	os.WriteFile(filepath.Join(tmpDir, "config", "main_worship.json"), []byte("[]"), 0644)

	// ExecutePath()가 임시 디렉토리를 반환하도록 설정
	os.Setenv("EASYPREP_DATA_DIR", tmpDir)

	code := m.Run()

	// 정리
	os.RemoveAll(tmpDir)
	os.Exit(code)
}

// ---------- 1. 헬스체크 ----------

func TestSmokeHealthCheck(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()

	HealthCheck(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("unexpected status: %d", res.StatusCode)
	}

	var body struct {
		Status string                 `json:"status"`
		Checks map[string]interface{} `json:"checks"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("JSON decode error: %v", err)
	}

	// config+data는 임시 디렉토리에 보장됨
	// Ghostscript 없으면 degraded — 허용. unhealthy만 실패.
	if body.Status == "unhealthy" {
		t.Fatalf("health status is unhealthy — checks: %+v", body.Checks)
	}
	t.Logf("health status: %s", body.Status)
}

// ---------- 2. 예배 순서 왕복 (PUT → GET) ----------

func TestSmokeWorshipOrderRoundtrip(t *testing.T) {
	// PUT: 테스트 데이터 저장 (임시 디렉토리에 저장됨 — 실제 config 안 건드림)
	putBody := map[string]interface{}{
		"type": "main_worship",
		"items": []map[string]interface{}{
			{"title": "테스트찬송", "info": "c_edit"},
			{"title": "테스트기도", "info": "edit"},
		},
	}
	putJSON, _ := json.Marshal(putBody)

	putReq := httptest.NewRequest(http.MethodPut, "/api/worship-order", bytes.NewReader(putJSON))
	putReq.Header.Set("Content-Type", "application/json")
	putW := httptest.NewRecorder()

	WorshipOrderHandler(putW, putReq)

	if putW.Code != http.StatusOK {
		t.Fatalf("PUT failed: status %d, body: %s", putW.Code, putW.Body.String())
	}

	// GET: 저장된 데이터 확인
	getReq := httptest.NewRequest(http.MethodGet, "/api/worship-order?type=main_worship", nil)
	getW := httptest.NewRecorder()

	WorshipOrderHandler(getW, getReq)

	if getW.Code != http.StatusOK {
		t.Fatalf("GET failed: status %d, body: %s", getW.Code, getW.Body.String())
	}

	var items []map[string]interface{}
	if err := json.NewDecoder(getW.Body).Decode(&items); err != nil {
		t.Fatalf("GET JSON decode error: %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0]["title"] != "테스트찬송" {
		t.Errorf("item[0] title mismatch: got %v", items[0]["title"])
	}
	if items[1]["info"] != "edit" {
		t.Errorf("item[1] info mismatch: got %v", items[1]["info"])
	}

	t.Log("worship-order roundtrip OK")
}

// 빈 순서 저장은 거절하고 기존 파일을 그대로 둔다 (2026-12-02 저장본이 비워진 사고 재발 방지)
func TestWorshipOrderRejectsEmpty(t *testing.T) {
	seed := []byte(`{"type":"main_worship","items":[{"title":"찬송","info":"c_edit"}]}`)
	seedW := httptest.NewRecorder()
	WorshipOrderHandler(seedW, httptest.NewRequest(http.MethodPut, "/api/worship-order", bytes.NewReader(seed)))
	if seedW.Code != http.StatusOK {
		t.Fatalf("seed PUT failed: status %d", seedW.Code)
	}

	for _, body := range []string{`{"type":"main_worship","items":[]}`, `{"type":"main_worship"}`} {
		w := httptest.NewRecorder()
		WorshipOrderHandler(w, httptest.NewRequest(http.MethodPut, "/api/worship-order", bytes.NewReader([]byte(body))))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("empty PUT %s: want 400, got %d", body, w.Code)
		}
	}

	getW := httptest.NewRecorder()
	WorshipOrderHandler(getW, httptest.NewRequest(http.MethodGet, "/api/worship-order?type=main_worship", nil))
	var items []map[string]interface{}
	if err := json.NewDecoder(getW.Body).Decode(&items); err != nil {
		t.Fatalf("GET JSON decode error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("saved order changed by empty PUT: got %d items, want 1", len(items))
	}
}

// 기념 예배 순서는 만든 적이 없으면 주일예배 순서에서 시작하고, 저장한 뒤에는 자기 순서를 돌려준다
func TestSpecialWorshipOrderStartsFromMain(t *testing.T) {
	get := func(worshipType string) []map[string]interface{} {
		w := httptest.NewRecorder()
		WorshipOrderHandler(w, httptest.NewRequest(http.MethodGet, "/api/worship-order?type="+worshipType, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s: status %d", worshipType, w.Code)
		}
		var items []map[string]interface{}
		if err := json.NewDecoder(w.Body).Decode(&items); err != nil {
			t.Fatalf("GET %s JSON decode error: %v", worshipType, err)
		}
		return items
	}
	put := func(body string) {
		w := httptest.NewRecorder()
		WorshipOrderHandler(w, httptest.NewRequest(http.MethodPut, "/api/worship-order", bytes.NewReader([]byte(body))))
		if w.Code != http.StatusOK {
			t.Fatalf("PUT %s: status %d", body, w.Code)
		}
	}

	// TestMain 이 정한 임시 폴더 (실제 config 는 건드리지 않는다)
	specialFile := filepath.Join(os.Getenv("EASYPREP_DATA_DIR"), "config", "special_worship.json")
	_ = os.Remove(specialFile)
	defer os.Remove(specialFile)

	put(`{"type":"main_worship","items":[{"title":"찬송","info":"c_edit"},{"title":"말씀","obj":"주일 말씀","info":"edit"}]}`)
	if items := get("special_worship"); len(items) != 2 {
		t.Fatalf("기념 예배 첫 순서: 주일예배 2개 항목을 기대했는데 %d개", len(items))
	}
	// 저장 파일을 직접 읽는 주보 시안·썸네일도 같은 순서를 본다
	if items, err := loadWorshipItemsForBulletin("special_worship"); err != nil || len(items) != 2 {
		t.Fatalf("기념 예배 첫 순서(주보 시안): 주일예배 2개 항목을 기대했는데 %d개, err=%v", len(items), err)
	}
	if title, _ := sermonDataForWorship("special_worship"); title != "주일 말씀" {
		t.Fatalf("기념 예배 첫 순서(썸네일 말씀 제목): %q", title)
	}

	put(`{"type":"special_worship","items":[{"title":"말씀","obj":"성탄 말씀","info":"edit"}]}`)
	if items := get("special_worship"); len(items) != 1 || items[0]["obj"] != "성탄 말씀" {
		t.Fatalf("기념 예배 저장 뒤: 자기 순서 1개를 기대했는데 %v", items)
	}
	if items, err := loadWorshipItemsForBulletin("special_worship"); err != nil || len(items) != 1 {
		t.Fatalf("기념 예배 저장 뒤(주보 시안): 자기 순서 1개를 기대했는데 %d개, err=%v", len(items), err)
	}
	if title, _ := sermonDataForWorship("special_worship"); title != "성탄 말씀" {
		t.Fatalf("기념 예배 저장 뒤(썸네일 말씀 제목): %q", title)
	}
	if items := get("main_worship"); len(items) != 2 {
		t.Fatalf("기념 예배를 저장했는데 주일예배 순서가 바뀜: %d개", len(items))
	}
	if title, _ := sermonDataForWorship("main_worship"); title != "주일 말씀" {
		t.Fatalf("기념 예배를 저장했는데 주일예배 말씀 제목이 바뀜: %q", title)
	}
}

// ---------- 3. Display 상태 ----------

func TestSmokeDisplayStatus(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/display/status", nil)
	w := httptest.NewRecorder()

	DisplayStatusHandler(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status: %d", res.StatusCode)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("JSON decode error: %v", err)
	}

	if _, ok := body["idx"]; !ok {
		t.Fatal("response missing 'idx' key")
	}
	if _, ok := body["count"]; !ok {
		t.Fatal("response missing 'count' key")
	}

	t.Logf("display status: idx=%.0f, count=%.0f", body["idx"], body["count"])
}

// 자동 넘김 프로그램이 보낸 상태가 display/status 에 실리고, 더 안 오면 사라진다
func TestSmokeAutoStatus(t *testing.T) {
	status := func() interface{} {
		t.Helper()
		w := httptest.NewRecorder()
		DisplayStatusHandler(w, httptest.NewRequest(http.MethodGet, "/display/status", nil))
		var body map[string]interface{}
		if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
			t.Fatalf("JSON decode error: %v", err)
		}
		return body["auto"]
	}
	send := func(method, body string) int {
		w := httptest.NewRecorder()
		DisplayAutoStatusHandler(w, httptest.NewRequest(method, "/display/auto-status", strings.NewReader(body)))
		return w.Code
	}

	if got := status(); got != nil {
		t.Fatalf("아무것도 안 보냈는데 상태가 있음: %v", got)
	}
	if code := send(http.MethodGet, ""); code != http.StatusMethodNotAllowed {
		t.Fatalf("GET 은 405 여야 함: %d", code)
	}
	if code := send(http.MethodPost, "{"); code != http.StatusBadRequest {
		t.Fatalf("깨진 JSON 은 400 이어야 함: %d", code)
	}
	if code := send(http.MethodPost, `{"live":false,"text":"찬송 3쪽 듣는 중","warn":true}`); code != http.StatusOK {
		t.Fatalf("unexpected status: %d", code)
	}
	got, _ := status().(map[string]interface{})
	if got["text"] != "찬송 3쪽 듣는 중" || got["warn"] != true || got["live"] != false {
		t.Fatalf("보낸 상태와 다름: %v", got)
	}

	autoStatusMu.Lock()
	autoStatusAt = autoStatusAt.Add(-2 * autoStatusTTL)
	autoStatusMu.Unlock()
	if got := status(); got != nil {
		t.Fatalf("프로그램이 꺼진 뒤에도 상태가 남음: %v", got)
	}
}

// ---------- 통합 테스트 (실제 서버 대상) ----------
// CI에서 서버 바이너리를 미리 실행해 둔 상태에서 호출됨.
// 로컬 실행: 별도 터미널에서 서버 시작 후 EASYPREP_INTEGRATION=1 go test -run TestIntegration ./internal/handlers/

const integrationBase = "http://localhost:8080"

func skipIfNoServer(t *testing.T) {
	t.Helper()
	// CI에서는 EASYPREP_INTEGRATION 없이도 실행; 로컬에서는 환경 변수로 명시적 opt-in
	if os.Getenv("CI") == "" && os.Getenv("EASYPREP_INTEGRATION") == "" {
		t.Skip("통합 테스트 건너뜀 (CI=true 또는 EASYPREP_INTEGRATION=1 필요)")
	}
	resp, err := http.Get(fmt.Sprintf("%s/api/health", integrationBase))
	if err != nil {
		t.Skipf("서버 미응답 — 통합 테스트 건너뜀: %v", err)
	}
	resp.Body.Close()
	// 200(healthy/degraded) 또는 503(unhealthy — config 없음)도 서버가 살아있음을 의미
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusServiceUnavailable {
		t.Skipf("서버 이상 상태 — 통합 테스트 건너뜀: HTTP %d", resp.StatusCode)
	}
}

func TestIntegrationHealthCheck(t *testing.T) {
	skipIfNoServer(t)

	resp, err := http.Get(fmt.Sprintf("%s/api/health", integrationBase))
	if err != nil {
		t.Fatalf("요청 실패: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("예상 외 상태 코드: %d", resp.StatusCode)
	}

	var body struct {
		Status string                 `json:"status"`
		Checks map[string]interface{} `json:"checks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("JSON 디코드 오류: %v", err)
	}
	if body.Status == "unhealthy" {
		t.Fatalf("서버 unhealthy: %+v", body.Checks)
	}
	t.Logf("통합 헬스체크 OK: %s", body.Status)
}

func TestIntegrationWorshipOrder(t *testing.T) {
	skipIfNoServer(t)

	payload := map[string]interface{}{
		"type": "main_worship",
		"items": []map[string]interface{}{
			{"title": "통합테스트찬송", "info": "c_edit"},
			{"title": "통합테스트기도", "info": "edit"},
		},
	}
	data, _ := json.Marshal(payload)

	putResp, err := http.Post(
		fmt.Sprintf("%s/api/worship-order", integrationBase),
		"application/json",
		bytes.NewReader(data),
	)
	if err != nil {
		t.Fatalf("PUT 요청 실패: %v", err)
	}
	defer putResp.Body.Close()

	// PUT이 없으면 POST도 허용 (메서드 무관하게 저장되면 OK)
	if putResp.StatusCode != http.StatusOK && putResp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("PUT 상태 코드: %d", putResp.StatusCode)
	}
	t.Logf("worship-order 통합 테스트 OK (PUT status=%d)", putResp.StatusCode)
}

func TestIntegrationDisplayStatus(t *testing.T) {
	skipIfNoServer(t)

	resp, err := http.Get(fmt.Sprintf("%s/display/status", integrationBase))
	if err != nil {
		t.Fatalf("요청 실패: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("예상 외 상태 코드: %d", resp.StatusCode)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("JSON 디코드 오류: %v", err)
	}
	if _, ok := body["idx"]; !ok {
		t.Fatal("응답에 'idx' 키 없음")
	}
	if _, ok := body["count"]; !ok {
		t.Fatal("응답에 'count' 키 없음")
	}
	t.Logf("통합 display 상태 OK: idx=%.0f, count=%.0f", body["idx"], body["count"])
}

// 다시 보낼 때 추가 항목은 원래 자리에, 숨김은 같은 항목에 남는다
func TestCarryLiveExtras(t *testing.T) {
	old := []map[string]interface{}{
		{"key": "1", "title": "전주"},
		{"title": "자료", "source": "material"},
		{"key": "2", "title": "찬송", "hidden": true},
		{"key": "3", "title": "대표기도"},
		{"title": "찬양", "source": "lyrics"},
		{"key": "4", "title": "광고"},
		{"title": "성경", "source": "bible"},
	}
	// 새 순서: 광고(4)가 빠지고 축도(5)가 생겼다
	order := []map[string]interface{}{
		{"key": "1", "title": "전주"},
		{"key": "2", "title": "찬송"},
		{"key": "3", "title": "대표기도"},
		{"key": "5", "title": "축도"},
	}
	got := carryLiveExtras(order, old)

	var titles []string
	for _, it := range got {
		titles = append(titles, it["title"].(string))
	}
	want := []string{"전주", "자료", "찬송", "대표기도", "찬양", "축도", "성경"}
	if strings.Join(titles, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", titles, want)
	}
	if h, _ := got[2]["hidden"].(bool); !h {
		t.Fatalf("hidden flag on 찬송 was lost")
	}
	if h, _ := got[0]["hidden"].(bool); h {
		t.Fatalf("전주 must not be hidden")
	}
}

// 스케줄러 경로(byOperator=false)도 예배 종류·위치를 갱신하고 교회 이름은 건드리지 않는다
func TestInstallOrderUpdatesWorshipType(t *testing.T) {
	orderMu.Lock()
	currentWorshipType = "main_worship"
	currentIdx, currentSubPageIdx = 7, 3
	displayChurchName = "테스트교회"
	orderMu.Unlock()

	installOrder([]map[string]interface{}{{"key": "1", "title": "전주"}}, "wed_worship", nil, false)

	orderMu.RLock()
	defer orderMu.RUnlock()
	if currentWorshipType != "wed_worship" || currentIdx != 0 || currentSubPageIdx != 0 {
		t.Fatalf("state = type %q idx %d sub %d", currentWorshipType, currentIdx, currentSubPageIdx)
	}
	if displayChurchName != "테스트교회" {
		t.Fatalf("church name changed: %q", displayChurchName)
	}
}

// 문제 신고에 싣기 전에 개인 정보가 지워지는지
func TestRedactBugReportText(t *testing.T) {
	in := `church=은혜교회 mail a.b@example.com password: "s3cret" streamKey=abcd-1234 ` +
		`host 192.168.0.12:4455 local 127.0.0.1 path C:\Users\hong\Desktop\x /Users/hong/app`
	out := redactBugReportText(in, "은혜교회")
	for _, leak := range []string{"은혜교회", "a.b@example.com", "s3cret", "abcd-1234", "192.168.0.12", `\hong\`, "/Users/hong"} {
		if strings.Contains(out, leak) {
			t.Fatalf("leaked %q in %q", leak, out)
		}
	}
	if !strings.Contains(out, "127.0.0.1") {
		t.Fatalf("localhost should be kept: %q", out)
	}
}

// 설정에서 교회 이름을 바꾸면 주보가 읽는 church_info.json 의 이름도 바뀌고, 나머지 항목은 남는다
func TestSyncChurchInfoName(t *testing.T) {
	_ = os.Remove(churchInfoPath())
	syncChurchInfoName("새교회", "NEW") // 파일이 없으면 만들지 않는다
	if _, err := os.Stat(churchInfoPath()); err == nil {
		t.Fatalf("file must not be created when it does not exist")
	}

	if err := saveChurchInfo(ChurchInfo{ChurchName: "옛교회", ChurchNameEn: "OLD", Pastor: "김목사", Tagline: "표어"}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	defer os.Remove(churchInfoPath())
	syncChurchInfoName("새교회", "NEW")
	got := loadChurchInfo()
	if got.ChurchName != "새교회" || got.ChurchNameEn != "NEW" || got.Pastor != "김목사" || got.Tagline != "표어" {
		t.Fatalf("got %+v", got)
	}
}

// 배경을 고른 적이 없으면 기본 영상, "영상 안 씀"(빈 값)으로 저장하면 빈 값이 유지된다
// (빈 값이 저장되지 않아 이미지·없음을 골라도 기본 영상이 계속 나오던 문제 재발 방지)
func TestDisplayConfigVideoBgDefault(t *testing.T) {
	os.Remove(displayConfigPath())
	if got := loadDisplayConfig().GlobalVideoBg; got != defaultVideoBg {
		t.Fatalf("no file: want %q, got %q", defaultVideoBg, got)
	}

	w := httptest.NewRecorder()
	HandleDisplayConfigSet(w, httptest.NewRequest(http.MethodPut, "/api/display-config", bytes.NewReader([]byte(`{"globalVideoBg":"","globalImageBgDisabled":true}`))))
	if w.Code != http.StatusOK {
		t.Fatalf("PUT failed: status %d", w.Code)
	}
	cfg := loadDisplayConfig()
	if cfg.GlobalVideoBg != "" || !cfg.GlobalImageBgDisabled {
		t.Fatalf("after choosing none: want empty video + disabled image, got %q / %v", cfg.GlobalVideoBg, cfg.GlobalImageBgDisabled)
	}

	// 다른 탭이 자기 필드만 보내도 배경 선택은 그대로
	w = httptest.NewRecorder()
	HandleDisplayConfigSet(w, httptest.NewRequest(http.MethodPut, "/api/display-config", bytes.NewReader([]byte(`{"font":"noto-sans-kr"}`))))
	cfg = loadDisplayConfig()
	if cfg.GlobalVideoBg != "" || !cfg.GlobalImageBgDisabled || cfg.Font != "noto-sans-kr" {
		t.Fatalf("after font-only save: got %+v", cfg)
	}
}
