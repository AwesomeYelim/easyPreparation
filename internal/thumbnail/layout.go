package thumbnail

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
)

// 틀 이름 (설정의 layout 값)
const (
	LayoutClassic = "classic" // 지금 모양 — 가운데 세 줄. Generate 가 그린다
	LayoutCenter  = "center"  // 틀 1 — 가운데 정렬 + 아래 정보 띠
	LayoutLeft    = "left"    // 틀 2 — 왼쪽 정렬 + 큰 제목
	LayoutCard    = "card"    // 틀 3 — 테두리 카드 + 명조 제목
)

// LayoutConfig — 새 틀(LayoutCenter·LayoutLeft·LayoutCard) 생성 설정.
// 글꼴·크기·자리는 틀이 정한다(지금 모양의 TextStyles 는 쓰지 않는다)
type LayoutConfig struct {
	Layout string

	Background image.Image // 배경 그림 (nil 이면 단색)
	Builtin    string      // 배경이 기본 제공 배경이면 그 이름 — 강조색을 맞추고 밝기 보정을 하지 않는다

	Church      string // 교회 이름
	Label       string // 예배 이름 (주일예배, 성탄예배 …)
	DateText    string // "2026. 12. 27"
	SermonTitle string // 말씀 제목
	Scripture   string // 본문
	// 위 다섯 칸은 빈 값이면 그리지 않는다

	LogoPath        string
	LogoPosition    string  // "top-left" | "top-right" | "bottom-left" | 그 밖은 오른쪽 아래
	LogoSizePercent float64 // 캔버스 폭 %

	OutputPath string // GenerateLayout 이 저장할 경로
	Width      int    // 기본 1280
	Height     int    // 기본 720
}

// layoutInput — 틀이 그리는 글자와 강조색, 피해야 할 로고 자리
type layoutInput struct {
	church, label, date, title, scripture string
	accent                                color.NRGBA
	logo                                  box
	beside                                bool // 글자가 로고에 닿아서 로고 옆에 남은 자리에 다시 그리는 중
}

// column — 글자를 놓을 가로 자리(왼쪽 끝, 오른쪽 끝). 보통은 틀이 정한 x0~x1 이고,
// 로고에 닿아 다시 그릴 때는 로고 옆에 남은 자리다(margin 은 화면 끝에서 띄우는 거리)
func (in layoutInput) column(x0, x1, margin float64) (float64, float64) {
	switch {
	case !in.beside:
		return x0, x1
	case in.logo.x0+in.logo.x1 < 1280:
		return in.logo.x1 + 24, 1280 - margin
	}
	return margin, in.logo.x0 - 24
}

// box — 설계 단위(1280×720 기준) 사각형. 비어 있으면 없는 것이다
type box struct{ x0, y0, x1, y1 float64 }

func (b box) empty() bool { return b.x1 <= b.x0 || b.y1 <= b.y0 }

// near — 로고에 닿는가 (둘레 12 안쪽까지 닿은 것으로 본다)
func (b box) near(logo box) bool {
	return !logo.empty() && b.x0 < logo.x1+12 && b.x1 > logo.x0-12 && b.y0 < logo.y1+12 && b.y1 > logo.y0-12
}

// 새 틀에서 로고를 모서리에서 띄우는 거리(1280 기준). 틀 3 의 테두리(30) 안쪽에 들어오게 한다
const layoutLogoPadding = 44

// 올린 배경이 이보다 밝으면(평균, 0~1) 흰 글자가 읽히도록 이 값까지 어둡게 한다
const layoutDimTarget = 0.30

