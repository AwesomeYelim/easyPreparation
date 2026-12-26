package handlers

import (
	_ "embed"
	"encoding/json"
	"log"
)

//go:embed hymn_pages.json
var hymnPagesJSON []byte

// hymnPages — 악보 그림마다 실제로 적힌 가사 (장 번호 → 쪽별 가사, 줄바꿈도 그림과 같음).
// 줄 수로 똑같이 나누면(mapLyricsToPages) 그림과 어긋나는 곡만 들어 있다.
var hymnPages = loadHymnPages()

func loadHymnPages() map[int][]string {
	pages := map[int][]string{}
	if err := json.Unmarshal(hymnPagesJSON, &pages); err != nil {
		log.Printf("[display] hymn_pages.json parse failed: %v", err)
	}
	return pages
}

// hymnLyricsMap — 찬송가 그림 쪽마다 붙일 가사. 표에 있고 쪽수가 맞으면 표를, 아니면 균등 분배를 쓴다.
func hymnLyricsMap(number, pageCount int) []string {
	if pages := hymnPages[number]; len(pages) == pageCount {
		return pages
	}
	lyrics := fetchHymnLyrics(number)
	if lyrics == "" {
		return nil
	}
	return mapLyricsToPages(splitVerses(lyrics), pageCount)
}
