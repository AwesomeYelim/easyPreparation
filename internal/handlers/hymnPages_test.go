package handlers

import (
	"strings"
	"testing"
)

// 표의 모든 쪽에 가사가 있고 두 줄 이하인지(세 줄부터는 그림이 안 바뀐 채 NEXT 를 더 눌러야 한다),
// 쪽수가 다르면 표를 쓰지 않는지
func TestHymnPages(t *testing.T) {
	if len(hymnPages) != 127 {
		t.Fatalf("hymnPages has %d hymns, want 127", len(hymnPages))
	}
	for n, pages := range hymnPages {
		for i, p := range pages {
			if strings.TrimSpace(p) == "" || strings.Count(p, "\n") > 1 {
				t.Errorf("hymn %d page %d: %q", n, i+1, p)
			}
		}
	}

	want := "기쁘다 구주 오셨네 만백성 맞으라\n온 교회여 다 일어나"
	if got := hymnLyricsMap(115, 8); len(got) != 8 || got[0] != want {
		t.Errorf("hymn 115 = %q", got)
	}
	if got := hymnLyricsMap(115, 7); len(got) > 0 && got[0] == want {
		t.Error("table used although the page count differs")
	}
}
