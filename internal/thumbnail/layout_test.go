package thumbnail

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var newLayouts = []string{LayoutCenter, LayoutLeft, LayoutCard}

func sampleLayoutConfig(layout string) LayoutConfig {
	bg, builtin := ResolveBackground("", "main", layout)
	return LayoutConfig{
		Layout: layout, Background: bg, Builtin: builtin,
		Church: "우리교회", Label: "주일예배", DateText: "2026. 12. 27",
		SermonTitle: "평안을 너희에게 주노라", Scripture: "요한복음 14:25-31",
	}
}

// TestRenderLayoutInputs — 어떤 글자·배경·크기가 와도 오류 없이 그림이 나온다
func TestRenderLayoutInputs(t *testing.T) {
	white := image.NewRGBA(image.Rect(0, 0, 400, 300))
	draw.Draw(white, white.Bounds(), image.White, image.Point{}, draw.Src)

	cases := map[string]func(c *LayoutConfig){
		"typical":        func(c *LayoutConfig) {},
		"all-empty":      func(c *LayoutConfig) { c.Church, c.Label, c.DateText, c.SermonTitle, c.Scripture = "", "", "", "", "" },
		"blank-title":    func(c *LayoutConfig) { c.SermonTitle = "  \n\t " },
		"no-scripture":   func(c *LayoutConfig) { c.Scripture = "" },
		"unbroken-title": func(c *LayoutConfig) { c.SermonTitle = strings.Repeat("가", 40) },
		"long-title": func(c *LayoutConfig) {
			c.SermonTitle = strings.Repeat("너희는 먼저 그의 나라와 그의 의를 구하라 ", 6)
		},
		"long-label":     func(c *LayoutConfig) { c.Label = strings.Repeat("추수감사주일연합예배", 3) },
		"long-scripture": func(c *LayoutConfig) { c.Scripture = strings.Repeat("마태복음 6:25-34, ", 8) },
		"hanja-emoji":    func(c *LayoutConfig) { c.SermonTitle = "福 있는 사람 🙏 (Blessed)" },
		"no-background":  func(c *LayoutConfig) { c.Background, c.Builtin = nil, "" },
		"empty-image":    func(c *LayoutConfig) { c.Background, c.Builtin = image.NewRGBA(image.Rectangle{}), "" },
		"uploaded-white": func(c *LayoutConfig) { c.Background, c.Builtin = white, "" },
		"missing-logo":   func(c *LayoutConfig) { c.LogoPath = filepath.Join(t.TempDir(), "none.png") },
		"full-hd":        func(c *LayoutConfig) { c.Width, c.Height = 1920, 1080 },
		"small":          func(c *LayoutConfig) { c.Width, c.Height = 320, 180 },
	}
	for _, layout := range newLayouts {
		for name, mutate := range cases {
			cfg := sampleLayoutConfig(layout)
			mutate(&cfg)
			img, err := RenderLayout(cfg)
			if err != nil {
				t.Errorf("%s/%s: %v", layout, name, err)
				continue
			}
			wantW, wantH := cfg.Width, cfg.Height
			if wantW == 0 {
				wantW, wantH = 1280, 720
			}
			if img.Bounds().Dx() != wantW || img.Bounds().Dy() != wantH {
				t.Errorf("%s/%s: size %v, want %dx%d", layout, name, img.Bounds(), wantW, wantH)
			}
		}
	}
}

// TestRenderLayoutNeverPanics — 그릴 수 없는 크기여도 panic 이 밖으로 나가지 않는다(오류는 괜찮다).
// 방송 시작 때 사람 없이 도는 경로라, 여기서 panic 이 나가면 서버가 죽는다
func TestRenderLayoutNeverPanics(t *testing.T) {
	for _, layout := range newLayouts {
		for _, size := range [][2]int{{1, 1}, {16, 9}, {3, 2000}, {2000, 3}} {
			cfg := sampleLayoutConfig(layout)
			cfg.Width, cfg.Height = size[0], size[1]
			cfg.SermonTitle = strings.Repeat("가", 40)
			_, _ = RenderLayout(cfg)
		}
	}
}

func TestRenderLayoutRejectsOtherLayouts(t *testing.T) {
	for _, layout := range []string{"", LayoutClassic, "nope"} {
		if _, err := RenderLayout(LayoutConfig{Layout: layout}); err == nil {
			t.Errorf("layout %q: want error", layout)
		}
	}
}

func TestGenerateLayoutWritesPNG(t *testing.T) {
	cfg := sampleLayoutConfig(LayoutCard)
	cfg.OutputPath = filepath.Join(t.TempDir(), "sub", "out.png")
	p, err := GenerateLayout(cfg)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 1280 || img.Bounds().Dy() != 720 {
		t.Errorf("size %v, want 1280x720", img.Bounds())
	}
}

