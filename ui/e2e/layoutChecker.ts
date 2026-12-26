/*
 * 화면이 깨진 곳을 규칙으로 찾는다 — 잘림, 가려짐, 글자 겹침, 세로로 늘어선 글자.
 * page.evaluate 로 브라우저에 그대로 넘기므로 함수 바깥의 것을 쓰지 않는다.
 * 규칙을 고치면 layoutChecker.spec.ts(일부러 깨뜨린 화면)로 여전히 잡는지 확인한다.
 */
type Box = { x0: number; y0: number; x1: number; y1: number };
export type LayoutBreak = { rule: string; text: string; where: string; rect: { x: number; y: number; w: number; h: number } };

export function findLayoutBreaks(): LayoutBreak[] {
  const W = window.innerWidth, H = window.innerHeight;
  const ALL: Box = { x0: -1e6, y0: -1e6, x1: 1e6, y1: 1e6 };
  const found: LayoutBreak[] = [];
  const css = (el: Element) => getComputedStyle(el);
  const boxOf = (el: Element): Box => { const r = el.getBoundingClientRect(); return { x0: r.left, y0: r.top, x1: r.right, y1: r.bottom }; };
  const meet = (a: Box, b: Box): Box => ({ x0: Math.max(a.x0, b.x0), y0: Math.max(a.y0, b.y0), x1: Math.min(a.x1, b.x1), y1: Math.min(a.y1, b.y1) });
  const area = (b: Box) => Math.max(0, b.x1 - b.x0) * Math.max(0, b.y1 - b.y0);
  const describe = (el: Element) => el.tagName.toLowerCase() + (el.getAttribute('class') || '').split(/\s+/).filter(Boolean).slice(0, 4).map((c) => '.' + c).join('');
  const add = (rule: string, text: string, b: Box, where: string) =>
    found.push({ rule, text: text.trim().replace(/\s+/g, ' ').slice(0, 40), where, rect: { x: Math.round(b.x0), y: Math.round(b.y0), w: Math.round(b.x1 - b.x0), h: Math.round(b.y1 - b.y0) } });

  // 크기와 스타일로 보아 그려지는 것인가. 창 밖에 있어도 참이다
  const painted = (el: Element) => {
    const r = el.getBoundingClientRect();
    if (r.width < 2 || r.height < 2 || css(el).visibility === 'hidden') return false;
    for (let p: Element | null = el; p; p = p.parentElement) if (parseFloat(css(p).opacity) <= 0.05) return false;
    return true;
  };

  // 조상이 가리는 범위를 둘로 나눈다: 스크롤하면 보이는 것(scroll)과 볼 방법이 없는 것(hard, 창 가장자리 포함).
  // fixed 는 조상이 자르지 못하고, absolute 는 기준이 되는 조상부터 자른다
  const clips = (el: Element, withSelf: boolean) => {
    let scroll = ALL, hard: Box = { x0: 0, y0: 0, x1: W, y1: H }, collapsed = false;
    const cut = (p: Element) => {
      const s = css(p);
      if (s.overflowX === 'visible' && s.overflowY === 'visible') return;
      const b = boxOf(p);
      if (b.x1 - b.x0 < 2 || b.y1 - b.y0 < 2) collapsed = true;
      const bx = { ...ALL, x0: b.x0, x1: b.x1 }, by = { ...ALL, y0: b.y0, y1: b.y1 };
      if (/(auto|scroll)/.test(s.overflowX) && p.scrollWidth > p.clientWidth + 1) scroll = meet(scroll, bx); else hard = meet(hard, bx);
      if (/(auto|scroll)/.test(s.overflowY) && p.scrollHeight > p.clientHeight + 1) scroll = meet(scroll, by); else hard = meet(hard, by);
    };
    if (withSelf) cut(el);
    let pos = css(el).position;
    for (let p = el.parentElement; p && p !== document.body && p !== document.documentElement; p = p.parentElement) {
      if (pos === 'fixed') break;
      const s = css(p);
      if (pos === 'absolute' && s.position === 'static' && s.transform === 'none') continue;
      cut(p);
      pos = s.position;
    }
    return { scroll, hard, collapsed };
  };

  // 지금 스크롤 위치에서 보여야 할 것 중 실제로 보이는 비율. 스크롤로 넘어가 있거나 접힌 것은 null
  const shown = (el: Element) => {
    const c = clips(el, false), b = boxOf(el);
    const inScroll = meet(b, c.scroll), box = meet(inScroll, c.hard);
    if (c.collapsed || area(inScroll) / area(b) < 0.6) return null;
    return { ratio: area(box) / area(inScroll), box };
  };

  // 닫혀서 창 밖에 통째로 나가 있는 서랍(옆 메뉴) 안의 것은 고장이 아니다
  const inClosedDrawer = (el: Element) => {
    for (let p = el.parentElement; p && p !== document.body; p = p.parentElement) {
      const b = boxOf(p);
      if (css(p).position === 'fixed' && (b.x0 >= W || b.x1 <= 0 || b.y0 >= H || b.y1 <= 0)) return true;
    }
    return false;
  };

  if (document.documentElement.scrollWidth > W + 1) add('창보다 넓음', `문서 폭 ${document.documentElement.scrollWidth}`, { x0: 0, y0: 0, x1: W, y1: H }, 'html');

  // 1. 글자가 자기 칸에 맞는가
  const NOT_TEXT = /^(SCRIPT|STYLE|OPTION|NOSCRIPT)$/;
  for (const el of Array.from(document.querySelectorAll('body *'))) {
    const nodes = Array.from(el.childNodes).filter((n) => n.nodeType === 3 && n.textContent!.trim());
    if (!nodes.length || NOT_TEXT.test(el.tagName) || !painted(el)) continue;
    const v = shown(el);
    if (!v || v.ratio < 0.05) continue;
    const text = nodes.map((n) => n.textContent!.trim()).join(' ');
    const rows = new Set<number>();
    for (const n of nodes) {
      const range = document.createRange();
      range.selectNodeContents(n);
      for (const r of Array.from(range.getClientRects())) if (r.width > 1) rows.add(Math.round(r.top));
    }
    if (text.length >= 6 && rows.size >= 4 && text.length / rows.size <= 2.5) add('세로로 늘어섬', text, v.box, `${describe(el)} ${rows.size}줄`);
    const s = css(el);
    if (s.display === 'inline') continue;
    const overX = el.scrollWidth - el.clientWidth, overY = el.scrollHeight - el.clientHeight;
    const hides = (o: string) => /(hidden|clip)/.test(o);
    // 줄임표(…)로 줄인 것과 줄 수를 정해 둔 것은 의도한 것으로 본다
    if (overX > 2 && hides(s.overflowX) && s.textOverflow !== 'ellipsis') add('옆이 잘림', text, v.box, `${describe(el)} ${overX}px`);
    if (overX > 2 && s.overflowX === 'visible') add('칸 밖으로 나감', text, v.box, `${describe(el)} ${overX}px`);
    if (overY > 3 && hides(s.overflowY) && s.webkitLineClamp === 'none') add('위아래가 잘림', text, v.box, `${describe(el)} ${overY}px`);
  }

  // 2. 옆으로 밀어야 보이는 칸이 생겼는가 (일부러 overflow-x-auto 로 둔 칸은 뺀다)
  for (const el of Array.from(document.querySelectorAll('body *'))) {
    const s = css(el);
    if (!/(auto|scroll)/.test(s.overflowX) || !/(auto|scroll)/.test(s.overflowY) || el.scrollWidth <= el.clientWidth + 2) continue;
    if (/overflow-(x-)?auto/.test(el.getAttribute('class') || '') || /^(TEXTAREA|SELECT)$/.test(el.tagName) || !painted(el)) continue;
    const v = shown(el);
    if (v && v.ratio >= 0.05) add('옆으로 밀어야 보임', '', v.box, `${describe(el)} ${el.scrollWidth - el.clientWidth}px`);
  }

  // 3. 누를 수 있는 것이 창 밖으로 나갔거나, 잘렸거나, 다른 것에 가려졌는가
  for (const el of Array.from(document.querySelectorAll('button, a[href], input, select, textarea, [role="button"]'))) {
    if (!painted(el)) continue;
    const v = shown(el);
    if (!v) continue;
    const label = (el as HTMLElement).innerText || (el as HTMLInputElement).value || el.getAttribute('title') || el.getAttribute('aria-label') || '';
    if (v.ratio < 0.9) {
      if (!inClosedDrawer(el)) add('버튼이 잘림', label, boxOf(el), `${describe(el)} ${Math.round(v.ratio * 100)}% 보임`);
      continue;
    }
    const top = document.elementFromPoint((v.box.x0 + v.box.x1) / 2, (v.box.y0 + v.box.y1) / 2);
    if (top && !el.contains(top) && !top.contains(el)) add('버튼이 가려짐', label, v.box, `${describe(el)} ← ${describe(top)}`);
  }

  // 4. 글자끼리 겹치는가 — 둘 사이에 불투명한 바탕이 있으면 아래 글자는 가려진 것이라 겹침이 아니다
  const lines: { el: Element; b: Box; text: string }[] = [];
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const node = walker.currentNode, el = node.parentElement;
    if (!node.textContent!.trim() || !el || NOT_TEXT.test(el.tagName) || !painted(el)) continue;
    const c = clips(el, true);
    if (c.collapsed) continue;
    const range = document.createRange();
    range.selectNodeContents(node);
    for (const r of Array.from(range.getClientRects())) {
      const b = meet(meet({ x0: r.left, y0: r.top, x1: r.right, y1: r.bottom }, c.scroll), c.hard);
      if (b.x1 - b.x0 >= 4 && b.y1 - b.y0 >= 6) lines.push({ el, b, text: node.textContent!.trim().slice(0, 18) });
    }
  }
  const opaque = (el: Element) => {
    const s = css(el), rgba = s.backgroundColor.match(/[\d.]+/g) || [];
    return s.backgroundImage !== 'none' || rgba.length === 3 || parseFloat(rgba[3]) > 0.9;
  };
  const seen = new Set<string>();
  lines.forEach((p, i) => lines.slice(i + 1).forEach((q) => {
    if (p.el.contains(q.el) || q.el.contains(p.el)) return;
    const m = meet(p.b, q.b);
    if (m.x1 - m.x0 < 4 || m.y1 - m.y0 < 0.35 * Math.min(p.b.y1 - p.b.y0, q.b.y1 - q.b.y0)) return;
    const stack = document.elementsFromPoint((m.x0 + m.x1) / 2, (m.y0 + m.y1) / 2);
    const ip = stack.indexOf(p.el), iq = stack.indexOf(q.el), key = `${p.text} ↔ ${q.text}`;
    if (ip < 0 || iq < 0 || seen.has(key) || stack.slice(Math.min(ip, iq), Math.max(ip, iq)).some(opaque)) return;
    seen.add(key);
    add('글자 겹침', key, m, `${describe(p.el)} ↔ ${describe(q.el)}`);
  }));

  return found;
}
