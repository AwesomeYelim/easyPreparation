package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"easyPreparation_1.0/internal/types"
)

// recordingMux — 등록되는 경로를 기록하면서 실제 mux 에 넘긴다
type recordingMux struct {
	*http.ServeMux
	patterns []string
}

func (m *recordingMux) Handle(pattern string, handler http.Handler) {
	m.patterns = append(m.patterns, pattern)
	m.ServeMux.Handle(pattern, handler)
}

func (m *recordingMux) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	m.patterns = append(m.patterns, pattern)
	m.ServeMux.HandleFunc(pattern, handler)
}

// corsExempt — CORS 미들웨어로 감싸지 않는 경로와, 그 경로가 OPTIONS 에 돌려주는 상태 코드.
// 화면(개발 모드 :3000)이 fetch 로 부르지 않는 것만 여기에 둔다: 주소창·<script>·서비스 워커·OAuth 리디렉트·다른 서버가 부르는 것
var corsExempt = map[string]int{
	"/ws":                    http.StatusBadRequest,       // WebSocket 업그레이드 요청이 아님
	"/mobile/manifest.json":  http.StatusOK,               // PWA 부속 파일
	"/mobile/sw.js":          http.StatusOK,               // PWA 부속 파일
	"/mobile/icon-192.svg":   http.StatusOK,               // PWA 부속 파일
	"/mobile":                http.StatusFound,            // 개발 모드: Next dev(:3000)로 넘김
	"/display/sw.js":         http.StatusOK,               // 서비스 워커
	"/display/bulletin-js/":  http.StatusOK,               // 주보 시안 <script src> — 핸들러가 OPTIONS 에 직접 답한다
	"/api/bug-report/intake": http.StatusMethodNotAllowed, // 접수 서버용 (앱이 서버에서 서버로 보냄)
	"/api/youtube/callback":  http.StatusBadRequest,       // 구글이 브라우저를 되돌려 보내는 주소
}

// TestRoutesAnswerPreflight — 모든 라우트에 OPTIONS(preflight)를 보내 본다.
// 개발 모드에서는 화면(:3000)이 서버(:8080)를 다른 출처로 부르므로, CORS 로 감싸지 않은 라우트는 운영판에서만 동작한다.
// 감싼 라우트는 미들웨어가 핸들러보다 먼저 200 으로 답해야 하고(핸들러 안에서 OPTIONS 를 따로 처리할 필요가 없다),
// 감싸지 않는 라우트는 corsExempt 에 이유와 함께 적혀 있어야 한다
func TestRoutesAnswerPreflight(t *testing.T) {
	const origin = "http://localhost:3000"
	mux := &recordingMux{ServeMux: http.NewServeMux()}
	registerRoutes(mux, make(chan types.DataEnvelope, 1))

	seen := map[string]bool{}
	for _, pattern := range mux.patterns {
		seen[pattern] = true
		target := pattern
		if strings.HasSuffix(pattern, "/") && pattern != "/" {
			target += "x" // 하위 경로를 받는 라우트
		}
		req := httptest.NewRequest(http.MethodOptions, target, nil)
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		h := rec.Header()
		if testing.Verbose() { // -v 로 돌리면 라우트마다 응답을 찍는다 — 고치기 전후를 통째로 비교할 때 쓴다
			t.Logf("OPTIONS %-36s %d allow-origin=%q methods=%q headers=%q vary=%q body=%d",
				pattern, rec.Code, h.Get("Access-Control-Allow-Origin"), h.Get("Access-Control-Allow-Methods"),
				h.Get("Access-Control-Allow-Headers"), h.Get("Vary"), rec.Body.Len())
		}

		if want, exempt := corsExempt[pattern]; exempt {
			if h.Get("Access-Control-Allow-Methods") != "" {
				t.Errorf("%s is CORS-wrapped but listed in corsExempt: remove it from the list", pattern)
			}
			if rec.Code != want {
				t.Errorf("%s: OPTIONS status = %d, want %d", pattern, rec.Code, want)
			}
			continue
		}
		if h.Get("Access-Control-Allow-Methods") == "" {
			t.Errorf("%s is not CORS-wrapped: wrap it with middleware.CORS (or FeatureGate), or add it to corsExempt with the reason", pattern)
			continue
		}
		if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
			t.Errorf("%s: preflight = %d with %d body bytes, want 200 with an empty body", pattern, rec.Code, rec.Body.Len())
		}
		if got := h.Get("Access-Control-Allow-Origin"); got != origin {
			t.Errorf("%s: Access-Control-Allow-Origin = %q, want %q", pattern, got, origin)
		}
		if h.Get("Access-Control-Allow-Headers") != "Content-Type" || h.Get("Vary") != "Origin" {
			t.Errorf("%s: preflight headers = %q / Vary %q, want Content-Type / Origin", pattern, h.Get("Access-Control-Allow-Headers"), h.Get("Vary"))
		}
	}
	for pattern := range corsExempt {
		if !seen[pattern] {
			t.Errorf("corsExempt lists %s, which is no longer registered: remove it from the list", pattern)
		}
	}
}
