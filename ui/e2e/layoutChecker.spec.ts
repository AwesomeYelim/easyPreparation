import { expect, test } from '@playwright/test';
import { findLayoutBreaks } from './layoutChecker';
import { openScreen } from './layoutData';

/*
 * 화면 검사 자체를 시험한다 — 주보 화면을 브라우저 안에서만 일부러 깨뜨리고, 검사가 그것을 잡는지 본다
 * 검사 결과가 "깨진 곳 없음"일 때 믿어도 되는 근거다. 규칙(layoutChecker.ts)을 고치면 여기도 통과해야 한다
 */
test.describe.configure({ mode: 'parallel' });
test.use({ viewport: { width: 1366, height: 768 } });

// [고장, 잡아야 할 규칙, 깨뜨릴 요소, 그 요소의 글자, 깨뜨리는 CSS]
const DEFECTS: [string, string, string, RegExp, string][] = [
  ['제목이 옆에서 잘림', '옆이 잘림', 'h1, h2', /Worship Sequence/, 'display:block; width:90px; overflow:hidden; white-space:nowrap'],
  ['글자가 위아래로 잘림', '위아래가 잘림', 'span, div, p', /^Display 화면 실시간 미리보기$/, 'display:block; height:7px; overflow:hidden'],
  ['버튼 글자가 칸 밖으로 나감', '칸 밖으로 나감', 'button', /PDF 다운로드/, 'width:60px; min-width:0; white-space:nowrap; padding:0'],
  ['글이 한 글자씩 세로로', '세로로 늘어섬', 'span, div, p', /^Display 화면 실시간 미리보기$/, 'display:block; width:14px; word-break:break-all'],
  ['글자끼리 겹침', '글자 겹침', 'span, div, p', /^· Pro Console$/, 'position:relative; left:-70px'],
  ['제목이 버튼 위로 내려옴', '버튼이 가려짐', 'h1, h2', /Worship Sequence/, 'position:relative; top:42px'],
  ['다른 것이 버튼을 덮음', '버튼이 가려짐', 'h1, h2', /Worship Sequence/, 'position:fixed; inset:0; background:#555; z-index:99999'],
  ['버튼이 창 밖으로 조금 나감', '버튼이 잘림', 'button', /프로젝터에 보내기/, 'position:fixed; top:300px; width:160px; left:calc(100vw - 130px)'],
  ['버튼이 창 밖으로 많이 나감', '버튼이 잘림', 'button', /프로젝터에 보내기/, 'position:fixed; top:300px; width:160px; left:calc(100vw - 40px)'],
  ['버튼이 창 밖으로 다 나감', '버튼이 잘림', 'button', /프로젝터에 보내기/, 'position:fixed; top:300px; width:160px; left:calc(100vw + 60px)'],
  ['페이지가 옆으로 넘침', '창보다 넓음', 'body', /./, 'max-width:none; width:calc(100vw + 300px)'],
  ['목록 줄이 칸보다 넓음', '옆으로 밀어야 보임', '[data-testid=seq-item]', /신앙고백/, 'width:140%'],
];

for (const [name, rule, selector, text, css] of DEFECTS) {
  test(`${name} → ${rule}`, async ({ page }) => {
    await openScreen(page, '/bulletin/');
    expect(await page.evaluate(findLayoutBreaks)).toEqual([]);
    await page.locator(selector).filter({ hasText: text }).last().evaluate((el) => el.setAttribute('data-broken', ''));
    await page.addStyleTag({ content: `[data-broken] { ${css.replace(/;|$/g, ' !important;')} }` });
    const rules = (await page.evaluate(findLayoutBreaks)).map((f) => f.rule);
    expect(rules).toContain(rule);
  });
}