// RenderLayout — 새 틀로 그린 그림을 돌려준다.
// 그리다 잘못되면(panic 포함) 오류를 돌려준다. 부르는 쪽은 그때 지금 모양(Generate)으로 그린다
func RenderLayout(cfg LayoutConfig) (canvas *image.RGBA, err error) {
	defer func() {
		if r := recover(); r != nil {
			canvas, err = nil, fmt.Errorf("layout %q render panic: %v", cfg.Layout, r)
		}
	}()
	if cfg.Layout != LayoutCenter && cfg.Layout != LayoutLeft && cfg.Layout != LayoutCard {
		return nil, fmt.Errorf("unknown layout %q", cfg.Layout)
	}
	if cfg.Width <= 0 {
		cfg.Width = 1280
	}
	if cfg.Height <= 0 {
		cfg.Height = 720
	}

	// 배경: 비율을 유지하고 가운데를 잘라 채운다. 없으면 단색
	canvas = image.NewRGBA(image.Rect(0, 0, cfg.Width, cfg.Height))
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{color.RGBA{25, 25, 55, 255}}, image.Point{}, draw.Src)
	if bg := cfg.Background; bg != nil && !bg.Bounds().Empty() {
		xdraw.CatmullRom.Scale(canvas, canvas.Bounds(), bg, coverCropSrcBounds(bg.Bounds(), canvas.Bounds()), xdraw.Over, nil)
		if cfg.Builtin == "" {
			dimForText(canvas, layoutDimTarget)
		}
	}

	p, err := newPainter(canvas)
	if err != nil {
		return nil, err
	}
	defer p.close()

	// 로고 자리를 먼저 정해 틀이 피하게 한다. 로고 실패는 지금 모양과 같이 무시하고 계속한다
	var logo *image.RGBA
	var logoRect image.Rectangle
	if cfg.LogoPath != "" {
		logo, logoRect, _ = placeLogo(GenerateConfig{
			LogoPath: cfg.LogoPath, LogoPosition: cfg.LogoPosition, LogoSizePercent: cfg.LogoSizePercent,
			Width: cfg.Width, Height: cfg.Height,
		}, int(layoutLogoPadding*p.s+0.5))
	}

	in := layoutInput{
		church:    oneLine(cfg.Church),
		label:     oneLine(cfg.Label),
		date:      oneLine(cfg.DateText),
		title:     oneLine(cfg.SermonTitle),
		scripture: oneLine(cfg.Scripture),
		accent:    accentFor(cfg.Builtin),
	}
	drawText := p.layoutCenter
	switch cfg.Layout {
	case LayoutLeft:
		drawText = p.layoutLeft
	case LayoutCard:
		drawText = p.layoutCard
	}
	if logo == nil {
		drawText(in)
		return canvas, nil
	}

	in.logo = box{float64(logoRect.Min.X) / p.s, float64(logoRect.Min.Y) / p.s, float64(logoRect.Max.X) / p.s, float64(logoRect.Max.Y) / p.s}
	plain := append([]uint8(nil), canvas.Pix...)
	drawText(in)
	if p.cramped || p.touches(in.logo) {
		// 글자가 로고나 화면 위아래 끝에 닿거나, 로고를 피하느라 잘렸으면 지우고 로고 옆에 남은 자리에 다시 그린다
		copy(canvas.Pix, plain)
		in.beside = true
		drawText(in)
	}
	draw.Draw(canvas, logoRect, logo, image.Point{}, draw.Over)
	return canvas, nil
}

// GenerateLayout — 새 틀로 그려 PNG 로 저장한다
func GenerateLayout(cfg LayoutConfig) (string, error) {
	canvas, err := RenderLayout(cfg)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(cfg.OutputPath), 0755); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}
	out, err := os.Create(cfg.OutputPath)
	if err != nil {
		return "", fmt.Errorf("create output file: %w", err)
	}
	defer out.Close()
	if err := png.Encode(out, canvas); err != nil {
		return "", fmt.Errorf("encode png: %w", err)
	}
	return cfg.OutputPath, nil
}

// oneLine — 앞뒤 공백을 떼고 줄바꿈·겹친 공백을 한 칸으로 만든다
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

var white = color.NRGBA{255, 255, 255, 255}

