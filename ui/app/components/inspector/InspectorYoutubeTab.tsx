"use client";

import { useState, useEffect, useRef } from "react";
import { useRecoilValue } from "recoil";
import { apiClient } from "@/lib/apiClient";
import { ThumbnailConfig } from "@/types";
import { worshipOrderState, WorshipType } from "@/recoilState";
import { extractSermon, formatTitle, tidyTitle } from "@/lib/broadcastTitle";
import { useAutoSave } from "./useAutoSave";

const WORSHIP_TYPES: { key: string; label: string }[] = [
  { key: "main_worship", label: "주일예배" },
  { key: "after_worship", label: "오후예배" },
  { key: "wed_worship", label: "수요예배" },
  { key: "fri_worship", label: "금요예배" },
];

// 고를 수 있는 제목 형식 — 저장되는 값은 지금까지와 같은 형식 문자열이다
const TITLE_PRESETS: ((label: string) => string)[] = [
  (label) => `{month}월 {weekOrd} ${label}`,
  (label) => `{month}월 {weekOrd} ${label} | {sermonTitle}`,
  (label) => `{sermonTitle} ({scripture}) | {month}월 {weekOrd} ${label}`,
];

// 직접 입력할 때 누르면 들어가는 자동 채움 항목
const TOKENS: { token: string; label: string }[] = [
  { token: "{year}", label: "연도" },
  { token: "{month}", label: "월" },
  { token: "{day}", label: "일" },
  { token: "{weekOrd}", label: "몇째 주" },
  { token: "{sermonTitle}", label: "말씀 제목" },
  { token: "{scripture}", label: "성경 본문" },
];

const inputClass =
  "w-full px-2 py-1.5 border border-white/20 rounded-md text-[11px] bg-white/10 text-white outline-none placeholder:text-[#666] focus:border-electric-blue";

/** 자동 채움 항목 버튼 + 입력칸 + 결과 한 줄 */
function TemplateField({
  value,
  onChange,
  preview,
  multiline,
  placeholder,
}: {
  value: string;
  onChange: (v: string) => void;
  preview: string;
  multiline?: boolean;
  placeholder?: string;
}) {
  const ref = useRef<HTMLInputElement & HTMLTextAreaElement>(null);

  // 커서 자리에 넣는다 (입력칸을 누른 적이 없으면 맨 뒤)
  const insert = (token: string) => {
    const el = ref.current;
    const start = el?.selectionStart ?? value.length;
    const end = el?.selectionEnd ?? value.length;
    onChange(value.slice(0, start) + token + value.slice(end));
    requestAnimationFrame(() => {
      el?.focus();
      el?.setSelectionRange(start + token.length, start + token.length);
    });
  };

  return (
    <div className="flex flex-col gap-1">
      <div className="flex flex-wrap items-center gap-1">
        <span className="text-[9px] text-[#888]">넣기:</span>
        {TOKENS.map((t) => (
          <button
            key={t.token}
            type="button"
            onClick={() => insert(t.token)}
            className="px-1.5 py-0.5 bg-white/10 hover:bg-white/20 rounded text-[9px] text-[#9ac2ff] border-none cursor-pointer"
          >
            {t.label}
          </button>
        ))}
      </div>
      {multiline ? (
        <textarea
          ref={ref}
          value={value}
          placeholder={placeholder}
          onChange={(e) => onChange(e.target.value)}
          rows={3}
          className={`${inputClass} resize-y max-h-40 overflow-y-auto`}
        />
      ) : (
        <input
          ref={ref}
          type="text"
          value={value}
          placeholder={placeholder}
          onChange={(e) => onChange(e.target.value)}
          className={inputClass}
        />
      )}
      {value && (
        <div className="text-[10px] text-[#aaa] whitespace-pre-wrap break-words">
          <span className="text-[#666]">이렇게 나와요: </span>
          {preview}
        </div>
      )}
    </div>
  );
}

