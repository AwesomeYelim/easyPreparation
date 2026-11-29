package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"easyPreparation_1.0/internal/httpx"
	"easyPreparation_1.0/internal/path"
)

// 자료 — 예배 순서에 끼워 Display 에 띄우는 이미지(사진·유인물).
// 업로드한 이미지는 data/materials/{업로드ID}/ 에 남고, 순서 항목(info "material")의 images 가 그 주소를 가리킨다.

func materialDir() string {
	return filepath.Join(path.ExecutePath("easyPreparation"), "data", "materials")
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

// MaterialUploadHandler — POST /api/material/upload (multipart 필드 "file", 여러 장)
// 이미지(PNG/JPG)를 저장하고 Display 가 읽을 주소 목록을 돌려준다.
// PDF 는 화면(브라우저)에서 쪽마다 이미지로 바꿔 올린다 — 서버는 이미지만 받는다.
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
	exts := make([]string, len(files))
	for i, fh := range files {
		exts[i] = strings.ToLower(filepath.Ext(fh.Filename))
		if exts[i] != ".png" && exts[i] != ".jpg" && exts[i] != ".jpeg" {
			json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "이미지(PNG/JPG)만 업로드할 수 있습니다"})
			return
		}
	}

	id := strconv.FormatInt(time.Now().UnixMilli(), 10)
	dir := filepath.Join(materialDir(), id)
	if err := os.MkdirAll(dir, 0755); err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "디렉터리 생성 실패"})
		return
	}

	images := make([]string, len(files))
	for i, fh := range files {
		name := fmt.Sprintf("%03d%s", i+1, exts[i])
		if err := saveMaterialFile(fh, filepath.Join(dir, name)); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": "파일 저장 실패"})
			return
		}
		images[i] = "/display/materials/" + id + "/" + name
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"ok": true, "images": images})
}

// MaterialFileHandler — GET /display/materials/{업로드ID}/{NNN}.{ext}
// 업로드된 자료 이미지 서빙
func MaterialFileHandler(w http.ResponseWriter, r *http.Request) {
	rel := filepath.FromSlash(strings.TrimPrefix(r.URL.Path, "/display/materials/"))
	root := materialDir()
	imgPath := filepath.Clean(filepath.Join(root, rel))
	if !strings.HasPrefix(imgPath, root+string(filepath.Separator)) {
		httpx.Error(w, http.StatusBadRequest, "Bad Request")
		return
	}
	http.ServeFile(w, r, imgPath)
}
