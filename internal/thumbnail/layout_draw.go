package thumbnail

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"sync"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"

	epfont "easyPreparation_1.0/internal/font"
)

// 새 틀이 쓰는 글꼴 파일 (internal/font/fonts)
const (
	layoutFontSemi     = "Pretendard-SemiBold.ttf"     // 라벨·날짜·본문
	layoutFontHeavy    = "Pretendard-Black.ttf"        // 제목·예배 이름
	layoutFontSerif    = "NanumMyeongjo-ExtraBold.ttf" // 틀 3 의 말씀 제목
	layoutFontFallback = "NanumGothic-800.ttf"         // 위 글꼴에 없는 글자(한자 등)
)

var (
	layoutFontMu    sync.Mutex
	layoutFontCache = map[string]*truetype.Font{}
)

// loadFontFile — 내장 글꼴을 파일 이름으로 읽는다. 한 번 읽은 글꼴은 다시 풀지 않는다
func loadFontFile(fileName string) (*truetype.Font, error) {
	layoutFontMu.Lock()
	defer layoutFontMu.Unlock()
	if f, ok := layoutFontCache[fileName]; ok {
		return f, nil
	}
	data, err := epfont.GetFontByFileName(fileName)
	if err != nil {
		return nil, fmt.Errorf("load font %s: %w", fileName, err)
	}
	f, err := truetype.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse font %s: %w", fileName, err)
	}
	layoutFontCache[fileName] = f
	return f, nil
}

// painter — 1280×720 을 기준(설계 단위)으로 그린다. 실제 크기는 s 배
type painter struct {
	dst                          *image.RGBA
	s                            float64
	semi, heavy, serif, fallback *truetype.Font
	open                         []font.Face
	marks                        []box // 그린 글자·도형의 자리 (로고에 닿는지 보는 데 쓴다)
	cramped                      bool  // 로고를 피하느라 폭이 줄어 글이 "…" 으로 잘렸다
}

func newPainter(dst *image.RGBA) (*painter, error) {
	p := &painter{dst: dst, s: float64(dst.Bounds().Dx()) / 1280}
	for _, f := range []struct {
		dst  **truetype.Font
		file string
	}{{&p.semi, layoutFontSemi}, {&p.heavy, layoutFontHeavy}, {&p.serif, layoutFontSerif}, {&p.fallback, layoutFontFallback}} {
		ft, err := loadFontFile(f.file)
		if err != nil {
			return nil, err
		}
		*f.dst = ft
	}
	return p, nil
}

func (p *painter) close() {
	for _, f := range p.open {
		f.Close()
	}
}

// mface — 한 크기의 글꼴. 없는 글자는 fallback 글꼴로 그린다
type mface struct {
	size      float64 // 설계 단위 글자 크기
	asc, desc float64 // 설계 단위
	main, fb  *truetype.Font
	mainFace  font.Face
	fbFace    font.Face
}

func (m *mface) pick(r rune) font.Face {
	if m.fbFace != nil && m.main.Index(r) == 0 && m.fb.Index(r) != 0 {
		return m.fbFace
	}
	return m.mainFace
}

// run — 한 줄의 글자
type run struct {
	m       *mface
	text    string
	x, base float64 // 첫 글자 왼쪽, 기준선 (설계 단위)
	trackEm float64 // 자간 (em)
}

func (p *painter) face(f *truetype.Font, size float64) *mface {
	opt := &truetype.Options{Size: size * p.s, DPI: 72, Hinting: font.HintingNone}
	m := &mface{size: size, main: f, fb: p.fallback}
	m.mainFace = truetype.NewFace(f, opt)
	p.open = append(p.open, m.mainFace)
	if m.fb != nil && m.fb != f {
		m.fbFace = truetype.NewFace(m.fb, opt)
		p.open = append(p.open, m.fbFace)
	}
	mt := m.mainFace.Metrics()
	m.asc = float64(mt.Ascent) / 64 / p.s
	m.desc = float64(mt.Descent) / 64 / p.s
	return m
}

// inkWidth — 글자들의 폭(설계 단위). 자간은 글자 사이에만 넣는다
func (p *painter) inkWidth(m *mface, text string, trackEm float64) float64 {
	w, n := 0.0, 0
	for _, r := range text {
		a, _ := m.pick(r).GlyphAdvance(r)
		w += float64(a) / 64 / p.s
		n++
	}
	if n > 1 {
		w += trackEm * m.size * float64(n-1)
	}
	return w
}

// fitOne — 한 줄 글자가 maxW 에 들어갈 때까지 크기를 줄인다. 가장 작은 크기로도 넘치면 뒤를 자르고 "…" 을 붙인다
func (p *painter) fitOne(f *truetype.Font, text string, start, min, trackEm, maxW float64) (*mface, string) {
	size := start
	m := p.face(f, size)
	for p.inkWidth(m, text, trackEm) > maxW && size > min {
		size = math.Max(min, size-4)
		m = p.face(f, size)
	}
	return m, p.ellipsize(m, text, trackEm, maxW)
}