export default function InspectorYoutubeTab() {
  const [thumbConfig, setThumbConfig] = useState<ThumbnailConfig | null>(null);
  const worshipOrder = useRecoilValue(worshipOrderState);
  // 예배별로 "직접 입력"·"설명" 칸을 펼쳤는지
  const [customOpen, setCustomOpen] = useState<Record<string, boolean>>({});
  const [descOpen, setDescOpen] = useState<Record<string, boolean>>({});
  // 예시를 눌러도 직접 적어 둔 형식을 잃지 않게 예배별로 기억해 둔다
  const [customDraft, setCustomDraft] = useState<Record<string, string>>({});

  useEffect(() => {
    apiClient.getThumbnailConfig().then(setThumbConfig).catch(console.error);
  }, []);

  useAutoSave(thumbConfig, (c) => apiClient.saveThumbnailConfig(c).catch(console.error));

  if (!thumbConfig) {
    return <div className="text-pro-text-dim text-center py-5 text-xs">로딩 중...</div>;
  }

  const updateField = (type: string, field: "titleFormat" | "descriptionFormat", value: string) => {
    setThumbConfig((prev) => {
      if (!prev) return prev;
      const current = prev.defaults[type] ?? { background: "", titleFormat: "" };
      return {
        ...prev,
        defaults: {
          ...prev.defaults,
          [type]: { ...current, [field]: value },
        },
      };
    });
  };

  const today = new Date();

  return (
    <div className="flex flex-col gap-4">
      <div className="text-[10px] text-[#888]">
        방송을 시작하면 유튜브 제목과 설명이 아래에서 고른 형식으로 자동으로 들어갑니다. 날짜와 말씀 제목은 그날 것으로 채워집니다.
      </div>

      {WORSHIP_TYPES.map(({ key, label }) => {
        const theme = thumbConfig.defaults[key];
        const titleFormat = theme?.titleFormat ?? "";
        const descriptionFormat = theme?.descriptionFormat ?? "";
        const { sermonTitle, scripture } = extractSermon(worshipOrder[key as WorshipType] ?? []);
        const fill = (format: string) => formatTitle(format, today, sermonTitle, scripture);
        const presets = TITLE_PRESETS.map((p) => p(label));
        const isCustom = customOpen[key] ?? !presets.includes(titleFormat);
        const usesSermon = (isCustom ? titleFormat : presets.join("")).includes("{sermonTitle}");

        return (
          <div key={key} className="flex flex-col gap-2 px-2 py-2.5 bg-white/5 rounded-lg border border-white/10">
            <div className="text-[11px] font-semibold text-pro-text">{label}</div>

            <div className="flex flex-col gap-1">
              <span className="text-[9px] text-[#888]">제목</span>
              {presets.map((format) => {
                const selected = !isCustom && titleFormat === format;
                return (
                  <button
                    key={format}
                    type="button"
                    onClick={() => {
                      if (isCustom) setCustomDraft((m) => ({ ...m, [key]: titleFormat }));
                      setCustomOpen((m) => ({ ...m, [key]: false }));
                      updateField(key, "titleFormat", format);
                    }}
                    className={`text-left px-2 py-1.5 rounded-md text-[11px] border cursor-pointer transition-colors ${
                      selected
                        ? "border-[#4a9eff] bg-[rgba(74,158,255,0.12)] text-white"
                        : "border-white/15 bg-transparent text-[#ccc] hover:border-white/30"
                    }`}
                  >
                    {/* 값이 없으면 자리 이름을 대신 보여 준다 — 비우면 세 예시가 똑같아 보여 고를 수 없다 */}
                    {formatTitle(format, today, sermonTitle || "말씀 제목", scripture || "성경 본문")}
                  </button>
                );
              })}
              <button
                type="button"
                onClick={() => {
                  if (!isCustom && customDraft[key]) updateField(key, "titleFormat", customDraft[key]);
                  setCustomOpen((m) => ({ ...m, [key]: true }));
                }}
                className={`text-left px-2 py-1.5 rounded-md text-[11px] border cursor-pointer transition-colors ${
                  isCustom
                    ? "border-[#4a9eff] bg-[rgba(74,158,255,0.12)] text-white"
                    : "border-white/15 bg-transparent text-[#888] hover:border-white/30"
                }`}
              >
                직접 입력
              </button>
              {isCustom && (
                <TemplateField
                  value={titleFormat}
                  onChange={(v) => updateField(key, "titleFormat", v)}
                  preview={tidyTitle(fill(titleFormat))}
                  placeholder="버튼을 눌러 넣거나 직접 적으세요"
                />
              )}
              {usesSermon && !sermonTitle && (
                <div className="text-[9px] text-[#fb923c]">
                  이 예배 순서에 말씀 제목이 아직 없습니다. 방송할 때도 비어 있으면 그 자리는 빼고 올라갑니다.
                </div>
              )}
            </div>

            <div className="flex flex-col gap-1">
              {descOpen[key] ?? !!descriptionFormat ? (
                <>
                  <span className="text-[9px] text-[#888]">설명 (선택)</span>
                  <TemplateField
                    value={descriptionFormat}
                    onChange={(v) => updateField(key, "descriptionFormat", v)}
                    preview={fill(descriptionFormat)}
                    multiline
                    placeholder="예: 예배에 오신 것을 환영합니다."
                  />
                </>
              ) : (
                <button
                  type="button"
                  onClick={() => setDescOpen((m) => ({ ...m, [key]: true }))}
                  className="text-left text-[10px] text-[#4a9eff] hover:text-white bg-transparent border-none cursor-pointer p-0"
                >
                  + 설명 추가 (선택)
                </button>
              )}
            </div>
          </div>
        );
      })}
    </div>
  );
}
