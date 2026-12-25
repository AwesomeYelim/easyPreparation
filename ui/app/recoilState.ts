import { atom } from "recoil";
import { WorshipOrderItem, UserChurchInfo, SongBlock, UserSettings, LicenseStatus } from "@/types";

// 예배 타입 키만 모아두기
export type WorshipType = "main_worship" | "after_worship" | "wed_worship" | "fri_worship" | "special_worship";

// localStorage 영속화 effect (atoms 선언 전에 정의)
// setTimeout(0)으로 React 하이드레이션 완료 후에 setSelf를 실행해 서버/클라이언트 HTML 불일치(hydration error) 방지
const localStorageEffect = <T>(key: string) => ({ setSelf, onSet }: any) => {
  if (typeof window === "undefined") return;
  const timer = setTimeout(() => {
    const savedValue = localStorage.getItem(key);
    if (savedValue != null) {
      try { setSelf(JSON.parse(savedValue) as T); } catch {}
    }
  }, 0);
  onSet((newValue: T, _: unknown, isReset: boolean) => {
    if (isReset) localStorage.removeItem(key);
    else localStorage.setItem(key, JSON.stringify(newValue));
  });
  // 다른 창(분리된 순서 패널 창 등)이 같은 키를 바꾸면 매번 storage 이벤트가 온다 → 이 창의 값도 갱신.
  // 값을 쓴 창 자신에게는 이벤트가 오지 않으므로 되먹임 루프가 생기지 않는다.
  const onStorage = (e: StorageEvent) => {
    if (e.storageArea !== localStorage || e.key !== key || e.newValue == null) return;
    try { setSelf(JSON.parse(e.newValue) as T); } catch {}
  };
  window.addEventListener("storage", onStorage);
  return () => {
    clearTimeout(timer);
    window.removeEventListener("storage", onStorage);
  };
};

// 예배 순서 상태 (API에서 로드 + localStorage 영속화 — 수동 추가 항목 보존)
export const worshipOrderState = atom<Record<WorshipType, WorshipOrderItem[]>>({
  key: "worshipOrderState",
  default: {
    main_worship: [],
    after_worship: [],
    wed_worship: [],
    fri_worship: [],
    special_worship: [],
  },
  effects: [localStorageEffect<Record<WorshipType, WorshipOrderItem[]>>("ep_worship_order")],
});

// 편집 화면에서 고른 예배 종류 — 썸네일 탭이 같은 예배를 따라가도록 같이 쓴다.
// 예전부터 따옴표 없는 글자로 저장해 왔으므로(ep_selected_worship_type) 그 형식 그대로 읽고 쓴다.
// 처음 값은 바로 읽는다 — 편집 화면이 첫 그림부터 저장된 예배의 순서를 불러오던 동작을 그대로 둔다
const WORSHIP_TYPES: WorshipType[] = ["main_worship", "after_worship", "wed_worship", "fri_worship", "special_worship"];
export const selectedWorshipTypeState = atom<WorshipType>({
  key: "selectedWorshipTypeState",
  default: "main_worship",
  effects: [
    ({ setSelf, onSet }) => {
      if (typeof window === "undefined") return;
      const saved = localStorage.getItem("ep_selected_worship_type") as WorshipType | null;
      if (saved && WORSHIP_TYPES.includes(saved)) setSelf(saved);
      onSet((type) => localStorage.setItem("ep_selected_worship_type", type));
    },
  ],
});

export const selectedDetailState = atom<WorshipOrderItem>({
  key: "selectedDetailState",
  default: { key: "", title: "", obj: "", info: "-", lead: "" },
});

// 가사 곡 목록 (페이지 이동해도 유지)
export const lyricsSongsState = atom<SongBlock[]>({
  key: "lyricsSongsState",
  default: [],
});

// Display 제어판 열림 상태
export const displayPanelOpenState = atom<boolean>({
  key: "displayPanelOpenState",
  default: false,
});

// Display에 전송된 항목 목록 (localStorage 영속화 — 페이지 새로고침 후 복원)
export const displayItemsState = atom<WorshipOrderItem[]>({
  key: "displayItemsState",
  default: [],
  effects: [localStorageEffect<WorshipOrderItem[]>("ep_display_items")],
});

