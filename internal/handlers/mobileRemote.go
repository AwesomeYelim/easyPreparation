package handlers

import (
	_ "embed"
	"fmt"
	"net"
	"net/http"

	"easyPreparation_1.0/internal/httpx"
	qrcode "github.com/skip2/go-qrcode"
)

//go:embed html/mobile-manifest.json
var manifestJSON string

//go:embed html/mobile-sw.js
var serviceWorkerJS string

// getLocalIP — 로컬 WiFi/LAN IP 감지 (192.168.x.x, 10.x.x.x, 172.16-31.x.x)
// 실제 아웃바운드 라우팅에 쓰이는 인터페이스를 우선 사용 — 인터페이스 열거 순서(net.Interfaces)에만
// 의존하면 카메라 등 전용 장비용 고정 IP 유선 어댑터를 라우팅 우선순위와 무관하게 먼저 골라버려,
// 정작 휴대폰이 붙어있는 Wi-Fi 대역과 다른 IP를 QR에 넣는 문제가 있었음
func getLocalIP() string {
	if conn, err := net.Dial("udp", "8.8.8.8:80"); err == nil {
		defer conn.Close()
		if udpAddr, ok := conn.LocalAddr().(*net.UDPAddr); ok && udpAddr.IP != nil {
			if ip := udpAddr.IP.To4(); ip != nil && !ip.IsLoopback() {
				return ip.String()
			}
		}
	}

	// 폴백: 라우팅 조회 실패 시 인터페이스 순회
	ifaces, err := net.Interfaces()
	if err != nil {
		return "localhost"
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			ip = ip.To4()
			if ip == nil {
				continue
			}
			// 사설 IP 대역만 허용 (192.x.x.x / 10.x.x.x / 172.16-31.x.x)
			if ip[0] == 192 || ip[0] == 10 || (ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31) {
				return ip.String()
			}
		}
	}
	return "localhost"
}

// MobileManifestHandler — GET /mobile/manifest.json
func MobileManifestHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write([]byte(manifestJSON))
}

// MobileServiceWorkerHandler — GET /mobile/sw.js
func MobileServiceWorkerHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript")
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(serviceWorkerJS))
}

// MobileIconHandler — GET /mobile/icon-192.svg
func MobileIconHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=604800")
	w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="192" height="192" viewBox="0 0 192 192">
<rect width="192" height="192" rx="32" fill="#002045"/>
<text x="96" y="120" text-anchor="middle" font-size="80" font-weight="bold" fill="#adc7f7" font-family="sans-serif">EP</text>
</svg>`))
}

// mobileRemoteURL — 폰이 접속할 리모컨 주소. 터널 URL이 있으면 그걸, 없으면 이 PC의 LAN IP.
// QR 이미지와 화면에 보여 주는 주소 글자가 같은 값을 쓴다.
func mobileRemoteURL(r *http.Request) string {
	if tunnelURL := GetTunnelURL(); tunnelURL != "" {
		return tunnelURL + "/mobile"
	}
	// 실제 TCP 리스너 포트 추출 (Host 헤더 대신 LocalAddr 사용 — Wails WebView는 Host가 다름)
	port := "8080"
	if localAddr, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
		if _, p, err := net.SplitHostPort(localAddr.String()); err == nil && p != "" {
			port = p
		}
	}
	return fmt.Sprintf("http://%s:%s/mobile", getLocalIP(), port)
}

// MobileQRHandler — GET /mobile/qr.png
// 터널 URL이 있으면 그걸 사용, 없으면 로컬 IP로 /mobile URL QR 생성
func MobileQRHandler(w http.ResponseWriter, r *http.Request) {
	targetURL := mobileRemoteURL(r)

	png, err := qrcode.Encode(targetURL, qrcode.Medium, 256)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "QR 생성 실패: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(png)
}
