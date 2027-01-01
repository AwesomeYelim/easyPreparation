// report-intake — 문제 신고 접수만 하는 서버. 앱이 보낸 신고를 GitHub 이슈로 만든다.
// 이지프렙 전체를 띄우지 않고 접수만 남기려고 따로 둔다. 이 PC 안에서만 듣고, 앞의 nginx 가 넘겨준다.
// 환경 변수 EP_REPORT_GITHUB_TOKEN·EP_REPORT_REPO 가 필요하다.
package main

import (
	"log"
	"net/http"
	"os"

	"easyPreparation_1.0/internal/handlers"
)

const addr = "127.0.0.1:8090"

func main() {
	http.HandleFunc("/api/bug-report/intake", handlers.BugReportIntakeHandler)
	log.Printf("[bug-report] intake listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Printf("[bug-report] intake stopped: %v", err)
		os.Exit(1)
	}
}
