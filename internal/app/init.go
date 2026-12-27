// Package app — 서버/Wails 앱 공통 초기화 로직
package app

import (
	"context"
	"easyPreparation_1.0/internal/api"
	"easyPreparation_1.0/internal/handlers"
	"easyPreparation_1.0/internal/license"
	"easyPreparation_1.0/internal/obs"
	"easyPreparation_1.0/internal/path"
	"easyPreparation_1.0/internal/quote"
	"easyPreparation_1.0/internal/selfupdate"
	"easyPreparation_1.0/internal/types"
	"easyPreparation_1.0/internal/youtube"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Config — Initialize에 전달하는 옵션
type Config struct {
	// FrontendFS — embed된 정적 파일 FS. nil이면 개발 모드(Next.js dev server)
	FrontendFS fs.FS
	// EmbeddedDataFS — embed된 bible.db + 기본 설정 파일 FS. nil이면 개발 모드
	EmbeddedDataFS fs.FS
	// OnServerError — HTTP 서버 시작 실패 시 호출. nil이면 로그 후 프로세스 종료(log.Fatalf).
	// 데스크톱은 여기서 다이얼로그를 띄우고 앱을 종료한다.
	OnServerError func(error)
}

// App — 초기화 결과 및 종료 훅을 담는 구조체
type App struct {
	DataChan chan types.DataEnvelope
	// Shutdown — 서버/앱 종료 시 호출할 정리 함수 목록
	shutdownFns []func()
}

// consoleWriter — 콘솔 출력을 따로 도는 고루틴에 맡겨, 콘솔이 막혀도 로그를 쓰는 쪽이 기다리지 않게 한다.
// (Windows 콘솔 창은 마우스로 글자를 선택하면 출력이 멈춘다. 슬라이드 넘김이 로그를 쓴 뒤 방송하므로 같이 멈췄다)
// 밀린 줄이 가득 차면 콘솔 쪽만 버린다. 파일에는 모두 남는다.
type consoleWriter chan []byte

func newConsoleWriter(w io.Writer) consoleWriter {
	c := make(consoleWriter, 256)
	go func() {
		for line := range c {
			_, _ = w.Write(line)
		}
	}()
	return c
}

func (c consoleWriter) Write(p []byte) (int, error) {
	select {
	case c <- append([]byte(nil), p...): // log 가 p 를 다시 쓰므로 복사한다
	default:
	}
	return len(p), nil
}

// SetupLogFile — execPath/logs/app.log 에 로그를 저장 (콘솔 동시 출력)
// 반환된 *os.File은 앱 종료 시 닫아야 합니다.
func SetupLogFile(execPath string) *os.File {
	logDir := filepath.Join(execPath, "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Printf("[log] 로그 디렉토리 생성 실패: %v", err)
		return nil
	}
	// 날짜별 로그 파일 (최대 7일 보관)
	logPath := filepath.Join(logDir, "app_"+time.Now().Format("2006-01-02")+".log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("[log] 로그 파일 생성 실패: %v", err)
		return nil
	}
	// 파일 + 콘솔 동시 출력
	log.SetOutput(io.MultiWriter(f, newConsoleWriter(os.Stderr)))
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	log.Printf("[log] 로그 파일: %s", logPath)
	// 7일 이상 된 로그 파일 정리
	go cleanOldLogs(logDir, 7)
	return f
}

// cleanOldLogs — 7일 이상 된 app_*.log 파일 삭제
func cleanOldLogs(logDir string, keepDays int) {
	entries, err := os.ReadDir(logDir)
	if err != nil {
		return
	}
	cutoff := time.Now().AddDate(0, 0, -keepDays)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(logDir, e.Name()))
		}
	}
}