// TestLayoutChurchNameAndLogo — 로고가 교회 이름 자리(틀 1 왼쪽 위, 틀 2 오른쪽 위)에 오면 교회 이름을 빼고, 그 밖에는 둘 다 그린다
func TestLayoutChurchNameAndLogo(t *testing.T) {
	logo := filepath.Join(t.TempDir(), "logo.png")
	writeTestPNG(t, logo, logoImage())
	render := func(layout, position, church string) []uint8 {
		cfg := sampleLayoutConfig(layout)
		cfg.LogoPath, cfg.LogoPosition, cfg.Church = logo, position, church
		img, err := RenderLayout(cfg)
		if err != nil {
			t.Fatal(err)
		}
		return img.Pix
	}
	cases := []struct {
		layout, position string
		wantChurch       bool
	}{
		{LayoutCenter, "top-left", false},
		{LayoutCenter, "", true},
		{LayoutLeft, "top-right", false},
		{LayoutLeft, "top-left", true},
		{LayoutCard, "", true},
		{LayoutCard, "top-left", true},
	}
	for _, c := range cases {
		drawn := !bytes.Equal(render(c.layout, c.position, "우리교회"), render(c.layout, c.position, ""))
		if drawn != c.wantChurch {
			t.Errorf("%s, logo %q: church name drawn = %v, want %v", c.layout, c.position, drawn, c.wantChurch)
		}
	}
}

// TestLayoutTextClearsLogo — 로고가 어느 모서리에 어떤 크기·모양으로 와도 글자가 로고 밑으로 들어가거나 그림 끝에서 잘리지 않는다.
// 단색 배경에 투명한 로고를 두고 그려서, 로고 자리와 그림 끝에 밝은 픽셀(글자)이 있는지 본다
func TestLayoutTextClearsLogo(t *testing.T) {
	const w, h = 320, 180
	long := "하나님의 나라와 그의 의를 먼저 구하는 삶으로 부르시는 주님의 음성을 듣는 사람들"
	texts := []struct{ label, title string }{
		{"주일예배", "은혜 위에 은혜"},
		{"주일예배", long},
		{"창립 오십 주년 기념 감사 예배와 임직식", "은혜 위에 은혜"},
	}
	dir := t.TempDir()
	logos := map[string]image.Point{"square": {300, 300}, "wide": {450, 150}, "tall": {200, 400}}
	for name, size := range logos {
		writeTestPNG(t, filepath.Join(dir, name+".png"), image.NewNRGBA(image.Rect(0, 0, size.X, size.Y)))
	}
	check := func(t *testing.T, layout, name, position string, percent float64, label, title string) {
		cfg := sampleLayoutConfig(layout)
		cfg.Background, cfg.Width, cfg.Height = nil, w, h
		cfg.Label, cfg.SermonTitle = label, title
		cfg.LogoPath, cfg.LogoPosition, cfg.LogoSizePercent = filepath.Join(dir, name+".png"), position, percent
		img, err := RenderLayout(cfg)
		if err != nil {
			t.Fatal(err)
		}
		_, logoRect, err := placeLogo(GenerateConfig{
			LogoPath: cfg.LogoPath, LogoPosition: position, LogoSizePercent: percent, Width: w, Height: h,
		}, layoutLogoPadding*w/1280)
		if err != nil {
			t.Fatal(err)
		}
		inLogo, atEdge := 0, 0
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if c := img.RGBAAt(x, y); c.R < 150 && c.G < 150 && c.B < 150 {
					continue
				}
				if image.Pt(x, y).In(logoRect) {
					inLogo++
				}
				if y < 3 || y >= h-3 {
					atEdge++
				}
			}
		}
		if inLogo > 0 || atEdge > 0 {
			t.Errorf("%s logo %s %v%%, %q / %q: %d px under the logo, %d px at the top or bottom edge",
				name, position, percent, label, title, inLogo, atEdge)
		}
	}
	for _, layout := range newLayouts {
		t.Run(layout, func(t *testing.T) {
			t.Parallel()
			for name := range logos {
				for _, position := range []string{"top-left", "top-right", "bottom-left", "bottom-right"} {
					for _, percent := range []float64{18, 30} {
						for _, text := range texts {
							check(t, layout, name, position, percent, text.label, text.title)
						}
					}
				}
			}
		})
	}
}

