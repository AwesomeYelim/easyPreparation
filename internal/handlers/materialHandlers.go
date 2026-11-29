package handlers

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"easyPreparation_1.0/internal/httpx"
	"easyPreparation_1.0/internal/path"
)

//go:embed html/material-display.html
var materialDisplayHTML string

// ── 자료 슬라이드 상태 (메모리) ──
var (
	materialMu           sync.RWMutex
	materialSlideCount   int
	materialCurrentIndex int
	materialUploadTs     int64    // 업로드 시각 (ms) — 브라우저 변경 감지용
	materialImages       []string // 이미지 슬라이드 파일명(업로드 순). 비어 있으면 PDF 모드
)

func materialDir() string {
	return filepath.Join(path.ExecutePath("easyPreparation"), "data", "materials")
}

func materialPDFPath() string {
	return filepath.Join(materialDir(), "current.pdf")
}

// clearMaterialFiles — 이전에 올린 PDF·이미지 파일을 지운다
func clearMaterialFiles() {
	_ = os.Remove(materialPDFPath())
	old, _ := filepath.Glob(filepath.Join(materialDir(), "img-*"))
	for _, f := range old {
		_ = os.Remove(f)
	}
}

// saveMaterialFile — 업로드된 파일 하나를 dstPath 에 저장
func saveMaterialFile(fh *multipart.FileHeader, dstPath string) error {
	src, err := fh.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

// MaterialUploadHandler — POST /api/material/upload (multipart, 최대 50 MB)
// PDF 1개 또는 이미지(PNG/JPG) 여러 장을 저장만 함. 변환 없음 — 브라우저가 직접 그린다.
func MaterialUploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		httpx.Error(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	w.Header().Set("Content-Type", "application/json")

	const maxSize = 50 << 20
	if err := r.ParseMultipartForm(maxSize); err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "파일 크기 초과 또는 파싱 실패"})
		return
	}

	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "파일 없음"})
		return
	}

	// PDF 는 1개만, 이미지는 여러 장. 섞어 올릴 수 없다.
	exts := make([]string, len(files))
	for i, fh := range files {
		exts[i] = strings.ToLower(filepath.Ext(fh.Filename))
	}
	isPDF := exts[0] == ".pdf"
	valid := !isPDF || len(files) == 1
	if !isPDF {
		for _, ext := range exts {
			if ext != ".png" && ext != ".jpg" && ext != ".jpeg" {
				valid = false
			}
		}
	}
	if !valid {
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "PDF 1개 또는 이미지(PNG/JPG)만 업로드할 수 있습니다"})
		return
	}

	if err := os.MkdirAll(materialDir(), 0755); err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "디렉터리 생성 실패"})
		return
	}
	clearMaterialFiles()

	var images []string
	for i, fh := range files {
		name := "current.pdf"
		if !isPDF {
			name = fmt.Sprintf("img-%03d%s", i, exts[i])
			images = append(images, name)
		}
		if err := saveMaterialFile(fh, filepath.Join(materialDir(), name)); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "파일 저장 실패"})
			return
		}
	}

	materialMu.Lock()
	materialImages = images
	materialSlideCount = len(images) // PDF 는 0 — 브라우저가 로드 후 /api/material/count 로 보고
	materialCurrentIndex = 0
	materialUploadTs = time.Now().UnixMilli()
	materialMu.Unlock()

	json.NewEncoder(w).Encode(map[string]interface{}{"ok": true})
}

// MaterialCountHandler — POST /api/material/count {count: N}
// PDF.js 브라우저가 PDF 로드 완료 후 페이지 수를 서버에 보고
func MaterialCountHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		httpx.Error(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	var body struct {
		Count int `json:"count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Count <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	materialMu.Lock()
	materialSlideCount = body.Count
	materialMu.Unlock()

	w.WriteHeader(http.StatusNoContent)
}

// MaterialSlidesHandler — GET /api/material/slides (상태 조회) | DELETE /api/material/slides (초기화)
func MaterialSlidesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		materialMu.RLock()
		count := materialSlideCount
		idx := materialCurrentIndex
		ts := materialUploadTs
		kind := "pdf"
		if len(materialImages) > 0 {
			kind = "image"
		}
		materialMu.RUnlock()
		json.NewEncoder(w).Encode(map[string]interface{}{
			"count":        count,
			"currentIndex": idx,
			"uploadTs":     ts,
			"kind":         kind,
		})

	case http.MethodDelete:
		clearMaterialFiles()
		materialMu.Lock()
		materialImages = nil
		materialSlideCount = 0
		materialCurrentIndex = 0
		materialUploadTs = 0
		materialMu.Unlock()
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": true})

	default:
		httpx.Error(w, http.StatusMethodNotAllowed, "Method Not Allowed")
	}
}

// MaterialNavigateHandler — POST /api/material/navigate {action: "prev"|"next"|"goto", index: N}
func MaterialNavigateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		httpx.Error(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	w.Header().Set("Content-Type", "application/json")

	var body struct {
		Action string `json:"action"`
		Index  int    `json:"index"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "잘못된 요청")
		return
	}

	materialMu.Lock()
	switch body.Action {
	case "next":
		if materialCurrentIndex < materialSlideCount-1 {
			materialCurrentIndex++
		}
	case "prev":
		if materialCurrentIndex > 0 {
			materialCurrentIndex--
		}
	case "goto":
		if body.Index >= 0 && body.Index < materialSlideCount {
			materialCurrentIndex = body.Index
		}
	}
	idx := materialCurrentIndex
	count := materialSlideCount
	materialMu.Unlock()

	json.NewEncoder(w).Encode(map[string]interface{}{"ok": true, "currentIndex": idx, "count": count})
}

// MaterialFileHandler — GET /display/material-file
// 업로드된 PDF 원본 파일 서빙 (PDF.js가 이 URL로 PDF 로드).
// 이미지 자료일 때는 ?i=N 번째 이미지를 서빙한다.
func MaterialFileHandler(w http.ResponseWriter, r *http.Request) {
	materialMu.RLock()
	images := materialImages
	materialMu.RUnlock()
	if len(images) > 0 {
		i, err := strconv.Atoi(r.URL.Query().Get("i"))
		if err != nil || i < 0 || i >= len(images) {
			httpx.Error(w, http.StatusNotFound, "Not Found")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, filepath.Join(materialDir(), images[i]))
		return
	}

	fp := materialPDFPath()
	if _, err := os.Stat(fp); os.IsNotExist(err) {
		httpx.Error(w, http.StatusNotFound, "Not Found")
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, fp)
}

// MaterialDisplayHandler — GET /display/material (OBS Browser Source용 HTML)
// PDF 는 PDF.js 로, 이미지는 캔버스에 직접 그린다 — 외부 툴 없음
func MaterialDisplayHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	_, _ = w.Write([]byte(materialDisplayHTML))
}
