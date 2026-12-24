package thumbnail

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
)

// 기본 제공 배경 — 프로그램에 들어 있어서 배경을 올리지 않아도 쓸 수 있다.
// 글꼴(internal/font)처럼 embed 로 바로 읽는다. data/ 로 풀어 두는 방식은 개발 모드에서 동작하지 않는다
//
//go:embed backgrounds/*.jpg
var builtinFS embed.FS

// BuiltinPrefix — 설정의 배경 칸에 기본 제공 배경을 적을 때 붙이는 말머리 (예: "builtin:xmas")
const BuiltinPrefix = "builtin:"

// BuiltinBackground — 기본 제공 배경 하나
type BuiltinBackground struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Accent string `json:"accent"` // 새 틀에서 이 배경과 같이 쓰는 강조색
}

var builtinBackgrounds = []BuiltinBackground{
	{Name: "main", Label: "아침 빛", Accent: "#ffd774"},
	{Name: "after", Label: "물결", Accent: "#ffe38f"},
	{Name: "wed", Label: "동심원", Accent: "#ffc2ad"},
	{Name: "fri", Label: "밤 산", Accent: "#9fd8ff"},
	{Name: "xmas", Label: "성탄 별밤", Accent: "#f6d27e"},
}

// defaultAccent — 사용자가 올린 배경에서 쓰는 강조색
var defaultAccent = color.NRGBA{0xff, 0xd7, 0x74, 0xff}

// BuiltinBackgrounds — 고를 수 있는 기본 제공 배경 (화면에 보이는 순서)
func BuiltinBackgrounds() []BuiltinBackground {
	return append([]BuiltinBackground(nil), builtinBackgrounds...)
}

// DefaultBuiltinFor — 배경을 올리지 않은 예배가 쓰는 기본 제공 배경
func DefaultBuiltinFor(worshipType string) string {
	switch worshipType {
	case "after_worship":
		return "after"
	case "wed_worship":
		return "wed"
	case "fri_worship":
		return "fri"
	}
	return "main"
}

func findBuiltin(name string) (BuiltinBackground, bool) {
	for _, b := range builtinBackgrounds {
		if b.Name == name {
			return b, true
		}
	}
	return BuiltinBackground{}, false
}

// BuiltinBackgroundJPEG — 기본 제공 배경의 JPEG 바이트. 틀에 맞춘 장면이 따로 있으면 그것을 준다
// (성탄 배경은 글자 자리에 맞춰 별·언덕 위치가 다른 장면이 있다: xmas-left, xmas-classic)
func BuiltinBackgroundJPEG(name, layout string) ([]byte, bool) {
	if _, ok := findBuiltin(name); !ok {
		return nil, false
	}
	if layout == LayoutLeft || layout == LayoutClassic {
		if data, err := builtinFS.ReadFile("backgrounds/" + name + "-" + layout + ".jpg"); err == nil {
			return data, true
		}
	}
	data, err := builtinFS.ReadFile("backgrounds/" + name + ".jpg")
	return data, err == nil
}

func loadBuiltinBackground(name, layout string) (image.Image, bool) {
	data, ok := BuiltinBackgroundJPEG(name, layout)
	if !ok {
		return nil, false
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	return img, err == nil
}

// ResolveBackground — 설정의 배경 값(ref)으로 실제 그림을 정한다.
//
//	"builtin:이름" → 그 기본 제공 배경
//	파일 경로      → 그 파일. 못 읽으면 fallback
//	빈 값          → fallback
//
// fallback 은 기본 제공 배경 이름이다. builtin 은 실제로 쓴 기본 제공 배경 이름이고, 올린 파일을 썼으면 빈 값이다.
// 아무것도 구하지 못하면 img 가 nil 이다(부르는 쪽이 단색으로 채운다)
func ResolveBackground(ref, fallback, layout string) (img image.Image, builtin string) {
	if name, ok := strings.CutPrefix(ref, BuiltinPrefix); ok {
		if img, ok := loadBuiltinBackground(name, layout); ok {
			return img, name
		}
	} else if ref != "" {
		if img, err := loadImage(ref); err == nil {
			return img, ""
		}
	}
	if img, ok := loadBuiltinBackground(fallback, layout); ok {
		return img, fallback
	}
	return nil, ""
}

// accentFor — 새 틀의 강조색. 기본 제공 배경이면 그 배경의 색, 올린 배경이면 기본 강조색
func accentFor(builtin string) color.NRGBA {
	if b, ok := findBuiltin(builtin); ok {
		c := ParseHexColor(b.Accent)
		r, g, bl, _ := c.RGBA()
		return color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8), 0xff}
	}
	return defaultAccent
}
