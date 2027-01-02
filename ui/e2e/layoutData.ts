import { expect, Page } from '@playwright/test';
import fs from 'fs';
import path from 'path';

/*
 * 화면 검사용 자료 — 실제 교회 자료를 쓰지 않는다.
 * Go 서버로 가는 요청과 WebSocket 은 여기서 모두 대신 답한다. 앱이 떠 있어도 읽거나 고치지 않는다.
 */
const many = <T>(n: number, make: (i: number) => T) => Array.from({ length: n }, (_, i) => make(i + 1));

const defaultOrder = path.join(__dirname, '../../internal/embedded/data/defaults/main_worship.json');
const order = JSON.parse(fs.readFileSync(defaultOrder, 'utf8'))
  .map((item: { obj: string }) => (item.obj === '-' ? { ...item, obj: '조금 길게 적은 시험용 내용' } : item));

const RESPONSES: Record<string, unknown> = {
  '/api/setup/status': { needsSetup: false, church: { id: 1, name: '시험교회', englishName: 'Test Church', email: 'test@example.com' } },
  '/api/license': { plan: 'pro', is_active: true, features: ['obs_control', 'auto_scheduler', 'youtube_integration', 'thumbnail', 'multi_worship', 'cloud_backup'] }, // 운영 빌드는 features 가 없으면 화면이 뜨지 않는다
  '/api/obs/scene-mapping': { cameraScene: 'camera', displayScene: 'monitor', mapping: { 찬송: 'monitor', 말씀: 'camera' }, presets: {} },
  '/api/worship-order': order,
  '/display/status': {
    items: order, idx: 3, count: order.length, subPageIdx: 0, title: '찬송', timerEnabled: false, scheduleActive: false,
    obs: { connected: false, currentScene: '', cameraScene: 'camera', host: '' }, stream: { active: false, reconnecting: false, timecode: '', bytesSent: 0 },
  },
  '/api/bible/versions': [{ id: 1, code: 'A', name: '시험역본' }, { id: 2, code: 'B', name: '비교역본' }],
  '/api/bible/books': Object.fromEntries(many(66, (i) => [i === 1 ? '창세기' : `시험용 성경 ${i}서`, { index: i, kor: '창', eng: 'Gen', chapters: many(50, () => 31) }])),
  '/api/bible/verses': many(31, (i) => ({ verse: i, text: `시험용 본문 ${i}절입니다. 좁은 칸에서 줄이 넘어가는지 보려고 한 줄보다 길게 적어 둔 글입니다.` })),
  '/api/hymns/search': many(26, (i) => ({
    id: i, number: 100 + i, title: `시험용 찬송가 제목 ${i}`, first_line: '', category: '찬양', hymnbook: 'new', has_pdf: false,
    lyrics: many(4, (v) => `${v}. 시험용 가사 첫 줄입니다\n둘째 줄은 조금 더 길게 적어 둔 시험용 가사입니다`).join('\n\n'),
  })),
  '/api/songs': many(40, (i) => ({
    id: i, title: `시험용 찬양 ${i}`, artist: '시험 작곡가', lyrics: '1절\n가사\n---\n2절', tags: ['경배', '주일'], used_count: i, created_at: '', updated_at: '',
  })),
};

/** 시험용 자료로 화면을 연다 */
export async function openScreen(page: Page, url: string) {
  await page.addInitScript(() => {
    localStorage.setItem('ep_tour_done', '1');
    localStorage.setItem('ep_onboarding_dismissed', 'true');
  });
  await page.clock.setFixedTime(new Date(2026, 11, 25, 9, 0)); // 위 막대의 시계가 전후 비교에 걸리지 않게
  await page.routeWebSocket(/\/ws$/, () => {});
  await page.route(/\/(api|display|submit|submitLyrics|searchLyrics|download)([/?]|$)/, (route) => {
    const pathname = new URL(route.request().url()).pathname.replace(/\/$/, '');
    if (pathname === '/display') return route.fulfill({ contentType: 'text/html', body: '<body style="background:#14304f">' }); // Studio 의 미리보기 칸
    const body = RESPONSES[pathname];
    return route.fulfill({ status: body ? 200 : 404, headers: { 'access-control-allow-origin': '*' }, json: body ?? {} });
  });
  await page.goto(url, { waitUntil: 'networkidle' });
  // 아이콘은 글꼴로 그린다. 못 받으면 아이콘 자리에 영어 이름이 나와 멀쩡한 화면도 깨져 보인다
  const icons = await page.evaluate(async () => {
    await document.fonts.ready;
    // 글꼴이 오기 전에 그려진 선택 상자는 글자가 1픽셀 어긋난 채 남아 전후 비교에 걸린다. 다시 그리게 한다
    document.querySelectorAll('select').forEach((s) => { s.style.display = 'none'; s.getBoundingClientRect(); s.style.display = ''; });
    return Array.from(document.fonts).some((f) => f.family.includes('Material Symbols') && f.status === 'loaded');
  });
  expect(icons, '아이콘 글꼴을 받지 못했다 — 인터넷 연결 확인').toBe(true);
}

/** 순서 패널에 자동 넘김 상태 줄이 뜨게 한다. 패널은 5초마다 상태를 묻는다 */
export async function showAutoStatus(page: Page, auto: { live: boolean; text: string; warn: boolean }) {
  await page.route(/\/display\/status$/, (route) =>
    route.fulfill({ headers: { 'access-control-allow-origin': '*' }, json: { ...(RESPONSES['/display/status'] as object), auto } }));
  await expect(page.getByTestId('auto-status')).toContainText(auto.text, { timeout: 15_000 });
}
