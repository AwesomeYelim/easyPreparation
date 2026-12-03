"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState, useEffect, useRef } from "react";
import { useRecoilValue } from "recoil";
import Sidebar from "./SideBar";
import BugReportModal from "./BugReportModal";
import { panelDetachedState } from "@/recoilState";
import { panelApi } from "@/lib/apiClient";

const NAV_ITEMS = [
  { href: "/bulletin", icon: "newspaper", label: "주보" },
  { href: "/lyrics", icon: "format_quote", label: "찬양" },
  { href: "/bible", icon: "auto_stories", label: "성경" },
];

function QRPopover({ onClose }: { onClose: () => void }) {
  const ref = useRef<HTMLDivElement>(null);
  // 프로덕션 빌드는 env 가 비어 있으므로 접속 주소(origin)를 쓴다 — 빈 값이면 WS 가 상대경로("/ws")가 됨
  const BASE = process.env.NEXT_PUBLIC_API_BASE_URL || window.location.origin;
  // 폰이 접속할 주소 — 서버가 QR 과 같은 값(LAN IP 또는 터널)을 알려 준다. 받기 전에는 비워 둔다
  const [localMobileUrl, setLocalMobileUrl] = useState("");
  const [tunnelUrl, setTunnelUrl] = useState<string | null>(null);
  const [qrKey, setQrKey] = useState(0); // QR 이미지 강제 리로드용

  // 서버에서 현재 터널 URL 초기 조회
  useEffect(() => {
    fetch(BASE.replace(/:\d+$/, ":8080") + "/api/tunnel/status")
      .then((r) => r.json())
      .then((d) => {
        if (d.mobileUrl) setLocalMobileUrl(d.mobileUrl);
        if (d.url) {
          setTunnelUrl(d.url + "/mobile");
          setQrKey((k) => k + 1);
        }
      })
      .catch(() => {});
  }, [BASE]);

  // WS tunnel_url 메시지 수신
  useEffect(() => {
    const wsBase = BASE.replace(/^http/, "ws").replace(/:\d+$/, ":8080");
    const ws = new WebSocket(wsBase + "/ws");
    ws.onmessage = (e) => {
      try {
        const msg = JSON.parse(e.data);
        if (msg.type === "tunnel_url" && msg.data?.url) {
          setTunnelUrl(msg.data.url + "/mobile");
          setQrKey((k) => k + 1);
        }
      } catch {}
    };
    return () => ws.close();
  }, [BASE]);

  const displayUrl = tunnelUrl ?? localMobileUrl;
  // QR는 항상 Go 서버 직접 호출 (tunnel_url이 생기면 이미지도 새로 요청)
  const qrSrc = BASE.replace(/:\d+$/, ":8080") + "/mobile/qr.png?_=" + qrKey;

  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) onClose();
    };
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, [onClose]);

  return (
    <div
      ref={ref}
      className="absolute left-12 bottom-12 z-50 bg-pro-elevated border border-pro-border rounded-xl shadow-2xl p-3 flex flex-col gap-2"
      style={{ width: 200 }}
    >
      <div className="text-[11px] font-semibold text-pro-text text-center">모바일 리모컨</div>
      {tunnelUrl && (
        <div className="text-[9px] text-green-400 text-center font-medium">터널 연결됨 (외부 접속 가능)</div>
      )}
      <img key={qrKey} src={qrSrc} alt="QR" className="w-full rounded-lg border border-pro-border" />
      <div className="text-[9px] text-pro-text-dim text-center break-all">{displayUrl}</div>
      <button
        onClick={async () => {
          try {
            await fetch(BASE.replace(/:\d+$/, ":8080") + "/api/open-mobile");
          } catch {
            window.open(displayUrl, "_blank", "noopener");
          }
        }}
        className="text-[10px] text-center text-pro-accent hover:underline cursor-pointer bg-transparent border-none"
      >
        바로 열기 →
      </button>
    </div>
  );
}

