package thumbnail

import (
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestGenerateClassicUnchanged — 틀 고르기를 넣기 전의 "지금 모양" 결과(픽셀)가 그대로인지 본다.
// 기준값은 틀 코드를 넣기 전 master(1408b98)에서 뽑았다. 일부러 모양을 바꾼 게 아니라면 이 값이 달라지면 안 된다
func TestGenerateClassicUnchanged(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		// 그림 크기를 조절하는 소수 계산이 CPU 마다 조금 달라 픽셀이 다를 수 있다
		t.Skip("golden hashes were captured on amd64")
	}
	dir := t.TempDir()
	bg := filepath.Join(dir, "bg.png")
	writeTestPNG(t, bg, gradientImage(1920, 1080))
	logo := filepath.Join(dir, "logo.png")
	writeTestPNG(t, logo, logoImage())

	cases := []struct {
		name string
		cfg  GenerateConfig
		want string
	}{
		{"no-background", GenerateConfig{DateLabel: "26.12.27 주일예배", SermonTitle: "평안을 너희에게 주노라", Scripture: "요한복음 14:25-31"},
			"6e09ab70f5501b7deb824dbe2587bbe10a40febbfca4a33fe9c6bf2540c6f6a0"},
		{"background-long-title", GenerateConfig{BackgroundPath: bg, DateLabel: "26.12.27 주일예배", SermonTitle: "너희는 먼저 그의 나라와 그의 의를 구하라 그리하면 이 모든 것을 너희에게 더하시리라", Scripture: "마태복음 6:25-34"},
			"1deb17b58499456e5affe77811f9ba227c69bef50d629710baeef629e7a84013"},
		{"logo", GenerateConfig{BackgroundPath: bg, DateLabel: "26.12.27 주일예배", SermonTitle: "평안을 너희에게 주노라", Scripture: "요한복음 14:25-31", LogoPath: logo},
			"1d41884b7630164e22583962384c30d7456e597dd2f3d6935170d57f7f8822b3"},
		{"no-sermon-title", GenerateConfig{DateLabel: "26.12.25 성탄예배", Scripture: "누가복음 2:1-14"},
			"1efe1b1d6381faf3e01c95c4e3094376b974568bbbe201ef13bb5e609a73d111"},
		{"text-styles", GenerateConfig{BackgroundPath: bg, DateLabel: "26.12.30 수요예배", SermonTitle: "기도의 자리로", Scripture: "마태복음 6:5-13", LogoPath: logo, LogoPosition: "top-left", LogoSizePercent: 10,
			TextStyles: &TextStyles{
				Header: TextStyle{FontName: "NanumBrush", Size: 60, Color: "#ffd774"},
				Main:   TextStyle{FontName: "NanumGothicBold", Size: 120, Color: "#ffffff"},
				Footer: TextStyle{FontName: "NanumGothic", Size: 40, Color: "#9fd8ff"},
			}},
			"078e9185292ab6708cc8bd6a18edea5c6d0d707feafd07904f452061a4d380af"},
	}
	for _, c := range cases {
		c.cfg.OutputPath = filepath.Join(dir, c.name+".png")
		if _, err := Generate(c.cfg); err != nil {
			t.Fatalf("%s: Generate failed: %v", c.name, err)
		}
		got := pixelHash(t, c.cfg.OutputPath)
		if got != c.want {
			t.Errorf("%s: classic output changed: got %s want %s", c.name, got, c.want)
		}
	}
}

// pixelHash — PNG 를 풀어 픽셀만 해시한다 (PNG 압축 방식이 달라져도 값이 같게)
func pixelHash(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
	sum := sha256.Sum256(rgba.Pix)
	return hex.EncodeToString(sum[:])
}

func writeTestPNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

// gradientImage — 매번 같은 값이 나오는 시험용 배경
func gradientImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{uint8(40 + x*120/w), uint8(60 + y*100/h), uint8(140 - x*60/w), 255})
		}
	}
	return img
}

// logoImage — 반투명 테두리가 있는 시험용 로고
func logoImage() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 300, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 300; x++ {
			a := uint8(255)
			if x < 20 || x >= 280 || y < 20 || y >= 100 {
				a = 96
			}
			img.SetNRGBA(x, y, color.NRGBA{250, 250, 250, a})
		}
	}
	return img
}
