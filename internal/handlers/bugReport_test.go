package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"easyPreparation_1.0/internal/license"
	"easyPreparation_1.0/internal/path"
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

// 문제 신고: 미리보기는 저장하지 않고, 서버가 없으면 파일로 남겼다가 서버가 생기면 다시 보낸다
func TestBugReportFlow(t *testing.T) {
	root := path.ExecutePath("easyPreparation") // TestMain 이 임시 폴더로 지정
	_ = os.RemoveAll(bugReportDir())
	_ = os.Remove(filepath.Join(root, "config", "license.json"))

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

	// 3) 라이선스 서버가 없으면 저장만 하고 sent=false
	code, out = postBugReport(t, "", `{"message":"첫 번째 신고"}`)
	if code != http.StatusOK || out["sent"] != false {
		t.Fatalf("offline send: code %d, body %v", code, out)
	}
	if n := len(bugReportFiles(t, ".pending.json")); n != 1 {
		t.Fatalf("want 1 pending file, got %d", n)
	}

	// 4) 서버가 생기면 밀린 신고를 다시 보낸다
	var received []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got BugReport
		_ = json.NewDecoder(r.Body).Decode(&got)
		received = append(received, r.URL.Path+" "+got.Message)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"issue":1}`))
	}))
	defer srv.Close()
	_ = os.WriteFile(filepath.Join(root, "config", "license.json"), []byte(`{"server_url":"`+srv.URL+`"}`), 0644)
	license.LoadServerConfig(filepath.Join(root, "config"))
	defer os.Remove(filepath.Join(root, "config", "license.json"))

	RetryPendingBugReports()
	if len(received) != 1 || received[0] != "/api/bug-report 첫 번째 신고" {
		t.Fatalf("retry: received %v", received)
	}
	if len(bugReportFiles(t, ".pending.json")) != 0 || len(bugReportFiles(t, ".sent.json")) != 1 {
		t.Fatalf("retry: pending %v sent %v", bugReportFiles(t, ".pending.json"), bugReportFiles(t, ".sent.json"))
	}
}
