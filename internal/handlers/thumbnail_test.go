package handlers

import (
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"easyPreparation_1.0/internal/thumbnail"
)

// saveThumbnailConfigForTest — 시험용 썸네일 설정을 저장하고, 시험이 끝나면 지운다
func saveThumbnailConfigForTest(t *testing.T, cfg thumbnail.ThumbnailConfig) {
	t.Helper()
	if err := thumbnail.SaveConfig(&cfg); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		os.Remove(filepath.Join(os.Getenv("EASYPREP_DATA_DIR"), "data", "thumbnail_config.json"))
	})
}

var thumbnailTestDate = time.Date(2026, 12, 27, 0, 0, 0, 0, time.Local)

// TestThumbnailJob — 설정에서 틀·배경·글자를 어떻게 정하는지
func TestThumbnailJob(t *testing.T) {
	// 올린 배경 파일 하나 (설정에는 업로드 때처럼 상대 경로로 적힌다)
	uploaded := "data/templates/thumbnail/wed_worship.png"
	abs := filepath.Join(os.Getenv("EASYPREP_DATA_DIR"), filepath.FromSlash(uploaded))
	if err := os.MkdirAll(filepath.Dir(abs), 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(abs)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 16, 9))); err != nil {
		t.Fatal(err)
	}
	f.Close()
	t.Cleanup(func() { os.Remove(abs) })

	saveThumbnailConfigForTest(t, thumbnail.ThumbnailConfig{Defaults: map[string]thumbnail.DefaultTheme{
		"main_worship":  {Background: ""},                                           // 안 올림
		"after_worship": {Background: "data/templates/thumbnail/after_worship.png"}, // 설정만 있고 파일이 없음
		"wed_worship":   {Background: uploaded},                                     // 올린 파일
		"fri_worship":   {Background: "builtin:xmas"},                               // 고른 기본 제공 배경
	}})

	// 틀을 고른 적이 없으면 틀 1. 새 틀에는 예배 이름과 날짜를 따로 넘긴다
	job, err := newThumbnailJob("main_worship", thumbnailTestDate, "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if job.layout != thumbnail.LayoutCenter || job.modern.Layout != thumbnail.LayoutCenter {
		t.Errorf("layout: got %q, want center", job.layout)
	}
	if job.modern.Label != "주일예배" || job.modern.DateText != "2026. 12. 27" {
		t.Errorf("modern label/date: %q / %q", job.modern.Label, job.modern.DateText)
	}
	if job.classic.DateLabel != "26.12.27 주일예배" {
		t.Errorf("classic header: %q", job.classic.DateLabel)
	}

	// 배경: 비었거나 파일이 없으면 예배별 기본 제공 배경, 올린 파일은 그대로, 고른 기본 제공 배경은 그 이름
	for worshipType, wantBuiltin := range map[string]string{"main_worship": "main", "after_worship": "after", "wed_worship": "", "fri_worship": "xmas"} {
		job, err := newThumbnailJob(worshipType, thumbnailTestDate, "", "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		if job.modern.Builtin != wantBuiltin || job.modern.Background == nil || job.classic.BackgroundImage == nil {
			t.Errorf("%s: builtin %q (want %q), background set: %v/%v", worshipType, job.modern.Builtin, wantBuiltin, job.modern.Background != nil, job.classic.BackgroundImage != nil)
		}
	}

	// 화면에서 고친 글자: 새 틀은 예배 이름을, 지금 모양은 위 줄 전체를 바꾼다
	job, err = newThumbnailJob("main_worship", thumbnailTestDate, "성탄 축하예배", "기쁘다 구주 오셨네", "누가복음 2:1-14", "")
	if err != nil {
		t.Fatal(err)
	}
	if job.modern.Label != "성탄 축하예배" || job.classic.DateLabel != "성탄 축하예배" {
		t.Errorf("header override: modern %q, classic %q", job.modern.Label, job.classic.DateLabel)
	}
	if job.modern.SermonTitle != "기쁘다 구주 오셨네" || job.modern.Scripture != "누가복음 2:1-14" || job.classic.SermonTitle != "기쁘다 구주 오셨네" || job.classic.Scripture != "누가복음 2:1-14" {
		t.Errorf("text override not applied: %+v", job.modern)
	}

	// 미리보기의 틀 고르기는 저장된 틀보다 먼저다
	if job, _ := newThumbnailJob("main_worship", thumbnailTestDate, "", "", "", thumbnail.LayoutClassic); job.layout != thumbnail.LayoutClassic {
		t.Errorf("layout override: got %q, want classic", job.layout)
	}
	saveThumbnailConfigForTest(t, thumbnail.ThumbnailConfig{Layout: thumbnail.LayoutCard})
	if job, _ := newThumbnailJob("main_worship", thumbnailTestDate, "", "", "", ""); job.layout != thumbnail.LayoutCard {
		t.Errorf("saved layout: got %q, want card", job.layout)
	}
}

