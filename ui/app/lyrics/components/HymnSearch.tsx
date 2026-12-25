"use client";

import { useState, useCallback } from "react";
import { useSetRecoilState } from "recoil";
import { displayPanelOpenState } from "@/recoilState";
import { apiClient, openDisplayWindow } from "@/lib/apiClient";
import { Hymn } from "@/types";
import toast from "react-hot-toast";

export default function HymnSearch() {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<Hymn[]>([]);
  const [searching, setSearching] = useState(false);
  const [selected, setSelected] = useState<Hymn | null>(null);
  const [pickedHymns, setPickedHymns] = useState<Hymn[]>([]);
  const setDisplayPanelOpen = useSetRecoilState(displayPanelOpenState);

  const handleSearch = useCallback(() => {
    if (!query.trim()) return;
    setSearching(true);
    setSelected(null);
    apiClient
        .searchHymns(query)
        .then((data: Hymn[]) => {
          const newData = Array.isArray(data) ? data : [];
          setResults((prev) => {
            const existing = new Set(prev.map((h) => `${h.hymnbook}-${h.number}`));
            const unique = newData.filter((h) => !existing.has(`${h.hymnbook}-${h.number}`));
            return [...prev, ...unique];
          });
        })
        .catch(() => {})
        .finally(() => setSearching(false));
  }, [query]);

  const handleSelect = useCallback((hymn: Hymn) => {
    if (hymn.lyrics) {
      setSelected(hymn);
    } else {
      apiClient
          .getHymnDetail(hymn.number, hymn.hymnbook)
          .then((data: Hymn) => setSelected(data))
          .catch(() => setSelected(hymn));
    }
  }, []);

  const handleSendToDisplay = useCallback(async () => {
    if (!selected) return;
    try {
      setDisplayPanelOpen(true);
      openDisplayWindow();
      await apiClient.appendToDisplay([
        {
          title: "찬송",
          info: "c_edit",
          obj: `${selected.number}장`,
        },
      ], "lyrics");
      // 보낸 게 확인된 뒤에만 전송 목록에 올린다 (중복 방지)
      setPickedHymns((prev) => {
        if (prev.some((h) => h.number === selected.number && h.hymnbook === selected.hymnbook)) return prev;
        return [...prev, selected];
      });
      toast.success("프로젝터 순서에 추가했습니다.");
    } catch (e) {
      console.error("Display 전송 에러:", e);
      toast.error("프로젝터로 보내지 못했습니다.");
    }
  }, [selected, setDisplayPanelOpen]);

  return (
      <div className="[container-type:inline-size] flex flex-wrap h-full min-h-[500px]">
        {/* 좌측: 검색 & 목록 — 이 탭의 폭이 좁으면(양옆 패널을 연 좁은 창) 가사 위에 놓인다 */}
        <section className="w-80 [@container(max-width:540px)]:w-full flex-shrink-0 border-r border-pro-border flex flex-col bg-pro-surface rounded-bl-xl">
          {/* 검색 헤더 */}
          <div className="p-5 space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="text-lg font-black tracking-tight text-pro-text">찬송가 검색</h2>
              {results.length > 0 && (
                  <span className="text-[10px] font-bold text-pro-text-dim uppercase tracking-wider">
                {results.length}곡
              </span>
              )}
            </div>

            {/* 검색 입력 */}
            <div className="relative">
              <input
                  type="text"
                  placeholder="번호 또는 제목을 입력하세요..."
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  onKeyUp={(e) => e.key === "Enter" && handleSearch()}
                  className="w-full h-11 pl-10 pr-4 bg-pro-elevated border border-pro-border rounded-lg text-sm text-pro-text placeholder:text-pro-text-dim/60 focus:outline-none focus:ring-1 focus:ring-secondary focus:border-secondary transition-all"
              />
              <svg
                  className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-pro-text-dim"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
              >
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
              </svg>
            </div>

            <button
                onClick={handleSearch}
                disabled={searching}
                className="w-full py-2.5 bg-secondary text-white text-sm font-bold rounded-lg hover:bg-secondary/90 active:scale-95 disabled:opacity-50 disabled:cursor-not-allowed transition-all"
            >
              {searching ? "검색 중..." : "검색"}
            </button>
          </div>

          {/* 결과 목록 */}
          <div className="flex-1 [@container(max-width:540px)]:max-h-40 overflow-y-auto divide-y divide-pro-border/30 [&::-webkit-scrollbar]:w-1.5 [&::-webkit-scrollbar-thumb]:bg-pro-border [&::-webkit-scrollbar-thumb]:rounded-full">
            {results.length === 0 ? (
                <div className="flex items-center justify-center min-h-[200px] text-sm text-pro-text-dim px-4 text-center">
                  {query ? "검색 결과가 없습니다" : "번호나 제목으로 찬송가를 검색하세요"}
                </div>
            ) : (
                results.map((h) => {
                  const isActive =
                      selected?.number === h.number && selected?.hymnbook === h.hymnbook;
                  return (
                      <div
                          key={`${h.hymnbook}-${h.number}`}
                          onClick={() => handleSelect(h)}
                          className={`flex items-center gap-3 px-5 py-3.5 cursor-pointer transition-colors group ${
                              isActive
                                  ? "bg-pro-accent/10 border-l-4 border-pro-accent"
                                  : "hover:bg-pro-hover border-l-4 border-transparent"
                          }`}
                      >
                  <span
                      className={`text-sm font-black w-8 text-center flex-shrink-0 ${
                          isActive ? "text-pro-accent" : "text-pro-text-dim"
                      }`}
                  >
                    {h.number}
                  </span>
                        <div className="flex-1 min-w-0">
                          <div
                              className={`text-sm font-bold truncate ${
                                  isActive ? "text-pro-text" : "text-pro-text"
                              }`}
                          >
                            {h.title}
                          </div>
                          {h.first_line && (
                              <div className="text-[11px] text-pro-text-dim truncate mt-0.5">
                                {h.first_line}
                              </div>
                          )}
                        </div>
                        <svg
                            className="w-4 h-4 text-pro-text-dim opacity-0 group-hover:opacity-100 transition-opacity flex-shrink-0"
                            fill="none"
                            stroke="currentColor"
                            viewBox="0 0 24 24"
                        >
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
                        </svg>
                      </div>
                  );
                })
            )}
          </div>

          {/* 전송된 찬송가 목록 */}
          {pickedHymns.length > 0 && (
              <div className="border-t border-pro-border bg-pro-surface">
                <div className="px-5 py-3 flex items-center justify-between">
              <span className="text-[10px] font-black text-pro-accent uppercase tracking-widest">
                전송 목록 ({pickedHymns.length})
              </span>
                  <button
                      onClick={() => setPickedHymns([])}
                      className="text-[10px] text-pro-text-dim hover:text-red-400 transition-colors"
                  >
                    전체 삭제
                  </button>
                </div>
                <div className="max-h-40 overflow-y-auto px-3 pb-3 space-y-1 [&::-webkit-scrollbar]:w-1.5 [&::-webkit-scrollbar-thumb]:bg-pro-border [&::-webkit-scrollbar-thumb]:rounded-full">
                  {pickedHymns.map((h) => (
                      <div
                          key={`picked-${h.hymnbook}-${h.number}`}
                          className="flex items-center gap-2 px-3 py-2 bg-pro-accent/10 rounded-lg group"
                      >
                  <span className="text-xs font-black text-pro-accent w-7 text-center flex-shrink-0">
                    {h.number}
                  </span>
                        <span className="text-xs font-medium text-pro-text truncate flex-1">
                    {h.title}
                  </span>
                        <button
                            onClick={() =>
                                setPickedHymns((prev) =>
                                    prev.filter((p) => !(p.number === h.number && p.hymnbook === h.hymnbook))
                                )
                            }
                            className="w-6 h-6 flex items-center justify-center rounded-full text-pro-text-dim hover:bg-red-900/30 hover:text-red-400 opacity-0 group-hover:opacity-100 transition-all flex-shrink-0 text-[10px]"
                        >
                          ×
                        </button>
                      </div>
                  ))}
                </div>
              </div>
          )}
        </section>

        {/* 우측: 상세 뷰 */}
        <section className="flex-1 [@container(max-width:540px)]:basis-full flex flex-col min-w-0 overflow-hidden">
          {selected ? (
              <>
                {/* 상세 헤더 */}
                <div className="px-8 py-5 border-b border-pro-border/40 bg-pro-elevated flex flex-col sm:flex-row [@container(max-width:620px)]:flex-col justify-between items-start sm:items-center [@container(max-width:620px)]:items-start gap-4">
                  <div>
                    <div className="flex items-center gap-2 mb-2">
                  <span className="px-2 py-0.5 bg-pro-accent/10 text-pro-accent text-[10px] font-black rounded uppercase tracking-widest">
                    찬송 #{selected.number}
                  </span>
                    </div>
                    <h3 className="text-2xl font-black text-pro-text tracking-tight">
                      {selected.title}
                    </h3>
                    <p className="text-sm text-pro-text-dim mt-1">
                      {selected.number}장
                    </p>
                  </div>
                  <button
                      onClick={handleSendToDisplay}
                      className="flex items-center gap-2 px-5 py-2.5 bg-secondary text-white text-sm font-bold rounded-lg hover:bg-secondary/90 active:scale-95 transition-all shadow-md flex-shrink-0"
                  >
                    <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 17V7m0 10a2 2 0 01-2 2H5a2 2 0 01-2-2V7a2 2 0 012-2h2a2 2 0 012 2m0 10a2 2 0 002 2h2a2 2 0 002-2M9 7a2 2 0 012-2h2a2 2 0 012 2m0 10V7" />
                    </svg>
                    Display 전송
                  </button>
                </div>

                {/* 가사 내용 */}
                <div className="flex-1 overflow-y-auto p-8 [&::-webkit-scrollbar]:w-1.5 [&::-webkit-scrollbar-thumb]:bg-pro-border [&::-webkit-scrollbar-thumb]:rounded-full">
                  {selected.lyrics ? (
                      <div className="max-w-2xl">
                        {/* 코러스/절 구분: 빈 줄 기준 블록 분리 */}
                        {selected.lyrics.split(/\n\s*\n/).map((block, blockIdx) => {
                          const lines = block.trim().split("\n");
                          const isChorus =
                              lines[0]?.trim().match(/^(후렴|코러스|chorus|refrain)/i) !== null;
                          return (
                              <div
                                  key={blockIdx}
                                  className={`mb-7 ${
                                      isChorus
                                          ? "pl-5 border-l-4 border-pro-accent bg-pro-accent/10 py-4 pr-4 rounded-r-lg"
                                          : ""
                                  }`}
                              >
                        <pre className={`font-sans whitespace-pre-wrap leading-relaxed ${
                            isChorus
                                ? "text-lg font-bold text-pro-text"
                                : "text-base text-pro-text font-medium"
                        }`}>
                          {block.trim()}
                        </pre>
                              </div>
                          );
                        })}
                      </div>
                  ) : (
                      <div className="flex items-center justify-center min-h-[200px] text-sm text-pro-text-dim">
                        가사 데이터가 없습니다
                      </div>
                  )}
                </div>
              </>
          ) : (
              /* 미선택 상태 */
              <div className="flex-1 flex flex-col items-center justify-center gap-3 text-pro-text-dim">
                <div className="w-16 h-16 rounded-full bg-pro-elevated flex items-center justify-center">
                  <svg className="w-8 h-8 text-pro-text-dim/50" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M9 19V6l12-3v13M9 19c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zm12-3c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zM9 10l12-3" />
                  </svg>
                </div>
                <p className="text-sm font-medium">찬송가를 선택하세요</p>
                <p className="text-xs text-pro-text-dim/60">좌측 목록에서 찬송가를 클릭하면 가사가 표시됩니다</p>
              </div>
          )}
        </section>
      </div>
  );
}
