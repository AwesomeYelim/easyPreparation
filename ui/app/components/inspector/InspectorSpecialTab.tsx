"use client";

import { useState, useEffect, useCallback, useRef, useMemo } from "react";
import { useRecoilValue, useRecoilState } from "recoil";
import { apiClient } from "@/lib/apiClient";
import { ThumbnailConfig, TextStyles, TextStyle, ThumbnailLayout, BuiltinBackground } from "@/types";
import {
  worshipOrderState,
  WorshipType,
  includeThumbnailOnStreamState,
  includeTitleOnStreamState,
  selectedWorshipTypeState,
} from "@/recoilState";
import { useAutoSave } from "./useAutoSave";
import { extractSermon } from "@/lib/broadcastTitle";
import DarkImageDropZone from "./DarkImageDropZone";

const WORSHIP_LABELS: Record<string, string> = {
  main_worship: "주일예배",
  after_worship: "오후예배",
  wed_worship: "수요예배",
  fri_worship: "금요예배",
  special_worship: "기념 예배",
};

const BASE_URL =
  process.env.NEXT_PUBLIC_API_BASE_URL ||
  (typeof window !== "undefined" ? window.location.origin : "http://localhost:8080");

/** Go 폰트명 -> CSS font-family */
const FONT_CSS_MAP: Record<string, { family: string; weight?: number }> = {
  NanumBrush: { family: "'NanumBrush', cursive" },
  NanumGothic: { family: "'NanumGothic', sans-serif" },
  NanumGothicBold: { family: "'NanumGothicBold', sans-serif", weight: 800 },
  JacquesFrancois: { family: "'JacquesFrancois', serif" },
};

const DEFAULT_TEXT_STYLES: TextStyles = {
  header: { fontName: "NanumGothicBold", size: 50, color: "#ffffff" },
  main: { fontName: "NanumGothicBold", size: 100, color: "#ffffff" },
  footer: { fontName: "NanumGothic", size: 45, color: "#ffffff" },
};

type ActiveArea = "header" | "main" | "footer";

/** 틀 — 서버(internal/thumbnail)의 layout 값. 고른 적이 없으면 서버가 틀 1 로 그린다 */
const LAYOUTS: { key: ThumbnailLayout; label: string }[] = [
  { key: "center", label: "틀 1 · 가운데" },
  { key: "left", label: "틀 2 · 왼쪽" },
  { key: "card", label: "틀 3 · 테두리" },
  { key: "classic", label: "직접 꾸미기" },
];
const DEFAULT_LAYOUT: ThumbnailLayout = "center";

/** 설정의 배경 칸에 기본 제공 배경을 적는 말머리 (서버 thumbnail.BuiltinPrefix) */
const BUILTIN_PREFIX = "builtin:";

/** 배경 값(설정) → 화면에 보여 줄 주소. 서버(ResolveBackground)처럼 비어 있으면 그 예배의 기본 제공 배경 */
function thumbBgUrl(ref: string, worshipType: string, layout: string, version = 0): string {
  if (ref.startsWith(BUILTIN_PREFIX)) {
    return apiClient.getThumbnailBuiltinUrl({ name: ref.slice(BUILTIN_PREFIX.length), layout });
  }
  if (ref) return apiClient.getThumbnailImageUrl(ref) + `&v=${version}`;
  return apiClient.getThumbnailBuiltinUrl({ forType: worshipType, layout });
}

/** 오늘 날짜(이 PC 의 시간대, "2026-12-25"). toISOString 은 UTC 라 오전 9시 전에는 어제가 된다 */
function localToday(): string {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

/** 그 날짜의 기념 예배 이름을 바꾼 설정. 등록이 없으면 만들고, 이름을 다 지웠는데 고른 배경도 없으면 등록을 없앤다 */
function withSpecialName(config: ThumbnailConfig, date: string, name: string): ThumbnailConfig {
  if (!date) return config;
  const idx = config.specials.findIndex((s) => s.date === date);
  if (idx < 0) {
    if (!name) return config;
    return { ...config, specials: [...config.specials, { date, label: name, background: "", titleOverride: name }] };
  }
  if (!name && !config.specials[idx].background) {
    return { ...config, specials: config.specials.filter((_, i) => i !== idx) };
  }
  const specials = [...config.specials];
  specials[idx] = { ...specials[idx], label: name, titleOverride: name };
  return { ...config, specials };
}

/** 값이 delay ms 동안 그대로일 때만 따라간다 (글자를 칠 때마다 미리보기를 다시 받지 않게) */
function useDebounced<T>(value: T, delay = 400): T {
  const [settled, setSettled] = useState(value);
  useEffect(() => {
    const t = setTimeout(() => setSettled(value), delay);
    return () => clearTimeout(t);
  }, [value, delay]);
  return settled;
}

/** 배경 고르기 — 올린 사진이 없을 때 쓸 기본 제공 배경. "자동"은 예배마다 정해진 배경 */
function BuiltinSelect({
  value,
  builtins,
  onChange,
}: {
  value: string; // "" (자동) | "builtin:<name>" | 올린 사진의 경로
  builtins: BuiltinBackground[];
  onChange: (background: string) => void;
}) {
  const uploaded = value !== "" && !value.startsWith(BUILTIN_PREFIX);
  return (
    <select
      value={uploaded ? "uploaded" : value}
      onChange={(e) => onChange(e.target.value)}
      className="w-full h-6 px-1 border border-white/20 rounded text-[10px] bg-white/10 text-white outline-none"
    >
      {uploaded && <option value="uploaded" className="bg-[#2c2c2c]">올린 사진</option>}
      <option value="" className="bg-[#2c2c2c]">기본 제공 (자동)</option>
      {builtins.map((b) => (
        <option key={b.name} value={BUILTIN_PREFIX + b.name} className="bg-[#2c2c2c]">
          {b.label}
        </option>
      ))}
    </select>
  );
}

/* ── 생성된 썸네일 섹션 ── */
function GeneratedThumbnailSection({
  onReuse,
  refreshKey,
}: {
  onReuse?: (worshipType: string, date: string) => void;
  refreshKey?: number;
}) {
  const [list, setList] = useState<
    Array<{
      filename: string;
      label: string;
      date: string;
      worshipType: string;
      url: string;
    }>
  >([]);
  const [loading, setLoading] = useState(false);

  const refresh = () => {
    setLoading(true);
    fetch(`${BASE_URL}/api/thumbnail/generated`)
      .then((r) => r.json())
      .then(setList)
      .catch(console.error)
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    refresh();
  }, [refreshKey]); // eslint-disable-line react-hooks/exhaustive-deps

  const handleDelete = async (filename: string) => {
    await fetch(
      `${BASE_URL}/api/thumbnail/generated?filename=${encodeURIComponent(filename)}`,
      { method: "DELETE" }
    );
    refresh();
  };

  if (list.length === 0 && !loading) return null;

  return (
    <>
      <div className="h-px bg-white/10" />
      <div className="flex items-center justify-between">
        <div className="text-[10px] font-semibold text-[#ccc]">생성된 썸네일</div>
        <button onClick={refresh} className="text-[9px] text-[#666] hover:text-[#aaa]">
          새로고침
        </button>
      </div>
      {loading && <div className="text-[10px] text-[#666]">로딩 중...</div>}
      {list.map((item) => (
        <div
          key={item.filename}
          className="flex items-center gap-2 px-2 py-1.5 bg-white/5 rounded border border-white/10 hover:border-white/20 transition-colors"
        >
          <a href={item.url} target="_blank" rel="noreferrer" className="flex-shrink-0" title="원본 보기">
            <img
              src={item.url}
              alt={item.label}
              className="w-16 h-9 object-cover rounded border border-white/10 hover:border-electric-blue/50 transition-colors"
            />
          </a>
          <div className="flex-1 min-w-0">
            <div className="text-[10px] font-medium text-white truncate">{item.label}</div>
          </div>
          {onReuse && (
            <button
              onClick={() => onReuse(item.worshipType, item.date)}
              className="text-[#666] hover:text-electric-blue transition-colors text-[10px] flex-shrink-0 border-none bg-transparent cursor-pointer px-1"
              title="이 설정으로 재생성"
            >
              ↺
            </button>
          )}
          <button
            onClick={() => handleDelete(item.filename)}
            className="text-[#666] hover:text-[#ff6b6b] transition-colors text-[10px] flex-shrink-0 border-none bg-transparent cursor-pointer px-1"
            title="삭제"
          >
            ×
          </button>
        </div>
      ))}
    </>
  );
}

