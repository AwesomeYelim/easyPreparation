"use client";

import { useEffect, useState } from "react";
import toast from "react-hot-toast";
import { apiClient } from "@/lib/apiClient";

// 화면에서 마지막으로 난 오류 — 신고에 같이 붙인다 (모듈이 로드될 때 한 번만 등록)
let lastClientError = "";
if (typeof window !== "undefined") {
  window.addEventListener("error", (e) => {
    lastClientError = `${e.message} (${e.filename}:${e.lineno})`;
  });
  window.addEventListener("unhandledrejection", (e) => {
    lastClientError = `unhandled: ${String((e.reason && (e.reason.stack || e.reason.message)) || e.reason)}`.slice(0, 2000);
  });
}

interface Props {
  open: boolean;
  onClose: () => void;
}

/**
 * 문제 신고 — 한 줄만 적으면 버전·OS·현재 상태·최근 로그를 앱이 붙여 보낸다.
 * 보내기 전에 실제로 전송될 내용을 그대로 볼 수 있다.
 */
export default function BugReportModal({ open, onClose }: Props) {
  const [message, setMessage] = useState("");
  const [preview, setPreview] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!open) return;
    setPreview(null);
    const handler = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, [open, onClose]);

  if (!open) return null;

  const payload = () => ({
    message: message.trim(),
    clientError: lastClientError,
    page: window.location.pathname,
  });

  const showPreview = async () => {
    setBusy(true);
    try {
      const res = await apiClient.bugReport(payload(), true);
      setPreview(res.report ? JSON.stringify(res.report, null, 2) : res.error || "내용을 불러오지 못했습니다.");
    } catch {
      setPreview("내용을 불러오지 못했습니다.");
    }
    setBusy(false);
  };

  const send = async () => {
    if (!message.trim()) {
      toast.error("무슨 문제인지 한 줄 적어 주세요.");
      return;
    }
    setBusy(true);
    try {
      const res = await apiClient.bugReport(payload(), false);
      if (!res.ok) {
        toast.error(res.error || "신고를 저장하지 못했습니다.");
      } else {
        toast.success(res.sent ? "신고를 보냈습니다. 고맙습니다." : "신고를 저장했습니다. 인터넷이 연결되면 자동으로 보냅니다.");
        setMessage("");
        onClose();
      }
    } catch {
      toast.error("신고를 저장하지 못했습니다.");
    }
    setBusy(false);
  };

  return (
    <div className="fixed inset-0 z-[11000] flex items-center justify-center">
      <div className="absolute inset-0 bg-black/50 backdrop-blur-sm" onClick={onClose} />
      <div className="relative bg-[#2c2c2c] rounded-xl px-7 py-6 w-[460px] max-w-[92vw] max-h-[86vh] flex flex-col shadow-2xl">
        <div className="text-[#e8e8e8] text-sm font-bold mb-1">문제 신고</div>
        <p className="text-[#999] text-xs leading-relaxed mb-3 break-keep">
          무슨 문제인지 한 줄만 적어 주세요. 앱 버전, 현재 상태, 최근 로그 200줄은 자동으로 붙습니다. 교회 이름·이메일·비밀번호·IP 는
          지우고 보냅니다.
        </p>
        <textarea
          autoFocus
          value={message}
          onChange={(e) => setMessage(e.target.value)}
          maxLength={500}
          rows={3}
          placeholder="예) 다음 버튼을 눌렀는데 찬송 화면이 안 넘어가요"
          className="w-full px-3 py-2 bg-white/10 border border-white/20 rounded-md text-white text-sm outline-none resize-none"
        />
        {preview !== null && (
          <pre className="mt-3 p-3 bg-black/40 rounded-md text-[10px] leading-snug text-[#bbb] overflow-auto flex-1 min-h-[120px] whitespace-pre-wrap break-all">
            {preview}
          </pre>
        )}
        <div className="flex gap-2 justify-end mt-4">
          <button
            onClick={showPreview}
            disabled={busy}
            className="mr-auto px-3 py-2 text-xs bg-transparent border-none text-[#8ab4f8] cursor-pointer hover:underline disabled:opacity-50"
          >
            보낼 내용 보기
          </button>
          <button
            onClick={onClose}
            className="px-4 py-2 text-sm bg-white/10 border border-white/15 rounded-lg text-[#ccc] cursor-pointer hover:bg-white/[0.18] transition-colors"
          >
            취소
          </button>
          <button
            onClick={send}
            disabled={busy}
            className="px-4 py-2 text-sm font-semibold rounded-lg text-white cursor-pointer transition-colors bg-[#204d87] hover:bg-[#1a3d6e] disabled:opacity-60"
          >
            {busy ? "처리 중..." : "보내기"}
          </button>
        </div>
      </div>
    </div>
  );
}
