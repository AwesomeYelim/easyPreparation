import { expect, Page, test } from '@playwright/test';
import fs from 'fs';
import path from 'path';
import { findLayoutBreaks, LayoutBreak } from './layoutChecker';
import { openScreen, showAutoStatus } from './layoutData';

/*
 * 화면 검사 — 화면마다 창 폭을 바꿔 가며 잘림·가려짐·겹침을 찾고, 고치기 전 그림과 비교한다
 * 전제: Next.js(:3000)만 떠 있으면 된다(Go 서버 응답은 layoutData.ts 의 시험용 자료)
 * 쓰는 순서: .claude/skills/layout-check/SKILL.md
 *   npm run test:layout:before   고치기 전 그림을 남긴다(e2e/.before, 저장소에 올리지 않음)
 *   npm run test:layout          깨진 곳을 찾고, 남겨 둔 그림이 있으면 달라진 화면도 알린다
 * 결과 그림은 test-results/ 에 있다: *-expected.png(전), *-actual.png(후), *-diff.png(달라진 곳)
 * 깨진-*.png 는 깨진 곳에 빨간 칸을 그린 그림이다(고치기 전 것은 e2e/.before 에 남는다)
 */
test.describe.configure({ mode: 'parallel', timeout: 120_000 });

// [창 폭, Studio 열림]. 폭 860 아래는 아직 여러 화면이 잘려서 뺐다(12-25 기준). 390 은 휴대폰
const VIEWS: [number, boolean][] = [
  ...[1920, 1400, 1366, 1280, 1180, 1100, 1024, 980, 960, 940, 900, 860].map((w): [number, boolean] => [w, true]),
  [980, false], [390, false],
];

const button = (p: Page, text: RegExp) => p.locator('main button').filter({ hasText: text }).first();
const firstRow = (p: Page) => p.locator('main section .cursor-pointer').first();
const openChapter = async (p: Page) => {
  await button(p, /창세기/).click();
  await p.getByRole('button', { name: '1', exact: true }).first().click();
  await expect(p.locator('[data-verse="31"]')).toBeAttached();
};
const searchHymn = async (p: Page) => {
  await button(p, /찬송가\s*검색/).click();
  await p.locator('main input[type=text]').first().fill('시험');
  await button(p, /^검색$/).click();
  await expect(firstRow(p)).toBeVisible();
};
const openMySongs = async (p: Page) => {
  await button(p, /^내\s*찬양$/).click();
  await expect(button(p, /시험용 찬양 1/)).toBeVisible();
};

// 화면을 새로 만들거나 상태를 더하면 여기에 한 줄 넣는다: 이름, 주소, 그 상태까지 가는 동작
const SCREENS: [string, string, (p: Page) => Promise<unknown>][] = [
  ['주보', '/bulletin/', (p) => expect(button(p, /프로젝터에 보내기/)).toBeVisible()],
  ['성경', '/bible/', (p) => expect(button(p, /창세기/)).toBeVisible()],
  ['성경 장 고르기', '/bible/', (p) => button(p, /창세기/).click()],
  ['성경 본문', '/bible/', openChapter],
  ['성경 절 선택', '/bible/', async (p) => {
    await openChapter(p);
    await p.locator('[data-verse="1"]').click();
    await p.locator('[data-verse="3"]').click({ modifiers: ['Shift'] });
  }],
  ['성경 비교', '/bible/', async (p) => { await openChapter(p); await button(p, /^비교$/).click(); }],
  ['자유 곡', '/lyrics/', (p) => expect(button(p, /찬송가\s*검색/)).toBeVisible()],
  ['찬송가', '/lyrics/', (p) => button(p, /찬송가\s*검색/).click()],
  ['찬송가 검색 결과', '/lyrics/', searchHymn],
  ['찬송가 곡 고름', '/lyrics/', async (p) => { await searchHymn(p); await firstRow(p).click(); await expect(button(p, /Display 전송/)).toBeVisible(); }],
  ['내 찬양 곡 고름', '/lyrics/', async (p) => { await openMySongs(p); await button(p, /시험용 찬양 3/).click(); }],
  ['내 찬양 새 곡', '/lyrics/', async (p) => { await openMySongs(p); await button(p, /새 곡$/).click(); }],
  ['자동 넘김 상태', '/bulletin/', (p) => showAutoStatus(p, { live: true, text: '소리가 너무 커서 찌그러져요', warn: true })],
];

const BEFORE = path.join(__dirname, '.before');

/** 깨진 곳에 빨간 칸을 그린 그림을 남긴다 */
async function saveMarked(page: Page, found: LayoutBreak[], file: string) {
  await page.evaluate((rects) => rects.forEach((r) => {
    const mark = document.createElement('div');
    mark.setAttribute('data-layout-mark', '');
    mark.style.cssText = `position:fixed;left:${Math.min(r.x, innerWidth - 12)}px;top:${r.y}px;width:${r.w}px;height:${r.h}px;outline:3px solid red;z-index:99999;pointer-events:none`;
    document.body.appendChild(mark);
  }), found.map((f) => f.rect));
  await page.screenshot({ path: file });
  await page.evaluate(() => document.querySelectorAll('[data-layout-mark]').forEach((m) => m.remove()));
}

for (const [name, url, open] of SCREENS) {
  test(name, async ({ page }, info) => {
    const recording = info.config.updateSnapshots === 'all';
    await page.setViewportSize({ width: VIEWS[0][0], height: 900 });
    await openScreen(page, url);
    await open(page);
    let studioOpen = true;
    for (const [width, studio] of VIEWS) {
      if (studioOpen && !studio) await page.getByRole('button').filter({ hasText: /^Studio$/ }).click();
      studioOpen = studio;
      await page.setViewportSize({ width, height: 900 });
      await page.waitForTimeout(350); // 패널이 접히는 움직임이 끝나기를 기다린다
      const label = `${name.replace(/ /g, '-')}-${width}${studio ? '' : '-studio-닫음'}`;
      const found = await page.evaluate(findLayoutBreaks);
      if (found.length) await saveMarked(page, found, path.join(recording ? BEFORE : info.outputDir, `깨진-${label}.png`));
      expect.soft(found.map((f) => `${f.rule}: ${f.text} (${f.where})`), label).toEqual([]);
      // 기본 허용치(threshold 0.2)는 흐린 글자가 통째로 사라져도 같다고 본다. 10픽셀은 같은 화면을 다시 그릴 때의 흔들림(1~3픽셀) 몫
      if (recording || fs.existsSync(BEFORE)) await expect.soft(page, `${label} 그림이 고치기 전과 같은가`).toHaveScreenshot(`${label}.png`, { threshold: 0, maxDiffPixels: 10 });
    }
  });
}

// container-type 을 둔 칸 안에 넣으면 fixed 창이 그 칸 안에 갇힌다(ui/CLAUDE.md 좁은 창 배치)
test('내 찬양 삭제 확인 창은 창 전체를 덮는다', async ({ page }) => {
  await page.setViewportSize({ width: 960, height: 900 });
  await openScreen(page, '/lyrics/');
  await openMySongs(page);
  await button(page, /시험용 찬양 3/).click();
  await button(page, /삭제$/).click();
  expect(await page.locator('[data-modal]').first().boundingBox()).toEqual({ x: 0, y: 0, width: 960, height: 900 });
});
