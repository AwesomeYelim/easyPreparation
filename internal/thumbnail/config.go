package thumbnail

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"easyPreparation_1.0/internal/path"
)

// TextStyle — 개별 텍스트 영역 스타일
type TextStyle struct {
	FontName string  `json:"fontName,omitempty"`
	Size     float64 `json:"size,omitempty"`
	Color    string  `json:"color,omitempty"`
}

// TextStyles — 3영역 텍스트 스타일
type TextStyles struct {
	Header TextStyle `json:"header"`
	Main   TextStyle `json:"main"`
	Footer TextStyle `json:"footer"`
}

// DefaultTextStyles — 기본 텍스트 스타일
func DefaultTextStyles() *TextStyles {
	return &TextStyles{
		Header: TextStyle{FontName: "NanumGothicBold", Size: 50, Color: "#ffffff"},
		Main:   TextStyle{FontName: "NanumGothicBold", Size: 100, Color: "#ffffff"},
		Footer: TextStyle{FontName: "NanumGothic", Size: 45, Color: "#ffffff"},
	}
}

// EffectiveTextStyles — TextStyles가 nil이면 기본값, 기존 FontName 있으면 3영역에 적용, 개별 필드 비어있으면 기본값 보충
func (c *ThumbnailConfig) EffectiveTextStyles() *TextStyles {
	defaults := DefaultTextStyles()

	// 기존 FontName이 있으면 3영역에 모두 적용
	if c.FontName != "" {
		defaults.Header.FontName = c.FontName
		defaults.Main.FontName = c.FontName
		defaults.Footer.FontName = c.FontName
	}

	if c.TextStyles == nil {
		return defaults
	}

	ts := *c.TextStyles

	// Header 보충
	if ts.Header.FontName == "" {
		ts.Header.FontName = defaults.Header.FontName
	}
	if ts.Header.Size == 0 {
		ts.Header.Size = defaults.Header.Size
	}
	if ts.Header.Color == "" {
		ts.Header.Color = defaults.Header.Color
	}

	// Main 보충
	if ts.Main.FontName == "" {
		ts.Main.FontName = defaults.Main.FontName
	}
	if ts.Main.Size == 0 {
		ts.Main.Size = defaults.Main.Size
	}
	if ts.Main.Color == "" {
		ts.Main.Color = defaults.Main.Color
	}

	// Footer 보충
	if ts.Footer.FontName == "" {
		ts.Footer.FontName = defaults.Footer.FontName
	}
	if ts.Footer.Size == 0 {
		ts.Footer.Size = defaults.Footer.Size
	}
	if ts.Footer.Color == "" {
		ts.Footer.Color = defaults.Footer.Color
	}

	return &ts
}

// ParseHexColor — "#ffffff" → color.RGBA, 실패 시 white fallback
func ParseHexColor(hex string) color.Color {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return color.White
	}
	r, err1 := strconv.ParseUint(hex[0:2], 16, 8)
	g, err2 := strconv.ParseUint(hex[2:4], 16, 8)
	b, err3 := strconv.ParseUint(hex[4:6], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return color.White
	}
	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
}

// ThumbnailConfig — 썸네일 전체 설정
type ThumbnailConfig struct {
	Defaults        map[string]DefaultTheme `json:"defaults"`
	Specials        []SpecialDate           `json:"specials"`
	FontName        string                  `json:"fontName,omitempty"`
	LogoPosition    string                  `json:"logoPosition,omitempty"`    // "bottom-right" | "bottom-left" | "top-right" | "top-left"
	LogoSizePercent float64                 `json:"logoSizePercent,omitempty"` // 5~30 (캔버스 폭 %), 0=없음
	TextStyles      *TextStyles             `json:"textStyles,omitempty"`
	Layout          string                  `json:"layout,omitempty"` // 틀: "classic"(지금 모양) | "center" | "left" | "card". 빈 값은 고른 적 없음 — EffectiveLayout 참고
}

// EffectiveLayout — 고른 틀. 고른 적이 없거나(빈 값) 모르는 값이면 틀 1(가운데 정렬)이다.
// 빈 값을 틀 1 로 보는 것은 설정을 읽는 여기서만 한다. Generate 는 틀을 모르고 언제나 지금 모양을 그린다
func (c *ThumbnailConfig) EffectiveLayout() string {
	switch c.Layout {
	case LayoutClassic, LayoutCenter, LayoutLeft, LayoutCard:
		return c.Layout
	}
	return LayoutCenter
}