// TestLayoutStaysPutWhenLogoIsClear — 글자가 로고에 닿지 않으면 로고가 없을 때와 같은 자리에 그린다
func TestLayoutStaysPutWhenLogoIsClear(t *testing.T) {
	logo := filepath.Join(t.TempDir(), "logo.png")
	writeTestPNG(t, logo, image.NewNRGBA(image.Rect(0, 0, 300, 300)))
	for _, layout := range newLayouts {
		cfg := sampleLayoutConfig(layout)
		want, err := RenderLayout(cfg)
		if err != nil {
			t.Fatal(err)
		}
		cfg.LogoPath, cfg.LogoPosition, cfg.LogoSizePercent = logo, "bottom-right", 8
		got, err := RenderLayout(cfg)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Errorf("%s: a small logo away from the text moved the text", layout)
		}
	}
}

// TestLayoutTitleIsLargest — 어느 틀이든 말씀 제목이 예배 이름보다 크게 그려진다.
// 같은 글자를 한 번은 예배 이름 칸에, 한 번은 말씀 제목 칸에 넣어 바뀐 넓이를 비교한다
func TestLayoutTitleIsLargest(t *testing.T) {
	changed := func(a, b []uint8) int {
		n := 0
		for i := 0; i < len(a); i += 4 {
			if !bytes.Equal(a[i:i+3], b[i:i+3]) {
				n++
			}
		}
		return n
	}
	for _, layout := range newLayouts {
		render := func(label, title string) []uint8 {
			cfg := sampleLayoutConfig(layout)
			cfg.Church, cfg.DateText, cfg.Scripture = "", "", ""
			cfg.Label, cfg.SermonTitle = label, title
			img, err := RenderLayout(cfg)
			if err != nil {
				t.Fatal(err)
			}
			return img.Pix
		}
		const text = "성탄 감사예배"
		empty := render("", "")
		label, title := changed(render(text, ""), empty), changed(render("", text), empty)
		if title < 2*label {
			t.Errorf("%s: title covers %d px, label %d px — the title should be the largest text", layout, title, label)
		}
	}
}

func testPainter(t *testing.T) *painter {
	t.Helper()
	p, err := newPainter(image.NewRGBA(image.Rect(0, 0, 1280, 720)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.close)
	return p
}

func TestLayoutWrap(t *testing.T) {
	p := testPainter(t)
	m := p.face(p.heavy, 124)
	const track, maxW = -0.012, 1060.0

	// 줄 길이를 고르게. 폭이 같게 나뉘는 방법이 둘이면 앞줄이 긴 쪽
	for text, want := range map[string]string{
		"평안을 너희에게 주노라":       "평안을 너희에게|주노라",
		"어둠 속에서도 길을 여시는 하나님": "어둠 속에서도 길을|여시는 하나님",
		"기도의 자리로":            "기도의 자리로",
	} {
		if got := strings.Join(p.wrap(m, text, track, maxW, true), "|"); got != want {
			t.Errorf("wrap(%q) = %q, want %q", text, got, want)
		}
	}

	// 띄어쓰기 없는 긴 제목은 글자 단위로 잘라 폭 안에 넣는다
	word := strings.Repeat("가", 40)
	lines := p.wrap(m, word, track, maxW, true)
	if strings.Join(lines, "") != word {
		t.Errorf("unbroken word lost characters: %q", lines)
	}
	for _, l := range lines {
		if w := p.inkWidth(m, l, track); w > maxW+0.5 {
			t.Errorf("line %q is %.0f wide, max %.0f", l, w, maxW)
		}
	}
	if got := p.wrap(m, "   ", track, maxW, true); got != nil {
		t.Errorf("blank text: got %q, want nil", got)
	}
}

func TestLayoutFit(t *testing.T) {
	p := testPainter(t)

	// 제목: 가장 작은 크기에서도 넘치면 hardMax 줄에서 "…" 으로 끝낸다
	m, lines := p.fitTitle(p.heavy, strings.Repeat("너희는 먼저 그의 나라와 그의 의를 구하라 ", 6), 124, 70, -0.012, 1060, 2, 3, true)
	if m.size != 70 || len(lines) != 3 || !strings.HasSuffix(lines[2], "…") {
		t.Errorf("fitTitle: size %.0f, lines %q", m.size, lines)
	}
	for _, l := range lines {
		if w := p.inkWidth(m, l, -0.012); w > 1060.5 {
			t.Errorf("fitTitle line %q is %.0f wide", l, w)
		}
	}
	// 짧은 제목은 처음 크기 그대로
	if m, lines := p.fitTitle(p.heavy, "기도의 자리로", 124, 70, -0.012, 1060, 2, 3, true); m.size != 124 || len(lines) != 1 {
		t.Errorf("short title: size %.0f, lines %q", m.size, lines)
	}

	// 한 줄 칸: 줄여도 넘치면 뒤를 자른다
	m, label := p.fitOne(p.heavy, strings.Repeat("추수감사주일연합예배", 3), 158, 64, 0.13, 1040)
	if m.size != 64 || !strings.HasSuffix(label, "…") || p.inkWidth(m, label, 0.13) > 1040.5 {
		t.Errorf("fitOne: size %.0f, label %q (%.0f wide)", m.size, label, p.inkWidth(m, label, 0.13))
	}
	if m, label := p.fitOne(p.heavy, "주일예배", 158, 64, 0.13, 1040); m.size != 158 || label != "주일예배" {
		t.Errorf("short label: size %.0f, label %q", m.size, label)
	}
}

func meanLuma(img *image.RGBA) float64 {
	var sum float64
	for i := 0; i < len(img.Pix); i += 4 {
		sum += 0.299*float64(img.Pix[i]) + 0.587*float64(img.Pix[i+1]) + 0.114*float64(img.Pix[i+2])
	}
	return sum / float64(len(img.Pix)/4) / 255
}

func TestDimForText(t *testing.T) {
	fill := func(c color.Color) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, 64, 36))
		draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
		return img
	}
	// 밝은 배경은 기준 밝기까지 어둡게
	bright := fill(color.RGBA{240, 240, 240, 255})
	dimForText(bright, 0.30)
	if got := meanLuma(bright); got < 0.28 || got > 0.32 {
		t.Errorf("bright background: mean %.3f, want about 0.30", got)
	}
	// 어두운 배경은 그대로
	dark := fill(color.RGBA{40, 50, 60, 255})
	before := append([]uint8(nil), dark.Pix...)
	dimForText(dark, 0.30)
	if !bytes.Equal(before, dark.Pix) {
		t.Error("dark background was changed")
	}
}

