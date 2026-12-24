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

// 기념 예배 순서는 그 날짜로 등록된 기념 예배의 이름·배경을 쓰고, 등록이 없는 날은 "기념 예배"·기본 배경을 쓴다
func TestResolveThemeSpecialWorship(t *testing.T) {
	christmas := time.Date(2026, 12, 25, 0, 0, 0, 0, time.Local)
	newYearsEve := time.Date(2026, 12, 31, 0, 0, 0, 0, time.Local)
	cfg := &ThumbnailConfig{
		Defaults: map[string]DefaultTheme{
			"main_worship": {Background: "main.png", TitleFormat: "{sermonTitle} ({scripture}) | {month}월 {weekOrd} 주일예배"},
			"fri_worship":  {Background: "fri.png", TitleFormat: "{month}월 {weekOrd} 금요예배"},
			SpecialWorship: {Background: "special-default.png"},
		},
		Specials: []SpecialDate{
			{Date: "2026-12-25", Label: "성탄예배", Background: "christmas.png"},
			{Date: "2027-01-01", Label: "신년예배"},
		},
	}

	cases := []struct {
		name              string
		worshipType       string
		date              time.Time
		sermon, scripture string
		wantBg, wantTitle string
	}{
		{"등록된 날", SpecialWorship, christmas, "기쁘다 구주 오셨네", "누가복음 2:1-14", "christmas.png", "기쁘다 구주 오셨네 (누가복음 2:1-14) | 12월 넷째주 성탄예배"},
		{"등록된 날, 말씀 제목 없음", SpecialWorship, christmas, "", "", "christmas.png", "12월 넷째주 성탄예배"},
		{"등록에 배경이 없으면 기념 예배 기본 배경", SpecialWorship, time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local), "", "", "special-default.png", "1월 첫째주 신년예배"},
		{"등록이 없는 날", SpecialWorship, newYearsEve, "", "", "special-default.png", "12월 다섯째주 기념 예배"},
		{"주일예배가 등록 날짜와 겹칠 때는 지금까지와 같다", "main_worship", christmas, "말씀", "본문", "christmas.png", "12월 넷째주 성탄예배"},
		{"다른 예배는 등록 날짜여도 자기 형식", "fri_worship", christmas, "말씀", "본문", "fri.png", "12월 넷째주 금요예배"},
	}
	for _, c := range cases {
		bg, title := cfg.ResolveTheme(c.worshipType, c.date, c.sermon, c.scripture)
		if bg != c.wantBg || title != c.wantTitle {
			t.Errorf("%s: want (%q, %q), got (%q, %q)", c.name, c.wantBg, c.wantTitle, bg, title)
		}
	}

	if got := cfg.SpecialLabel(christmas); got != "성탄예배" {
		t.Errorf("등록된 날의 이름: want 성탄예배, got %q", got)
	}
	if got := cfg.SpecialLabel(newYearsEve); got != "기념 예배" {
		t.Errorf("등록이 없는 날의 이름: want 기념 예배, got %q", got)
	}

	// 예전 설정 파일에는 기념 예배 칸이 없다 — 배경 없이 기본 제목 형식으로 동작한다
	old := &ThumbnailConfig{Defaults: map[string]DefaultTheme{"main_worship": {TitleFormat: "{month}월 {weekOrd} 주일예배"}}}
	if bg, title := old.ResolveTheme(SpecialWorship, christmas, "", ""); bg != "" || title != "12월 넷째주 기념 예배" {
		t.Errorf("예전 설정: want (\"\", 12월 넷째주 기념 예배), got (%q, %q)", bg, title)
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

func TestEffectiveLayout(t *testing.T) {
	for saved, want := range map[string]string{
		"":        LayoutCenter, // 고른 적 없음 → 틀 1
		"classic": LayoutClassic,
		"center":  LayoutCenter,
		"left":    LayoutLeft,
		"card":    LayoutCard,
		"nope":    LayoutCenter,
	} {
		if got := (&ThumbnailConfig{Layout: saved}).EffectiveLayout(); got != want {
			t.Errorf("layout %q: got %q, want %q", saved, got, want)
		}
	}
}