// TestThumbnailJobSpecialName — 썸네일 탭의 예배 이름 칸이 저장하는 모양(이름만 있고 배경 없음)의 기념 예배 등록이,
// 방송 시작 때처럼 글자를 따로 넘기지 않아도 썸네일과 방송 제목에 들어간다
func TestThumbnailJobSpecialName(t *testing.T) {
	saveThumbnailConfigForTest(t, thumbnail.ThumbnailConfig{Specials: []thumbnail.SpecialDate{
		{Date: thumbnailTestDate.Format("2006-01-02"), Label: "성탄 축하예배", TitleOverride: "성탄 축하예배"},
	}})
	job, err := newThumbnailJob(thumbnail.SpecialWorship, thumbnailTestDate, "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if job.modern.Label != "성탄 축하예배" || job.classic.DateLabel != "26.12.27 성탄 축하예배" {
		t.Errorf("registered name: modern %q, classic %q", job.modern.Label, job.classic.DateLabel)
	}
	if job.modern.Builtin != "main" {
		t.Errorf("no background chosen: builtin %q, want the default for the service", job.modern.Builtin)
	}
	cfg, err := thumbnail.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if _, title := cfg.ResolveTheme(thumbnail.SpecialWorship, thumbnailTestDate, "말씀 제목", "요한복음 1:1"); !strings.Contains(title, "성탄 축하예배") {
		t.Errorf("broadcast title %q does not carry the registered name", title)
	}

	// 등록이 없는 날은 "기념 예배"
	nextDay := thumbnailTestDate.AddDate(0, 0, 1)
	if job, _ := newThumbnailJob(thumbnail.SpecialWorship, nextDay, "", "", "", ""); job.modern.Label != "기념 예배" {
		t.Errorf("unregistered day: label %q, want 기념 예배", job.modern.Label)
	}
}

// TestThumbnailJobLogo — 새 틀은 로고 크기가 0(화면의 "없음")이면 로고를 넣지 않는다
func TestThumbnailJobLogo(t *testing.T) {
	logo := filepath.Join(os.Getenv("EASYPREP_DATA_DIR"), "data", "logo.png")
	f, err := os.Create(logo)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 30, 10))); err != nil {
		t.Fatal(err)
	}
	f.Close()
	t.Cleanup(func() { os.Remove(logo) })

	for size, wantLogo := range map[float64]bool{0: false, 12: true} {
		saveThumbnailConfigForTest(t, thumbnail.ThumbnailConfig{LogoSizePercent: size, LogoPosition: "top-left"})
		job, err := newThumbnailJob("main_worship", thumbnailTestDate, "", "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		if (job.modern.LogoPath != "") != wantLogo {
			t.Errorf("logo size %v: modern logo path %q, want logo %v", size, job.modern.LogoPath, wantLogo)
		}
		if job.classic.LogoPath != logo {
			t.Errorf("logo size %v: classic logo path %q, want %q (unchanged behaviour)", size, job.classic.LogoPath, logo)
		}
	}
}