/* ── 캔버스 프리뷰 컴포넌트 ── */
function ThumbnailCanvasPreview({
  bgUrl,
  dateLabel,
  sermonTitle,
  scripture,
  textStyles,
  activeArea,
  onAreaClick,
  onTextEdit,
  logoUrl,
  logoPosition,
  logoSizePercent,
}: {
  bgUrl: string;
  dateLabel: string;
  sermonTitle: string;
  scripture: string;
  textStyles: TextStyles;
  activeArea: ActiveArea | null;
  onAreaClick: (area: ActiveArea) => void;
  onTextEdit: (area: ActiveArea, text: string) => void;
  logoUrl?: string;
  logoPosition?: string;
  logoSizePercent?: number;
}) {
  const [editingArea, setEditingArea] = useState<ActiveArea | null>(null);
  const headerRef = useRef<HTMLSpanElement>(null);
  const mainRef = useRef<HTMLSpanElement>(null);
  const footerRef = useRef<HTMLSpanElement>(null);
  const areaRefs = { header: headerRef, main: mainRef, footer: footerRef };

  const pxToScale = (px: number) => `${(px / 1280) * 100}cqw`;

  const cssForArea = (area: keyof TextStyles) => {
    const style = textStyles[area] ?? DEFAULT_TEXT_STYLES[area];
    const fontMap = FONT_CSS_MAP[style.fontName || "NanumGothicBold"] ?? FONT_CSS_MAP.NanumGothicBold;
    return {
      fontFamily: fontMap.family,
      fontWeight: fontMap.weight ?? "normal",
      fontSize: pxToScale(style.size || DEFAULT_TEXT_STYLES[area].size!),
      color: style.color || "#ffffff",
      textShadow: "1px 1px 3px rgba(0,0,0,0.7), 0 0 8px rgba(0,0,0,0.4)",
    } as React.CSSProperties;
  };

  const borderClass = (area: ActiveArea) =>
    activeArea === area
      ? "outline outline-2 outline-[#4a9eff] outline-offset-2 rounded"
      : "hover:outline hover:outline-1 hover:outline-white/30 hover:outline-offset-2 hover:rounded";

  const mainText = sermonTitle || dateLabel;

  const handleDoubleClick = (area: ActiveArea) => {
    setEditingArea(area);
    onAreaClick(area);
    requestAnimationFrame(() => {
      const el = areaRefs[area].current;
      if (el) {
        el.focus();
        // 전체 텍스트 선택
        const range = document.createRange();
        range.selectNodeContents(el);
        const sel = window.getSelection();
        sel?.removeAllRanges();
        sel?.addRange(range);
      }
    });
  };

  const handleBlur = (area: ActiveArea, e: React.FocusEvent<HTMLSpanElement>) => {
    const text = e.currentTarget.textContent || "";
    onTextEdit(area, text);
    setEditingArea(null);
  };

  const handleKeyDown = (e: React.KeyboardEvent<HTMLSpanElement>) => {
    if (e.key === "Enter") {
      e.preventDefault();
      (e.target as HTMLElement).blur();
    }
  };

  const editableProps = (area: ActiveArea) =>
    editingArea === area
      ? {
          contentEditable: true as const,
          suppressContentEditableWarning: true as const,
          onBlur: (e: React.FocusEvent<HTMLSpanElement>) => handleBlur(area, e),
          onKeyDown: handleKeyDown,
          style: {
            ...cssForArea(area),
            outline: "none",
            cursor: "text",
            minWidth: "3cqw",
            borderBottom: "1px dashed rgba(74,158,255,0.6)",
          },
        }
      : { style: cssForArea(area) };

  return (
    <div
      className="relative w-full aspect-video bg-cover bg-center rounded-lg overflow-hidden border border-white/20"
      style={{
        backgroundImage: `url(${bgUrl})`,
        containerType: "inline-size",
      }}
    >
      <div className="absolute inset-0 bg-black/30 pointer-events-none" />

      {/* 헤더 (상단 12%) — 구분선 + 텍스트 */}
      <div
        className={`absolute left-0 right-0 cursor-pointer transition-all ${borderClass("header")}`}
        style={{ top: "12%" }}
        onClick={() => onAreaClick("header")}
        onDoubleClick={() => handleDoubleClick("header")}
      >
        <div className="flex items-center gap-[1.5cqw] px-[5%]">
          <div className="flex-1 h-[1px] opacity-40" style={{ background: textStyles.header?.color || "#ffffff" }} />
          <span ref={headerRef} {...editableProps("header")} className="whitespace-nowrap relative z-10 px-[1.5cqw]">
            {dateLabel || "헤더 텍스트"}
          </span>
          <div className="flex-1 h-[1px] opacity-40" style={{ background: textStyles.header?.color || "#ffffff" }} />
        </div>
      </div>

      {/* 메인 (중앙) */}
      <div
        className={`absolute left-0 right-0 flex items-center justify-center cursor-pointer px-4 transition-all ${borderClass("main")}`}
        style={{ top: "50%", transform: "translateY(-50%)" }}
        onClick={() => onAreaClick("main")}
        onDoubleClick={() => handleDoubleClick("main")}
      >
        {/* 길면 줄을 바꾼다 — 실제 썸네일(thumbnail.go drawMainLines: 폭 90%, 줄 간격 1.25)과 같게 */}
        <span ref={mainRef} {...editableProps("main")} className="text-center relative z-10 max-w-[90%] leading-tight [overflow-wrap:anywhere] [word-break:keep-all]">
          {mainText || "제목 텍스트"}
        </span>
      </div>

      {/* 푸터 (하단 12%) */}
      <div
        className={`absolute left-0 right-0 flex items-center justify-center cursor-pointer px-4 transition-all ${borderClass("footer")}`}
        style={{ bottom: "12%" }}
        onClick={() => onAreaClick("footer")}
        onDoubleClick={() => handleDoubleClick("footer")}
      >
        <span ref={footerRef} {...editableProps("footer")} className="text-center relative z-10">
          {scripture || "푸터 텍스트"}
        </span>
      </div>

      {/* 로고 */}
      {logoUrl && (() => {
        const isTop = logoPosition?.startsWith("top");
        const isRight = logoPosition?.endsWith("right");
        return (
          <img
            src={logoUrl}
            alt="logo"
            className={`absolute pointer-events-none object-contain opacity-90 ${
              isTop ? "top-[3%]" : "bottom-[3%]"
            } ${
              isRight ? "right-[3%]" : "left-[3%]"
            }`}
            style={{ width: `${logoSizePercent || 12}%` }}
            // 로고 파일을 올린 적이 없으면(404) 깨진 그림 대신 숨긴다
            onError={(e) => { e.currentTarget.style.display = "none"; }}
            onLoad={(e) => { e.currentTarget.style.display = ""; }}
          />
        );
      })()}

      {/* 편집 힌트 */}
      {!editingArea && (
        <div className="absolute bottom-1 left-1/2 -translate-x-1/2 text-[0.7cqw] text-white/40 pointer-events-none">
          클릭: 스타일 편집 · 더블클릭: 텍스트 편집
        </div>
      )}
    </div>
  );
}

