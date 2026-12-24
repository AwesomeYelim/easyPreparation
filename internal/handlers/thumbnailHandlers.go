package handlers

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	xdraw "golang.org/x/image/draw"

	"easyPreparation_1.0/internal/httpx"
	"easyPreparation_1.0/internal/path"
	"easyPreparation_1.0/internal/thumbnail"
	"easyPreparation_1.0/internal/youtube"
)

// cleanBibleRef — "고린도후서_47/6:14-6:18" → "고린도후서 6:14-6:18" (내부 북ID 제거)
func cleanBibleRef(ref string) string {
	if i := strings.Index(ref, "_"); i != -1 {
		if j := strings.Index(ref[i:], "/"); j != -1 {
			return ref[:i] + " " + ref[i+j+1:]
		}
	}
	return ref
}

// extractSermonData — order 슬라이스에서 말씀 제목과 성경봉독 참조 추출 (순수 함수, 락 없음)
// 성경봉독: title=="성경봉독" 우선, 없으면 b_edit 항목 fallback
func extractSermonData(order []map[string]interface{}) (sermonTitle, scripture string) {
	var bEditFallback string
	for _, item := range order {
		title, _ := item["title"].(string)
		obj, _ := item["obj"].(string)
		info, _ := item["info"].(string)
		obj = cleanBibleRef(obj)
		if (title == "말씀" || title == "설교") && obj != "" && obj != "-" {
			sermonTitle = obj
		}
		if title == "성경봉독" && obj != "" && obj != "-" {
			scripture = obj
		}
		if strings.HasPrefix(info, "b_") && obj != "" && obj != "-" && bEditFallback == "" {
			bEditFallback = obj
		}
	}
	if scripture == "" {
		scripture = bEditFallback
	}
	return
}

// loadSermonDataFromConfig — config/{worshipType}.json에서 말씀 제목과 성경봉독 참조 추출
// 성경봉독: title=="성경봉독" 우선, 없으면 b_edit 항목 fallback
func loadSermonDataFromConfig(configPath string) (sermonTitle, scripture string) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return
	}
	var items []map[string]interface{}
	if err := json.Unmarshal(data, &items); err != nil {
		return
	}
	var bEditFallback string
	for _, item := range items {
		title, _ := item["title"].(string)
		obj, _ := item["obj"].(string)
		info, _ := item["info"].(string)
		obj = cleanBibleRef(obj)
		if (title == "말씀" || title == "설교") && obj != "" && obj != "-" {
			sermonTitle = obj
		}
		if title == "성경봉독" && obj != "" && obj != "-" {
			scripture = obj
		}
		if strings.HasPrefix(info, "b_") && obj != "" && obj != "-" && bEditFallback == "" {
			bEditFallback = obj
		}
	}
	if scripture == "" {
		scripture = bEditFallback
	}
	return
}

// sermonDataForWorship — worshipType의 예배 순서 파일(worshipOrderReadPath)에서 말씀 제목·성경봉독 로드
func sermonDataForWorship(worshipType string) (sermonTitle, scripture string) {
	return loadSermonDataFromConfig(worshipOrderReadPath(filepath.Base(worshipType)))
}

// sermonDataPreferLive — "방송 시작"을 누른 시점이 아니라 마지막으로 Display에 전송한
// 시점(DisplayOrderHandler)의 스냅샷을 우선 사용하고, 값이 없을 때만
// config/{worshipType}.json으로 폴백한다.
// (currentOrder를 그 자리에서 다시 읽으면, Display 전송 이후 다른 예배 타입을 잠깐
// 열어보는 등 중간에 currentOrder가 바뀌었을 때 엉뚱한 내용으로 어긋날 수 있어서,
// 전송 시점에 고정된 스냅샷을 쓴다.)
func sermonDataPreferLive(worshipType string) (sermonTitle, scripture string) {
	sermonTitle, scripture = GetLastSentSermonData()
	if sermonTitle == "" || scripture == "" {
		fbTitle, fbScripture := sermonDataForWorship(worshipType)
		if sermonTitle == "" {
			sermonTitle = fbTitle
		}
		if scripture == "" {
			scripture = fbScripture
		}
	}
	return sermonTitle, scripture
}