// Initialize — DB, OBS, YouTube, Display, 스케줄러를 초기화하고
// HTTP 서버를 백그라운드 goroutine으로 시작합니다.
// 반환된 *App의 DataChan을 이벤트 루프에서 소비하면 됩니다.
func Initialize(cfg Config) *App {
	execPath := path.ExecutePath("easyPreparation")

	// 로그 파일 설정 (execPath/logs/app_YYYY-MM-DD.log)
	logFile := SetupLogFile(execPath)

	// embed된 데이터 파일 추출 (첫 실행 시)
	ExtractEmbeddedData(cfg.EmbeddedDataFS, execPath)

	app := &App{
		DataChan: make(chan types.DataEnvelope, 100),
	}
	if logFile != nil {
		app.shutdownFns = append(app.shutdownFns, func() { _ = logFile.Close() })
	}

	// 앱 DB 연결 (SQLite)
	dsn, err := quote.LoadDSN(filepath.Join(execPath, "config", "db.json"))
	if err != nil {
		log.Printf("앱 DB 설정 로드 실패: %v", err)
	} else {
		if err := quote.InitDB(dsn); err != nil {
			log.Printf("앱 DB 연결 실패: %v", err)
		} else {
			handlers.InitAPIDB(quote.GetDB())
			log.Println("앱 DB 연결 성공 (SQLite)")
			app.shutdownFns = append(app.shutdownFns, func() { _ = quote.CloseDB() })
		}
	}

	// 성경 DB 연결 (로컬 SQLite)
	biblePath := filepath.Join(execPath, "data", "bible.db")
	if err := quote.InitBibleDB(biblePath); err != nil {
		log.Printf("성경 DB 연결 실패 (성경/찬송 조회 비활성): %v", err)
	} else {
		handlers.InitBibleDB(quote.GetBibleDB())
		log.Println("성경 DB 연결 성공 (SQLite)")
	}

	// 라이선스 초기화 (DB 연결 이후)
	license.Init(quote.GetDB())
	log.Printf("[init] 라이선스 플랜: %s", license.Get().GetPlan())

	// 라이선스 서버 설정 로드 (config/license.json)
	license.LoadServerConfig(filepath.Join(execPath, "config"))

	// 24시간 주기 백그라운드 라이선스 검증 시작
	verifyCtx, verifyCancel := context.WithCancel(context.Background())
	license.StartBackgroundVerification(verifyCtx)
	app.shutdownFns = append(app.shutdownFns, func() { verifyCancel() })

	// OBS WebSocket 연결
	obs.Init(filepath.Join(execPath, "config", "obs.json"))
	app.shutdownFns = append(app.shutdownFns, func() {
		if m := obs.Get(); m != nil {
			m.Disconnect()
		}
	})

	// YouTube API 초기화
	youtube.Init(youtube.DefaultOAuthPath(), youtube.DefaultTokenPath())

	// Display 상태 복원 (이전 세션)
	handlers.LoadDisplayState()

	// 지난번에 보내지 못한 문제 신고 다시 보내기
	go handlers.RetryPendingBugReports()

	// 스케줄러 초기화
	handlers.InitScheduler()
	app.shutdownFns = append(app.shutdownFns, handlers.StopScheduler)

	// OBS 연결 시 YouTube 스트림 키 자동 동기화 훅 등록
	handlers.InitOBSStreamKeySync()

	// 업데이트 관련 초기화
	// WS 브로드캐스트 콜백 주입 (순환 참조 방지용 콜백 패턴)
	selfupdate.GetUpdater().SetBroadcast(handlers.BroadcastMessage)
	// 다운로드 디렉토리 설정
	selfupdate.GetUpdater().SetDownloadDir(filepath.Join(execPath, "data", "update"))
	// .bak 정리는 여기서 하지 않는다 — 호출자가 WaitForServer → RunHealthCheck 통과 후
	// CleanupBackup 을 호출해 롤백 기회를 보존한다 (cmd/server, cmd/desktop 동일 정책)

	// 프론트엔드 정적 파일 서빙 설정
	api.FrontendFS = cfg.FrontendFS
	if api.FrontendFS != nil {
		log.Println("프론트엔드 정적 파일 서빙 활성화 (embedded)")
	} else {
		log.Println("프론트엔드 정적 파일 서빙 비활성 (개발 모드 — Next.js dev server 사용)")
	}

	// HTTP 서버 + keepalive broadcast 시작
	go api.StartServer(app.DataChan)
	go handlers.StartKeepAliveBroadcast()
	// 종료 시 역순 실행이므로 서버 정지가 가장 먼저 수행된다
	app.shutdownFns = append(app.shutdownFns, handlers.StopKeepAliveBroadcast, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := api.StopServer(ctx); err != nil {
			log.Printf("[server] HTTP 서버 종료 실패: %v", err)
		}
	})

	// 서버 에러 감지
	go func() {
		err := <-api.ServerError
		if err == nil {
			return
		}
		if cfg.OnServerError != nil {
			cfg.OnServerError(err)
			return
		}
		log.Fatalf("[server] %v", err)
	}()

	return app
}

