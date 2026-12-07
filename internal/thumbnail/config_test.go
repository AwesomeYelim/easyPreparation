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

// 긴 제목은 폭에 맞춰 여러 줄로 나뉘고, 띄어쓰기 없는 긴 글자도 잘려서 폭을 넘지 않는다
func TestWrapText(t *testing.T) {
	measure := func(s string) int { return len([]rune(s)) } // 글자 하나 = 폭 1
	cases := []struct {
		text string
		max  int
		want []string
	}{
		{"짧은 제목", 10, []string{"짧은 제목"}},
		{"예수님을 믿으면 영생을 얻습니다", 9, []string{"예수님을 믿으면", "영생을 얻습니다"}},
		{"abcdefghij", 4, []string{"abcd", "efgh", "ij"}},
		{"가 abcdefgh 나", 4, []string{"가", "abcd", "efgh", "나"}},
	}
	for _, c := range cases {
		got := wrapText(c.text, c.max, measure)
		if len(got) != len(c.want) {
			t.Errorf("%q: want %q, got %q", c.text, c.want, got)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%q: want %q, got %q", c.text, c.want, got)
				break
			}
		}
	}
}