// ellipsize — maxW 를 넘으면 뒤를 자르고 "…" 을 붙인다
func (p *painter) ellipsize(m *mface, text string, trackEm, maxW float64) string {
	if p.inkWidth(m, text, trackEm) <= maxW {
		return text
	}
	return p.cutWithEllipsis(m, text, trackEm, maxW)
}

// cutWithEllipsis — "…" 을 붙인 채로 maxW 에 들어갈 때까지 뒤 글자를 뺀다
func (p *painter) cutWithEllipsis(m *mface, text string, trackEm, maxW float64) string {
	r := []rune(text)
	for len(r) > 0 {
		t := strings.TrimRight(string(r), " ") + "…"
		if p.inkWidth(m, t, trackEm) <= maxW {
			return t
		}
		r = r[:len(r)-1]
	}
	return "…"
}

// fitTitle — 줄 수(maxLines)와 폭(maxW)에 맞을 때까지 글자를 6 씩 줄인다.
// 가장 작은 크기(min)에서는 hardMax 줄까지 받아들이고, 그래도 넘치면 마지막 줄을 "…" 으로 끝낸다
func (p *painter) fitTitle(f *truetype.Font, text string, start, min, trackEm, maxW float64, maxLines, hardMax int, balanced bool) (*mface, []string) {
	size := start
	for {
		m := p.face(f, size)
		lines := p.wrap(m, text, trackEm, maxW, balanced)
		if len(lines) <= maxLines {
			return m, lines
		}
		if size <= min {
			if len(lines) > hardMax {
				lines = lines[:hardMax]
				lines[hardMax-1] = p.cutWithEllipsis(m, lines[hardMax-1], trackEm, maxW)
			}
			return m, lines
		}
		size = math.Max(min, size-6)
	}
}

// wrap — 낱말 단위로 줄을 나눈다. 한 낱말이 폭보다 길면 글자 단위로 자른다.
// balanced 면 줄 길이를 고르게 한다: 같은 줄 수를 유지하는 가장 좁은 폭으로 다시 나눈다(폭이 같으면 앞줄이 길다)
func (p *painter) wrap(m *mface, text string, trackEm, maxW float64, balanced bool) []string {
	var words []string
	for _, w := range strings.Fields(text) {
		words = append(words, p.splitLong(m, w, trackEm, maxW)...)
	}
	if len(words) == 0 {
		return nil
	}
	lines := p.greedy(m, words, trackEm, maxW)
	if !balanced || len(lines) < 2 {
		return lines
	}
	best := maxW
	for i := range words {
		for j := i; j < len(words); j++ {
			w := p.inkWidth(m, strings.Join(words[i:j+1], " "), trackEm)
			if w < best && len(p.greedy(m, words, trackEm, w)) <= len(lines) {
				best = w
			}
		}
	}
	return p.greedy(m, words, trackEm, best)
}

// splitLong — 폭보다 긴 낱말을 글자 단위로 자른다 (띄어쓰기 없는 긴 제목)
func (p *painter) splitLong(m *mface, word string, trackEm, maxW float64) []string {
	if p.inkWidth(m, word, trackEm) <= maxW {
		return []string{word}
	}
	var parts []string
	for r := []rune(word); len(r) > 0; {
		n := len(r)
		for n > 1 && p.inkWidth(m, string(r[:n]), trackEm) > maxW {
			n--
		}
		parts = append(parts, string(r[:n]))
		r = r[n:]
	}
	return parts
}

func (p *painter) greedy(m *mface, words []string, trackEm, maxW float64) []string {
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		if p.inkWidth(m, cur+" "+w, trackEm) <= maxW+0.01 {
			cur += " " + w
		} else {
			lines = append(lines, cur)
			cur = w
		}
	}
	return append(lines, cur)
}

func (p *painter) text(r run, c color.NRGBA) {
	p.marks = append(p.marks, p.runBox(r))
	p.drawRun(p.dst, r, image.NewUniform(c), 0)
}

func (p *painter) runBox(r run) box {
	return box{r.x, r.base - r.m.asc, r.x + p.inkWidth(r.m, r.text, r.trackEm), r.base + r.m.desc}
}

// cornerText — 모서리에 두는 교회 이름. r.base 에는 글자 위쪽을 넣는다. 로고에 닿으면 그리지 않는다
func (p *painter) cornerText(r run, logo box) {
	r.base += r.m.asc
	if !p.runBox(r).near(logo) {
		p.text(r, fade(white, 0.88))
	}
}

