"use client";

import { useEffect, useState, useCallback, useRef } from "react";
import { useSetRecoilState, useRecoilValue } from "recoil";
import toast from "react-hot-toast";
import { displayPanelOpenState, userSettingsState } from "@/recoilState";
import { apiClient, openDisplayWindow } from "@/lib/apiClient";
// bible.scss 마이그레이션 완료 — Tailwind CSS로 전환됨

type Book = {
  name_kor: string;
  abbr_kor: string;
  book_order: number;
  chapterCount: number;
};

type Version = { id: number; name: string; code: string };
type Verse = { verse: number; text: string };
type SearchResult = {
  book_name: string;
  book_order: number;
  chapter: number;
  verse: number;
  text: string;
};

export default function BiblePage() {
  const [versions, setVersions] = useState<Version[]>([]);
  const [versionId, setVersionId] = useState(1);
  const [books, setBooks] = useState<Book[]>([]);
  const [selectedBook, setSelectedBook] = useState<Book | null>(null);
  const [chapterCount, setChapterCount] = useState(0);
  const [selectedChapter, setSelectedChapter] = useState(0);
  const [verses, setVerses] = useState<Verse[]>([]);
  const [searchQuery, setSearchQuery] = useState("");
  const [searchResults, setSearchResults] = useState<SearchResult[]>([]);
  const [searching, setSearching] = useState(false);
  const [tab, setTab] = useState<"ot" | "nt">("ot");
  const [selectedVerses, setSelectedVerses] = useState<Set<number>>(new Set());
  const setDisplayPanelOpen = useSetRecoilState(displayPanelOpenState);
  const settings = useRecoilValue(userSettingsState);
  const versesRef = useRef<HTMLDivElement>(null);

  // 비교 모드
  const [compareMode, setCompareMode] = useState(false);
  const [compareVersionId, setCompareVersionId] = useState(0);
  const [compareVerses, setCompareVerses] = useState<Verse[]>([]);

  useEffect(() => {
    apiClient.getBibleVersions()
      .then((data) => {
        if (Array.isArray(data) && data.length > 0) {
          setVersions(data);
          // 선호 버전이 유효하면 적용, 아니면 첫 번째 버전
          const preferred = settings.preferred_bible_version;
          const hasPreferred = data.some((v: Version) => v.id === preferred);
          setVersionId(hasPreferred ? preferred : data[0].id);
          if (data.length > 1) setCompareVersionId(data[1].id);
        }
      })
      .catch((e) => {
        console.error("bible fetch 에러:", e);
        toast.error("성경 역본 목록을 불러오지 못했습니다.");
      });

    apiClient.getBibleBooks()
      .then((data) => {
        if (data && !Array.isArray(data) && typeof data === "object") {
          const parsed: Book[] = Object.entries(data).map(([name, info]: [string, any]) => ({
            name_kor: name,
            abbr_kor: info.kor || name,
            book_order: info.index,
            chapterCount: info.chapters?.length || 0,
          }));
          parsed.sort((a, b) => a.book_order - b.book_order);
          setBooks(parsed);
        }
      })
      .catch((e) => {
        console.error("bible fetch 에러:", e);
        toast.error("성경 목록을 불러오지 못했습니다.");
      });
  }, []);

  // 이전 요청 취소용 — 빠른 장/버전 전환 시 이전 응답이 최신 상태를 덮어쓰는 race 방지
  const versesAbortRef = useRef<AbortController | null>(null);
  const compareAbortRef = useRef<AbortController | null>(null);
  const searchAbortRef = useRef<AbortController | null>(null);

  const loadVerses = useCallback(
    (
      bookOrder: number,
      chapter: number,
      version: number,
      target: "main" | "compare",
      onLoaded?: () => void
    ) => {
      const ref = target === "main" ? versesAbortRef : compareAbortRef;
      ref.current?.abort();
      const ctrl = new AbortController();
      ref.current = ctrl;
      apiClient.getBibleVerses(bookOrder, chapter, version, ctrl.signal)
        .then((data) => {
          if (ctrl.signal.aborted) return;
          if (Array.isArray(data)) {
            (target === "main" ? setVerses : setCompareVerses)(data);
            onLoaded?.();
          } else if (target === "compare") {
            setCompareVerses([]);
          }
        })
        .catch((e) => {
          if (ctrl.signal.aborted) return;
          console.error("bible fetch 에러:", e);
          if (target === "compare") setCompareVerses([]);
          else toast.error("성경 본문을 불러오지 못했습니다.");
        });
    },
    []
  );

  const handleBookSelect = useCallback((book: Book) => {
    setSelectedBook(book);
    setSelectedChapter(0);
    setVerses([]);
    setCompareVerses([]);
    setSearchResults([]);
    setChapterCount(book.chapterCount);
    setSelectedVerses(new Set());
  }, []);

  const fetchChapter = useCallback(
    (bookOrder: number, chapter: number, highlightVerse?: number) => {
      setSelectedChapter(chapter);
      setSearchResults([]);
      setSelectedVerses(highlightVerse ? new Set([highlightVerse]) : new Set());
      versesRef.current?.scrollTo({ top: 0 });

      loadVerses(bookOrder, chapter, versionId, "main", () => {
        if (highlightVerse) {
          requestAnimationFrame(() => {
            const el = versesRef.current?.querySelector(`[data-verse="${highlightVerse}"]`);
            el?.scrollIntoView({ block: "center", behavior: "smooth" });
          });
        }
      });

      // 비교 모드가 켜져 있으면 비교 버전도 fetch
      if (compareMode && compareVersionId) {
        loadVerses(bookOrder, chapter, compareVersionId, "compare");
      }
    },
    [versionId, compareMode, compareVersionId, loadVerses]
  );

  // 메인 버전 변경 시 현재 장 다시 로드
  // 책/장 전환은 fetchChapter가 담당하므로 의도적으로 versionId에만 반응
  useEffect(() => {
    if (selectedBook && selectedChapter > 0) {
      loadVerses(selectedBook.book_order, selectedChapter, versionId, "main");
    }
  }, [versionId]); // eslint-disable-line react-hooks/exhaustive-deps

  // 비교 모드 토글 시 / 비교 버전 변경 시 비교 데이터 fetch
  useEffect(() => {
    if (compareMode && compareVersionId && selectedBook && selectedChapter > 0) {
      loadVerses(selectedBook.book_order, selectedChapter, compareVersionId, "compare");
    } else {
      setCompareVerses([]);
    }
  }, [compareMode, compareVersionId, selectedBook, selectedChapter, loadVerses]);

  const handleChapterSelect = useCallback(
    (chapter: number) => {
      if (!selectedBook) return;
      fetchChapter(selectedBook.book_order, chapter);
    },
    [selectedBook, fetchChapter]
  );

  const handleSearch = useCallback(() => {
    if (!searchQuery.trim()) return;
    setSearching(true);
    setSelectedBook(null);
    setSelectedChapter(0);
    setVerses([]);
    setCompareVerses([]);

    searchAbortRef.current?.abort();
    const ctrl = new AbortController();
    searchAbortRef.current = ctrl;
    apiClient.searchBible(searchQuery, versionId, ctrl.signal)
      .then((data) => {
        if (ctrl.signal.aborted) return;
        if (Array.isArray(data)) setSearchResults(data);
        else setSearchResults([]);
      })
      .catch((e) => {
        if (ctrl.signal.aborted) return;
        console.error("bible fetch 에러:", e);
        setSearchResults([]);
        toast.error("성경 검색에 실패했습니다.");
      })
      .finally(() => {
        if (!ctrl.signal.aborted) setSearching(false);
      });
  }, [searchQuery, versionId]);

  const handleSearchResultClick = useCallback(
    (result: SearchResult) => {
      const book = books.find((b) => b.book_order === result.book_order);
      if (book) {
        setSelectedBook(book);
        setChapterCount(book.chapterCount);
        setTab(book.book_order <= 39 ? "ot" : "nt");
        fetchChapter(book.book_order, result.chapter, result.verse);
      }
    },
    [books, fetchChapter]
  );

  const lastClickedRef = useRef<number | null>(null);

  const handleVerseClick = useCallback((e: React.MouseEvent, verse: number) => {
    if (e.shiftKey && lastClickedRef.current !== null) {
      e.preventDefault();
      const lo = Math.min(lastClickedRef.current, verse);
      const hi = Math.max(lastClickedRef.current, verse);
      setSelectedVerses((prev) => {
        const next = new Set(prev);
        // 범위가 모두 선택된 상태면 해제, 아니면 선택
        let allSelected = true;
        for (let v = lo; v <= hi; v++) {
          if (!next.has(v)) { allSelected = false; break; }
        }
        for (let v = lo; v <= hi; v++) {
          if (allSelected) next.delete(v);
          else next.add(v);
        }
        return next;
      });
    } else {
      lastClickedRef.current = verse;
      setSelectedVerses((prev) => {
        const next = new Set(prev);
        if (next.has(verse)) next.delete(verse);
        else next.add(verse);
        return next;
      });
    }
  }, []);

  const groupRanges = useCallback((verses: number[]): [number, number][] => {
    const sorted = [...verses].sort((a, b) => a - b);
    const ranges: [number, number][] = [];
    let start = sorted[0], end = sorted[0];
    for (let i = 1; i < sorted.length; i++) {
      if (sorted[i] === end + 1) {
        end = sorted[i];
      } else {
        ranges.push([start, end]);
        start = end = sorted[i];
      }
    }
    ranges.push([start, end]);
    return ranges;
  }, []);

  const selectionLabel = useCallback(() => {
    if (selectedVerses.size === 0 || !selectedBook) return "";
    const ranges = groupRanges([...selectedVerses]);
    const parts = ranges.map(([s, e]) => s === e ? `${s}` : `${s}-${e}`);
    return `${selectedBook.name_kor} ${selectedChapter}:${parts.join(", ")}`;
  }, [selectedVerses, selectedBook, selectedChapter, groupRanges]);

  const handleSendToDisplay = useCallback(async () => {
    if (!selectedBook || selectedChapter === 0 || selectedVerses.size === 0) return;
    const ranges = groupRanges([...selectedVerses]);
    const objParts = ranges.map(([s, e]) =>
      `${selectedBook.name_kor}_${selectedBook.book_order}/${selectedChapter}:${s}` +
      (e > s ? `-${selectedChapter}:${e}` : "")
    );
    const obj = objParts.join(", ");

    try {
      setDisplayPanelOpen(true);
      openDisplayWindow();
      await apiClient.appendToDisplay([{
        title: "성경",
        info: "b_edit",
        obj,
        versionId,
      }], "bible");
      toast.success("프로젝터 순서에 추가했습니다.");
    } catch (e) {
      console.error("Display 전송 에러:", e);
      toast.error("프로젝터로 보내지 못했습니다.");
    }
  }, [selectedBook, selectedChapter, selectedVerses, groupRanges, setDisplayPanelOpen, versionId]);

  const otBooks = books.filter((b) => b.book_order <= 39);
  const ntBooks = books.filter((b) => b.book_order > 39);
  const displayBooks = tab === "ot" ? otBooks : ntBooks;

  const canPrev = selectedChapter > 1;
  const canNext = selectedChapter > 0 && selectedChapter < chapterCount;

  const getVersionName = (id: number) => versions.find((v) => v.id === id)?.name || "";

  return (
    <div className="[container-type:inline-size] flex flex-col w-full overflow-hidden" style={{ height: "calc(100vh - 44px - 90px - 48px)" }}>

      {/* ── 상단 컨트롤 바 ── */}
      <div className="flex-shrink-0 flex flex-wrap items-center gap-x-2 gap-y-1.5 px-4 py-2 bg-pro-surface border-b border-pro-border">
        {/* 좌측: 로고 + 버전 선택 — contents 라서 좁으면 하나씩 다음 줄로 넘어간다 */}
        <div className="contents">
          <h1 className="text-xl font-black tracking-tight text-pro-text whitespace-nowrap">Scripture Bible</h1>
          {versions.length > 1 && (
            <select
              className="h-9 px-3 text-sm font-semibold rounded-lg border border-pro-border bg-pro-elevated text-pro-text focus:outline-none focus:ring-2 focus:ring-electric-blue/40 cursor-pointer"
              value={versionId}
              onChange={(e) => setVersionId(Number(e.target.value))}
            >
              {versions.map((v) => (
                <option key={v.id} value={v.id}>{v.name}</option>
              ))}
            </select>
          )}

          {versions.length > 1 && (
            <button
              className={`h-9 px-3 text-xs font-bold rounded-lg border transition-all ${
                compareMode
                  ? "bg-electric-blue text-white border-electric-blue"
                  : "bg-pro-elevated text-pro-text-muted border-pro-border hover:bg-pro-hover hover:text-electric-blue hover:border-electric-blue/40"
              }`}
              onClick={() => setCompareMode(!compareMode)}
              title="비교 모드"
            >
              비교
            </button>
          )}

          {compareMode && versions.length > 1 && (
            <select
              className="h-9 px-3 text-sm font-semibold rounded-lg border border-pro-border bg-pro-elevated text-pro-text focus:outline-none focus:ring-2 focus:ring-electric-blue/40 cursor-pointer"
              value={compareVersionId}
              onChange={(e) => setCompareVersionId(Number(e.target.value))}
            >
              {versions
                .filter((v) => v.id !== versionId)
                .map((v) => (
                  <option key={v.id} value={v.id}>{v.name}</option>
                ))}
            </select>
          )}
        </div>

        {/* 우측: 선택 바 + 검색 */}
        <div className="flex flex-wrap items-center justify-end gap-2 ml-auto">
          {selectedVerses.size > 0 && selectedBook && (
            <button
              className="px-4 text-xs font-bold bg-secondary text-white rounded-lg hover:bg-secondary/90 active:scale-95 transition-all flex-shrink-0 flex flex-col items-center justify-center py-1 gap-0.5"
              onClick={handleSendToDisplay}
            >
              <span className="text-[9px] font-semibold opacity-90 leading-none whitespace-nowrap">{selectionLabel()}</span>
              <span className="leading-none">Display</span>
            </button>
          )}

          <div className="flex">
            <input
              type="text"
              placeholder="구절 검색..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyUp={(e) => e.key === "Enter" && handleSearch()}
              className="h-9 w-28 px-3 text-sm border border-r-0 border-pro-border rounded-l-lg bg-pro-elevated text-pro-text placeholder:text-pro-text-muted/60 focus:outline-none focus:border-electric-blue focus:ring-2 focus:ring-electric-blue/20 transition-all"
            />
            <button
              onClick={handleSearch}
              disabled={searching}
              className="h-9 px-4 text-sm font-bold bg-electric-blue text-white rounded-r-lg hover:bg-secondary disabled:bg-pro-text-muted/40 disabled:cursor-not-allowed transition-all"
            >
              {searching ? "..." : "검색"}
            </button>
          </div>
        </div>
      </div>

      {/* ── 본문 영역 — 이 화면의 폭이 좁으면(양옆 패널을 연 좁은 창) 책 목록을 본문 위에 둔다 ── */}
      <div className="flex [@container(max-width:400px)]:flex-col flex-1 min-h-0">

        {/* ── 좌측 사이드바 ── */}
        <aside className="w-44 [@container(max-width:400px)]:w-full [@container(max-width:400px)]:h-40 flex-shrink-0 flex flex-col bg-pro-elevated border-r border-pro-border overflow-hidden">
          {/* 구약/신약 탭 */}
          <div className="flex flex-shrink-0 border-b border-pro-border">
            <button
              className={`flex-1 py-2.5 text-xs font-bold text-center transition-all border-b-2 ${
                tab === "ot"
                  ? "text-electric-blue border-electric-blue bg-pro-surface"
                  : "text-pro-text-muted border-transparent hover:text-pro-text hover:bg-pro-hover"
              }`}
              onClick={() => setTab("ot")}
            >
              구약
            </button>
            <button
              className={`flex-1 py-2.5 text-xs font-bold text-center transition-all border-b-2 ${
                tab === "nt"
                  ? "text-electric-blue border-electric-blue bg-pro-surface"
                  : "text-pro-text-muted border-transparent hover:text-pro-text hover:bg-pro-hover"
              }`}
              onClick={() => setTab("nt")}
            >
              신약
            </button>
          </div>

          {/* 책 목록 */}
          <div className="flex-1 overflow-y-auto py-1 [&::-webkit-scrollbar]:w-1 [&::-webkit-scrollbar-thumb]:bg-outline/40 [&::-webkit-scrollbar-thumb]:rounded-full">
            {displayBooks.map((b) => (
              <button
                key={b.book_order}
                className={`flex items-center gap-2 w-full px-3 py-2 text-left text-sm transition-all border-l-[3px] ${
                  selectedBook?.book_order === b.book_order
                    ? "border-electric-blue bg-electric-blue/10 text-electric-blue font-semibold"
                    : "border-transparent text-pro-text hover:bg-electric-blue/5 hover:text-electric-blue"
                }`}
                onClick={() => handleBookSelect(b)}
              >
                <span className={`text-xs font-black min-w-[1.5rem] ${
                  selectedBook?.book_order === b.book_order ? "text-electric-blue" : "text-pro-text-muted"
                }`}>
                  {b.abbr_kor}
                </span>
                <span className="truncate">{b.name_kor}</span>
              </button>
            ))}
          </div>
        </aside>

        {/* ── 우측 메인 ── */}
        <main
          ref={versesRef}
          className="flex-1 overflow-y-auto px-8 [@container(max-width:400px)]:px-3 py-6 bg-pro-surface [&::-webkit-scrollbar]:w-1.5 [&::-webkit-scrollbar-thumb]:bg-pro-border/60 [&::-webkit-scrollbar-thumb]:rounded-full"
        >

          {/* ── 장 선택 그리드 ── */}
          {selectedBook && chapterCount > 0 && selectedChapter === 0 && (
            <div className="max-w-2xl mx-auto">
              <h3 className="text-2xl font-bold text-pro-text mb-1">{selectedBook.name_kor}</h3>
              <p className="text-sm text-pro-text-muted mb-5">{chapterCount}장</p>
              <div className="grid gap-1.5" style={{ gridTemplateColumns: "repeat(auto-fill, minmax(44px, 1fr))" }}>
                {Array.from({ length: chapterCount }, (_, i) => i + 1).map((ch) => (
                  <button
                    key={ch}
                    className="aspect-square flex items-center justify-center text-sm font-medium bg-pro-elevated border border-pro-border rounded-lg text-pro-text hover:bg-electric-blue/10 hover:border-electric-blue/40 hover:text-electric-blue active:scale-95 transition-all"
                    onClick={() => handleChapterSelect(ch)}
                  >
                    {ch}
                  </button>
                ))}
              </div>
            </div>
          )}

          {/* ── 절 본문 — 비교 모드 ── */}
          {selectedChapter > 0 && verses.length > 0 && compareMode && compareVerses.length > 0 && (
            <div className="max-w-4xl mx-auto">
              {/* 헤더 */}
              <div className="flex items-center justify-center gap-5 mb-7 pb-4 border-b border-pro-border">
                <button
                  className="w-9 h-9 flex items-center justify-center text-lg rounded-full bg-pro-elevated border border-pro-border text-pro-text hover:bg-electric-blue/10 hover:border-electric-blue/40 disabled:opacity-30 disabled:cursor-default transition-all"
                  disabled={!canPrev}
                  onClick={() => handleChapterSelect(selectedChapter - 1)}
                >
                  ‹
                </button>
                <h3 className="text-xl font-bold text-pro-text min-w-40 [@container(max-width:400px)]:min-w-0 text-center">
                  {selectedBook?.name_kor} {selectedChapter}장
                </h3>
                <button
                  className="w-9 h-9 flex items-center justify-center text-lg rounded-full bg-pro-elevated border border-pro-border text-pro-text hover:bg-electric-blue/10 hover:border-electric-blue/40 disabled:opacity-30 disabled:cursor-default transition-all"
                  disabled={!canNext}
                  onClick={() => handleChapterSelect(selectedChapter + 1)}
                >
                  ›
                </button>
              </div>

              {/* 버전 레이블 */}
              <div className="grid grid-cols-2 gap-3 px-7 pb-3 border-b border-pro-border mb-4">
                <div className="flex items-center gap-2">
                  <span className="w-2 h-2 rounded-full bg-electric-blue flex-shrink-0" />
                  <span className="text-xs font-black uppercase tracking-wider text-pro-text">
                    {getVersionName(versionId)}
                  </span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="w-2 h-2 rounded-full bg-accent-cyan flex-shrink-0" />
                  <span className="text-xs font-black uppercase tracking-wider text-pro-text">
                    {getVersionName(compareVersionId)}
                  </span>
                </div>
              </div>

              <p className="text-[11px] text-pro-text-muted mb-3 px-1">
                클릭하여 선택 · Shift+클릭으로 범위 선택
              </p>

              {/* 비교 절 목록 */}
              <div className="pb-5">
                {verses.map((v) => {
                  const cv = compareVerses.find((c) => c.verse === v.verse);
                  const isSelected = selectedVerses.has(v.verse);
                  return (
                    <div
                      key={v.verse}
                      className={`grid gap-3 px-1 py-2 rounded-lg cursor-pointer select-none transition-colors ${
                        isSelected
                          ? "bg-electric-blue/10"
                          : "hover:bg-pro-elevated"
                      }`}
                      style={{ gridTemplateColumns: "28px 1fr 1fr" }}
                      onClick={(e) => handleVerseClick(e, v.verse)}
                    >
                      <sup className="text-[11px] font-black text-right pt-0.5 text-electric-blue">
                        {v.verse}
                      </sup>
                      <div className={`text-[15px] leading-[1.8] ${
                        isSelected ? "text-electric-blue font-medium" : "text-pro-text"
                      }`}>
                        {v.text}
                      </div>
                      <div className={`text-[15px] leading-[1.8] border-l-2 border-pro-border pl-3 ${
                        isSelected ? "text-electric-blue font-medium" : "text-pro-text-muted"
                      }`}>
                        {cv?.text || ""}
                      </div>
                    </div>
                  );
                })}
              </div>

              {/* 푸터 */}
              <div className="flex justify-between pt-5 border-t border-pro-border mt-3">
                <button
                  className="px-5 py-2.5 text-sm font-medium rounded-lg bg-pro-elevated border border-pro-border text-pro-text hover:bg-electric-blue/10 hover:border-electric-blue/40 hover:text-electric-blue disabled:opacity-30 disabled:cursor-default transition-all"
                  disabled={!canPrev}
                  onClick={() => handleChapterSelect(selectedChapter - 1)}
                >
                  ‹ 이전 장
                </button>
                <button
                  className="px-5 py-2.5 text-sm font-medium rounded-lg bg-pro-elevated border border-pro-border text-pro-text hover:bg-electric-blue/10 hover:border-electric-blue/40 hover:text-electric-blue disabled:opacity-30 disabled:cursor-default transition-all"
                  disabled={!canNext}
                  onClick={() => handleChapterSelect(selectedChapter + 1)}
                >
                  다음 장 ›
                </button>
              </div>
            </div>
          )}

          {/* ── 절 본문 — 일반 모드 ── */}
          {selectedChapter > 0 && verses.length > 0 && !(compareMode && compareVerses.length > 0) && (
            <div className="max-w-2xl mx-auto">
              {/* 헤더 */}
              <div className="flex items-center justify-center gap-5 mb-7 pb-4 border-b border-pro-border">
                <button
                  className="w-9 h-9 flex items-center justify-center text-lg rounded-full bg-pro-elevated border border-pro-border text-pro-text hover:bg-electric-blue/10 hover:border-electric-blue/40 disabled:opacity-30 disabled:cursor-default transition-all"
                  disabled={!canPrev}
                  onClick={() => handleChapterSelect(selectedChapter - 1)}
                >
                  ‹
                </button>
                <h3 className="text-xl font-bold text-pro-text min-w-40 [@container(max-width:400px)]:min-w-0 text-center">
                  {selectedBook?.name_kor} {selectedChapter}장
                </h3>
                <button
                  className="w-9 h-9 flex items-center justify-center text-lg rounded-full bg-pro-elevated border border-pro-border text-pro-text hover:bg-electric-blue/10 hover:border-electric-blue/40 disabled:opacity-30 disabled:cursor-default transition-all"
                  disabled={!canNext}
                  onClick={() => handleChapterSelect(selectedChapter + 1)}
                >
                  ›
                </button>
              </div>

              <p className="text-[11px] text-pro-text-muted mb-3 px-1">
                클릭하여 선택 · Shift+클릭으로 범위 선택
              </p>

              {/* 절 목록 */}
              <div className="pb-5">
                {verses.map((v) => {
                  const isSelected = selectedVerses.has(v.verse);
                  return (
                    <p
                      key={v.verse}
                      data-verse={v.verse}
                      className={`group relative text-base leading-loose px-2 py-0.5 rounded-lg cursor-pointer select-none transition-colors ${
                        isSelected
                          ? "bg-electric-blue/10 text-electric-blue"
                          : "text-pro-text hover:bg-pro-elevated"
                      }`}
                      onClick={(e) => handleVerseClick(e, v.verse)}
                    >
                      <sup className="font-black text-[11px] mr-1.5 text-electric-blue">
                        {v.verse}
                      </sup>
                      {v.text}
                    </p>
                  );
                })}
              </div>

              {/* 푸터 */}
              <div className="flex justify-between pt-5 border-t border-pro-border mt-3">
                <button
                  className="px-5 py-2.5 text-sm font-medium rounded-lg bg-pro-elevated border border-pro-border text-pro-text hover:bg-electric-blue/10 hover:border-electric-blue/40 hover:text-electric-blue disabled:opacity-30 disabled:cursor-default transition-all"
                  disabled={!canPrev}
                  onClick={() => handleChapterSelect(selectedChapter - 1)}
                >
                  ‹ 이전 장
                </button>
                <button
                  className="px-5 py-2.5 text-sm font-medium rounded-lg bg-pro-elevated border border-pro-border text-pro-text hover:bg-electric-blue/10 hover:border-electric-blue/40 hover:text-electric-blue disabled:opacity-30 disabled:cursor-default transition-all"
                  disabled={!canNext}
                  onClick={() => handleChapterSelect(selectedChapter + 1)}
                >
                  다음 장 ›
                </button>
              </div>
            </div>
          )}

          {/* ── 검색 결과 ── */}
          {searchResults.length > 0 && (
            <div className="max-w-2xl mx-auto">
              <h3 className="text-lg font-bold text-pro-text mb-4">
                검색 결과 ({searchResults.length}건)
              </h3>
              {searchResults.map((r, i) => (
                <div
                  key={i}
                  className="px-4 py-3 border border-pro-border rounded-lg mb-2 cursor-pointer transition-all hover:border-electric-blue/40 hover:bg-electric-blue/5"
                  onClick={() => handleSearchResultClick(r)}
                >
                  <div className="text-[13px] font-bold text-electric-blue mb-1">
                    {r.book_name} {r.chapter}:{r.verse}
                  </div>
                  <div className="text-sm text-pro-text-muted leading-relaxed">{r.text}</div>
                </div>
              ))}
            </div>
          )}

          {/* ── 빈 상태 ── */}
          {!selectedBook && searchResults.length === 0 && (
            <div className="flex flex-col items-center justify-center h-full min-h-[300px] text-pro-text-muted">
              <div className="w-16 h-16 flex items-center justify-center text-3xl font-light bg-pro-elevated rounded-full mb-4 text-pro-text-muted border border-pro-border">
                +
              </div>
              <p className="text-[15px] my-0.5">성경 책을 선택하거나</p>
              <p className="text-[15px] my-0.5">검색어를 입력하세요</p>
            </div>
          )}
        </main>
      </div>
    </div>
  );
}