/* ── 영역별 설정 패널 ── */
function AreaStyleEditor({
  area,
  label,
  textStyles,
  onUpdateStyle,
}: {
  area: keyof TextStyles;
  label: string;
  textStyles: TextStyles;
  onUpdateStyle: (area: keyof TextStyles, field: keyof TextStyle, value: string | number) => void;
}) {
  const sizeRange = {
    header: { min: 20, max: 80 },
    main: { min: 40, max: 200 },
    footer: { min: 20, max: 80 },
  }[area];

  const fontOptions = [
    { value: "NanumGothicBold", label: "나눔고딕 Bold" },
    { value: "NanumGothic", label: "나눔고딕" },
  ];

  const ts = textStyles[area] ?? DEFAULT_TEXT_STYLES[area];

  return (
    <div className="flex flex-col gap-1.5 px-2 py-2 bg-[rgba(74,158,255,0.08)] rounded-lg border border-[#4a9eff]/30">
      <div className="text-[10px] font-semibold text-[#4a9eff]">{label} 스타일</div>
      <div className="flex items-center gap-1.5">
        <select
          value={ts.fontName || "NanumGothicBold"}
          onChange={(e) => onUpdateStyle(area, "fontName", e.target.value)}
          className="flex-1 px-1.5 py-0.5 border border-white/20 rounded text-[10px] bg-white/10 text-white outline-none"
        >
          {fontOptions.map((f) => (
            <option key={f.value} value={f.value} className="bg-[#2c2c2c]">{f.label}</option>
          ))}
        </select>
        <input
          type="color"
          value={ts.color || "#ffffff"}
          onChange={(e) => onUpdateStyle(area, "color", e.target.value)}
          className="w-6 h-6 p-0 border border-white/20 rounded cursor-pointer bg-transparent"
          title="텍스트 색상"
        />
      </div>
      <div className="flex items-center gap-1.5">
        <span className="text-[9px] text-[#888] w-8 text-right">{Math.round(ts.size || DEFAULT_TEXT_STYLES[area].size!)}px</span>
        <input
          type="range"
          min={sizeRange.min}
          max={sizeRange.max}
          step={1}
          value={ts.size || DEFAULT_TEXT_STYLES[area].size}
          onChange={(e) => onUpdateStyle(area, "size", Number(e.target.value))}
          className="flex-1 accent-[#4a9eff]"
        />
      </div>
    </div>
  );
}