// ── 틀 1: 가운데 정렬 + 아래 정보 띠 ──
func (p *painter) layoutCenter(in layoutInput) {
	x0, x1 := in.column(110, 1170, 64)
	cx, colW := (x0+x1)/2, x1-x0
	p.darken(func(u, v float64) float64 { return both(scrimCenter(u-(cx-640)/1280, v), vignette(u, v)) })

	if in.church != "" {
		p.cornerText(run{p.face(p.semi, 26), in.church, 64, 50, 0.32}, in.logo)
	}

	// 예배 이름 — 테두리만 있는 알약
	if in.label != "" {
		m, label := p.fitOne(p.semi, in.label, 39, 24, 0.16, math.Min(900, colW-100))
		tw := p.inkWidth(m, label, 0.16)
		w := tw + 2*0.16*m.size + 80 + 5
		h := m.asc + m.desc + 23 + 5
		x, y := cx-w/2, 122.0
		p.roundRect(x, y, w, h, h/2, 0, color.NRGBA{0, 0, 0, 46})
		p.roundRect(x, y, w, h, h/2, 2.5, in.accent)
		p.text(run{m, label, cx - tw/2, y + 2.5 + 11 + m.asc, 0.16}, in.accent)
	}

	// 말씀 제목 — 두 줄 이상이면 첫 줄을 강조색으로
	if in.title != "" {
		m, lines := p.fitTitle(p.heavy, in.title, 124, 70, -0.012, colW, 2, 3, true)
		lh := 1.14 * m.size
		top := 360 - 0.52*lh*float64(len(lines))
		runs := make([]run, len(lines))
		for i, line := range lines {
			w := p.inkWidth(m, line, -0.012)
			runs[i] = run{m, line, cx - w/2, top + float64(i)*lh + (lh-(m.asc+m.desc))/2 + m.asc, -0.012}
		}
		p.shadow(runs, 6, 30, 0.5)
		for i, r := range runs {
			col := white
			if len(runs) >= 2 && i == 0 {
				col = in.accent
			}
			p.text(r, col)
		}
	}

	// 아래 정보 띠 — 본문 | 날짜
	var parts []string
	for _, s := range []string{in.scripture, in.date} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) > 0 {
		const gap = 28.0
		maxW := 1280.0 - 2*64
		if in.beside {
			maxW = colW
		} else if lg := in.logo; !lg.empty() && lg.y1 > 560 && lg.y0 < 660 {
			// 로고가 띠 옆(아래 모서리)에 있으면 띠가 닿지 않게 폭을 줄인다
			half := lg.x0 - 24 - 640
			if lg.x0 < 640 {
				half = 640 - 24 - lg.x1
			}
			maxW = math.Max(320, math.Min(maxW, 2*half))
		}
		barW := func(m *mface) float64 {
			w := 84.0 + 4
			for i, s := range parts {
				if i > 0 {
					w += gap*2 + 2
				}
				w += p.inkWidth(m, s, 0)
			}
			return w
		}
		size := 41.0
		m := p.face(p.semi, size)
		for barW(m) > maxW && size > 26 {
			size -= 3
			m = p.face(p.semi, size)
		}
		if over := barW(m) - maxW; over > 0 {
			// 가장 작은 글자로도 넘치면 본문(첫 칸)을 줄인다
			p.cramped = maxW < 1280-2*64
			parts[0] = p.ellipsize(m, parts[0], 0, p.inkWidth(m, parts[0], 0)-over)
		}
		w := barW(m)
		h := m.asc + m.desc + 27 + 4
		x, y := cx-w/2, 720-70-h
		p.roundRect(x, y, w, h, 14, 0, color.NRGBA{0, 0, 0, 66})
		p.roundRect(x, y, w, h, 14, 2, fade(white, 0.6))
		cx := x + 2 + 42
		for i, s := range parts {
			if i > 0 {
				p.roundRect(cx+gap, y+h/2-17, 2, 34, 0, 0, fade(white, 0.55))
				cx += gap*2 + 2
			}
			p.text(run{m, s, cx, y + 2 + 13 + m.asc, 0}, white)
			cx += p.inkWidth(m, s, 0)
		}
	}
}