// TestThumbnailJobFallsBackToClassic — 새 틀이 그리지 못하면 지금 모양으로 그린다 (썸네일이 빠지지 않는다)
func TestThumbnailJobFallsBackToClassic(t *testing.T) {
	saveThumbnailConfigForTest(t, thumbnail.ThumbnailConfig{})
	job, err := newThumbnailJob("main_worship", thumbnailTestDate, "", "말씀 제목", "", "")
	if err != nil {
		t.Fatal(err)
	}
	job.modern.Layout = "broken"

	out := filepath.Join(t.TempDir(), "out.png")
	if _, err := job.save(out); err != nil {
		t.Fatalf("save: %v", err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if img, err := png.Decode(f); err != nil || img.Bounds().Dx() != 1280 {
		t.Errorf("saved file: err %v", err)
	}
	if img, err := job.render(); err != nil || img.Bounds().Dx() != 1280 {
		t.Errorf("render: err %v", err)
	}
}

func TestThumbnailPreviewHandler(t *testing.T) {
	saveThumbnailConfigForTest(t, thumbnail.ThumbnailConfig{})
	for query, wantWidth := range map[string]int{
		"":                      1280,
		"&layout=left":          1280,
		"&layout=card&w=320":    320,
		"&layout=classic&w=320": 320,
		"&w=99999&main=제목":      1280,
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/thumbnail/preview?worshipType=main_worship&date=2026-12-27"+query, nil)
		rec := httptest.NewRecorder()
		ThumbnailPreviewHandler(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" {
			t.Errorf("%q: status %d, type %q", query, rec.Code, rec.Header().Get("Content-Type"))
			continue
		}
		img, err := png.Decode(rec.Body)
		if err != nil {
			t.Errorf("%q: %v", query, err)
			continue
		}
		if img.Bounds().Dx() != wantWidth || img.Bounds().Dy() != wantWidth*9/16 {
			t.Errorf("%q: size %v, want width %d", query, img.Bounds(), wantWidth)
		}
	}
}

func TestThumbnailBuiltinHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	ThumbnailBuiltinHandler(rec, httptest.NewRequest(http.MethodGet, "/api/thumbnail/builtin", nil))
	var list []thumbnail.BuiltinBackground
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list) == 0 {
		t.Fatalf("list: err %v, body %s", err, rec.Body.String())
	}
	for _, b := range list {
		rec := httptest.NewRecorder()
		ThumbnailBuiltinHandler(rec, httptest.NewRequest(http.MethodGet, "/api/thumbnail/builtin?name="+b.Name+"&layout=left", nil))
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/jpeg" || rec.Body.Len() == 0 {
			t.Errorf("%s: status %d, type %q, %d bytes", b.Name, rec.Code, rec.Header().Get("Content-Type"), rec.Body.Len())
		}
	}
	// 예배 종류로 물으면 그 예배의 기본 배경
	rec = httptest.NewRecorder()
	ThumbnailBuiltinHandler(rec, httptest.NewRequest(http.MethodGet, "/api/thumbnail/builtin?for=wed_worship", nil))
	if want, _ := thumbnail.BuiltinBackgroundJPEG(thumbnail.DefaultBuiltinFor("wed_worship"), ""); rec.Code != http.StatusOK || rec.Body.Len() != len(want) {
		t.Errorf("for=wed_worship: status %d, %d bytes, want %d bytes", rec.Code, rec.Body.Len(), len(want))
	}
	rec = httptest.NewRecorder()
	ThumbnailBuiltinHandler(rec, httptest.NewRequest(http.MethodGet, "/api/thumbnail/builtin?name=nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown name: status %d, want 404", rec.Code)
	}
}
