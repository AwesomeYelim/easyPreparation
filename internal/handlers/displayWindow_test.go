package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// 따로 띄운 Display 창(?client=display)만 세고, 창이 닫히면 다시 false 가 되는지 (신고 #3)
func TestDisplayWindowOpen(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(WebSocketHandler))
	defer srv.Close()
	base := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"

	waitFor := func(want bool) {
		t.Helper()
		for i := 0; i < 50; i++ {
			if DisplayWindowOpen() == want {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("DisplayWindowOpen() = %v, want %v", !want, want)
	}

	// OBS 소스·미리보기처럼 표시 없이 접속한 것은 세지 않는다
	other, _, err := websocket.DefaultDialer.Dial(base, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	waitFor(false)

	win, _, err := websocket.DefaultDialer.Dial(base+"?client=display", nil)
	if err != nil {
		t.Fatal(err)
	}
	waitFor(true)

	win.Close()
	waitFor(false)
}
