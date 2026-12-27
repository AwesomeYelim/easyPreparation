import { WorshipOrderItem, UserSettings, ScheduleConfig, ThumbnailConfig, BuiltinBackground, LicenseStatus, OBSSourceItem, OBSDevice, OBSInitialSetupResult, PTZConfig, PTZPreset } from "@/types";

export interface DisplayConfig {
  font: string;
  overlayBgOpacity: number;   // 0.0 ~ 1.0
  overlayTextColor: string;   // "#ffffff"
  overlayPosition: string;    // "flex-end" | "center" | "flex-start"
  overlayFontScale: number;   // 0.5 ~ 2.0
  globalVideoBg?: string;     // 파일명
  globalImageBgDisabled?: boolean; // true = 이미지 배경 비활성 (없음)
  // 프로젝터 로고 위치/크기
  logoPosition?: string;      // "bottom-right" | "bottom-left" | "top-right" | "top-left"
  logoSizePercent?: number;   // 5 ~ 30 (vw%)
}

const BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL
  || (typeof window !== 'undefined' ? window.location.origin : 'http://localhost:8080');

/**
 * 응답 본문을 JSON 으로 파싱한다. 서버는 에러도 {"error": "..."} JSON 으로 주지만,
 * 프록시/네트워크 계층이 plain text 를 돌려주는 경우에도 SyntaxError 대신
 * { ok: false, error: <본문 또는 HTTP 상태> } 를 반환해 호출자의 res.ok / res.error 계약을 유지한다.
 */
async function toJSON(res: Response): Promise<any> {
  const text = await res.text();
  if (!text) return res.ok ? {} : { ok: false, error: `HTTP ${res.status}` };
  try {
    return JSON.parse(text);
  } catch {
    return { ok: false, error: text.trim() || `HTTP ${res.status}` };
  }
}

/**
 * 진행 조작(넘김·점프·타이머·순서 추가/삭제/이동)용. HTTP 오류면 서버 메시지로 throw 한다.
 * fetch 는 4xx/5xx 에도 예외를 내지 않아서, 이게 없으면 호출자의 catch 가 서버 거절을 알 수 없다.
 */
async function okOrThrow(res: Response): Promise<Response> {
  if (res.ok) return res;
  let msg = `HTTP ${res.status}`;
  try {
    const j = JSON.parse(await res.clone().text());
    if (j?.error) msg = String(j.error);
  } catch {
    // 본문이 JSON 이 아니면 상태 코드만
  }
  throw new Error(msg);
}

type SongItem = { title: string; lyrics: string };

/**
 * Display 계열 화면(/display, /display/stage …)을 열거나 iframe 에 넣을 때 앞에 붙이는 주소.
 * 개발 환경(:3000)은 Next 를 거치면 WebSocket 프록시가 안 돼 빈 화면이 되므로, 같은 호스트의 Go 서버(:8080)로 직접 연다.
 * (localhost 로 고정하면 다른 기기에서 개발 서버를 열었을 때 그 기기 자신을 가리키게 된다)
 * 운영 빌드에서는 빈 문자열 — 같은 주소의 상대 경로.
 */
export const DISPLAY_ORIGIN =
  typeof window !== "undefined" && window.location.port === "3000"
    ? `${window.location.protocol}//${window.location.hostname}:8080`
    : "";

/** Display 창 참조 — 이미 열려있으면 reload 방지 */
let displayWindow: Window | null = null;

export async function openDisplayWindow(force = false) {
  // Desktop 모드: 서버에 요청해서 시스템 브라우저로 열기 (Wails WebView window.open 차단 우회)
  // 이미 열린 Display 창이 있으면 서버가 열지 않는다. 창을 닫았으면 다시 연다
  const res = await fetch(`${BASE_URL}/api/open-display${force ? "?force=1" : ""}`).catch(() => null);
  if (res?.ok) return;
  // 웹 브라우저 모드: window.open (named window → 이미 열려있으면 포커스)
  if (displayWindow && !displayWindow.closed) {
    displayWindow.focus();
    return;
  }
  displayWindow = window.open(`${DISPLAY_ORIGIN || BASE_URL}/display`, "display_window");
}

