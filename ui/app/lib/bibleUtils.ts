const BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL
  || (typeof window !== "undefined" ? window.location.origin : "http://localhost:8080");

export type BibleBookInfo = {
  index: number;
  eng: string;
  kor: string;
  chapters: number[];
};

export type BibleData = Record<string, BibleBookInfo>;

let _cache: BibleData | null = null;

export async function fetchBibleData(): Promise<BibleData> {
  if (_cache) return _cache;
  const res = await fetch(`${BASE_URL}/api/bible/books`, { cache: "force-cache" });
  _cache = await res.json();
  return _cache!;
}

type Selection = {
  book: string;
  chapter: number;
  verse: number;
};

export const formatBibleRanges = (multiSelection: Selection[][], bibleData: BibleData): string =>
  multiSelection
    .map((ranges) => {
      const first = ranges[0];
      const last = ranges[1] || first;
      return (
        `${first.book}_${bibleData[first.book]?.index}/${first.chapter}:${first.verse}` +
        (ranges.length > 1 ? `-${last.chapter}:${last.verse}` : "")
      );
    })
    .join(", ");

export const formatBibleReference = (obj: string): string => {
  if (!obj) return "";
  const bibleRegex = /^(.+?)_\d+\/(\d+):(\d+)(?:-(\d+):)?(\d+)?$/;
  return obj
    .split(",")
    .map((item) => {
      const trimmed = item.trim();
      const match = trimmed.match(bibleRegex);
      if (!match) return trimmed;
      const [, bookName, chapterStart, verseStart, chapterEnd, verseEnd] = match;
      if (!chapterEnd && !verseEnd) return `${bookName} ${chapterStart}:${verseStart}`;
      if (!chapterEnd || chapterStart === chapterEnd) return `${bookName} ${chapterStart}:${verseStart}-${verseEnd}`;
      return `${bookName} ${chapterStart}:${verseStart}-${chapterEnd}:${verseEnd}`;
    })
    .join(", ");
};

export type BibleInputResult =
  | { kind: "ok"; range: Selection[] }                    // 시작(·끝) 구절
  | { kind: "candidates"; books: string[]; rest: string } // 책 이름이 여러 권에 걸림 — rest 는 책 이름 뒤의 장·절 부분
  | { kind: "error"; message: string };

/**
 * "요 1:9-14", "창세기 1:1-2:3", "시편 23장 1절~6절" 같은 한 줄 입력을 구절 범위로 바꾼다.
 * 책 이름은 전체 이름·약어(창, 요, 고전 …)·앞글자 일부를 받는다. 범위는 한 책 안에서만 된다(저장 형식이 그렇다).
 */
export function parseBibleInput(text: string, bibleData: BibleData): BibleInputResult {
  const m = text.trim().match(
    /^(.*?)\s*(\d+)\s*(?:[:.]|장)\s*(\d+)\s*절?\s*(?:[-~]\s*(?:(\d+)\s*(?:[:.]|장)\s*)?(\d+)\s*절?)?$/
  );
  if (!m || !m[1].trim()) return { kind: "error", message: "예: 요 1:9-14" };
  const token = m[1].replace(/\s+/g, "");
  const rest = text.trim().slice(m[1].length).trim();

  const names = Object.keys(bibleData).sort((a, b) => bibleData[a].index - bibleData[b].index);
  const flat = (s: string) => s.replace(/\s+/g, "");
  let found = names.filter((n) => flat(n) === token || bibleData[n].kor === token);
  if (found.length === 0) found = names.filter((n) => flat(n).startsWith(token) || bibleData[n].kor.startsWith(token));
  if (found.length === 0) return { kind: "error", message: `"${m[1].trim()}" 에 맞는 책이 없습니다` };
  if (found.length > 1) return { kind: "candidates", books: found, rest };

  const book = found[0];
  const chapters = bibleData[book].chapters;
  const start = { book, chapter: +m[2], verse: +m[3] };
  const end = m[5] ? { book, chapter: m[4] ? +m[4] : start.chapter, verse: +m[5] } : null;
  for (const p of end ? [start, end] : [start]) {
    if (p.chapter < 1 || p.chapter > chapters.length) return { kind: "error", message: `${book}은(는) ${chapters.length}장까지 있습니다` };
    if (p.verse < 1 || p.verse > chapters[p.chapter - 1]) return { kind: "error", message: `${book} ${p.chapter}장은 ${chapters[p.chapter - 1]}절까지 있습니다` };
  }
  if (end && (end.chapter < start.chapter || (end.chapter === start.chapter && end.verse < start.verse))) {
    return { kind: "error", message: "끝 구절이 시작 구절보다 앞입니다" };
  }
  if (end && end.chapter === start.chapter && end.verse === start.verse) return { kind: "ok", range: [start] };
  return { kind: "ok", range: end ? [start, end] : [start] };
}
