export type WorshipOrderItem = {
  key: string;
  title: string;
  obj: string;
  info: string;
  lead?: string;
  contents?: string;
  children?: WorshipOrderItem[];
  bpm?: number;
  pages?: string[];
  lyricsMap?: string[];
  sections?: { label: string; startPage: number; text: string }[];
  source?: string;
  versionId?: number;
  ptzPreset?: number; // PTZ 카메라 프리셋 (0=없음, 1~9)
  hidden?: boolean; // true = Display 에서 건너뜀 (순서 패널 눈 버튼)
};

export type PTZConfig = {
  ip: string;
  port: number;
  username: string;
  password: string;
  profileToken: string;
  streamPath: string;
  presetCount: number;
  presetNames?: Record<string, string>; // {"1":"강대상","2":"피아노"}
  enabled: boolean;
};

export type PTZPreset = {
  token: string; // "1", "2", ...
  name: string;  // 카메라에 저장된 이름 (e.g. "강대상", "피아노")
};

export type OBSStatus = { connected: boolean; currentScene: string; cameraScene?: string };

export type SongBlock = {
  title: string;
  lyrics: string;
  bpm: number;
  expanded: boolean;
  // 가사 검색 결과 출처 — saved(저장본) | hymn(찬송가) | gasazip(가사집) | none(못 찾음). 검색 전엔 없음
  source?: "saved" | "hymn" | "gasazip" | "none";
  searchError?: string; // 가사집 접속 실패 사유
};

export type UserChurchInfo = {
  id: number;
  name: string;
  english_name: string;
  title: string;
  content: string;
  email: string;
};

export type Hymn = {
  id: number;
  hymnbook: string;
  number: number;
  title: string;
  first_line?: string;
  category?: string;
  lyrics?: string;
  has_pdf: boolean;
};

export type UserSettings = {
  preferred_bible_version: number;
  default_bpm: number;
  theme?: string;        // deprecated — 미사용, 하위호환
  font_size?: number;    // deprecated — 미사용, 하위호환
  display_layout?: string; // deprecated — 미사용, 하위호환
};

export type GenerationHistory = {
  id: number;
  type: string;
  filename?: string;
  status: string;
  metadata?: Record<string, any>;
  order_data?: WorshipOrderItem[] | { title: string; lyrics: string; bpm?: number }[];
  created_at: string;
};

export type ScheduleEntry = {
  worshipType: string;
  label: string;
  weekday: number;
  hour: number;
  minute: number;
  enabled: boolean;
};

export type ScheduleConfig = {
  entries: ScheduleEntry[];
  autoStream: boolean;
  countdownMinutes: number;
};

export type StreamStatus = {
  active: boolean;
  reconnecting: boolean;
  timecode: string;
  bytesSent: number;
};

/** 자동 넘김 프로그램(auto-advance)의 상태 한 줄. 꺼져 있으면 null */
export type AutoStatus = { live: boolean; text: string; warn: boolean } | null;

export type DefaultTheme = {
  background: string;
  titleFormat: string;
  descriptionFormat?: string;
};

export type SpecialDate = {
  date: string;
  label: string;
  background: string;
  titleOverride: string;
};

export type TextStyle = {
  fontName?: string;
  size?: number;
  color?: string;
};

export type TextStyles = {
  header: TextStyle;
  main: TextStyle;
  footer: TextStyle;
};

// 썸네일 틀. "classic" 은 글꼴·크기·색을 직접 고르는 예전 모양, 나머지는 디자인이 정해진 틀 (서버 internal/thumbnail 의 layout 값)
export type ThumbnailLayout = "classic" | "center" | "left" | "card";

// 기본 제공 배경 (프로그램에 들어 있는 배경). 설정의 background 에는 "builtin:<name>" 으로 적는다
export type BuiltinBackground = {
  name: string;
  label: string;
  accent: string;
};

export type ThumbnailConfig = {
  defaults: Record<string, DefaultTheme>;
  specials: SpecialDate[];
  fontName?: string;
  logoPosition?: string;     // "bottom-right" | "bottom-left" | "top-right" | "top-left"
  logoSizePercent?: number;  // 0~30 (0=없음)
  textStyles?: TextStyles;
  layout?: ThumbnailLayout;  // 없으면 고른 적 없음 — 서버가 틀 1("center")로 그린다
};

export type YouTubeStatus = {
  connected: boolean;
};

export type OBSSourceItem = {
  sceneItemId: number;
  sourceName: string;
  inputKind: string;
  enabled: boolean;
  positionX: number;
  positionY: number;
  scaleX: number;
  scaleY: number;
};

export type OBSDevice = {
  name: string;
  value: string;
};

export type LicensePlan = 'free' | 'pro' | 'enterprise';

export type LicenseFeature =
  | 'obs_control'
  | 'auto_scheduler'
  | 'youtube_integration'
  | 'thumbnail'
  | 'multi_worship'
  | 'cloud_backup';

export interface LicenseStatus {
  plan: LicensePlan;
  features: LicenseFeature[];
  expires_at: string | null;
  days_remaining: number;
  device_id: string;
  grace_period: boolean;
  is_active: boolean;
  dev_mode?: boolean;
}

export type OBSInitialSetupResult = {
  success: boolean;
  scenes_created: string[];
  sources_created: string[];
  warnings: string[];
};

declare global {
  interface Window {
    __resetTour?: () => void;
  }
}

// 서버 파일 목록 API(배경/영상 등)가 반환하는 항목
export type FileItem = { name: string; url: string; size: number };