func TestResolveBackground(t *testing.T) {
	file := filepath.Join(t.TempDir(), "bg.png")
	writeTestPNG(t, file, gradientImage(64, 36))

	cases := []struct {
		name, ref, fallback string
		wantBuiltin         string
		wantImage           bool
	}{
		{"chosen builtin", "builtin:xmas", "main", "xmas", true},
		{"unknown builtin falls back", "builtin:nope", "wed", "wed", true},
		{"empty falls back", "", "fri", "fri", true},
		{"uploaded file", file, "main", "", true},
		{"missing file falls back", filepath.Join(t.TempDir(), "gone.png"), "after", "after", true},
		{"nothing", "", "", "", false},
	}
	for _, c := range cases {
		img, builtin := ResolveBackground(c.ref, c.fallback, LayoutCenter)
		if builtin != c.wantBuiltin || (img != nil) != c.wantImage {
			t.Errorf("%s: builtin %q, image %v; want %q, %v", c.name, builtin, img != nil, c.wantBuiltin, c.wantImage)
		}
	}
}

func TestBuiltinBackgrounds(t *testing.T) {
	// 목록의 배경은 모두 들어 있고, 예배 종류의 기본 배경도 목록에 있다
	for _, b := range BuiltinBackgrounds() {
		if img, ok := loadBuiltinBackground(b.Name, LayoutCenter); !ok || img.Bounds().Dx() != 1280 || img.Bounds().Dy() != 720 {
			t.Errorf("builtin %q: missing or not 1280x720", b.Name)
		}
	}
	for _, wt := range []string{"main_worship", "after_worship", "wed_worship", "fri_worship", SpecialWorship, "unknown"} {
		if _, ok := findBuiltin(DefaultBuiltinFor(wt)); !ok {
			t.Errorf("default builtin for %q is not in the list", wt)
		}
	}
	// 성탄 배경은 틀마다 장면이 다르고, 나머지는 한 장을 같이 쓴다
	center, _ := BuiltinBackgroundJPEG("xmas", LayoutCenter)
	for _, layout := range []string{LayoutLeft, LayoutClassic} {
		if other, _ := BuiltinBackgroundJPEG("xmas", layout); bytes.Equal(center, other) {
			t.Errorf("xmas: layout %q should have its own scene", layout)
		}
	}
	mainCenter, _ := BuiltinBackgroundJPEG("main", LayoutCenter)
	if mainLeft, _ := BuiltinBackgroundJPEG("main", LayoutLeft); !bytes.Equal(mainCenter, mainLeft) {
		t.Error("main: layouts should share one scene")
	}
	if _, ok := BuiltinBackgroundJPEG("nope", LayoutCenter); ok {
		t.Error("unknown builtin should not be found")
	}
}