export const userInfoState = atom<UserChurchInfo>({
  key: "userInfoState",
  default: {
    id: 0,
    name: "",
    english_name: "",
    title: "",
    content: "",
    email: "",
  },
});

export const userSettingsState = atom<UserSettings>({
  key: "userSettingsState",
  default: {
    preferred_bible_version: 1,
    default_bpm: 100,
  },
});

export const licenseState = atom<LicenseStatus>({
  key: "licenseState",
  default: {
    plan: "free",
    features: [],
    expires_at: null,
    days_remaining: 0,
    device_id: "",
    grace_period: false,
    is_active: false,
  },
});


// ── ProShell 전용 UI 상태 ──

// Sequence 패널(좌측 예배순서 패널) 열림/닫힘
export const sequencePanelOpenState = atom<boolean>({
  key: "sequencePanelOpenState",
  default: true,
});

// 순서 패널이 별도 창으로 분리돼 있는지 (서버 /api/panel/state + WS panel_dock 으로 갱신)
export const panelDetachedState = atom<boolean>({
  key: "panelDetachedState",
  default: false,
});

// 순서 패널 분리를 쓸 수 있는지 — 데스크톱 앱(네이티브 창)일 때만 true. 브라우저 모드에서는 분리 버튼을 숨긴다.
export const panelNativeState = atom<boolean>({
  key: "panelNativeState",
  default: false,
});

// Inspector 패널(우측 정보 패널) 열림/닫힘
export const inspectorOpenState = atom<boolean>({
  key: "inspectorOpenState",
  default: true,
});

// Inspector 현재 탭 (ProSequencePanel → ProInspectorPanel 자동 전환)
export type InspectorCategory = "preview" | "display" | "backgrounds" | "special" | "schedule" | "obs" | "config" | "youtube";
export const inspectorTabState = atom<InspectorCategory>({
  key: "inspectorTabState",
  default: "preview",
});

// 서비스 시작 시각 (하단 타임라인 경과 시간 표시용, Phase 4에서 사용)
export const serviceStartTimeState = atom<number | null>({
  key: "serviceStartTimeState",
  default: null,
});

// 아이템별 자동 타이머 (초 단위, key → seconds)
export const itemTimersState = atom<Record<string, number>>({
  key: "itemTimersState",
  default: {},
  effects: [localStorageEffect<Record<string, number>>("ep_item_timers")],
});

// 자동 진행 ON/OFF
export const autoAdvanceState = atom<boolean>({
  key: "autoAdvanceState",
  default: false,
});

// 현재 display 위치 — ProTimeline + ProSequencePanel 공유
// 낙관적 업데이트(자동진행) + WS position 메시지 모두 이 atom을 통해 동기화
export const displayPositionState = atom<number>({
  key: "displayPositionState",
  default: 0,
});

// 현재 서브페이지 인덱스 — ProSequencePanel + ProInspectorPanel 공유
export const displaySubPageState = atom<number>({
  key: "displaySubPageState",
  default: 0,
});

// 주보 시안 미리보기 상태 — TemplateSelector → ProInspectorPanel 통신
export const bulletinPreviewState = atom<{ template: number | null; worshipType: string }>({
  key: "bulletinPreviewState",
  default: { template: null, worshipType: "main_worship" },
});

export const scheduleActiveState = atom<boolean>({
  key: "scheduleActiveState",
  default: false,
});

// 방송 시작 시 유튜브 썸네일 자동 생성 여부 — Studio 썸네일 탭 ↔ 방송 시작 버튼 공유
export const includeThumbnailOnStreamState = atom<boolean>({
  key: "includeThumbnailOnStreamState",
  default: true,
  effects: [localStorageEffect<boolean>("ep_include_thumbnail")], // 분리 창과 공유
});

// 방송 시작 시 유튜브 제목·설명 자동 생성 여부 — 썸네일과 독립적으로 on/off
export const includeTitleOnStreamState = atom<boolean>({
  key: "includeTitleOnStreamState",
  default: true,
  effects: [localStorageEffect<boolean>("ep_include_title")], // 분리 창과 공유
});