// ── 틀 2: 왼쪽 정렬 + 큰 제목 ──
func (p *painter) layoutLeft(in layoutInput) {
	left, right := in.column(92, 912, 92)
	colW := math.Min(820, right-left)
	p.darken(func(u, v float64) float64 { return both(scrimLeft(u-(left-92)/1280), vignette(u, v)) })

	if in.church != "" {
		m := p.face(p.semi, 26)
		w := p.inkWidth(m, in.church, 0.32)
		p.cornerText(run{m, in.church, 1280 - 64 - 0.32*26 - w, 50, 0.32}, in.logo)
	}

	dateM := p.face(p.semi, 37)
	dateW := 0.0
	if in.date != "" {
		dateW = p.inkWidth(dateM, in.date, 0.05) + 22
	}
	pillM, label := p.fitOne(p.heavy, in.label, 37, 24, 0.06, colW-dateW-52-0.06*37)
	scrM, scripture := p.fitOne(p.semi, in.scripture, 47, 30, 0, colW)
	hasRow := label != "" || in.date != ""
	rowH := pillM.asc + pillM.desc + 19

	var titleM *mface
	var lines []string
	titleH := 0.0
	if in.title != "" {
		titleM, lines = p.fitTitle(p.heavy, in.title, 130, 70, -0.015, colW, 3, 4, false)
		titleH = 1.12 * titleM.size * float64(len(lines))
	}

	// 세로 가운데에 맞추기 위한 전체 높이
	total := titleH
	if hasRow {
		total += rowH
		if in.title != "" {
			total += 30
		}
	}
	if scripture != "" {
		total += 36 + 8 + 24 + scrM.asc + scrM.desc
	}
	top, bottom := 0.0, 720.0
	if lg := in.logo; !lg.empty() && lg.x0 < left+colW && lg.x1 > left {
		// 로고가 글자 기둥 위나 아래에 있으면 그만큼 비켜서 가운데를 잡는다
		if (lg.y0+lg.y1)/2 < 360 {
			top = lg.y1 + 16
		} else {
			bottom = lg.y0 - 16
		}
	}
	y := top + math.Max(0, (bottom-top-total)/2)

	// 예배 이름(채운 라벨) + 날짜
	if hasRow {
		x := left
		if label != "" {
			tw := p.inkWidth(pillM, label, 0.06)
			w := tw + 0.06*pillM.size + 52
			p.roundRect(x, y, w, rowH, 10, 0, in.accent)
			p.text(run{pillM, label, x + 26, y + 9 + pillM.asc, 0.06}, color.NRGBA{0x0f, 0x14, 0x20, 255})
			x += w + 22
		}
		if in.date != "" {
			top := y + (rowH-(dateM.asc+dateM.desc))/2
			p.text(run{dateM, in.date, x, top + dateM.asc, 0.05}, fade(white, 0.92))
		}
		y += rowH
		if in.title != "" {
			y += 30
		}
	}

	// 말씀 제목 — 두 줄 이상이면 마지막 줄을 강조색으로
	if in.title != "" {
		lh := 1.12 * titleM.size
		runs := make([]run, len(lines))
		for i, line := range lines {
			runs[i] = run{titleM, line, left, y + float64(i)*lh + (lh-(titleM.asc+titleM.desc))/2 + titleM.asc, -0.015}
		}
		p.shadow(runs, 6, 28, 0.55)
		for i, r := range runs {
			col := white
			if len(runs) >= 2 && i == len(runs)-1 {
				col = in.accent
			}
			p.text(r, col)
		}
		y += titleH
	}

	// 짧은 줄 + 본문
	if scripture != "" {
		y += 36
		p.roundRect(left, y, 96, 8, 4, 0, in.accent)
		y += 8 + 24
		p.text(run{scrM, scripture, left, y + scrM.asc, 0}, white)
	}
}