export default function ProIconBar() {
  const pathname = usePathname();
  const panelDetached = useRecoilValue(panelDetachedState);
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [bugOpen, setBugOpen] = useState(false);
  const [qrOpen, setQrOpen] = useState(false);

  return (
    <>
      <aside
        className="flex flex-col items-center py-3 gap-1 bg-pro-surface border-r border-pro-border relative"
        style={{ gridColumn: "1", gridRow: "2" }}
      >
        {/* 네비 아이콘 */}
        <nav className="flex flex-col gap-1 flex-1 w-full items-center pt-1">
          {NAV_ITEMS.map(({ href, icon, label }) => {
            const isActive = pathname?.startsWith(href);
            return (
              <Link
                key={href}
                href={href}
                title={label}
                className={`w-9 h-9 flex items-center justify-center rounded-lg transition-all ${
                  isActive
                    ? "bg-pro-accent/20 text-pro-accent"
                    : "text-pro-text-muted hover:text-pro-text hover:bg-pro-hover"
                }`}
              >
                <span
                  className="material-symbols-outlined"
                  style={{
                    fontSize: "18px",
                    fontVariationSettings: isActive
                      ? "'FILL' 1, 'wght' 400, 'GRAD' 0, 'opsz' 24"
                      : "'FILL' 0, 'wght' 400, 'GRAD' 0, 'opsz' 24",
                  }}
                >
                  {icon}
                </span>
              </Link>
            );
          })}
        </nav>

        {/* 순서 패널이 분리돼 있을 때: 분리 창 앞으로 가져오기 */}
        {panelDetached && (
          <button
            className="w-9 h-9 flex items-center justify-center rounded-lg bg-pro-accent/20 text-pro-accent hover:bg-pro-accent/30 transition-all"
            onClick={() => panelApi.focus().catch(() => {})}
            title="분리된 예배 순서 창 앞으로 가져오기"
            data-testid="panel-focus"
          >
            <span
              className="material-symbols-outlined"
              style={{ fontSize: "18px", fontVariationSettings: "'FILL' 0, 'wght' 400, 'GRAD' 0, 'opsz' 24" }}
            >
              open_in_new
            </span>
          </button>
        )}

        {/* QR 버튼 (설정 위) */}
        <div className="relative">
          <button
            className={`w-9 h-9 flex items-center justify-center rounded-lg transition-all ${
              qrOpen ? "bg-pro-accent/20 text-pro-accent" : "text-pro-text-muted hover:text-pro-text hover:bg-pro-hover"
            }`}
            onClick={() => setQrOpen((v) => !v)}
            title="모바일 리모컨 QR"
          >
            <span
              className="material-symbols-outlined"
              style={{ fontSize: "18px", fontVariationSettings: "'FILL' 0, 'wght' 400, 'GRAD' 0, 'opsz' 24" }}
            >
              qr_code
            </span>
          </button>
          {qrOpen && <QRPopover onClose={() => setQrOpen(false)} />}
        </div>

        {/* 문제 신고 버튼 */}
        <button
          className="w-9 h-9 flex items-center justify-center rounded-lg text-pro-text-muted hover:text-pro-text hover:bg-pro-hover transition-all"
          onClick={() => setBugOpen(true)}
          title="문제 신고"
        >
          <span
            className="material-symbols-outlined"
            style={{ fontSize: "18px", fontVariationSettings: "'FILL' 0, 'wght' 400, 'GRAD' 0, 'opsz' 24" }}
          >
            bug_report
          </span>
        </button>

        {/* 설정 버튼 */}
        <button
          className="w-9 h-9 flex items-center justify-center rounded-lg text-pro-text-muted hover:text-pro-text hover:bg-pro-hover transition-all"
          onClick={() => setSidebarOpen(true)}
          title="설정"
        >
          <span
            className="material-symbols-outlined"
            style={{ fontSize: "18px", fontVariationSettings: "'FILL' 0, 'wght' 400, 'GRAD' 0, 'opsz' 24" }}
          >
            settings
          </span>
        </button>
      </aside>

      <Sidebar open={sidebarOpen} onClose={() => setSidebarOpen(false)} />
      <BugReportModal open={bugOpen} onClose={() => setBugOpen(false)} />
    </>
  );
}