// ── 순서 패널 분리/도킹 (데스크톱 앱 전용) ──
// Go 가 네이티브 창을 띄우고 숨긴다. 브라우저 모드(native=false)에서는 분리 기능을 쓰지 않는다.
export interface PanelDockState {
  detached: boolean;
  pinned: boolean;
  native: boolean;
}

const postPanel = (path: string, body?: unknown): Promise<PanelDockState> =>
  fetch(`${BASE_URL}/api/panel/${path}`, {
    method: "POST",
    headers: body ? { "Content-Type": "application/json" } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  }).then((r) => r.json());

export const panelApi = {
  getState: (): Promise<PanelDockState> =>
    fetch(`${BASE_URL}/api/panel/state`).then((r) => r.json()),
  /** 별도 창으로 분리 (drag=true: 커서 아래에 띄우고 끄는 동작을 이어받음) */
  detach: (opts?: { drag?: boolean }) => postPanel(opts?.drag ? "detach?drag=1" : "detach"),
  /** 메인 창에 다시 붙이기 */
  dock: () => postPanel("dock"),
  /** 분리 창 앞으로 가져오기 */
  focus: () => postPanel("focus"),
  /** 항상 위 토글 */
  setPinned: (pinned: boolean) => postPanel("pin", { pinned }),
};