/* ── 특별일 설정 섹션 ── */
export default function InspectorSpecialTab() {
  const [thumbConfig, setThumbConfig] = useState<ThumbnailConfig | null>(null);
  const worshipOrder = useRecoilValue(worshipOrderState);
  const [includeThumbnailOnStream, setIncludeThumbnailOnStream] = useRecoilState(includeThumbnailOnStreamState);
  const [includeTitleOnStream, setIncludeTitleOnStream] = useRecoilState(includeTitleOnStreamState);

  // 썸네일 로고 설정 (thumbConfig에서 직접 읽음)
  const [missingBg, setMissingBg] = useState<Record<string, boolean>>({});
  const thumbLogoPos = thumbConfig?.logoPosition ?? "bottom-right";
  const thumbLogoSize = thumbConfig?.logoSizePercent ?? 0;

  const [builtins, setBuiltins] = useState<BuiltinBackground[]>([]);
  // 저장이 끝난 횟수 — 서버가 그리는 미리보기는 저장된 설정을 쓰므로 저장 뒤에 다시 받는다
  const [savedTick, setSavedTick] = useState(0);

  // 마지막으로 저장한(또는 불러온) 설정 — 같은 것을 두 번 보내지 않고, 탭을 떠날 때 남은 변경을 알아낸다
  const lastSaved = useRef<ThumbnailConfig | null>(null);
  const latestConfig = useRef<ThumbnailConfig | null>(null);
  latestConfig.current = thumbConfig;

  useEffect(() => {
    apiClient
      .getThumbnailConfig()
      .then((c) => {
        lastSaved.current = c;
        setThumbConfig(c);
      })
      .catch(console.error);
    apiClient.getThumbnailBuiltins().then(setBuiltins).catch(console.error);
    // 탭을 떠날 때 아직 보내지 않은 변경을 저장한다 (자동 저장은 600ms 뒤라 바로 떠나면 빠진다)
    return () => {
      const c = latestConfig.current;
      if (c && c !== lastSaved.current) apiClient.saveThumbnailConfig(c).catch(console.error);
    };
  }, []);

  const saveNow = (c: ThumbnailConfig) => {
    lastSaved.current = c;
    apiClient.saveThumbnailConfig(c).then(() => setSavedTick((n) => n + 1)).catch(console.error);
  };
  useAutoSave(thumbConfig, (c) => {
    if (c !== lastSaved.current) saveNow(c);
  });

  const layout: ThumbnailLayout = thumbConfig?.layout || DEFAULT_LAYOUT;

  const [newDate, setNewDate] = useState("");
  const [newLabel, setNewLabel] = useState("");
  const [newBgFile, setNewBgFile] = useState<File | null>(null);
  const [newBgPreview, setNewBgPreview] = useState<string | null>(null);
  const [uploading, setUploading] = useState<string | null>(null);
  const [previewType, setPreviewType] = useState("main_worship");
  const [previewDate, setPreviewDate] = useState(localToday);
  const [generating, setGenerating] = useState(false);
  const [activeArea, setActiveArea] = useState<ActiveArea | null>(null);
  const [textOverridesByType, setTextOverridesByType] = useState<Record<string, Record<string, string>>>({});
  const textOverrides = textOverridesByType[previewType] || {};
  const setTextOverrides = (updater: (prev: Record<string, string>) => Record<string, string>) => {
    setTextOverridesByType((prev) => ({
      ...prev,
      [previewType]: updater(prev[previewType] || {}),
    }));
  };
  const [genCounter, setGenCounter] = useState(0);
  const [bgVersions, setBgVersions] = useState<Record<string, number>>({});

  const handleSelectChange = (val: string) => {
    setActiveArea(null);
    if (val.startsWith("special:")) {
      // 등록한 기념 예배를 고르면 그 날짜의 기념 예배 순서로 미리 본다
      setPreviewDate(val.slice(8));
      setPreviewType("special_worship");
    } else {
      setPreviewType(val);
    }
  };

  // 편집 화면에서 고른 예배를 따라간다 — 기념 예배를 준비 중이면 이 탭도 기념 예배로 연다.
  // 기념 예배는 오늘(없으면 가장 가까운 다음) 등록 날짜로 맞춘다. 이 탭에서 직접 바꾼 선택은 편집 화면의 예배가 다시 바뀔 때까지 둔다
  const editorType = useRecoilValue(selectedWorshipTypeState);
  const followedType = useRef<string | null>(null);
  useEffect(() => {
    if (!thumbConfig || followedType.current === editorType) return;
    followedType.current = editorType;
    setPreviewType(editorType);
    setActiveArea(null);
    if (editorType === "special_worship") {
      const today = localToday();
      const next = thumbConfig.specials.map((s) => s.date).filter((d) => d >= today).sort()[0];
      if (next) setPreviewDate(next);
    }
  }, [editorType, thumbConfig]);

  // 예배 순서에서 말씀 제목 + 성경봉독 추출 (유튜브 탭과 같은 함수)
  // 기념 예배 순서를 아직 연 적이 없으면 서버(worshipOrderReadPath)와 같이 주일예배 순서로 본다
  const { sermonTitle, scripture } = useMemo(() => {
    const order = worshipOrder[previewType as WorshipType] ?? [];
    const fromMain = previewType === "special_worship" && order.length === 0;
    return extractSermon(fromMain ? worshipOrder.main_worship : order);
  }, [worshipOrder, previewType]);

  // 예배 이름: "주일예배", 등록한 기념 예배면 그 이름
  const typeLabel = useMemo(() => {
    const special = thumbConfig?.specials.find((s) => s.date === previewDate);
    return special?.titleOverride || special?.label || WORSHIP_LABELS[previewType] || "예배";
  }, [previewDate, previewType, thumbConfig?.specials]);

  // dateLabel 빌드 (Go 로직 재현): "26.04.05 주일예배"
  const dateLabel = useMemo(() => {
    if (!previewDate) return "";
    const d = new Date(previewDate + "T00:00:00");
    const yy = String(d.getFullYear()).slice(2);
    const mm = String(d.getMonth() + 1).padStart(2, "0");
    const dd = String(d.getDate()).padStart(2, "0");
    return `${yy}.${mm}.${dd} ${typeLabel}`;
  }, [previewDate, typeLabel]);

  // "직접 꾸미기" 미리보기의 배경 — 없거나 못 읽으면 서버처럼 그 예배의 기본 제공 배경
  const bgUrl = useMemo(() => {
    const special = thumbConfig?.specials.find((s) => s.date === previewDate);
    const ref =
      special?.background ||
      (missingBg[previewType] ? "" : thumbConfig?.defaults[previewType]?.background) ||
      "";
    return thumbBgUrl(ref, previewType, "classic", bgVersions[previewType] || 0);
  }, [thumbConfig, previewType, previewDate, bgVersions, missingBg]);

  // 서버가 그린 미리보기 주소. 글자를 고치거나 저장이 끝나면 잠깐 기다렸다가 다시 받는다
  const previewInputs = useDebounced(
    JSON.stringify({
      header: textOverrides.header ?? "",
      main: textOverrides.main ?? "",
      footer: textOverrides.footer ?? "",
      v: `${savedTick}|${sermonTitle}|${scripture}`,
    })
  );
  const serverPreviewUrl = (l: ThumbnailLayout, width: number) => {
    const inputs = JSON.parse(previewInputs);
    // 위 칸의 뜻이 틀과 "직접 꾸미기"에서 다르다 — 지금 고른 쪽과 다른 종류의 카드에는 위 칸 글자를 넘기지 않는다
    if ((l === "classic") !== (layout === "classic")) inputs.header = "";
    return apiClient.getThumbnailPreviewUrl(previewType, previewDate, { layout: l, width, ...inputs });
  };

  // 틀을 고르면 바로 저장한다 (자동 저장은 600ms 뒤라 탭을 바로 떠나면 빠진다)
  const chooseLayout = (next: ThumbnailLayout) => {
    if (!thumbConfig || next === layout) return;
    const config = { ...thumbConfig, layout: next };
    setThumbConfig(config);
    setActiveArea(null);
    saveNow(config);
    if ((next === "classic") !== (layout === "classic")) {
      // 위 칸의 뜻이 다르다(틀: 예배 이름 / 직접 꾸미기: "날짜 예배 이름" 한 줄) — 고쳐 둔 값은 지운다
      setTextOverridesByType((prev) =>
        Object.fromEntries(Object.entries(prev).map(([type, { header: _dropped, ...rest }]) => [type, rest]))
      );
    }
  };

  const setDefaultBackground = (worshipType: string, background: string) =>
    setThumbConfig((prev) =>
      prev
        ? { ...prev, defaults: { ...prev.defaults, [worshipType]: { ...prev.defaults[worshipType], background } } }
        : prev
    );

  const setSpecialBackground = (idx: number, background: string) =>
    setThumbConfig((prev) => {
      if (!prev) return prev;
      const updated = [...prev.specials];
      updated[idx] = { ...updated[idx], background };
      return { ...prev, specials: updated };
    });

  const previewSpecial = thumbConfig?.specials.find((s) => s.date === previewDate);
  // 선택 상자에 보이는 값 — 기념 예배이고 그 날짜에 등록이 있으면 그 등록 항목
  const selectValue =
    previewType === "special_worship" && previewSpecial ? `special:${previewDate}` : previewType;

  // 틀 1·2·3 에 서버가 넣는 예배 이름(newThumbnailJob 과 같은 규칙): 기념 예배 순서일 때만 등록한 이름을 쓴다
  const specialName = previewSpecial?.titleOverride || previewSpecial?.label || "";
  const autoLabel =
    previewType === "special_worship" ? specialName || "기념 예배" : WORSHIP_LABELS[previewType] || "예배";

  // 기념 예배의 "예배 이름" 칸은 그 날짜의 등록 이름을 바로 고친다(등록이 없으면 만든다).
  // 설정에 저장되므로 탭을 옮겨도 남고, 방송 시작 때의 제목·썸네일에도 쓰인다
  const renameSpecial = (name: string) =>
    setThumbConfig((prev) => prev && withSpecialName(prev, previewDate, name));
  // 칸을 떠날 때 앞뒤 공백을 떼고 바로 저장한다
  const commitSpecialName = () => {
    if (!thumbConfig) return;
    const trimmed = specialName.trim();
    const next = trimmed === specialName ? thumbConfig : withSpecialName(thumbConfig, previewDate, trimmed);
    if (next !== thumbConfig) setThumbConfig(next);
    if (next !== lastSaved.current) saveNow(next);
  };

  const handleNewBgFile = useCallback((file: File) => {
    setNewBgFile(file);
    setNewBgPreview(URL.createObjectURL(file));
  }, []);

  const addSpecial = async () => {
    if (!newDate || !newLabel) return;
    let bgPath = "";
    if (newBgFile) {
      setUploading("new");
      try {
        const slug = newLabel.replace(/\s+/g, "_").toLowerCase();
        const res = await apiClient.uploadThumbnailBg(newBgFile, slug);
        if (res.ok) bgPath = res.path;
      } catch (e) {
        console.error("배경 업로드 실패:", e);
      } finally {
        setUploading(null);
      }
    }
    const finalBgPath = bgPath,
      finalDate = newDate,
      finalLabel = newLabel;
    setThumbConfig((prev) => {
      if (!prev) return prev;
      const entry = { date: finalDate, label: finalLabel, background: finalBgPath, titleOverride: finalLabel };
      const idx = prev.specials.findIndex((s) => s.date === finalDate);
      if (idx < 0) return { ...prev, specials: [...prev.specials, entry] };
      // 같은 날짜가 이미 있으면 그 등록을 고친다 (날짜 하나에 등록 하나 — 배경을 새로 올리지 않았으면 있던 배경을 둔다)
      const specials = [...prev.specials];
      specials[idx] = { ...entry, background: finalBgPath || specials[idx].background };
      return { ...prev, specials };
    });
    setNewDate("");
    setNewLabel("");
    setNewBgFile(null);
    if (newBgPreview) {
      URL.revokeObjectURL(newBgPreview);
      setNewBgPreview(null);
    }
  };

  const handleSpecialBgUpload = async (idx: number, file: File) => {
    setUploading(`special_${idx}`);
    try {
      const label = thumbConfig?.specials[idx]?.label || "special";
      const res = await apiClient.uploadThumbnailBg(
        file,
        label.replace(/\s+/g, "_").toLowerCase()
      );
      if (res.ok) {
        setThumbConfig((prev) => {
          if (!prev) return prev;
          const updated = [...prev.specials];
          updated[idx] = { ...updated[idx], background: res.path };
          return { ...prev, specials: updated };
        });
        setBgVersions((prev) => ({
          ...prev,
          [`special_${idx}`]: (prev[`special_${idx}`] || 0) + 1,
        }));
      }
    } catch (e) {
      console.error("배경 업로드 실패:", e);
    } finally {
      setUploading(null);
    }
  };

  const handleDefaultBgUpload = async (worshipType: string, file: File) => {
    setUploading(`default_${worshipType}`);
    try {
      const res = await apiClient.uploadThumbnailBg(file, `default_${worshipType}`);
      if (res.ok) {
        setThumbConfig((prev) =>
          prev
            ? {
                ...prev,
                defaults: {
                  ...prev.defaults,
                  [worshipType]: { ...prev.defaults[worshipType], background: res.path },
                },
              }
            : prev
        );
        setBgVersions((prev) => ({
          ...prev,
          [worshipType]: (prev[worshipType] || 0) + 1,
        }));
      }
    } catch (e) {
      console.error("기본 배경 업로드 실패:", e);
    } finally {
      setUploading(null);
    }
  };

  const removeSpecial = (idx: number) => {
    setThumbConfig((prev) =>
      prev ? { ...prev, specials: prev.specials.filter((_, i) => i !== idx) } : prev
    );
  };

  // 텍스트 스타일 업데이트
  const updateStyle = useCallback(
    (area: keyof TextStyles, field: keyof TextStyle, value: string | number) => {
      setThumbConfig((prev) => {
        if (!prev) return prev;
        const current = prev.textStyles ?? DEFAULT_TEXT_STYLES;
        return {
          ...prev,
          textStyles: {
            ...current,
            [area]: { ...current[area], [field]: value },
          },
        };
      });
    },
    []
  );

  // PNG 생성 (서버 호출) — 생성 전 config를 먼저 저장하여 스타일 반영 보장
  const handleGeneratePNG = async () => {
    if (!previewDate || !thumbConfig) return;
    setGenerating(true);
    try {
      // 디바운스 대기 없이 즉시 저장 → 서버가 최신 config로 생성
      lastSaved.current = thumbConfig;
      await apiClient.saveThumbnailConfig(thumbConfig);
      const overrides = textOverridesByType[previewType];
      await apiClient.generateThumbnail(previewType, previewDate, false, overrides
        ? { header: overrides.header, main: overrides.main, footer: overrides.footer }
        : undefined
      );
      setGenCounter((c) => c + 1);
    } catch (e) {
      console.error(e);
    } finally {
      setGenerating(false);
    }
  };

  if (!thumbConfig) {
    return <div className="text-[#888] text-center py-5 text-xs">로딩 중...</div>;
  }

  const ts: TextStyles = thumbConfig.textStyles ?? DEFAULT_TEXT_STYLES;

  const inputClass =
    "px-2 py-1 border border-white/20 rounded-md text-[10px] bg-white/10 text-white outline-none placeholder:text-[#666]";

  return (
    <div className="flex flex-col gap-3">
      {/* ── 방송 시작 시 자동 생성 여부 (썸네일/제목 독립 토글) ── */}
      <label className="flex items-center gap-2 text-[10px] text-pro-text cursor-pointer px-2 py-1.5 bg-white/5 rounded-md border border-white/10">
        <input
          type="checkbox"
          checked={includeThumbnailOnStream}
          onChange={(e) => setIncludeThumbnailOnStream(e.target.checked)}
          className="w-3 h-3"
        />
        방송 시작 시 유튜브 썸네일 자동 생성
      </label>
      <label className="flex items-center gap-2 text-[10px] text-pro-text cursor-pointer px-2 py-1.5 bg-white/5 rounded-md border border-white/10">
        <input
          type="checkbox"
          checked={includeTitleOnStream}
          onChange={(e) => setIncludeTitleOnStream(e.target.checked)}
          className="w-3 h-3"
        />
        방송 시작 시 유튜브 제목 · 설명 자동 생성
      </label>

      {/* ── 예배 타입 + 날짜 선택 ── */}
      <div id="thumbnail-editor-top" className="flex gap-1.5 items-center">
        <select
          value={selectValue}
          onChange={(e) => handleSelectChange(e.target.value)}
          className="flex-1 h-7 px-2 border border-white/20 rounded-md text-[10px] bg-white/10 text-white outline-none"
        >
          {Object.entries(WORSHIP_LABELS).map(([k, v]) => (
            <option key={k} value={k} className="bg-[#2c2c2c]">{v}</option>
          ))}
          {thumbConfig.specials.length > 0 && (
            <optgroup label="── 등록한 기념 예배 ──" className="bg-[#2c2c2c]">
              {thumbConfig.specials.map((s) => (
                <option key={s.date} value={`special:${s.date}`} className="bg-[#2c2c2c]">
                  {s.label || "기념 예배"} ({s.date.slice(2).replace(/-/g, ".")})
                </option>
              ))}
            </optgroup>
          )}
        </select>
        <input
          type="date"
          value={previewDate}
          onChange={(e) => setPreviewDate(e.target.value)}
          className="h-7 px-2 border border-white/20 rounded-md text-[10px] bg-white/10 text-white outline-none"
        />
      </div>

      {previewSpecial && (
        <div className="text-[10px] text-[#60a5fa] bg-[#1e3a5f] px-2 py-1.5 rounded-md font-medium">
          기념 예배 적용: {previewSpecial.label || "기념 예배"}
          {!previewSpecial.background
            ? " (기본 배경)"
            : previewSpecial.background.startsWith(BUILTIN_PREFIX)
            ? " (기본 제공 배경)"
            : " (커스텀 배경)"}
        </div>
      )}

      {/* ── 틀 고르기: 지금 고른 예배·날짜로 서버가 그린 그림을 보고 고른다 ── */}
      <div className="grid grid-cols-2 gap-1.5">
        {LAYOUTS.map((l) => (
          <button
            key={l.key}
            onClick={() => chooseLayout(l.key)}
            className={`p-0 bg-transparent rounded-md overflow-hidden cursor-pointer border-2 transition-all ${
              layout === l.key ? "border-[#4a9eff]" : "border-white/10 hover:border-white/30"
            }`}
          >
            <img src={serverPreviewUrl(l.key, 320)} alt="" className="block w-full aspect-video object-cover bg-black/40" />
            <div className={`text-[9px] py-0.5 ${layout === l.key ? "text-[#4a9eff] font-semibold" : "text-[#aaa]"}`}>
              {l.label}
            </div>
          </button>
        ))}
      </div>

      {layout === "classic" ? (
        /* 직접 꾸미기 — 화면에서 바로 글꼴·크기·색을 고친다 */
        <ThumbnailCanvasPreview
          bgUrl={bgUrl}
          dateLabel={textOverrides.header ?? dateLabel}
          sermonTitle={textOverrides.main ?? sermonTitle}
          scripture={textOverrides.footer ?? scripture}
          textStyles={ts}
          activeArea={activeArea}
          onAreaClick={setActiveArea}
          onTextEdit={(area, text) => setTextOverrides((prev) => ({ ...prev, [area]: text }))}
          logoUrl={thumbLogoSize > 0 ? `${BASE_URL}/api/logo` : undefined}
          logoPosition={thumbLogoPos}
          logoSizePercent={thumbLogoSize}
        />
      ) : (
        /* 틀 1·2·3 — 서버가 그린 실제 결과를 그대로 보여 준다. 글자만 고칠 수 있다 */
        <>
          <img
            src={serverPreviewUrl(layout, 640)}
            alt="썸네일 미리보기"
            className="block w-full aspect-video rounded-md bg-black/40"
          />
          <div className="flex flex-col gap-1">
            {(
              [
                ["header", "예배 이름", autoLabel],
                ["main", "말씀 제목", sermonTitle],
                ["footer", "본문", scripture],
              ] as const
            ).map(([area, name, auto]) => {
              // 기념 예배의 이름은 그 날짜의 등록 이름이다 — 다른 칸과 달리 저장된다
              const saved = area === "header" && previewType === "special_worship";
              return (
                <label key={area} className="flex items-center gap-1.5 text-[10px] text-pro-text-dim">
                  <span className="w-12 flex-shrink-0">{name}</span>
                  <input
                    type="text"
                    value={saved ? specialName : textOverrides[area] ?? ""}
                    placeholder={auto || "없음"}
                    onChange={(e) =>
                      saved
                        ? renameSpecial(e.target.value)
                        : setTextOverrides((prev) => ({ ...prev, [area]: e.target.value }))
                    }
                    onBlur={saved ? commitSpecialName : undefined}
                    className={`${inputClass} flex-1 min-w-0`}
                  />
                </label>
              );
            })}
            <div className="text-[9px] text-[#666]">
              {previewType === "special_worship"
                ? "예배 이름은 이 날짜의 기념 예배 이름으로 저장되어 방송 제목·썸네일에 쓰입니다. 말씀 제목·본문은 "
                : ""}
              비워 두면 예배 순서에 적힌 값을 쓰고, 여기서 고친 글자는 &quot;썸네일 생성&quot;에만 쓰입니다(저장 안 됨).
              글꼴·크기·색은 &quot;직접 꾸미기&quot;에서만 바꿀 수 있습니다.
            </div>
          </div>
        </>
      )}

      {/* 선택된 영역 설정 패널 */}
      {activeArea && (
        <AreaStyleEditor
          area={activeArea}
          label={{ header: "헤더", main: "제목", footer: "푸터" }[activeArea]}
          textStyles={ts}
          onUpdateStyle={updateStyle}
        />
      )}

      {/* PNG 생성 버튼 */}
      <div className="flex gap-1.5 items-center">
        <button
          onClick={handleGeneratePNG}
          disabled={generating || !previewDate}
          className={`flex-1 h-7 text-[10px] font-semibold rounded-md border-none cursor-pointer transition-all ${
            generating
              ? "bg-white/10 text-[#666]"
              : "bg-[#4a9eff] text-white hover:bg-[#3b8fe8]"
          }`}
        >
          {generating ? (
            <span className="flex items-center justify-center gap-1.5">
              <span className="w-3 h-3 border border-white/20 border-t-white rounded-full animate-spin" />
              생성 중...
            </span>
          ) : (
            "썸네일 생성"
          )}
        </button>
        {activeArea && (
          <button
            onClick={() => setActiveArea(null)}
            className="h-7 px-3 text-[10px] text-[#888] bg-white/5 border border-white/10 rounded-md cursor-pointer hover:text-white hover:border-white/20 transition-all"
          >
            선택 해제
          </button>
        )}
      </div>

      <div className="h-px bg-white/10" />

      {/* 텍스트 스타일 — 선택 안 했을 때 안내만 (직접 꾸미기에서만) */}
      {layout === "classic" && !activeArea && (
        <div className="text-[10px] text-[#666] text-center py-2">
          캔버스에서 텍스트를 클릭하여 스타일 편집
        </div>
      )}

      {/* 썸네일 로고 */}
      <div className="mt-1">
        <div className="text-[10px] font-semibold text-pro-text mb-1">썸네일 로고</div>
        <div className="flex items-center gap-2 mb-1">
          <span className="text-[10px] text-pro-text-dim w-10">위치</span>
          <div className="grid grid-cols-2 gap-1 flex-1">
            {[
              { key: "top-left", label: "좌상" },
              { key: "top-right", label: "우상" },
              { key: "bottom-left", label: "좌하" },
              { key: "bottom-right", label: "우하" },
            ].map((p) => (
              <button
                key={p.key}
                onClick={() =>
                  setThumbConfig((prev) =>
                    prev ? { ...prev, logoPosition: p.key } : prev
                  )
                }
                className={`py-1 rounded text-[10px] cursor-pointer border transition-all ${
                  thumbLogoPos === p.key
                    ? "bg-[rgba(74,158,255,0.2)] border-[#4a9eff] text-[#4a9eff]"
                    : "bg-white/[0.06] border-white/15 text-[#aaa] hover:border-white/30"
                }`}
              >
                {p.label}
              </button>
            ))}
          </div>
        </div>
        <div className="flex items-center gap-2">
          <span className="text-[10px] text-pro-text-dim w-14 whitespace-nowrap">
            크기: {thumbLogoSize === 0 ? "없음" : `${Math.round(thumbLogoSize)}%`}
          </span>
          <input
            type="range"
            min={0}
            max={30}
            step={1}
            value={thumbLogoSize}
            onChange={(e) =>
              setThumbConfig((prev) =>
                prev ? { ...prev, logoSizePercent: Number(e.target.value) } : prev
              )
            }
            className="flex-1 accent-[#4a9eff]"
          />
        </div>
      </div>

      <div className="h-px bg-white/10" />

      {/* 기본 배경 이미지 */}
      <div className="text-[10px] font-semibold text-[#ccc]">기본 배경 이미지</div>
      <div className="grid grid-cols-2 gap-2">
        {Object.entries(WORSHIP_LABELS).map(([type, label]) => {
          // 설정에는 경로가 있어도 파일이 없을 수 있다(기본 경로만 있고 올린 적 없음) → 못 불러오면 서버처럼 기본 제공 배경으로 본다
          const background = missingBg[type] ? "" : thumbConfig.defaults[type]?.background ?? "";
          const uploaded = background !== "" && !background.startsWith(BUILTIN_PREFIX);
          return (
            <div key={type} className="flex flex-col gap-1">
              <div className="flex items-center gap-1">
                <span className="text-[10px] font-medium text-[#ccc]">{label}</span>
                <span
                  className={`text-[9px] font-semibold px-1 py-0.5 rounded-lg ${
                    uploaded ? "bg-[#052e16] text-[#4ade80]" : "bg-white/10 text-[#aaa]"
                  }`}
                >
                  {uploaded ? "올린 사진" : "기본 제공"}
                </span>
              </div>
              <DarkImageDropZone
                imageUrl={thumbBgUrl(background, type, layout, bgVersions[type] || 0)}
                loading={uploading === `default_${type}`}
                onImageError={() => setMissingBg((m) => ({ ...m, [type]: true }))}
                onFile={(f) => { setMissingBg((m) => ({ ...m, [type]: false })); handleDefaultBgUpload(type, f); }}
                // × 로 올린 사진을 비운다 — 비우면 그 예배의 기본 제공 배경을 쓴다
                onClear={uploaded ? () => setDefaultBackground(type, "") : undefined}
                height={55}
                placeholder="드래그 또는 클릭"
              />
              <BuiltinSelect
                value={background}
                builtins={builtins}
                onChange={(v) => { setMissingBg((m) => ({ ...m, [type]: false })); setDefaultBackground(type, v); }}
              />
            </div>
          );
        })}
      </div>

      <div className="h-px bg-white/10" />

      {/* 기념 예배 목록 */}
      <div className="text-[10px] font-semibold text-[#ccc]">기념 예배</div>
      {thumbConfig.specials.length === 0 && (
        <div className="text-[10px] text-[#666] py-1">등록된 기념 예배가 없습니다</div>
      )}
      {thumbConfig.specials.map((s, i) => (
        <div
          key={i}
          className="flex gap-2 px-2 py-2 bg-white/5 rounded-lg items-stretch border border-white/10"
        >
          <div className="w-[100px] flex-shrink-0">
            <DarkImageDropZone
              imageUrl={thumbBgUrl(s.background, "special_worship", layout, bgVersions["special_" + i] || 0)}
              loading={uploading === `special_${i}`}
              onFile={(f) => handleSpecialBgUpload(i, f)}
              onClear={
                s.background && !s.background.startsWith(BUILTIN_PREFIX)
                  ? () => setSpecialBackground(i, "")
                  : undefined
              }
              height={70}
              placeholder="배경 드래그"
            />
          </div>
          <div className="flex-1 min-w-0 flex flex-col justify-center gap-1">
            <span className="text-xs font-medium text-white">{s.label || "기념 예배"}</span>
            <span className="text-[10px] text-[#888]">{s.date}</span>
            <BuiltinSelect value={s.background} builtins={builtins} onChange={(v) => setSpecialBackground(i, v)} />
          </div>
          <button
            onClick={() => removeSpecial(i)}
            className="bg-transparent border-none text-base text-[#666] cursor-pointer self-start leading-none p-0 hover:text-[#ff6b6b] transition-colors"
          >
            &times;
          </button>
        </div>
      ))}

      <div className="h-px bg-white/10" />

      {/* 추가 */}
      <div className="text-[10px] font-semibold text-[#ccc]">추가</div>
      <div className="flex flex-col gap-1.5">
        <input
          type="date"
          value={newDate}
          onChange={(e) => setNewDate(e.target.value)}
          className={`${inputClass} w-full`}
        />
        <input
          type="text"
          placeholder="이름 (예: 부활절 예배)"
          value={newLabel}
          onChange={(e) => setNewLabel(e.target.value)}
          className={`${inputClass} w-full`}
        />
        <div className="flex gap-1.5 items-end">
          <div className="flex-1">
            <DarkImageDropZone
              imageUrl={newBgPreview || undefined}
              loading={uploading === "new"}
              onFile={handleNewBgFile}
              onClear={
                newBgPreview
                  ? () => {
                      setNewBgFile(null);
                      URL.revokeObjectURL(newBgPreview);
                      setNewBgPreview(null);
                    }
                  : undefined
              }
              height={50}
              placeholder="배경 이미지 (선택)"
            />
          </div>
          <button
            onClick={addSpecial}
            disabled={!newDate || !newLabel || uploading === "new"}
            className={`px-3 py-1.5 text-[10px] font-semibold bg-[#4a9eff] text-white border-none rounded-md cursor-pointer whitespace-nowrap transition-opacity flex-shrink-0 ${
              !newDate || !newLabel ? "opacity-40" : "hover:bg-[#3b8fe8]"
            }`}
          >
            {uploading === "new" ? "..." : "추가"}
          </button>
        </div>
      </div>

      <GeneratedThumbnailSection
        refreshKey={genCounter}
        onReuse={(type, date) => {
          setPreviewType(type);
          setPreviewDate(date);
          // 편집 영역으로 스크롤
          document.getElementById("thumbnail-editor-top")?.scrollIntoView({ behavior: "smooth" });
        }}
      />
    </div>
  );
}