// Shutdown — 등록된 정리 함수를 역순으로 호출합니다.
func (a *App) Shutdown() {
	for i := len(a.shutdownFns) - 1; i >= 0; i-- {
		a.shutdownFns[i]()
	}
}

// RunEventLoop — DataChan을 소비하는 이벤트 루프 (메인 goroutine에서 호출)
// 채널이 닫히면 반환됩니다.
func (a *App) RunEventLoop() {
	// import cycle 방지를 위해 bulletin/lyrics는 호출자에서 처리
	// 이 함수는 채널 소비 패턴의 편의 래퍼만 제공합니다.
	// 실제 핸들러 분기는 cmd/server/main.go에서 수행합니다.
	<-a.DataChan // 채널 닫힘 대기 (이 함수를 직접 사용하는 경우)
}

// ExtractEmbeddedData — embed된 bible.db와 기본 설정 파일을 디스크에 추출합니다.
// 이미 파일이 존재하면 스킵합니다.
func ExtractEmbeddedData(dataFS fs.FS, execPath string) {
	if dataFS == nil {
		return // 개발 모드 — embed 데이터 없음
	}

	// bible.db 추출
	bibleDst := filepath.Join(execPath, "data", "bible.db")
	extractFile(dataFS, "bible.db", bibleDst)

	// default_bg.png 추출 (슬라이드 fallback 배경)
	extractFile(dataFS, "default_bg.png", filepath.Join(execPath, "data", "default_bg.png"))

	// schema.sql 추출 (앱 DB 자동 초기화용)
	schemaDst := filepath.Join(execPath, "data", "schema.sql")
	extractFile(dataFS, "schema.sql", schemaDst)

	// 기본 설정 파일 추출
	defaults := []string{
		"main_worship.json",
		"after_worship.json",
		"wed_worship.json",
		"fri_worship.json",
	}
	for _, name := range defaults {
		dst := filepath.Join(execPath, "config", name)
		extractFile(dataFS, "defaults/"+name, dst)
	}

	// 기본 비디오 배경 추출
	videoBgDir := filepath.Join(execPath, "data", "video-bg")
	os.MkdirAll(videoBgDir, 0755)
	extractFile(dataFS, "defaults/video-bg/lent.mp4", filepath.Join(videoBgDir, "lent.mp4"))
}

// extractFile — srcFS에서 srcPath를 읽어 dstPath에 저장합니다.
// dstPath가 이미 존재하면 스킵합니다.
// 단, .db 파일은 SQLite가 빈 파일을 먼저 생성하는 경우를 대비해 1MB 미만이면 재추출합니다.
func extractFile(srcFS fs.FS, srcPath, dstPath string) {
	if info, err := os.Stat(dstPath); err == nil {
		ext := filepath.Ext(dstPath)
		if ext == ".db" && info.Size() < 1*1024*1024 {
			// .db 파일이 비정상적으로 작으면 빈 파일로 간주해 재추출
			log.Printf("[embed] %s 크기 이상 (%.1f KB) — 재추출합니다", filepath.Base(dstPath), float64(info.Size())/1024)
			_ = os.Remove(dstPath)
		} else if ext == ".json" {
			// JSON 설정 파일이 빈 배열/객체면 default로 재추출
			content, readErr := os.ReadFile(dstPath)
			if readErr == nil {
				trimmed := strings.TrimSpace(string(content))
				if trimmed == "[]" || trimmed == "{}" || trimmed == "" {
					log.Printf("[embed] %s 가 비어있음 — 기본값으로 재추출합니다", filepath.Base(dstPath))
					_ = os.Remove(dstPath)
				} else {
					return // 데이터 있음
				}
			} else {
				return
			}
		} else {
			return // 정상적으로 존재
		}
	}

	data, err := fs.ReadFile(srcFS, srcPath)
	if err != nil {
		log.Printf("[embed] %s 읽기 실패 (스킵): %v", srcPath, err)
		return
	}

	if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
		log.Printf("[embed] 디렉토리 생성 실패: %v", err)
		return
	}

	if err := os.WriteFile(dstPath, data, 0644); err != nil {
		log.Printf("[embed] %s 쓰기 실패: %v", dstPath, err)
		return
	}

	log.Printf("[embed] 추출 완료: %s (%.1f MB)", filepath.Base(dstPath), float64(len(data))/1024/1024)
}
