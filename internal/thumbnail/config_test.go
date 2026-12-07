package thumbnail

import (
	"testing"
	"time"
)

// 말씀 제목·성경 본문이 비어도 방송 제목에 빈 괄호나 구분자만 남지 않는다
func TestResolveThemeTidiesEmptyValues(t *testing.T) {
	date := time.Date(2026, 12, 6, 0, 0, 0, 0, time.Local)
	cases := []struct {
		format, sermon, scripture, want string
	}{
		{"{month}월 {weekOrd} 주일예배", "", "", "12월 첫째주 주일예배"},
		{"{month}월 {weekOrd} 주일예배 | {sermonTitle}", "", "", "12월 첫째주 주일예배"},
		{"{sermonTitle} ({scripture}) | {month}월 {weekOrd} 주일예배", "", "", "12월 첫째주 주일예배"},
		{"{sermonTitle} ({scripture}) | {month}월 {weekOrd} 주일예배", "예수님을 믿으면", "", "예수님을 믿으면 | 12월 첫째주 주일예배"},
		{"{sermonTitle} ({scripture}) | {month}월 {weekOrd} 주일예배", "예수님을 믿으면", "요한복음 1:9-14", "예수님을 믿으면 (요한복음 1:9-14) | 12월 첫째주 주일예배"},
	}
	for _, c := range cases {
		cfg := &ThumbnailConfig{Defaults: map[string]DefaultTheme{"main_worship": {TitleFormat: c.format}}}
		if _, got := cfg.ResolveTheme("main_worship", date, c.sermon, c.scripture); got != c.want {
			t.Errorf("format %q sermon %q scripture %q: want %q, got %q", c.format, c.sermon, c.scripture, c.want, got)
		}
	}
}