// ── 틀 3: 테두리 카드 — 예배 이름은 작게, 말씀 제목(명조)을 가장 크게 ──
func (p *painter) layoutCard(in layoutInput) {
	x0, x1 := in.column(120, 1160, 64)
	cx, colW := (x0+x1)/2, x1-x0
	p.darken(func(u, v float64) float64 { return both(scrimCenter(u-(cx-640)/1280, v), vignette(u, v)) })
	p.roundRect(30, 30, 1220, 660, 6, 2, fade(white, 0.4))
	p.marks = nil // 테두리는 로고를 둘러싸는 것이라 "닿음"에서 뺀다

	if in.church != "" {
		m := p.face(p.semi, 28)
		w := p.inkWidth(m, in.church, 0.5)
		p.text(run{m, in.church, cx - w/2, 84 + m.asc, 0.5}, fade(white, 0.92))
	}

	// 예배 이름 — 강조색, 양옆에 가는 줄. 길면 줄인다(자리가 좁으면 줄부터 짧게)
	if in.label != "" {
		rule := 150.0
		if in.beside {
			rule = 40
		}
		m, label := p.fitOne(p.semi, in.label, 38, 24, 0.12, colW-2*(rule+26))
		boxW := p.inkWidth(m, label, 0.12) + 0.12*m.size
		x := cx - (rule+26+boxW+26+rule)/2
		cy := 176 + (m.asc+m.desc)/2
		line := fade(in.accent, 0.75)
		p.roundRect(x, cy-1, rule, 2, 0, 0, line)
		p.text(run{m, label, x + rule + 26, 176 + m.asc, 0.12}, in.accent)
		p.roundRect(x+rule+26+boxW+26, cy-1, rule, 2, 0, 0, line)
	}

	// 가운데에 놓는 줄이 로고에 닿지 않는 폭 — 로고가 그 높이(y0~y1)에 걸칠 때만 줄인다 (틀 1 의 띠와 같은 규칙)
	clearW := func(y0, y1 float64) float64 {
		lg := in.logo
		if in.beside || lg.empty() || lg.y1 <= y0 || lg.y0 >= y1 {
			return colW
		}
		half := lg.x0 - 24 - 640
		if lg.x0 < 640 {
			half = 640 - 24 - lg.x1
		}
		return math.Max(320, math.Min(1040, 2*half))
	}

	// 아래 한 줄 — 본문 · 날짜
	const footSep = "  ·  "
	foot := in.scripture
	if foot != "" && in.date != "" {
		foot += footSep
	}
	foot += in.date
	footH := 0.0
	if foot != "" {
		m := p.face(p.semi, 39)
		footH = m.asc + m.desc
	}

	// 말씀 제목(명조, 따옴표) — 가장 크게. 아래 한 줄과 한 덩어리로 세로 가운데에 둔다
	var titleM *mface
	var lines []string
	var titleH, gap, y float64
	place := func(maxW float64) {
		if in.title != "" {
			titleM, lines = p.fitTitle(p.serif, "“"+in.title+"”", 112, 56, 0, maxW, 2, 3, true)
			titleH = 1.3 * titleM.size * float64(len(lines))
			if footH > 0 {
				gap = 22
			}
		}
		y = 236 + (640-236-(titleH+gap+footH))/2 // 가장 큰 경우(112 두 줄 + 아래 줄)도 이 높이 안에 든다
	}
	place(colW)
	if w := clearW(y, y+titleH); w < colW {
		// 제목이 로고 높이에 걸치면 로고 옆 폭 안에서 다시 맞춘다
		place(w)
		p.cramped = in.title != "" && strings.HasSuffix(lines[len(lines)-1], "…")
	}

	if in.title != "" {
		lh := 1.3 * titleM.size
		runs := make([]run, len(lines))
		for i, line := range lines {
			w := p.inkWidth(titleM, line, 0)
			runs[i] = run{titleM, line, cx - w/2, y + float64(i)*lh + (lh-(titleM.asc+titleM.desc))/2 + titleM.asc, 0}
		}
		p.shadow(runs, 6, 28, 0.5)
		for _, r := range runs {
			p.text(r, white)
		}
		y += titleH + gap
	}

	if foot != "" {
		maxW := clearW(y, y+footH)
		m, text := p.fitOne(p.semi, foot, 39, 26, 0.04, maxW)
		p.cramped = p.cramped || (maxW < colW && text != foot)
		if over := p.inkWidth(m, foot, 0.04) - maxW; over > 0 && in.scripture != "" && in.date != "" {
			// 가장 작은 글자로도 넘치면 날짜는 남기고 본문을 줄인다
			text = p.ellipsize(m, in.scripture, 0.04, p.inkWidth(m, in.scripture, 0.04)-over) + footSep + in.date
		}
		w := p.inkWidth(m, text, 0.04)
		r := run{m, text, cx - w/2, y + (footH-(m.asc+m.desc))/2 + m.asc, 0.04}
		p.shadow([]run{r}, 3, 12, 0.5) // 배경의 밝은 자리(눈 언덕 등)에 걸쳐도 읽히게
		p.text(r, fade(white, 0.9))
	}
}
