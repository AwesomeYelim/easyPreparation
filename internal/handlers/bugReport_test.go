package handlers

import (
	"bytes"
	"encoding/base64"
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

// 그림 붙인 신고: 앱은 형식·장수를 확인하고, 접수 서버는 그림을 저장소에 올린 뒤 이슈 본문에 넣는다
func TestBugReportImages(t *testing.T) {
	jpeg := base64.StdEncoding.EncodeToString([]byte{0xFF, 0xD8, 0xFF, 0xE0, 1, 2, 3})
	gif := base64.StdEncoding.EncodeToString([]byte("GIF89a...."))

	// 앱 쪽: 미리보기는 그림 데이터 대신 장수만
	code, out := postBugReport(t, "?preview=1", `{"message":"그림 신고","images":["`+jpeg+`"]}`)
	report, _ := out["report"].(map[string]interface{})
	if code != http.StatusOK || out["images"] != float64(1) || report == nil || report["images"] != nil {
		t.Fatalf("preview: code %d, body %v", code, out)
	}
	// 형식이 다르거나, 너무 크거나, 너무 많으면 거절
	big := strings.Repeat("A", bugReportMaxImageB64+4)
	for name, imgs := range map[string]string{
		"gif":    `["` + gif + `"]`,
		"big":    `["` + big + `"]`,
		"many":   `["` + jpeg + `","` + jpeg + `","` + jpeg + `","` + jpeg + `"]`,
		"notb64": `["@@@"]`,
	} {
		if code, _ := postBugReport(t, "?preview=1", `{"message":"x","images":`+imgs+`}`); code != http.StatusBadRequest {
			t.Fatalf("%s: want 400, got %d", name, code)
		}
	}

	// 접수 서버 쪽: 첫 그림은 올라가고 둘째는 실패 → 이슈는 만들고 실패 장수를 적는다
	var puts []string
	var issueBody string
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPut:
			puts = append(puts, r.URL.Path)
			if strings.HasSuffix(r.URL.Path, "/2.jpg") {
				w.WriteHeader(http.StatusUnprocessableEntity)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"content":{"html_url":"https://github.com/owner/reports/blob/main` + strings.TrimPrefix(r.URL.Path, "/repos/owner/reports/contents") + `"}}`))
		default:
			var issue struct {
				Body string `json:"body"`
			}
			_ = json.NewDecoder(r.Body).Decode(&issue)
			issueBody = issue.Body
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"number":7}`))
		}
	}))
	defer gh.Close()
	oldBase := githubAPIBase
	githubAPIBase = gh.URL
	defer func() { githubAPIBase = oldBase }()
	t.Setenv("EP_REPORT_GITHUB_TOKEN", "tok")
	t.Setenv("EP_REPORT_REPO", "owner/reports")

	code, out = postIntake(`{"id":"../../x","message":"그림 신고","os":"windows","deviceId":"dev-img-test","images":["` + jpeg + `","` + jpeg + `"]}`)
	if code != http.StatusOK || out["issue"] != float64(7) {
		t.Fatalf("intake: code %d, body %v", code, out)
	}
	if len(puts) != 2 || strings.Contains(puts[0], "..") || !strings.HasPrefix(puts[0], "/repos/owner/reports/contents/attachments/") {
		t.Fatalf("uploads: %v", puts)
	}
	if !strings.Contains(issueBody, "/1.jpg?raw=true)") || !strings.Contains(issueBody, "그림 1장 올리기 실패") {
		t.Fatalf("issue body: %s", issueBody)
	}

	// 그림이 형식에 안 맞으면 접수 서버도 거절
	if code, _ := postIntake(`{"message":"x","deviceId":"dev-img-test","images":["` + gif + `"]}`); code != http.StatusBadRequest {
		t.Fatalf("intake gif: want 400, got %d", code)
	}
}