// touches — 그린 것 중에 로고에 닿거나 화면 위아래 끝에 붙은 것이 있는가
func (p *painter) touches(logo box) bool {
	for _, b := range p.marks {
		if b.near(logo) || b.y0 < 20 || b.y1 > 720-20 {
			return true
		}
	}
	return false
}

func (p *painter) drawRun(dst draw.Image, r run, src image.Image, dy float64) {
	dot := fixed.Point26_6{
		X: fixed.Int26_6(math.Round(r.x * p.s * 64)),
		Y: fixed.Int26_6(math.Round((r.base + dy) * p.s * 64)),
	}
	track := fixed.Int26_6(math.Round(r.trackEm * r.m.size * p.s * 64))
	for _, ch := range r.text {
		dr, mask, maskp, adv, ok := r.m.pick(ch).Glyph(dot, ch)
		if ok {
			draw.DrawMask(dst, dr, src, image.Point{}, mask, maskp, draw.Over)
		}
		dot.X += adv + track
	}
}

// shadow — 글자 뒤에 번진 그림자 (아래로 offY, 번짐 blur, 진하기 alpha)
func (p *painter) shadow(runs []run, offY, blur, alpha float64) {
	if len(runs) == 0 {
		return
	}
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, r := range runs {
		minX = math.Min(minX, r.x)
		maxX = math.Max(maxX, r.x+p.inkWidth(r.m, r.text, r.trackEm))
		minY = math.Min(minY, r.base-r.m.asc)
		maxY = math.Max(maxY, r.base+r.m.desc)
	}
	pad := blur * 1.5
	rect := image.Rect(
		int(math.Floor((minX-pad)*p.s)), int(math.Floor((minY-pad+offY)*p.s)),
		int(math.Ceil((maxX+pad)*p.s)), int(math.Ceil((maxY+pad+offY)*p.s)),
	).Intersect(p.dst.Rect)
	if rect.Empty() {
		return
	}
	mask := image.NewAlpha(rect)
	for _, r := range runs {
		p.drawRun(mask, r, image.Opaque, offY)
	}
	// 상자 흐림 3번이면 가우시안(표준편차 blur/2)에 가깝다
	rad := int(math.Round(blur*p.s/2 - 0.5))
	for i := 0; i < 3; i++ {
		boxBlur(mask, rad)
	}
	black := color.NRGBA{0, 0, 0, 255}
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if a := mask.AlphaAt(x, y).A; a > 0 {
				p.blend(x, y, black, float64(a)/255*alpha)
			}
		}
	}
}

// boxBlur — 반지름 r 의 상자 흐림 (가로 한 번, 세로 한 번)
func boxBlur(img *image.Alpha, r int) {
	if r <= 0 {
		return
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	buf := make([]int, max(w, h))
	div := 2*r + 1
	pass := func(get func(i int) uint8, set func(i int, v uint8), length int) {
		sum := 0
		for i := 0; i < length; i++ {
			buf[i] = int(get(i))
		}
		for i := 0; i <= r && i < length; i++ {
			sum += buf[i]
		}
		for i := 0; i < length; i++ {
			set(i, uint8(sum/div))
			if i-r >= 0 {
				sum -= buf[i-r]
			}
			if i+r+1 < length {
				sum += buf[i+r+1]
			}
		}
	}
	for y := 0; y < h; y++ {
		row := img.Pix[y*img.Stride : y*img.Stride+w]
		pass(func(i int) uint8 { return row[i] }, func(i int, v uint8) { row[i] = v }, w)
	}
	for x := 0; x < w; x++ {
		pass(func(i int) uint8 { return img.Pix[i*img.Stride+x] }, func(i int, v uint8) { img.Pix[i*img.Stride+x] = v }, h)
	}
}

// ── 도형·명암 ──

// blend — (x,y) 에 색 c 를 cov(0~1)만큼 얹는다. 캔버스는 불투명이다
func (p *painter) blend(x, y int, c color.NRGBA, cov float64) {
	if !(image.Point{X: x, Y: y}.In(p.dst.Rect)) {
		return
	}
	a := cov * float64(c.A) / 255
	if a <= 0 {
		return
	}
	i := p.dst.PixOffset(x, y)
	pix := p.dst.Pix[i : i+4 : i+4]
	pix[0] = uint8(float64(pix[0])*(1-a) + float64(c.R)*a + 0.5)
	pix[1] = uint8(float64(pix[1])*(1-a) + float64(c.G)*a + 0.5)
	pix[2] = uint8(float64(pix[2])*(1-a) + float64(c.B)*a + 0.5)
	pix[3] = 255
}

// roundRect — 모서리가 둥근 사각형(설계 단위). lineW 가 0 이면 채우고, 0 보다 크면 그 두께의 테두리만 그린다
func (p *painter) roundRect(x, y, w, h, r, lineW float64, c color.NRGBA) {
	p.marks = append(p.marks, box{x, y, x + w, y + h})
	s := p.s
	x, y, w, h, r, lineW = x*s, y*s, w*s, h*s, r*s, lineW*s
	r = math.Min(r, math.Min(w, h)/2)
	for py := int(math.Floor(y)); py < int(math.Ceil(y+h)); py++ {
		for px := int(math.Floor(x)); px < int(math.Ceil(x+w)); px++ {
			fx, fy := float64(px)+0.5, float64(py)+0.5
			cov := rrCover(fx, fy, x, y, w, h, r)
			if lineW > 0 {
				cov -= rrCover(fx, fy, x+lineW, y+lineW, w-2*lineW, h-2*lineW, math.Max(r-lineW, 0))
			}
			if cov > 0 {
				p.blend(px, py, c, cov)
			}
		}
	}
}

// rrCover — 점이 둥근 사각형에 덮이는 정도 (가장자리 1px 을 부드럽게)
func rrCover(px, py, x, y, w, h, r float64) float64 {
	qx := math.Abs(px-(x+w/2)) - (w/2 - r)
	qy := math.Abs(py-(y+h/2)) - (h/2 - r)
	d := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - r
	return math.Max(0, math.Min(1, 0.5-d))
}

// darken — 화면 전체에 검정을 alphaAt(u,v) 만큼 덮는다 (u,v 는 0~1)
func (p *painter) darken(alphaAt func(u, v float64) float64) {
	b := p.dst.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		v := (float64(y-b.Min.Y) + 0.5) / h
		i := p.dst.PixOffset(b.Min.X, y)
		for x := 0; x < b.Dx(); x++ {
			if a := alphaAt((float64(x)+0.5)/w, v); a > 0 {
				k := 1 - a
				p.dst.Pix[i] = uint8(float64(p.dst.Pix[i])*k + 0.5)
				p.dst.Pix[i+1] = uint8(float64(p.dst.Pix[i+1])*k + 0.5)
				p.dst.Pix[i+2] = uint8(float64(p.dst.Pix[i+2])*k + 0.5)
			}
			i += 4
		}
	}
}