// DefaultTheme — 예배 유형별 기본 테마
type DefaultTheme struct {
	Background        string `json:"background"`
	TitleFormat       string `json:"titleFormat"`
	DescriptionFormat string `json:"descriptionFormat,omitempty"`
}

// SpecialDate — 기념 예배 설정 (날짜·이름·배경)
type SpecialDate struct {
	Date          string `json:"date"`          // "2026-04-05"
	Label         string `json:"label"`         // "부활절 예배"
	Background    string `json:"background"`    // 커스텀 배경 경로
	TitleOverride string `json:"titleOverride"` // 타이틀 전체 오버라이드
}

// SpecialWorship — 기념 예배 순서(config/special_worship.json)의 예배 종류 키
const SpecialWorship = "special_worship"

const (
	// 기념 예배 기본 제목 형식. {label} 은 그 날짜로 등록된 기념 예배 이름으로 바뀐다
	defaultSpecialTitleFormat = "{sermonTitle} ({scripture}) | {month}월 {weekOrd} {label}"
	// 그 날짜로 등록된 기념 예배가 없을 때 쓰는 이름
	defaultSpecialLabel = "기념 예배"
)

// SpecialOn — 그 날짜로 등록된 기념 예배 (없으면 nil)
func (c *ThumbnailConfig) SpecialOn(date time.Time) *SpecialDate {
	dateStr := date.Format("2006-01-02")
	for i := range c.Specials {
		if c.Specials[i].Date == dateStr {
			return &c.Specials[i]
		}
	}
	return nil
}

// SpecialLabel — 기념 예배 순서로 드리는 예배의 이름. 그 날짜로 등록된 이름을 쓰고, 없으면 "기념 예배"
func (c *ThumbnailConfig) SpecialLabel(date time.Time) string {
	if s := c.SpecialOn(date); s != nil {
		if s.TitleOverride != "" {
			return s.TitleOverride
		}
		if s.Label != "" {
			return s.Label
		}
	}
	return defaultSpecialLabel
}

func thumbnailConfigPath() string {
	return filepath.Join(path.ExecutePath("easyPreparation"), "data", "thumbnail_config.json")
}

// LoadConfig — 설정 파일 로드 (없으면 기본값 반환)
func LoadConfig() (*ThumbnailConfig, error) {
	data, err := os.ReadFile(thumbnailConfigPath())
	if err != nil {
		cfg := defaultConfig()
		_ = SaveConfig(cfg)
		return cfg, nil
	}
	var cfg ThumbnailConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("썸네일 설정 파싱 실패: %w", err)
	}
	return &cfg, nil
}

// SaveConfig — 설정 파일 저장
func SaveConfig(cfg *ThumbnailConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(thumbnailConfigPath()), 0755); err != nil {
		return err
	}
	return os.WriteFile(thumbnailConfigPath(), data, 0644)
}

// ResolveTheme — 예배 유형 + 날짜 + 말씀 제목/성경봉독으로 배경/타이틀 결정
// (등록된 기념 예배는 그 날짜의 주일예배와 기념 예배 순서에만 적용)
func (c *ThumbnailConfig) ResolveTheme(worshipType string, date time.Time, sermonTitle, scripture string) (bgPath, title string) {
	dateStr := date.Format("2006-01-02")

	// 기념 예배 순서 — 그 날짜로 등록된 기념 예배의 이름·배경을 쓴다 (등록이 없으면 "기념 예배"·기본 배경)
	if worshipType == SpecialWorship {
		d := c.Defaults[worshipType]
		bg := d.Background
		if s := c.SpecialOn(date); s != nil && s.Background != "" {
			bg = s.Background
		}
		format := d.TitleFormat
		if format == "" {
			format = defaultSpecialTitleFormat
		}
		format = strings.ReplaceAll(format, "{label}", c.SpecialLabel(date))
		return bg, tidyTitle(FormatTitle(format, date, sermonTitle, scripture))
	}

	// 주일예배가 기념 예배 날짜와 겹치는 경우 — main_worship에만 적용
	if worshipType == "main_worship" {
		for _, s := range c.Specials {
			if s.Date == dateStr {
				bg := s.Background
				if bg == "" {
					if d, ok := c.Defaults[worshipType]; ok {
						bg = d.Background
					}
				}
				label := s.TitleOverride
				if label == "" {
					label = s.Label
				}
				// "N월 N째주 {기념예배}" 형식
				t := FormatTitle("{month}월 {weekOrd} "+label, date, sermonTitle, scripture)
				return bg, tidyTitle(t)
			}
		}
	}

	// 기본 테마
	if d, ok := c.Defaults[worshipType]; ok {
		return d.Background, tidyTitle(FormatTitle(d.TitleFormat, date, sermonTitle, scripture))
	}

	return "", tidyTitle(FormatTitle("{month}월 {weekOrd} 예배", date, sermonTitle, scripture))
}