export const apiClient = {
  // 성경 API — verses/search는 연속 호출 시 이전 응답이 최신 상태를 덮어쓰지 않도록 AbortSignal 지원
  getBibleVersions: () =>
    fetch(`${BASE_URL}/api/bible/versions`).then(toJSON),

  getBibleBooks: () =>
    fetch(`${BASE_URL}/api/bible/books`).then(toJSON),

  getBibleVerses: (book: number, chapter: number, version: number, signal?: AbortSignal) =>
    fetch(`${BASE_URL}/api/bible/verses?book=${book}&chapter=${chapter}&version=${version}`, { signal })
      .then(toJSON),

  searchBible: (q: string, version: number, signal?: AbortSignal) =>
    fetch(`${BASE_URL}/api/bible/search?q=${encodeURIComponent(q)}&version=${version}`, { signal })
      .then(toJSON),

  // 예배 순서 API (Go 서버 마스터)
  getWorshipOrder: (type: string) =>
    fetch(`${BASE_URL}/api/worship-order?type=${type}`)
      .then(toJSON) as Promise<WorshipOrderItem[]>,

  // autosave: 편집 중 자동 저장 — 저장본만 바꾸고, 프로젝터에 떠 있는 순서는 건드리지 않는다
  saveWorshipOrder: (type: string, items: WorshipOrderItem[], autosave = false) =>
    fetch(`${BASE_URL}/api/worship-order`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ type, items, ...(autosave ? { autosave: true } : {}) }),
    }),

  submitBulletin: (payload: { mark: string; targetInfo: WorshipOrderItem[]; target: string; email?: string }) =>
    fetch(`${BASE_URL}/submit`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    }),

  searchLyrics: (songs: SongItem[]) =>
    fetch(`${BASE_URL}/searchLyrics`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ songs }),
    }),

  submitLyrics: (payload: { mark: string; songs: SongItem[]; email?: string }) =>
    fetch(`${BASE_URL}/submitLyrics`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    }),

  startDisplay: (order: WorshipOrderItem[], churchName?: string, email?: string, preprocessed?: boolean, worshipType?: string) =>
    fetch(`${BASE_URL}/display/order`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ items: order, churchName: churchName || "", email: email || "", worshipType: worshipType || "", ...(preprocessed ? { preprocessed: true } : {}) }),
    }),

  // 넘김은 Next 개발 서버(:3000)를 거치지 않고 Go 서버로 바로 보낸다 — :3000 이 멈춰도 예배 중 넘김은 계속되게
  navigateDisplay: (direction: "next" | "prev") =>
    fetch(`${DISPLAY_ORIGIN || BASE_URL}/display/navigate`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ direction }),
    }).then(okOrThrow),

  jumpDisplay: (index: number, subPageIdx?: number) =>
    fetch(`${DISPLAY_ORIGIN || BASE_URL}/display/jump`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ index, subPageIdx: subPageIdx ?? 0 }),
    }).then(okOrThrow),

  // 항목(셀) 단위 PTZ 프리셋 — live 순서 + 현재 예배 타입 config에 함께 반영 (0 = 삭제)
  patchDisplayItemPreset: (index: number, ptzPreset: number) =>
    fetch(`${BASE_URL}/display/item-patch`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ index, ptzPreset, hasPtzPreset: true }),
    }).then(toJSON) as Promise<{ ok: boolean }>,

  // 항목 숨김 — 숨긴 항목은 Display 가 건너뛰고 다음 순서를 보여 준다
  patchDisplayItemHidden: (index: number, hidden: boolean) =>
    fetch(`${BASE_URL}/display/item-patch`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ index, hidden, hasHidden: true }),
    }).then(toJSON) as Promise<{ ok: boolean }>,

  getDisplayStatus: () =>
    fetch(`${BASE_URL}/display/status`).then((res) => {
      if (!res.ok) throw new Error(`display/status ${res.status}`);
      return toJSON(res);
    }),

  timerControl: (action: string, factor?: number) =>
    fetch(`${BASE_URL}/display/timer`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ action, factor }),
    }).then(okOrThrow),

  sendLyricsToDisplay: (songs: { title: string; lyrics: string; bpm: number }[]) =>
    fetch(`${BASE_URL}/display/lyrics-order`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ songs }),
    }),

  // 자료 이미지 업로드 → Display 가 읽을 주소 목록 { ok, images }
  uploadMaterial: (files: File[]) => {
    const fd = new FormData();
    files.forEach((f) => fd.append("file", f));
    return fetch(`${BASE_URL}/api/material/upload`, { method: "POST", body: fd }).then(toJSON);
  },

  appendToDisplay: (items: any[], source?: string, afterIdx?: number) =>
    fetch(`${BASE_URL}/display/append`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        items,
        ...(source ? { source } : {}),
        ...(afterIdx !== undefined ? { afterIdx } : {}),
      }),
    }).then(okOrThrow),

  removeFromDisplay: (index: number) =>
    fetch(`${BASE_URL}/display/remove`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ index }),
    }).then(okOrThrow),

  reorderDisplay: (from: number, to: number) =>
    fetch(`${BASE_URL}/display/reorder`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ from, to }),
    }).then(okOrThrow),

  downloadFile: async (fileName: string): Promise<void> => {
    // Desktop 모드: 서버가 ~/Downloads에 직접 저장 + 폴더 열기
    const saveRes = await fetch(`${BASE_URL}/api/save-to-downloads?target=${encodeURIComponent(fileName)}`);
    if (saveRes.ok) return;
    if (saveRes.status !== 403) {
      throw new Error("다운로드 중 오류가 발생했습니다.");
    }
    // 웹 브라우저 모드: PDF 직접 다운로드
    const url = `${BASE_URL}/download?target=${encodeURIComponent(fileName)}`;
    const r = await fetch(url);
    if (!r.ok) throw new Error(`다운로드 실패 (${r.status})`);
    const blob = await r.blob();
    const blobUrl = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = blobUrl;
    a.download = `${fileName}.pdf`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(blobUrl);
  },

  // 찬송가 API
  getHymns: (page = 1, limit = 50, book?: string) =>
    fetch(`${BASE_URL}/api/hymns?page=${page}&limit=${limit}${book ? `&book=${book}` : ""}`)
      .then(toJSON),

  searchHymns: (q: string, type?: string) =>
    fetch(`${BASE_URL}/api/hymns/search?q=${encodeURIComponent(q)}${type ? `&type=${type}` : ""}`)
      .then(toJSON),

  getHymnDetail: (number: number, book = "new") =>
    fetch(`${BASE_URL}/api/hymns/detail?number=${number}&book=${book}`)
      .then(toJSON),

  // 설정 API
  getSettings: (email: string) =>
    fetch(`${BASE_URL}/api/settings?email=${encodeURIComponent(email)}`)
      .then(toJSON),

  saveSettings: (email: string, settings: Partial<UserSettings>) =>
    fetch(`${BASE_URL}/api/settings`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, ...settings }),
    }).then(toJSON),

  saveLicense: (email: string, licenseKey: string, token: string) =>
    fetch(`${BASE_URL}/api/settings/license`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, license_key: licenseKey, token }),
    }).then(toJSON),

  // 이력 API
  getHistory: (email: string, type?: string, page = 1) =>
    fetch(`${BASE_URL}/api/history?email=${encodeURIComponent(email)}${type ? `&type=${type}` : ""}&page=${page}`)
      .then(toJSON),

  deleteHistory: (id: number, email: string) =>
    fetch(`${BASE_URL}/api/history?id=${id}&email=${encodeURIComponent(email)}`, { method: "DELETE" }),

  // 스케줄러 API
  getSchedule: () =>
    fetch(`${BASE_URL}/api/schedule`).then(toJSON),

  saveSchedule: (config: ScheduleConfig) =>
    fetch(`${BASE_URL}/api/schedule`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(config),
    }).then(toJSON),

  streamControl: (action: "start" | "stop" | "status", includeThumbnail?: boolean, isTest?: boolean, includeTitle?: boolean) =>
    fetch(`${BASE_URL}/api/schedule/stream`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ action, includeThumbnail, isTest, includeTitle }),
    }).then(toJSON),

  scheduleTest: (action: "countdown" | "trigger", worshipType: string) =>
    fetch(`${BASE_URL}/api/schedule/test`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ action, worshipType }),
    }).then(toJSON),

  // 썸네일 API
  getThumbnailConfig: () =>
    fetch(`${BASE_URL}/api/thumbnail/config`).then(toJSON),

  saveThumbnailConfig: (config: ThumbnailConfig) =>
    fetch(`${BASE_URL}/api/thumbnail/config`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(config),
    }).then(toJSON),

  generateThumbnail: (
    worshipType: string,
    date?: string,
    upload?: boolean,
    overrides?: { header?: string; main?: string; footer?: string }
  ) =>
    fetch(`${BASE_URL}/api/thumbnail/generate`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        worshipType,
        date,
        upload,
        headerText: overrides?.header ?? "",
        mainText: overrides?.main ?? "",
        footerText: overrides?.footer ?? "",
      }),
    }).then(toJSON),

  // 서버가 실제 생성과 같은 코드로 그린 미리보기. layout 을 주면 저장된 틀 대신 그 틀로 그린다.
  // v 는 서버가 쓰지 않는 값으로, 바뀌면 브라우저가 그림을 다시 받는다
  getThumbnailPreviewUrl: (
    worshipType: string,
    date?: string,
    opts?: { layout?: string; header?: string; main?: string; footer?: string; width?: number; v?: string }
  ) => {
    const q = new URLSearchParams({ worshipType });
    if (date) q.set("date", date);
    if (opts?.layout) q.set("layout", opts.layout);
    if (opts?.header) q.set("header", opts.header);
    if (opts?.main) q.set("main", opts.main);
    if (opts?.footer) q.set("footer", opts.footer);
    if (opts?.width) q.set("w", String(opts.width));
    if (opts?.v) q.set("v", opts.v);
    return `${BASE_URL}/api/thumbnail/preview?${q.toString()}`;
  },

  uploadThumbnailBg: (file: File, target?: string) => {
    const fd = new FormData();
    fd.append("image", file);
    if (target) fd.append("target", target);
    return fetch(`${BASE_URL}/api/thumbnail/upload`, { method: "POST", body: fd })
      .then(toJSON);
  },

  getThumbnailImageUrl: (path: string) =>
    `${BASE_URL}/api/thumbnail/image?path=${encodeURIComponent(path)}`,

  // 기본 제공 배경(프로그램에 들어 있는 배경) 목록
  getThumbnailBuiltins: (): Promise<BuiltinBackground[]> =>
    fetch(`${BASE_URL}/api/thumbnail/builtin`).then(toJSON),

  // 기본 제공 배경 그림. name 대신 forType 을 주면 그 예배가 기본으로 쓰는 배경, layout 을 주면 그 틀에 맞춘 장면
  getThumbnailBuiltinUrl: (opts: { name?: string; forType?: string; layout?: string }) => {
    const q = new URLSearchParams();
    if (opts.name) q.set("name", opts.name);
    else if (opts.forType) q.set("for", opts.forType);
    if (opts.layout) q.set("layout", opts.layout);
    return `${BASE_URL}/api/thumbnail/builtin?${q.toString()}`;
  },

  // 버전 + 업데이트 API
  getVersion: () =>
    fetch(`${BASE_URL}/api/version`).then(toJSON) as Promise<{
      version: string;
      commit: string;
      buildTime: string;
    }>,

  checkUpdate: () =>
    fetch(`${BASE_URL}/api/update/check`).then(toJSON) as Promise<{
      ok: boolean;
      current: string;
      latest?: string;
      updateUrl?: string;
      notes?: string;
      hasUpdate?: boolean;
      error?: string;
    }>,

  startUpdateDownload: async () => {
    const res = await fetch(`${BASE_URL}/api/update/download`, { method: 'POST' });
    return toJSON(res) as Promise<{ ok: boolean; version?: string; error?: string }>;
  },

  applyUpdate: async () => {
    const res = await fetch(`${BASE_URL}/api/update/apply`, { method: 'POST' });
    return toJSON(res) as Promise<{ ok: boolean; restartRequired?: boolean; error?: string }>;
  },

  getUpdateStatus: async () => {
    const res = await fetch(`${BASE_URL}/api/update/status`);
    return toJSON(res) as Promise<{
      state: 'idle' | 'checking' | 'downloading' | 'downloaded' | 'applying' | 'restart_required' | 'error';
      percent: number;
      totalBytes: number;
      downloadedBytes: number;
      version: string;
      error?: string;
    }>;
  },

  cancelUpdateDownload: async () => {
    const res = await fetch(`${BASE_URL}/api/update/cancel`, { method: 'POST' });
    return toJSON(res) as Promise<{ ok: boolean }>;
  },

  // 라이선스 API
  getLicenseStatus: async (): Promise<LicenseStatus> => {
    const res = await fetch(`${BASE_URL}/api/license`);
    return toJSON(res);
  },

  activateLicense: async (licenseKey: string) => {
    const res = await fetch(`${BASE_URL}/api/license/activate`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ license_key: licenseKey }),
    });
    return toJSON(res);
  },

  deactivateLicense: async () => {
    const res = await fetch(`${BASE_URL}/api/license/deactivate`, { method: 'POST' });
    return toJSON(res);
  },

  verifyLicense: async () => {
    const res = await fetch(`${BASE_URL}/api/license/verify`, { method: 'POST' });
    return toJSON(res);
  },

  // 결제 API
  createCheckoutSession: async (plan: 'pro_monthly' | 'pro_annual') => {
    const res = await fetch(`${BASE_URL}/api/license/checkout`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ plan }),
    });
    return toJSON(res) as Promise<{ checkoutUrl: string; sessionId: string }>;
  },

  pollActivation: async (sessionId: string) => {
    const res = await fetch(`${BASE_URL}/api/license/callback`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ sessionId }),
    });
    return toJSON(res) as Promise<{ status: 'pending' | 'completed'; plan?: string; licenseKey?: string }>;
  },

  getPortalUrl: async () => {
    const res = await fetch(`${BASE_URL}/api/license/portal`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
    });
    return toJSON(res) as Promise<{ portalUrl: string }>;
  },

  setLicensePlan: async (plan: string, password?: string) => {
    const res = await fetch(`${BASE_URL}/api/license/set-plan`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ plan, password: password ?? '' }),
    });
    if (res.status === 401) throw new Error('비밀번호가 올바르지 않습니다.');
    if (!res.ok) throw new Error('플랜 변경 실패');
    return toJSON(res);
  },

  // 배경 템플릿 API
  getTemplates: (category: string) =>
    fetch(`${BASE_URL}/api/templates?category=${category}`)
      .then(toJSON) as Promise<{ files: { name: string; url: string; size: number }[] }>,

  uploadTemplate: (file: File, category: string, name?: string) => {
    const fd = new FormData();
    fd.append("image", file);
    fd.append("category", category);
    if (name) fd.append("name", name);
    return fetch(`${BASE_URL}/api/templates/upload`, { method: "POST", body: fd })
      .then(toJSON) as Promise<{ ok: boolean; name: string; url: string }>;
  },

  deleteTemplate: (category: string, filename: string) =>
    fetch(`${BASE_URL}/api/templates/${category}/${encodeURIComponent(filename)}`, { method: "DELETE" })
      .then(toJSON) as Promise<{ ok: boolean }>,

  getTemplateUrl: (category: string, filename: string) =>
    `${BASE_URL}/api/templates/${category}/${encodeURIComponent(filename)}`,

  // YouTube API
  getYoutubeStatus: () =>
    fetch(`${BASE_URL}/api/youtube/status`).then(toJSON),

  getYoutubeAuthUrl: () => `${BASE_URL}/api/youtube/auth`,
  openYoutubeAuth: () => fetch(`${BASE_URL}/api/youtube/open-auth`),

  setupOBSStream: (worshipType?: string) =>
    fetch(`${BASE_URL}/api/youtube/setup-obs`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ worshipType: worshipType || "main_worship" }),
    }).then(toJSON),

  // OBS 소스 관리 API
  getOBSScenes: () =>
    fetch(`${BASE_URL}/api/obs/scenes`).then(toJSON) as Promise<{
      connected: boolean; scenes: string[]; currentScene?: string; error?: string;
    }>,

  getOBSSources: (scene: string) =>
    fetch(`${BASE_URL}/api/obs/sources?scene=${encodeURIComponent(scene)}`)
      .then(toJSON) as Promise<{ items: OBSSourceItem[]; error?: string }>,

  uploadOBSLogo: (file: File) => {
    const fd = new FormData();
    fd.append("image", file);
    return fetch(`${BASE_URL}/api/obs/logo/upload`, { method: "POST", body: fd })
      .then(toJSON) as Promise<{ ok: boolean; path?: string }>;
  },

  applyOBSLogo: (scene: string, position: string, scale: number, x?: number, y?: number) =>
    fetch(`${BASE_URL}/api/obs/logo/apply`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ scene, position, scale, x: x ?? 0, y: y ?? 0 }),
    }).then(toJSON) as Promise<{ ok: boolean; sceneItemId?: number; error?: string }>,

  getOBSCameraDevices: () =>
    fetch(`${BASE_URL}/api/obs/camera/devices`).then(toJSON) as Promise<{
      devices: OBSDevice[]; error?: string;
    }>,

  toggleOBSSource: (scene: string, sceneItemId: number, enabled: boolean) =>
    fetch(`${BASE_URL}/api/obs/sources/toggle`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ scene, sceneItemId, enabled }),
    }).then(toJSON) as Promise<{ ok: boolean; error?: string }>,

  removeOBSSource: (inputName: string) =>
    fetch(`${BASE_URL}/api/obs/sources/remove`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ inputName }),
    }).then(toJSON) as Promise<{ ok: boolean; error?: string }>,

  setupOBSDisplay: (scene?: string, url?: string) =>
    fetch(`${BASE_URL}/api/obs/setup-display`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ scene: scene ?? "", url: url ?? "" }),
    }).then(toJSON) as Promise<{ ok: boolean; sceneItemId?: number; inputName?: string; scene?: string; url?: string; error?: string }>,

  obsSetupInitial: (cameraDeviceId?: string) =>
    fetch(`${BASE_URL}/api/obs/setup-initial`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ cameraDeviceId: cameraDeviceId ?? "" }),
    }).then(toJSON) as Promise<OBSInitialSetupResult>,

  obsGetStatus: () =>
    fetch(`${BASE_URL}/api/obs/status`).then(toJSON) as Promise<{ connected: boolean; currentScene?: string; host?: string }>,

  obsConnect: (ip: string, port: number, password: string) =>
    fetch(`${BASE_URL}/api/obs/connect`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ ip, port, password }),
    }).then(toJSON) as Promise<{ ok: boolean; connected: boolean; host: string }>,

  obsSyncStreamKey: () =>
    fetch(`${BASE_URL}/api/obs/sync-stream-key`, { method: "POST" })
      .then(toJSON) as Promise<{ ok: boolean; error?: string }>,

  getOBSLogoHistory: async (): Promise<{ paths: string[] }> => {
    const res = await fetch(`${BASE_URL}/api/obs/logo/history`);
    if (!res.ok) return { paths: [] };
    return toJSON(res);
  },

  getOBSLogoImageUrl: (name: string) =>
    `${BASE_URL}/api/obs/logo/image?name=${encodeURIComponent(name)}`,

  // Display 로고 API
  getLogoUrl: () => `${BASE_URL}/api/logo`,

  uploadLogo: (file: File) => {
    const fd = new FormData();
    fd.append("logo", file);
    return fetch(`${BASE_URL}/api/logo`, { method: "POST", body: fd })
      .then(toJSON) as Promise<{ ok: boolean }>;
  },

  deleteLogo: () =>
    fetch(`${BASE_URL}/api/logo`, { method: "DELETE" })
      .then(toJSON) as Promise<{ ok: boolean }>,

  hasLogo: () =>
    fetch(`${BASE_URL}/api/logo`, { method: "HEAD" })
      .then((r) => r.ok)
      .catch(() => false),

  // Display 전역 설정 (폰트 + 오버레이 + 비디오 배경)
  getDisplayConfig: () =>
    fetch(`${BASE_URL}/api/display-config`)
      .then(toJSON) as Promise<DisplayConfig>,

  saveDisplayConfig: (config: Partial<DisplayConfig>) =>
    fetch(`${BASE_URL}/api/display-config`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(config),
    }).then(toJSON) as Promise<DisplayConfig>,

  // 비디오 배경
  // 문제 신고 — preview 가 true 면 보내지 않고 보낼 내용만 받는다
  bugReport: (body: { message: string; clientError: string; page: string; images: string[] }, preview: boolean) =>
    fetch(`${BASE_URL}/api/bug-report${preview ? "?preview=1" : ""}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }).then(toJSON) as Promise<{ ok?: boolean; sent?: boolean; id?: string; report?: unknown; images?: number; error?: string }>,

  uploadVideoBg: (file: File) => {
    const fd = new FormData();
    fd.append("file", file);
    return fetch(`${BASE_URL}/api/video-bg/upload`, { method: "POST", body: fd }).then(toJSON);
  },
  listVideoBg: () =>
    fetch(`${BASE_URL}/api/video-bg/list`).then(toJSON) as Promise<{ filename: string; url: string }[]>,
  deleteVideoBg: (filename: string) =>
    fetch(`${BASE_URL}/api/video-bg/delete?filename=${encodeURIComponent(filename)}`, {
      method: "DELETE",
    }).then(toJSON),

  // PTZ 카메라 API
  getPTZConfig: () =>
    fetch(`${BASE_URL}/api/ptz/config`).then(toJSON) as Promise<PTZConfig>,

  savePTZConfig: (config: PTZConfig) =>
    fetch(`${BASE_URL}/api/ptz/config`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(config),
    }).then(toJSON) as Promise<{ ok: boolean }>,

  ptzGoto: (preset: number) =>
    fetch(`${BASE_URL}/api/ptz/goto`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ preset }),
    }).then(toJSON) as Promise<{ ok: boolean }>,

  ptzSetSource: (mode: "camera" | "slides") =>
    fetch(`${BASE_URL}/api/ptz/source`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ mode }),
    }).then(toJSON) as Promise<{ ok: boolean }>,

  ptzPing: () =>
    fetch(`${BASE_URL}/api/ptz/ping`).then(toJSON) as Promise<{ ok: boolean; latency_ms?: number; error?: string }>,

  ptzGetPresets: () =>
    fetch(`${BASE_URL}/api/ptz/presets`).then(toJSON) as Promise<{ ok: boolean; presets?: PTZPreset[]; error?: string }>,

  // OBS 씬 매핑 (obs.json scenes 맵) 조회/수정
  getObsSceneMapping: () =>
    fetch(`${BASE_URL}/api/obs/scene-mapping`).then(toJSON) as Promise<{
      mapping: Record<string, string>;
      cameraScene: string;
      displayScene: string;
    }>,

  setObsSceneMapping: (title: string, scene: string) =>
    fetch(`${BASE_URL}/api/obs/scene-mapping`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ title, scene }),
    }).then(toJSON) as Promise<{ ok: boolean }>,

};