// scrimCenter — 가운데 글자 뒤만 살짝 어둡게
func scrimCenter(u, v float64) float64 {
	t := math.Hypot((u-0.5)/0.62, (v-0.5)/0.46)
	if t >= 1 {
		return 0
	}
	return 0.34 * (1 - t)
}

// scrimLeft — 왼쪽 글자 뒤를 어둡게, 오른쪽으로 갈수록 옅게
func scrimLeft(u float64) float64 {
	switch {
	case u < 0.44:
		return 0.52 - 0.22*u/0.44
	case u < 0.74:
		return 0.30 * (1 - (u-0.44)/0.30)
	}
	return 0
}

// vignette — 네 귀퉁이를 어둡게
func vignette(u, v float64) float64 {
	t := math.Hypot((u-0.5)/0.7071, (v-0.46)/0.7637)
	if t <= 0.52 {
		return 0
	}
	return 0.42 * (math.Min(t, 1) - 0.52) / 0.48
}

func both(a, b float64) float64 { return 1 - (1-a)*(1-b) }

func fade(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(math.Round(float64(c.A) * a))
	return c
}

// dimForText — 사용자가 올린 배경이 밝으면 흰 글자가 읽히도록 전체를 어둡게 한다.
// 평균 밝기가 target(0~1)보다 높을 때만 target 까지 낮추고(최대 72%), 어두운 배경은 그대로 둔다
func dimForText(canvas *image.RGBA, target float64) {
	b := canvas.Bounds()
	n := b.Dx() * b.Dy()
	if n == 0 {
		return
	}
	var sum float64
	for y := b.Min.Y; y < b.Max.Y; y++ {
		i := canvas.PixOffset(b.Min.X, y)
		for x := 0; x < b.Dx(); x++ {
			sum += 0.299*float64(canvas.Pix[i]) + 0.587*float64(canvas.Pix[i+1]) + 0.114*float64(canvas.Pix[i+2])
			i += 4
		}
	}
	mean := sum / float64(n) / 255
	if mean <= target {
		return
	}
	k := 1 - math.Min(0.72, 1-target/mean)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		i := canvas.PixOffset(b.Min.X, y)
		for x := 0; x < b.Dx(); x++ {
			canvas.Pix[i] = uint8(float64(canvas.Pix[i])*k + 0.5)
			canvas.Pix[i+1] = uint8(float64(canvas.Pix[i+1])*k + 0.5)
			canvas.Pix[i+2] = uint8(float64(canvas.Pix[i+2])*k + 0.5)
			i += 4
		}
	}
}