var (
	emptyBracketRe = regexp.MustCompile(`\(\s*\)|\[\s*\]`)
	multiSpaceRe   = regexp.MustCompile(`\s{2,}`)
)

// tidyTitle — 말씀 제목·성경 본문이 비어 생긴 빈 괄호와 양 끝에 남은 구분자를 지운다.
// 예: "() | 12월 첫째주 오후예배" → "12월 첫째주 오후예배"
// (화면 미리보기 ui/app/lib/broadcastTitle.ts 의 tidyTitle 과 같은 규칙)
func tidyTitle(s string) string {
	s = emptyBracketRe.ReplaceAllString(s, "")
	s = strings.Trim(s, " \t|-/·:,")
	return multiSpaceRe.ReplaceAllString(s, " ")
}

// ResolveDescription — 예배 유형 + 날짜 + 말씀 제목/성경봉독으로 유튜브 방송 설명(description) 결정
// 예배 유형별 descriptionFormat이 없으면 빈 문자열 (제목과 달리 필수 아님)
func (c *ThumbnailConfig) ResolveDescription(worshipType string, date time.Time, sermonTitle, scripture string) string {
	if d, ok := c.Defaults[worshipType]; ok && d.DescriptionFormat != "" {
		return FormatTitle(d.DescriptionFormat, date, sermonTitle, scripture)
	}
	return ""
}

// FormatTitle — titleFormat 변수를 실제 값으로 치환 (sermonTitle/scripture는 없으면 빈 문자열로 치환됨)
func FormatTitle(format string, date time.Time, sermonTitle, scripture string) string {
	r := strings.NewReplacer(
		"{year}", fmt.Sprintf("%d", date.Year()),
		"{month}", fmt.Sprintf("%d", date.Month()),
		"{day}", fmt.Sprintf("%d", date.Day()),
		"{weekOrd}", weekOrdinal(date),
		"{sermonTitle}", sermonTitle,
		"{scripture}", scripture,
	)
	return r.Replace(format)
}

// weekOrdinal — 해당 월의 N째주 반환 ("첫째주", "둘째주", ...)
func weekOrdinal(date time.Time) string {
	day := date.Day()
	week := (day-1)/7 + 1
	ordinals := []string{"첫째주", "둘째주", "셋째주", "넷째주", "다섯째주"}
	if week >= 1 && week <= 5 {
		return ordinals[week-1]
	}
	return fmt.Sprintf("%d째주", week)
}

func defaultConfig() *ThumbnailConfig {
	return &ThumbnailConfig{
		FontName:        "NanumGothicBold",
		LogoPosition:    "bottom-right",
		LogoSizePercent: 0, // 기본: 로고 없음
		Defaults: map[string]DefaultTheme{
			"main_worship":  {Background: "data/templates/thumbnail/main_worship.png", TitleFormat: "{month}월 {weekOrd} 주일예배"},
			"after_worship": {Background: "data/templates/thumbnail/after_worship.png", TitleFormat: "{month}월 {weekOrd} 오후예배"},
			"wed_worship":   {Background: "data/templates/thumbnail/wed_worship.png", TitleFormat: "{month}월 {weekOrd} 수요예배"},
			"fri_worship":   {Background: "data/templates/thumbnail/fri_worship.png", TitleFormat: "{month}월 {weekOrd} 금요예배"},
		},
		Specials: []SpecialDate{},
	}
}
