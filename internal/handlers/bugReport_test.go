package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func postBugReport(t *testing.T, query, body string) (int, map[string]interface{}) {
	t.Helper()
	w := httptest.NewRecorder()
	BugReportHandler(w, httptest.NewRequest(http.MethodPost, "/api/bug-report"+query, bytes.NewReader([]byte(body))))
	var out map[string]interface{}
	_ = json.NewDecoder(w.Body).Decode(&out)
	return w.Code, out
}

func bugReportFiles(t *testing.T, suffix string) []string {
	t.Helper()
	entries, _ := os.ReadDir(bugReportDir())
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), suffix) {
			names = append(names, e.Name())
		}
	}
	return names
}

// 문제 신고(앱 쪽): 미리보기는 저장하지 않고, 접수 서버에 못 닿으면 파일로 남겼다가 닿으면 다시 보낸다
func TestBugReportFlow(t *testing.T) {
	_ = os.RemoveAll(bugReportDir())
	t.Setenv("EP_REPORT_URL", "http://127.0.0.1:1/unreachable") // 접수 서버에 닿지 않는 상태

	// 1) 미리보기 — 내용만 돌려주고 파일은 만들지 않는다
	code, out := postBugReport(t, "?preview=1", `{"message":"안 넘어가요 a@b.com","page":"/bulletin/"}`)
	report, _ := out["report"].(map[string]interface{})
	if code != http.StatusOK || report == nil {
		t.Fatalf("preview: code %d, body %v", code, out)
	}
	if msg, _ := report["message"].(string); strings.Contains(msg, "a@b.com") {
		t.Fatalf("preview message not redacted: %q", msg)
	}
	if len(bugReportFiles(t, ".json")) != 0 {
		t.Fatalf("preview must not save a file")
	}

	// 2) 빈 메시지는 거절
	if code, _ := postBugReport(t, "", `{"message":"   "}`); code != http.StatusBadRequest {
		t.Fatalf("empty message: want 400, got %d", code)
	}

	// 3) 접수 서버에 못 닿으면 저장만 하고 sent=false
	code, out = postBugReport(t, "", `{"message":"첫 번째 신고"}`)
	if code != http.StatusOK || out["sent"] != false {
		t.Fatalf("offline send: code %d, body %v", code, out)
	}
	if n := len(bugReportFiles(t, ".pending.json")); n != 1 {
		t.Fatalf("want 1 pending file, got %d", n)
	}

	// 4) 접수 서버에 닿으면 밀린 신고를 다시 보낸다
	var received []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got BugReport
		_ = json.NewDecoder(r.Body).Decode(&got)
		received = append(received, r.URL.Path+" "+got.Message)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"issue":1}`))
	}))
	defer srv.Close()
	t.Setenv("EP_REPORT_URL", srv.URL+"/api/bug-report/intake")

	RetryPendingBugReports()
	if len(received) != 1 || received[0] != "/api/bug-report/intake 첫 번째 신고" {
		t.Fatalf("retry: received %v", received)
	}
	if len(bugReportFiles(t, ".pending.json")) != 0 || len(bugReportFiles(t, ".sent.json")) != 1 {
		t.Fatalf("retry: pending %v sent %v", bugReportFiles(t, ".pending.json"), bugReportFiles(t, ".sent.json"))
	}
}

func postIntake(body string) (int, map[string]interface{}) {
	w := httptest.NewRecorder()
	BugReportIntakeHandler(w, httptest.NewRequest(http.MethodPost, "/api/bug-report/intake", bytes.NewReader([]byte(body))))
	var out map[string]interface{}
	_ = json.NewDecoder(w.Body).Decode(&out)
	return w.Code, out
}

// 접수 서버 쪽: 설정이 없으면 503, 있으면 GitHub 이슈를 만들고, 기기당 하루 횟수를 넘으면 429
func TestBugReportIntake(t *testing.T) {
	report := `{"id":"t1","message":"다음 버튼이 안 돼요","os":"darwin","arch":"arm64","version":"1.6.0","deviceId":"dev-intake-test","log":"line1\nline2"}`

	t.Setenv("EP_REPORT_GITHUB_TOKEN", "")
	t.Setenv("EP_REPORT_REPO", "")
	if code, _ := postIntake(report); code != http.StatusServiceUnavailable {
		t.Fatalf("not configured: want 503, got %d", code)
	}

	var gotPath, gotAuth string
	var gotIssue struct {
		Title  string   `json:"title"`
		Body   string   `json:"body"`
		Labels []string `json:"labels"`
	}
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotAuth = r.URL.Path, r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&gotIssue)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"number":42}`))
	}))
	defer gh.Close()
	oldBase := githubAPIBase
	githubAPIBase = gh.URL
	defer func() { githubAPIBase = oldBase }()
	t.Setenv("EP_REPORT_GITHUB_TOKEN", "tok")
	t.Setenv("EP_REPORT_REPO", "owner/reports")

	code, out := postIntake(report)
	if code != http.StatusOK || out["issue"] != float64(42) {
		t.Fatalf("intake: code %d, body %v", code, out)
	}
	if gotPath != "/repos/owner/reports/issues" || gotAuth != "Bearer tok" {
		t.Fatalf("github call: path %q auth %q", gotPath, gotAuth)
	}
	if strings.Join(gotIssue.Labels, ",") != "bug-report,os:mac" || !strings.HasPrefix(gotIssue.Title, "[darwin] 다음 버튼이") {
		t.Fatalf("issue: title %q labels %v", gotIssue.Title, gotIssue.Labels)
	}
	if !strings.Contains(gotIssue.Body, "line2") || !strings.Contains(gotIssue.Body, "1.6.0") {
		t.Fatalf("issue body misses log or version")
	}

	if code, _ := postIntake(`{"message":""}`); code != http.StatusBadRequest {
		t.Fatalf("empty message: want 400, got %d", code)
	}

	// 같은 기기에서 하루 한도까지는 받고, 넘으면 429
	for i := 1; i < bugReportDailyLimit; i++ {
		if code, _ := postIntake(report); code != http.StatusOK {
			t.Fatalf("report %d: want 200, got %d", i+1, code)
		}
	}
	if code, _ := postIntake(report); code != http.StatusTooManyRequests {
		t.Fatalf("over limit: want 429, got %d", code)
	}
}
