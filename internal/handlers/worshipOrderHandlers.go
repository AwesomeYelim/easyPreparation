package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"easyPreparation_1.0/internal/httpx"
	"easyPreparation_1.0/internal/path"
	"easyPreparation_1.0/internal/safefile"
)

// 허용할 예배 타입 (path traversal 방지)
var validWorshipTypes = map[string]bool{
	"main_worship":    true,
	"after_worship":   true,
	"wed_worship":     true,
	"fri_worship":     true,
	"special_worship": true, // 기념 예배 (성탄예배 등) — 썸네일은 그 날짜로 등록된 기념 예배를 따른다
}

// worshipOrderReadPath — 예배 순서를 읽을 파일(config/{type}.json).
// 기념 예배 순서를 아직 만든 적이 없으면 주일예배 순서 파일을 가리킨다 — 편집 화면·주보 시안·썸네일이 같은 순서를 보게.
// 읽을 때만 쓴다. 저장(PUT)·ptzPreset 반영은 항상 자기 파일에 한다
func worshipOrderReadPath(worshipType string) string {
	dir := filepath.Join(path.ExecutePath("easyPreparation"), "config")
	filePath := filepath.Join(dir, worshipType+".json")
	if worshipType == "special_worship" {
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return filepath.Join(dir, "main_worship.json")
		}
	}
	return filePath
}

// WorshipOrderHandler — GET/PUT /api/worship-order
func WorshipOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getWorshipOrder(w, r)
	case http.MethodPut:
		putWorshipOrder(w, r)
	default:
		httpx.Error(w, http.StatusMethodNotAllowed, "Method Not Allowed")
	}
}

// GET /api/worship-order?type=main_worship
func getWorshipOrder(w http.ResponseWriter, r *http.Request) {
	worshipType := r.URL.Query().Get("type")
	if !validWorshipTypes[worshipType] {
		httpx.Error(w, http.StatusBadRequest, "Invalid worship type")
		return
	}

	// 기념 예배 순서를 아직 만든 적이 없으면 주일예배 순서에서 시작한다 (고치면 special_worship.json 에 따로 저장된다)
	data, err := safefile.ReadJSONWithRecovery(worshipOrderReadPath(worshipType))
	if err != nil {
		// 파일 없으면 빈 배열 반환
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("[]"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

// PUT /api/worship-order
func putWorshipOrder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Type     string                   `json:"type"`
		Items    []map[string]interface{} `json:"items"`
		Autosave bool                     `json:"autosave"` // 편집 중 자동 저장 — 라이브 순서 갱신 생략
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if !validWorshipTypes[body.Type] {
		httpx.Error(w, http.StatusBadRequest, "Invalid worship type")
		return
	}

	// 빈 순서는 저장하지 않는다 — 화면이 순서를 불러오기 전에 저장이 눌리면 저장본이 통째로 비워진다
	if len(body.Items) == 0 {
		httpx.Error(w, http.StatusBadRequest, "Empty worship order")
		return
	}

	execPath := path.ExecutePath("easyPreparation")
	filePath := filepath.Join(execPath, "config", body.Type+".json")

	if err := safefile.WriteJSON(filePath, body.Items); err != nil {
		log.Printf("[worship-order] 안전 저장 실패: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "File write error: "+err.Error())
		return
	}

	log.Printf("[worship-order] 저장 완료: %s (%d items)", body.Type, len(body.Items))

	// config 변경 시 현재 display 순서에 해당 항목이 있으면 자동 재전처리
	// (현재 로드된 예배 타입과 일치할 때만 — refreshDisplayIfNeeded 참고)
	// 자동 저장은 타이핑 도중의 값이라 프로젝터에 반영하지 않는다 ("보내기"·PDF 생성 때만 반영)
	if !body.Autosave {
		go refreshDisplayIfNeeded(body.Type, body.Items)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"ok": true})
}

// WorshipOrderListHandler — GET /api/worship-order/list
// 사용 가능한 예배 타입 목록 + 각각 파일 존재 여부 반환
func WorshipOrderListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	execPath := path.ExecutePath("easyPreparation")
	result := make(map[string]bool)
	for t := range validWorshipTypes {
		filePath := filepath.Join(execPath, "config", t+".json")
		_, err := os.Stat(filePath)
		result[t] = err == nil
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// sanitizeWorshipType — 파일명에 안전한 문자만 허용
func sanitizeWorshipType(t string) bool {
	return regexp.MustCompile(`^[a-z_]+$`).MatchString(t)
}
