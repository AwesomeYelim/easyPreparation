import { WorshipOrderItem } from "@/types";
import { formatBibleReference } from "@/lib/bibleUtils";

/**
 * 방송 제목·설명 형식을 화면에서 미리 보여 주기 위한 함수들.
 * 실제 방송에 쓰이는 값은 서버가 만든다 — 여기는 그 결과를 미리 보는 용도라 서버 코드와 같게 유지한다.
 */

/** 예배 순서에서 말씀 제목과 성경 본문을 찾는다 (서버의 순서 → 말씀 제목 추출과 같은 규칙) */
export function extractSermon(items: WorshipOrderItem[]): { sermonTitle: string; scripture: string } {
  let sermon = "";
  let scrip = "";
  let bEditFallback = "";
  for (const item of items) {
    if ((item.title === "말씀" || item.title === "설교") && item.obj && item.obj !== "-") {
      sermon = item.obj;
    }
    if (item.title === "성경봉독" && item.obj && item.obj !== "-") {
      scrip = item.obj;
    }
    if (item.info?.startsWith("b_") && item.obj && item.obj !== "-" && !bEditFallback) {
      bEditFallback = item.obj;
    }
  }
  if (!scrip) scrip = bEditFallback;
  return { sermonTitle: sermon, scripture: formatBibleReference(scrip) };
}

const WEEK_ORDINALS = ["첫째주", "둘째주", "셋째주", "넷째주", "다섯째주"];

/** 형식의 {year} {month} {day} {weekOrd} {sermonTitle} {scripture} 를 채운다 (internal/thumbnail/config.go FormatTitle 과 같은 규칙) */
export function formatTitle(format: string, date: Date, sermonTitle: string, scripture: string): string {
  const values: Record<string, string> = {
    "{year}": String(date.getFullYear()),
    "{month}": String(date.getMonth() + 1),
    "{day}": String(date.getDate()),
    "{weekOrd}": WEEK_ORDINALS[Math.floor((date.getDate() - 1) / 7)],
    "{sermonTitle}": sermonTitle,
    "{scripture}": scripture,
  };
  return format.replace(/\{(year|month|day|weekOrd|sermonTitle|scripture)\}/g, (m) => values[m]);
}

/** 제목에서 빈 괄호와 양 끝에 남은 구분자를 지운다 (internal/thumbnail/config.go tidyTitle 과 같은 규칙). 설명에는 쓰지 않는다 */
export function tidyTitle(s: string): string {
  return s
    .replace(/\(\s*\)|\[\s*\]/g, "")
    .replace(/^[ \t|\-/·:,]+|[ \t|\-/·:,]+$/g, "")
    .replace(/\s{2,}/g, " ");
}