// ThumbnailGenerateHandler — POST /api/thumbnail/generate
// {worshipType: "main_worship", date?: "2026-04-05"}
func ThumbnailGenerateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		httpx.Error(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	var body struct {
		WorshipType string `json:"worshipType"`
		Date        string `json:"date"`
		Upload      bool   `json:"upload"`
		// 텍스트 오버라이드 (미리보기에서 편집한 값)
		HeaderText string `json:"headerText"`
		MainText   string `json:"mainText"`
		FooterText string `json:"footerText"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	date := time.Now()
	if body.Date != "" {
		if d, err := time.Parse("2006-01-02", body.Date); err == nil {
			date = d
		}
	}

	outPath, err := generateThumbnailWithOverrides(body.WorshipType, date, body.HeaderText, body.MainText, body.FooterText)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": err.Error()})
		return
	}

	// YouTube 업로드 (요청 시)
	if body.Upload {
		go func() {
			// 방송 제목 변경
			cfg, _ := thumbnail.LoadConfig()
			if cfg != nil {
				sermonTitle, scripture := sermonDataForWorship(body.WorshipType)
				if body.MainText != "" {
					sermonTitle = body.MainText
				}
				if body.FooterText != "" {
					scripture = body.FooterText
				}
				_, title := cfg.ResolveTheme(body.WorshipType, date, sermonTitle, scripture)
				description := cfg.ResolveDescription(body.WorshipType, date, sermonTitle, scripture)
				if err := youtube.UpdateBroadcastTitle(title, description); err != nil {
					log.Printf("[thumbnail] YouTube 제목 변경 실패: %v", err)
				}
			}
			// 썸네일 업로드
			if err := youtube.UploadThumbnail(outPath); err != nil {
				log.Printf("[thumbnail] YouTube 업로드 실패: %v", err)
			}
		}()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":   true,
		"path": outPath,
	})
}

// ThumbnailPreviewHandler — GET /api/thumbnail/preview?worshipType=main_worship&date=2026-04-05
// 실제 생성과 같은 코드로 그린 그림을 돌려준다(저장하지 않음). 더 줄 수 있는 값:
//
//	layout               저장된 틀 대신 이 틀로 그린다 (틀 고르기 화면)
//	header, main, footer 화면에서 고친 글자
//	w                    돌려줄 그림 폭 (160 이상, 원래 폭 1280 미만일 때만 줄인다)
func ThumbnailPreviewHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	q := r.URL.Query()
	worshipType := q.Get("worshipType")
	dateStr := q.Get("date")

	date := time.Now()
	if dateStr != "" {
		if d, err := time.Parse("2006-01-02", dateStr); err == nil {
			date = d
		}
	}
	if worshipType == "" {
		worshipType = "main_worship"
	}

	// worshipType에서 경로 순회 방지
	worshipType = filepath.Base(worshipType)
	if strings.Contains(worshipType, "..") || worshipType == "." {
		httpx.Error(w, http.StatusBadRequest, "잘못된 worshipType")
		return
	}

	job, err := newThumbnailJob(worshipType, date, q.Get("header"), q.Get("main"), q.Get("footer"), q.Get("layout"))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	img, err := job.render()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if width, _ := strconv.Atoi(q.Get("w")); width >= 160 && width < img.Bounds().Dx() {
		small := image.NewRGBA(image.Rect(0, 0, width, width*img.Bounds().Dy()/img.Bounds().Dx()))
		xdraw.CatmullRom.Scale(small, small.Bounds(), img, img.Bounds(), xdraw.Src, nil)
		img = small
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(w, img); err != nil {
		log.Printf("[thumbnail] preview encode failed: %v", err)
	}
}

// ThumbnailConfigHandler — GET/POST /api/thumbnail/config
func ThumbnailConfigHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case http.MethodGet:
		cfg, err := thumbnail.LoadConfig()
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cfg)

	case http.MethodPost:
		var cfg thumbnail.ThumbnailConfig
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			httpx.Error(w, http.StatusBadRequest, "Invalid JSON")
			return
		}
		if err := thumbnail.SaveConfig(&cfg); err != nil {
			httpx.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": true})

	default:
		httpx.Error(w, http.StatusMethodNotAllowed, "Method Not Allowed")
	}
}

// generateThumbnail — 내부 공통 생성 함수
func generateThumbnail(worshipType string, date time.Time) (string, error) {
	return generateThumbnailWithOverrides(worshipType, date, "", "", "")
}

// generateThumbnailWithOverridesAt — outPath를 지정하여 생성
func generateThumbnailWithOverridesAt(worshipType string, date time.Time, headerText, mainText, footerText, outPath string) (string, error) {
	job, err := newThumbnailJob(worshipType, date, headerText, mainText, footerText, "")
	if err != nil {
		return "", err
	}
	return job.save(outPath)
}

// thumbnailJob — 썸네일 한 장을 그리는 데 필요한 값. 설정·예배 순서·교회 정보에서 모은다.
// 새 틀(modern)이 실패하면 지금 모양(classic)으로 그린다 — 방송 시작 때 썸네일이 빠지지 않게
type thumbnailJob struct {
	layout  string
	modern  thumbnail.LayoutConfig   // 틀 1·2·3
	classic thumbnail.GenerateConfig // 지금 모양
}

// newThumbnailJob — layoutOverride 가 있으면 저장된 틀 대신 그 틀로 그린다(미리보기의 틀 고르기)
func newThumbnailJob(worshipType string, date time.Time, headerText, mainText, footerText, layoutOverride string) (*thumbnailJob, error) {
	worshipType = filepath.Base(worshipType)
	if strings.Contains(worshipType, "..") || worshipType == "." || worshipType == "" {
		return nil, fmt.Errorf("잘못된 worshipType: %s", worshipType)
	}
	cfg, err := thumbnail.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("설정 로드 실패: %w", err)
	}
	if layoutOverride != "" {
		cfg.Layout = layoutOverride
	}
	layout := cfg.EffectiveLayout()
	execPath := path.ExecutePath("easyPreparation")
	// sermon
	sermonTitle, scripture := sermonDataForWorship(worshipType)
	if mainText != "" {
		sermonTitle = mainText
	}
	if footerText != "" {
		scripture = footerText
	}

	// 배경: 기본 제공 배경("builtin:이름")이거나 올린 파일. 비었거나 못 읽으면 예배별 기본 제공 배경
	bgPath, _ := cfg.ResolveTheme(worshipType, date, sermonTitle, scripture)
	if bgPath != "" && !strings.HasPrefix(bgPath, thumbnail.BuiltinPrefix) && !filepath.IsAbs(bgPath) {
		bgPath = filepath.Join(execPath, bgPath)
	}
	bgImage, builtin := thumbnail.ResolveBackground(bgPath, thumbnail.DefaultBuiltinFor(worshipType), layout)

	// 예배 이름
	labels := map[string]string{"main_worship": "주일예배", "after_worship": "오후예배", "wed_worship": "수요예배", "fri_worship": "금요예배"}
	typeLabel := labels[worshipType]
	if worshipType == thumbnail.SpecialWorship {
		typeLabel = cfg.SpecialLabel(date) // 그 날짜로 등록된 기념 예배 이름 (예: "성탄예배")
	}
	if typeLabel == "" {
		typeLabel = "예배"
	}

	// logo
	logoPath, logoPosition, logoSizePercent := "", cfg.LogoPosition, cfg.LogoSizePercent
	for _, ext := range []string{"png", "jpg", "jpeg", "svg"} {
		p := filepath.Join(execPath, "data", "logo."+ext)
		if _, sErr := os.Stat(p); sErr == nil {
			logoPath = p
			break
		}
	}

	job := &thumbnailJob{layout: layout}

	// 지금 모양: 위 칸 한 줄에 "날짜 예배명". 화면에서 고친 글자(headerText)는 그 줄 전체를 바꾼다
	dateLabel := headerText
	if dateLabel == "" {
		dateLabel = date.Format("06.01.02") + " " + typeLabel
	}
	job.classic = thumbnail.GenerateConfig{
		BackgroundPath: bgPath, BackgroundImage: bgImage, DateLabel: dateLabel,
		SermonTitle: sermonTitle, Scripture: scripture,
		LogoPath: logoPath, LogoPosition: logoPosition, LogoSizePercent: logoSizePercent,
		FontName: cfg.FontName, TextStyles: cfg.EffectiveTextStyles(),
		Width: 1280, Height: 720,
	}

	// 새 틀: 예배 이름과 날짜를 따로 그린다. 화면에서 고친 글자(headerText)는 예배 이름을 바꾼다
	label := headerText
	if label == "" {
		label = typeLabel
	}
	job.modern = thumbnail.LayoutConfig{
		Layout: layout, Background: bgImage, Builtin: builtin,
		Church: thumbnailChurchName(), Label: label, DateText: date.Format("2006. 01. 02"),
		SermonTitle: sermonTitle, Scripture: scripture,
		Width: 1280, Height: 720,
	}
	// 새 틀은 화면 표시와 같게 로고 크기 0("없음")이면 로고를 넣지 않는다 (지금 모양은 0 이어도 18% 로 넣는다)
	if logoSizePercent > 0 {
		job.modern.LogoPath, job.modern.LogoPosition, job.modern.LogoSizePercent = logoPath, logoPosition, logoSizePercent
	}
	return job, nil
}

// thumbnailChurchName — 새 틀에 넣을 교회 이름. 이름을 정한 적이 없으면(기본값 "교회") 넣지 않는다
func thumbnailChurchName() string {
	name := strings.TrimSpace(loadChurchInfo().ChurchName)
	if name == "교회" {
		return ""
	}
	return name
}

// save — outPath 에 PNG 로 저장한다
func (j *thumbnailJob) save(outPath string) (string, error) {
	if j.layout != thumbnail.LayoutClassic {
		j.modern.OutputPath = outPath
		p, err := thumbnail.GenerateLayout(j.modern)
		if err == nil {
			return p, nil
		}
		log.Printf("[thumbnail] layout %q failed, drawing classic instead: %v", j.layout, err)
	}
	j.classic.OutputPath = outPath
	return thumbnail.Generate(j.classic)
}

// render — 저장하지 않고 그림만 돌려준다 (미리보기)
func (j *thumbnailJob) render() (image.Image, error) {
	if j.layout != thumbnail.LayoutClassic {
		img, err := thumbnail.RenderLayout(j.modern)
		if err == nil {
			return img, nil
		}
		log.Printf("[thumbnail] layout %q failed, drawing classic instead: %v", j.layout, err)
	}
	// 지금 모양은 파일로만 그릴 수 있어 임시 파일을 거친다
	tmp, err := os.CreateTemp("", "ep-thumbnail-preview-*.png")
	if err != nil {
		return nil, err
	}
	tmp.Close()
	defer os.Remove(tmp.Name())
	j.classic.OutputPath = tmp.Name()
	if _, err := thumbnail.Generate(j.classic); err != nil {
		return nil, err
	}
	f, err := os.Open(tmp.Name())
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

// generateThumbnailWithOverrides — 텍스트 오버라이드 지원 생성 함수 (generated/ 디렉토리에 저장)
func generateThumbnailWithOverrides(worshipType string, date time.Time, headerText, mainText, footerText string) (string, error) {
	execPath := path.ExecutePath("easyPreparation")
	outDir := filepath.Join(execPath, "data", "templates", "thumbnail", "generated")
	_ = os.MkdirAll(outDir, 0755)
	outPath := filepath.Join(outDir,
		fmt.Sprintf("%s_%s_%d.png", date.Format("2006-01-02"), filepath.Base(worshipType), time.Now().Unix()))
	return generateThumbnailWithOverridesAt(worshipType, date, headerText, mainText, footerText, outPath)
}

// ThumbnailUploadHandler — POST /api/thumbnail/upload (multipart)
// 배경 이미지를 data/templates/thumbnail/special/ 에 저장하고 상대 경로 반환
func ThumbnailUploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		httpx.Error(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	// 10MB 제한
	r.ParseMultipartForm(10 << 20)
	file, header, err := r.FormFile("image")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "이미지 파일 없음")
		return
	}
	defer file.Close()

	// 저장 경로 결정
	execPath := path.ExecutePath("easyPreparation")
	specialDir := filepath.Join(execPath, "data", "templates", "thumbnail", "special")
	os.MkdirAll(specialDir, 0755)

	// 파일명 정리 (확장자 유지, 경로 순회 방지)
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".png"
	}
	// target 파라미터가 있으면 사용 (예: "default_main_worship")
	target := r.FormValue("target")
	var saveName string
	if target != "" {
		// target에서 경로 구분자 및 .. 제거
		saveName = filepath.Base(target) + ext
	} else {
		// 업로드 파일명에서 디렉토리 부분 제거
		saveName = filepath.Base(header.Filename)
	}

	// 파일명에 경로 순회 문자가 없는지 최종 확인
	if strings.Contains(saveName, "..") || saveName == "." || saveName == "" {
		httpx.Error(w, http.StatusBadRequest, "잘못된 파일명")
		return
	}

	// default_ 접두사면 data/templates/thumbnail/ 에 저장 (기본 배경 교체)
	var savePath, relPath string
	if len(target) > 8 && target[:8] == "default_" {
		typeName := filepath.Base(target[8:]) // "main_worship" 등 — Base로 경로 순회 방지
		if strings.Contains(typeName, "..") || typeName == "." || typeName == "" {
			httpx.Error(w, http.StatusBadRequest, "잘못된 target")
			return
		}
		savePath = filepath.Join(execPath, "data", "templates", "thumbnail", typeName+ext)
		relPath = "data/templates/thumbnail/" + typeName + ext
	} else {
		savePath = filepath.Join(specialDir, saveName)
		relPath = "data/templates/thumbnail/special/" + saveName
	}

	// 최종 경로가 허용 디렉토리 내에 있는지 검증
	cleanSavePath := filepath.Clean(savePath)
	thumbDir := filepath.Clean(filepath.Join(execPath, "data", "templates", "thumbnail"))
	if !strings.HasPrefix(cleanSavePath, thumbDir+string(filepath.Separator)) {
		httpx.Error(w, http.StatusForbidden, "허용되지 않는 저장 경로")
		return
	}
	savePath = cleanSavePath

	dst, err := os.Create(savePath)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "파일 저장 실패")
		return
	}
	defer dst.Close()

	buf := make([]byte, 1024*64)
	for {
		n, readErr := file.Read(buf)
		if n > 0 {
			dst.Write(buf[:n])
		}
		if readErr != nil {
			break
		}
	}

	log.Printf("[thumbnail] 배경 업로드: %s", savePath)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":   true,
		"path": relPath,
	})
}

// ThumbnailImageHandler — GET /api/thumbnail/image?path=data/templates/thumbnail/special/easter.png
// 배경 이미지 서빙 (미리보기용)
func ThumbnailImageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	relPath := r.URL.Query().Get("path")
	if relPath == "" {
		httpx.Error(w, http.StatusBadRequest, "path 파라미터 없음")
		return
	}

	execPath := path.ExecutePath("easyPreparation")
	absPath := filepath.Clean(filepath.Join(execPath, relPath))

	// 보안: data/templates/thumbnail/ 하위만 허용
	thumbDir := filepath.Clean(filepath.Join(execPath, "data", "templates", "thumbnail"))
	if !isSubPath(thumbDir, absPath) {
		httpx.Error(w, http.StatusForbidden, "허용되지 않는 경로")
		return
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		httpx.Error(w, http.StatusNotFound, "파일 없음")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, absPath)
}

// ThumbnailBuiltinHandler — 기본 제공 배경 (프로그램에 들어 있는 배경)
//
//	GET /api/thumbnail/builtin                    → 목록 [{name, label, accent}]
//	GET /api/thumbnail/builtin?name=xmas[&layout] → 그 배경 그림(JPEG). layout 을 주면 그 틀에 맞춘 장면
//	GET /api/thumbnail/builtin?for=wed_worship     → 그 예배가 기본으로 쓰는 배경 그림
func ThumbnailBuiltinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	name := r.URL.Query().Get("name")
	if worshipType := r.URL.Query().Get("for"); name == "" && worshipType != "" {
		name = thumbnail.DefaultBuiltinFor(worshipType)
	}
	if name == "" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(thumbnail.BuiltinBackgrounds())
		return
	}
	data, ok := thumbnail.BuiltinBackgroundJPEG(name, r.URL.Query().Get("layout"))
	if !ok {
		httpx.Error(w, http.StatusNotFound, "파일 없음")
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "max-age=3600")
	w.Write(data)
}

func isSubPath(base, target string) bool {
	absBase, err := filepath.Abs(base)
	if err != nil {
		return false
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return false
	}
	// Clean으로 정규화 후 접두사 검사
	absBase = filepath.Clean(absBase)
	absTarget = filepath.Clean(absTarget)
	// target이 base 디렉토리 내의 파일이어야 함 (base 자체는 불허)
	return strings.HasPrefix(absTarget, absBase+string(filepath.Separator))
}

// GenerateAndUploadThumbnail — 스케줄러에서 호출하는 공개 함수 (썸네일 생성 + 업로드만, 제목과 독립)
func GenerateAndUploadThumbnail(worshipType string) {
	date := time.Now()

	outPath, err := generateThumbnail(worshipType, date)
	if err != nil {
		log.Printf("[thumbnail] 생성 실패: %v", err)
		return
	}
	log.Printf("[thumbnail] 생성 완료: %s", outPath)

	// YouTube 썸네일 업로드
	if err := youtube.UploadThumbnail(outPath); err != nil {
		log.Printf("[thumbnail] YouTube 업로드 실패: %v", err)
	}
}

// ThumbnailGeneratedListHandler — GET /api/thumbnail/generated
// 생성된 썸네일 목록 반환: [{filename, date, worshipType, label, url}]
func ThumbnailGeneratedListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	execPath := path.ExecutePath("easyPreparation")
	genDir := filepath.Join(execPath, "data", "templates", "thumbnail", "generated")

	entries, err := os.ReadDir(genDir)
	if err != nil {
		if os.IsNotExist(err) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode([]interface{}{})
			return
		}
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	type GeneratedItem struct {
		Filename    string `json:"filename"`
		Date        string `json:"date"`
		WorshipType string `json:"worshipType"`
		Label       string `json:"label"`
		URL         string `json:"url"`
	}

	worshipTypeLabels := map[string]string{
		"main_worship":    "주일예배",
		"after_worship":   "오후예배",
		"wed_worship":     "수요예배",
		"fri_worship":     "금요예배",
		"special_worship": "기념 예배",
	}

	var items []GeneratedItem
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".png") {
			continue
		}
		// 파일명 형식: YYYY-MM-DD_worship_type.png
		base := strings.TrimSuffix(name, ".png")
		// 파일명: YYYY-MM-DD_worship_type_timestamp.png
		// 첫 번째 _ 로 날짜 분리
		idx := strings.Index(base, "_")
		if idx < 0 {
			continue
		}
		dateStr := base[:idx]
		rest := base[idx+1:]
		if _, err := time.Parse("2006-01-02", dateStr); err != nil {
			continue
		}
		// rest에서 마지막 _숫자 (타임스탬프) 제거 → worshipType 추출
		worshipType := rest
		if lastUnderscore := strings.LastIndex(rest, "_"); lastUnderscore > 0 {
			possibleTS := rest[lastUnderscore+1:]
			if _, tsErr := strconv.ParseInt(possibleTS, 10, 64); tsErr == nil {
				worshipType = rest[:lastUnderscore]
			}
		}
		// 레이블: "2026.04.06 주일예배"
		typeLabel := worshipTypeLabels[worshipType]
		if typeLabel == "" {
			typeLabel = "예배"
		}
		dateParts := strings.Split(dateStr, "-")
		var labelDate string
		if len(dateParts) == 3 {
			labelDate = dateParts[0] + "." + dateParts[1] + "." + dateParts[2]
		} else {
			labelDate = dateStr
		}
		label := labelDate + " " + typeLabel
		url := "/api/thumbnail/generated/file?filename=" + name

		items = append(items, GeneratedItem{
			Filename:    name,
			Date:        dateStr,
			WorshipType: worshipType,
			Label:       label,
			URL:         url,
		})
	}

	// 날짜 기준 내림차순 정렬 (최신 먼저)
	for i := 0; i < len(items)-1; i++ {
		for j := i + 1; j < len(items); j++ {
			if items[i].Date < items[j].Date {
				items[i], items[j] = items[j], items[i]
			}
		}
	}

	if items == nil {
		items = []GeneratedItem{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

// ThumbnailGeneratedDeleteHandler — DELETE /api/thumbnail/generated?filename=xxx
// 특정 생성 썸네일 삭제 (DELETE 또는 POST 메서드 허용)
func ThumbnailGeneratedDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodDelete && r.Method != http.MethodPost {
		httpx.Error(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	filename := r.URL.Query().Get("filename")
	if filename == "" {
		httpx.Error(w, http.StatusBadRequest, "filename 파라미터 없음")
		return
	}

	// 경로 순회 방지
	filename = filepath.Base(filename)
	if strings.Contains(filename, "..") || filename == "." || filename == "" {
		httpx.Error(w, http.StatusBadRequest, "잘못된 파일명")
		return
	}

	execPath := path.ExecutePath("easyPreparation")
	targetPath := filepath.Join(execPath, "data", "templates", "thumbnail", "generated", filename)

	if err := os.Remove(targetPath); err != nil {
		if os.IsNotExist(err) {
			httpx.Error(w, http.StatusNotFound, "파일 없음")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"ok": true})
}

// ThumbnailGeneratedFileHandler — GET /api/thumbnail/generated/file?filename=xxx
// 생성된 썸네일 파일을 직접 서빙 (캐시 없음)
func ThumbnailGeneratedFileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	filename := filepath.Base(r.URL.Query().Get("filename"))
	if filename == "" || filename == "." || strings.Contains(filename, "..") {
		httpx.Error(w, http.StatusBadRequest, "잘못된 파일명")
		return
	}
	execPath := path.ExecutePath("easyPreparation")
	filePath := filepath.Join(execPath, "data", "templates", "thumbnail", "generated", filename)
	w.Header().Set("Cache-Control", "no-cache, no-store")
	http.ServeFile(w, r, filePath)
}

// GenerateAndUploadThumbnailTo — 특정 broadcastID에 썸네일 생성 + 업로드만 (제목과 독립)
// setup-obs에서 방송 생성 직후(upcoming 상태) 호출 → 확실히 반영됨
func GenerateAndUploadThumbnailTo(worshipType, broadcastID string) {
	date := time.Now()

	outPath, err := generateThumbnail(worshipType, date)
	if err != nil {
		log.Printf("[thumbnail] 생성 실패: %v", err)
		return
	}
	log.Printf("[thumbnail] 생성 완료: %s", outPath)

	// 특정 broadcastID에 썸네일 업로드 (upcoming 상태에서 호출 → 확실히 반영)
	if err := youtube.UploadThumbnailToBroadcast(broadcastID, outPath); err != nil {
		log.Printf("[thumbnail] YouTube 썸네일 업로드 실패: %v", err)
	}
}
