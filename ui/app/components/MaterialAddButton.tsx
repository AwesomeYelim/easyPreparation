"use client";

import { useRef, useState } from "react";
import toast from "react-hot-toast";
import { apiClient } from "@/lib/apiClient";

// PDF 를 쪽마다 JPG 로 바꾼다 — Display 는 이미지만 다룬다.
// pdf.js 는 PDF 를 골랐을 때만 public/pdfjs 에서 불러온다 (인터넷 불필요).
async function pdfToImages(file: File): Promise<File[]> {
  const w = window as any;
  if (!w.pdfjsLib) {
    await new Promise<void>((resolve, reject) => {
      const s = document.createElement("script");
      s.src = "/pdfjs/pdf.min.js";
      s.onload = () => resolve();
      s.onerror = () => reject(new Error("pdf.js load failed"));
      document.head.appendChild(s);
    });
    w.pdfjsLib.GlobalWorkerOptions.workerSrc = "/pdfjs/pdf.worker.min.js";
  }
  const pdf = await w.pdfjsLib.getDocument({ data: await file.arrayBuffer() }).promise;
  const images: File[] = [];
  for (let n = 1; n <= pdf.numPages; n++) {
    const page = await pdf.getPage(n);
    const viewport = page.getViewport({ scale: 1920 / page.getViewport({ scale: 1 }).width });
    const canvas = document.createElement("canvas");
    canvas.width = viewport.width;
    canvas.height = viewport.height;
    await page.render({ canvasContext: canvas.getContext("2d")!, viewport }).promise;
    const blob = await new Promise<Blob | null>((r) => canvas.toBlob(r, "image/jpeg", 0.9));
    if (!blob) throw new Error("page render failed");
    images.push(new File([blob], `${n}.jpg`, { type: "image/jpeg" }));
  }
  return images;
}

type MaterialAddButtonProps = {
  /** 이 순서 바로 뒤에 자료를 넣는다 (현재 진행 중인 항목) */
  afterIdx: number;
};

/** 이미지·PDF 를 올려 예배 순서(Display)에 "자료" 항목으로 끼워 넣는 버튼 */
export default function MaterialAddButton({ afterIdx }: MaterialAddButtonProps) {
  const [busy, setBusy] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);

  const handleFiles = async (fileList: FileList | null) => {
    const files = Array.from(fileList ?? []);
    if (inputRef.current) inputRef.current.value = "";
    if (files.length === 0) return;

    setBusy(true);
    try {
      const images: File[] = [];
      for (const f of files) {
        if (f.name.toLowerCase().endsWith(".pdf")) images.push(...(await pdfToImages(f)));
        else images.push(f);
      }
      const res = await apiClient.uploadMaterial(images);
      if (!res.ok) {
        toast.error(res.error || "자료 업로드 실패");
        return;
      }
      await apiClient.appendToDisplay(
        [{ title: "자료", obj: files[0].name.replace(/\.[^.]+$/, ""), info: "material", images: res.images }],
        "material",
        afterIdx
      );
    } catch {
      toast.error("자료 추가 실패");
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <button
        className="p-1.5 rounded border transition-colors flex-shrink-0 bg-pro-elevated border-pro-border text-pro-text-dim hover:bg-pro-hover disabled:opacity-40"
        onClick={() => inputRef.current?.click()}
        disabled={busy}
        title="자료 추가 — 이미지·PDF 를 현재 순서 뒤에 넣어 화면에 띄웁니다"
        data-testid="seq-material-add"
      >
        <span className="material-symbols-outlined" style={{ fontSize: "13px", lineHeight: 1 }}>
          {busy ? "hourglass_top" : "add_photo_alternate"}
        </span>
      </button>
      <input
        ref={inputRef}
        type="file"
        accept=".png,.jpg,.jpeg,.pdf"
        multiple
        className="hidden"
        onChange={(e) => handleFiles(e.target.files)}
      />
    </>
  );
}
