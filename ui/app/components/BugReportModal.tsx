"use client";

import { useEffect, useRef, useState } from "react";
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

// 그림: 서버(bugReportHandlers.go)의 장수·크기 상한과 맞춘다. 3장을 다 붙여도 요청이 1MB 안에 들어가는 크기
const MAX_IMAGES = 3;
const MAX_SIDE = 1600;
const TARGET_BYTES = 200 * 1024;

/** 그림을 긴 쪽 1600px JPEG 로 줄인다. 200KB 를 넘으면 화질을, 그래도 넘으면 크기를 낮춘다. 결과는 data URL */
async function shrinkImage(file: Blob): Promise<string> {
  const bitmap = await createImageBitmap(file);
  let scale = Math.min(1, MAX_SIDE / Math.max(bitmap.width, bitmap.height));
  const canvas = document.createElement("canvas");
  for (;;) {
    canvas.width = Math.round(bitmap.width * scale);
    canvas.height = Math.round(bitmap.height * scale);
    const ctx = canvas.getContext("2d")!;
    ctx.fillStyle = "#fff"; // PNG 의 투명한 곳이 JPEG 에서 검게 되지 않게
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
    for (let q = 0.85; q >= 0.45; q -= 0.1) {
      const url = canvas.toDataURL("image/jpeg", q);
      if ((url.length - url.indexOf(",") - 1) * 0.75 <= TARGET_BYTES) return url;
    }
    scale *= 0.75;
  }
}

/**
 * 문제 신고 — 한 줄만 적으면 버전·OS·현재 상태·최근 로그를 앱이 붙여 보낸다.
 * 보내기 전에 실제로 전송될 내용을 그대로 볼 수 있다.
 */
export default function BugReportModal({ open, onClose }: Props) {
  const [message, setMessage] = useState("");
  const [preview, setPreview] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [images, setImages] = useState<string[]>([]); // data URL
  const fileRef = useRef<HTMLInputElement>(null);

  const addImages = async (files: File[]) => {
    const picked = files.filter((f) => f.type.startsWith("image/"));
    if (picked.length === 0) return;
    const room = MAX_IMAGES - images.length;
    if (room <= 0 || picked.length > room) toast.error(`그림은 ${MAX_IMAGES}장까지 붙일 수 있어요.`);
    const urls: string[] = [];
    for (const f of picked.slice(0, Math.max(0, room))) {
      try {
        urls.push(await shrinkImage(f));
      } catch {
        toast.error("그림을 읽지 못했습니다.");
      }
    }
    if (urls.length) setImages((prev) => [...prev, ...urls].slice(0, MAX_IMAGES));
  };

  const addImagesRef = useRef(addImages);
  addImagesRef.current = addImages; // 붙여 넣기 처리가 지금 붙은 장수를 보게

  useEffect(() => {
    if (!open) return;
    setPreview(null);
    const handler = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    // 창이 열려 있으면 어디서 Ctrl+V 해도 그림을 붙인다 (글만 붙여 넣을 때는 그대로)
    const onPaste = (e: ClipboardEvent) => {
      const files = Array.from(e.clipboardData?.files ?? []).filter((f) => f.type.startsWith("image/"));
      if (files.length === 0) return;
      e.preventDefault();
      addImagesRef.current(files);
    };
    window.addEventListener("keydown", handler);
    window.addEventListener("paste", onPaste);
    return () => {
      window.removeEventListener("keydown", handler);
      window.removeEventListener("paste", onPaste);
    };
  }, [open, onClose]);

  if (!open) return null;

  const payload = () => ({
    message: message.trim(),
    clientError: lastClientError,
    page: window.location.pathname,
    images: images.map((u) => u.slice(u.indexOf(",") + 1)),
  });

  const showPreview = async () => {
    setBusy(true);
    try {
      const res = await apiClient.bugReport(payload(), true);
      setPreview(
        res.report
          ? (res.images ? `그림 ${res.images}장\n\n` : "") + JSON.stringify(res.report, null, 2)
          : res.error || "내용을 불러오지 못했습니다.",
      );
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
        setImages([]);
        onClose();
      }
    } catch {
      toast.error("신고를 저장하지 못했습니다.");
    }
    setBusy(false);
  };

  return (
    <div data-modal className="fixed inset-0 z-[11000] flex items-center justify-center">
      <div className="absolute inset-0 bg-black/50 backdrop-blur-sm" onClick={onClose} />
      <div
        className="relative bg-[#2c2c2c] rounded-xl px-7 py-6 w-[460px] max-w-[92vw] max-h-[86vh] flex flex-col shadow-2xl"
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => {
          e.preventDefault();
          addImages(Array.from(e.dataTransfer.files));
        }}
      >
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
        <div className="mt-3 flex flex-wrap items-center gap-2">
          {images.map((src, i) => (
            <div key={i} className="relative w-[72px] h-[48px] rounded overflow-hidden border border-white/15 bg-black/30">
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src={src} alt={`그림 ${i + 1}`} className="w-full h-full object-cover" />
              <button
                onClick={() => setImages((prev) => prev.filter((_, j) => j !== i))}
                title="빼기"
                className="absolute top-0 right-0 w-5 h-5 flex items-center justify-center bg-black/70 border-none text-white cursor-pointer"
              >
                <span className="material-symbols-outlined" style={{ fontSize: "14px", lineHeight: 1 }}>close</span>
              </button>
            </div>
          ))}
          {images.length < MAX_IMAGES && (
            <button
              onClick={() => fileRef.current?.click()}
              className="h-[48px] px-3 flex items-center gap-1 rounded border border-dashed border-white/25 bg-transparent text-[#aaa] text-xs cursor-pointer hover:border-white/40 hover:text-[#ddd]"
            >
              <span className="material-symbols-outlined" style={{ fontSize: "16px", lineHeight: 1 }}>add_photo_alternate</span>
              그림 붙이기
            </button>
          )}
          <input
            ref={fileRef}
            type="file"
            accept="image/*"
            multiple
            hidden
            onChange={(e) => {
              addImages(Array.from(e.target.files ?? []));
              e.target.value = "";
            }}
          />
        </div>
        <p className="mt-1.5 text-[#777] text-[11px] leading-relaxed break-keep">
          캡처한 화면을 Ctrl+V 로 붙이거나 끌어다 놓아도 돼요(최대 {MAX_IMAGES}장). 그림에 보이는 이름 등은 지워지지 않고, 개발자만 보는 곳에 올라갑니다.
        </p>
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
