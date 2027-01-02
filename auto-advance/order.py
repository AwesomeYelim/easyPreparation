"""예배 순서를 듣고 따라간다: 찬송가·교독문·신앙고백·성경 본문은 부르거나 읽는 데에 맞춰 쪽을 넘기고, 그 순서가 끝났거나 다음 순서를 부르는 말이 들리면 다음 항목으로 간다.
한 번에 한 항목만, 앞으로만 간다. 모르는 항목에서는 가만히 있는다. 규칙은 지난 예배를 보고 정했다."""
import json, os, re
import numpy as np
from ear import MODEL, TOK
from turner import Turner, han, lines

NAME = {i: s for s, i in TOK.items()}
with open(os.path.join(MODEL, 'readings.json'), encoding='utf-8') as f: READINGS = json.load(f)


def kind(item):
    t = (item.get('title') or '').replace(' ', ''); info = item.get('info') or ''
    if info == 'lyrics_display': return 'songs'
    if t in ('찬송', '헌금봉헌'): return 'hymn'
    if t == '성시교독': return 'responsive'
    if t == '신앙고백': return 'creed'
    if t == '주기도문': return 'creed'
    if t in ('말씀', '설교'): return 'sermon'
    if t == '축도': return 'blessing'
    if t == '교회소식' or info == 'notice': return 'news'
    if t == '찬양': return 'choir'
    if t == '전주': return 'prelude'
    if info.startswith('b_') and item.get('contents'): return 'reading'
    if t == '내주기도' or '안내' in t: return 'end'
    return 'prayer' if '기도' in t else 'other'


def pages(item):
    """쪽마다 부르거나 읽는 글. 표지와 글을 모르는 쪽은 빈 글. 이지프렙 프로젝터 화면(display.html)이 나누는 방법과 같다"""
    k = kind(item); cut = lambda text, n: (lambda l: ['\n'.join(l[i:i + n]) for i in range(0, len(l), n)])([x for x in text.split('\n') if x.strip()])
    if k == 'reading': return ([''] if item['title'] == '성경봉독' else []) + cut(item['contents'], 3)
    if k == 'creed': return cut(item.get('contents') or '', 10)
    if k == 'responsive': p = READINGS.get(number(item), {}).get('pages', []); return p if len(p) == len(item.get('images') or []) else []
    if k != 'hymn' or not item.get('images'): return []
    out, words = [''], item.get('lyricsMap') or []
    for i in range(len(item['images'])):
        l = [x for x in (words[i] if i < len(words) else '').split('\n') if x.strip()]; c = ['\n'.join(l[j:j + 2]) for j in range(0, len(l), 2)] if len(l) > 2 else ['\n'.join(l)]
        if len(c) > 1 and '\n' not in c[-1]: last = c.pop(); c[-1] += '\n' + last
        out += c
    return out


def number(item): m = re.match(r'\D*(\d+)', item.get('obj') or ''); return m[1] if m else ''


class Text(Turner):
    def sure(self): top0, words0 = self.hist[0]; n = self.words - words0; return n >= 8 and (self.top - top0) / n > -1.5 and self.P.max() > .6


class Hymn(Text):
    """찬송가 쪽은 절과 후렴이 부르는 차례대로 놓여 있어 거의 앞으로만 간다"""
    AGAIN, WENT, TARGET, SEEN, NEW = 4., 4., 4., 5., 4.
    FIRST, ONCE, JUMPED, STAY = .95, .95, .9, .1


class Reading(Text):
    """읽는 글은 차례대로만 간다"""
    AGAIN, WENT, TARGET, SEEN, NEW = 7., 7., 7., 7., 5.
    FIRST, ONCE, JUMPED, STAY, AHEAD, HOLD = 1., 1., 1., 0., 1.2, 1.2


class Order:
    END = re.compile(r'이름으로(.{0,18}?(기도|기원|봉헌|축원|아멘)|.{0,8}?(드리|드립|감사합|감사드|감사하옵))'); BLESS = re.compile(r'있을지어다|있으실지어다|있을찌어다|(축원|축복)하(옵|노|며)|영(원|어|호원)토[록로]?함께')
    CUE = dict(responsive=r'교독|교동|독은|효독|식의독', creed=r'사도신경|신앙고백|전능하신아버지|천지의?창조', reading=r'말씀은.{0,14}\d장|\d장\d+절|봉독하', choir=r'성가대|선가대|성가되|선가되|알렐리아성|할렐\S{1,3}성가', prayer=r'기도하겠|기도드리겠|기도합시다|기하겠|기도하시겠|기하?도?하?는시간|듣기전에|다같이기도|함께기도', sermon=r'말씀을?전하|말씀을?전합', news=r'교회소식|교회광고|소식(알려|간단|들려|전해|보시|을알)', blessing=r'예수.{0,10}은혜와|은혜와.{0,12}하나님|이제는.{0,10}(우리|예수)')
    SERMON = re.compile(r'(축원|축복|아멘|할렐루야|바랍니다).{0,16}(기도하|기도합|기하겠|기도드)'); LASTHYMN = re.compile(r'다같이.{0,4}일어나|축도하|예배.{0,8}마치|주의?기도[문송]')
    PACE = .16                                                  # 회중이 한 글자 읽는 초: 회중 소리는 마이크에 잘 안 잡혀서 남은 글자 수로 끝날 때를 셈한다
    SOON, LATE = 2.4, 12.                                      # 끝난 뒤 다음 말이 없어도 넘어가는 초(읽기·기도), 찬송에서 기다리는 초

    def __init__(self): self.at = None; self.text = []; self.last = 0; self.n = 0

    def enter(self, t, items, idx, sub=0):
        """지금 항목이 바뀌었다(누가 바꿨든)"""
        self.at, self.since, self.item, self.kind = idx, t, items[idx], kind(items[idx]); self.aim(items, idx)
        p = pages(self.item); self.place = [i for i, x in enumerate(p) if lines(x)]; self.sub = sub; self.done = None; self.music = self.speech = self.sang = 0
        self.f = (Hymn if self.kind == 'hymn' else Reading)([lines(p[i]) for i in self.place]) if len(self.place) else None; self.up = False; self.far = (-1, t)
        if sub: self.turned(t, sub)

    def aim(self, items, idx):
        """다음 항목과, 그것을 부르는 말. 순서에 항목이 끼거나 빠지면 다시 부른다. 말씀 구절로 잠깐 끼운 항목은 없는 것으로 친다"""
        rest = [i for i in range(idx + 1, len(items)) if not items[i].get('hidden') and not items[i].get('auto')]; self.at = idx; self.next = rest[0] if rest else None; self.then = kind(items[self.next]) if rest else None; self.want = number(items[self.next]) if self.then == 'hymn' else ''
        self.over = (rest[1], number(items[rest[1]])) if self.then == 'prayer' and len(rest) > 1 and kind(items[rest[1]]) == 'hymn' else None          # 설교 끝 기도를 못 알아챘어도 다음 찬송 번호를 들으면 따라간다
        self.near = self._opening(items[self.next]) if rest else set()

    def turned(self, t, sub):
        """사람이 쪽을 넘겼다"""
        self.sub = sub; self.done = None; before = [n for n, i in enumerate(self.place) if i <= sub]
        if self.f and before: self.up = self.f.begun = True; self.f.move(t, before[-1]); self.far = (-1, t)

    def _opening(self, item):
        """다음 항목의 첫머리 글: 세 글자 조각"""
        h = han(next((x for x in pages(item) if lines(x)), ''))[:40] if kind(item) in ('reading', 'creed') else ''; return {h[i:i + 3] for i in range(len(h) - 2)}

    @staticmethod
    def _hymn(want, s):
        """'635장'은 '35장', '104장'은 '백4장', '304장'은 '34장'으로 들리기도 한다"""
        s = re.sub(r'(\d?)백(\d{0,2})장', lambda m: f'{m[1] or 1}{int(m[2] or 0):02d}장', s)
        return any(len(m) > 1 and (want.endswith(m) or m.endswith(want)) or m == want for m in re.findall(r'(\d+)장', s)) or bool(re.search(f'송가?{want.replace("0", "")}장', s))

    def _said(self, t, sec): return ''.join(s for u, s in self.text if u > t - sec)

    def _called(self, t):
        """다음 항목을 부르는 말이 방금 들렸나"""
        s = self._said(t, min(9., t - self.since))
        if self.near: h = han(self._said(t, min(7., t - self.since))); return sum(h[i:i + 3] in self.near for i in range(len(h) - 2)) >= 4
        if self.want: return self._hymn(self.want, s)
        return bool(self.then in self.CUE and re.search(self.CUE[self.then], s))

    def hear(self, now, when, letters, rows, talk, song):
        """('page', 쪽) | ('next', 항목) | None"""
        for l, t in zip(letters, when):
            l = int(l)
            if l and l != self.last and not NAME[l].startswith('<|'): self.text.append((float(t), NAME[l].replace('▁', '')))
            self.last = l
        self.text = [x for x in self.text if now - x[0] < 30]
        if self.at is None or self.next is None and not self.f: return None
        self.speech = self.speech + 1 if talk > -1. else 0; self.music = self.music + 1 if talk < -1. else 0; self.sang += talk < -1.; age = now - self.since; k = self.kind; read = k != 'hymn'
        if self.f and len(rows):
            j = self.f.step(now, rows, -9. if read else talk, 9. if read else song); q = int(self.f.V.argmax()); l = int(self.f.ln[q])
            if not self.f.begun and self.f.sure(): self.f.begun = True; self.f.move(now, int(self.f.P.argmax())) if self.f.P.argmax() != self.f.cur else None          # 첫 줄을 못 들었어도 부르는 데부터 따라간다
            if not self.up and (self.f.begun if read else self.music >= 5 and age > 3): self.up = self.f.begun = True; self.sub = self.place[self.f.cur]; return 'page', self.sub
            if j is not None and self.up: self.sub = self.place[j]; return 'page', self.sub
            if k == 'responsive' and self.up:
                f = self.f; c = f.cur; here = int(f.owner[l]) == c; self.far = (q, now) if here and q > self.far[0] else self.far; end = int(f.end[f.last[c]])
                if self.far[0] >= f.start[f.first[c]] + 4 and now - self.far[1] > (end - self.far[0] - (f.last[c] - f.ln[self.far[0]])) * self.PACE:
                    if c + 1 < f.n: f.move(now, c + 1); self.far = (-1, now); self.sub = self.place[c + 1]; return 'page', self.sub
                    self.done = self.done or now
            if self.f.begun and l == self.f.L - 1 and self.f.rest[q] <= 2 and self.f.cur == self.f.n - 1: self.done = self.done or now
            elif self.done and read is False and now - self.done < 3: self.done = None
        if self.next is None or self.then == 'end' and k not in ('blessing',): return None
        if k == 'prayer' and not self.done and age > 8 and self.END.search(self._said(now, min(12., age))): self.done = now
        if k == 'blessing' and age > 15 and self.BLESS.search(self._said(now, 8.)): return self._go()
        called = self._called(now)
        if k == 'hymn': last = self.f and self.f.cur >= self.f.n - 1; return self._go() if self.done and (self.speech >= 2 or called or now - self.done > self.LATE) or last and called and age > 8 or age > 45 and self.speech >= 2 and (called or last and self.speech >= 4) or self.sang > max(60, .4 * len(self.f.V) if self.f else 0) and self.speech >= 10 else None          # 말소리 판정은 8초 창이라 7초쯤 늦다: 부르는 말이 또렷하면 기다리지 않는다. 조용해졌어도 글자 수에 견줘 너무 짧게 불렀으면 간주나 작은 소리다(찬송 48번에서 가장 빠른 것이 글자당 0.37초, 여기는 0.24초)
        if k in ('reading', 'creed', 'responsive'): return self._go() if self.done and now - self.done > (1. if self.then == 'creed' else self.SOON) or called and age > 12 else None
        if k == 'prayer': return self._go() if self.done and (now - self.done > self.SOON or '아멘' in self._said(now, now - self.done + 1.5)) or called and age > 20 and self.then in ('hymn', 'news', 'responsive', 'reading') else None
        if k == 'sermon': return ('next', self.over[0]) if age > 600 and self.over and self._hymn(self.over[1], self._said(now, 6.)) and '찬' in self._said(now, 12.) else self._go() if age > 600 and self.speech >= 1 and self.SERMON.search(self._said(now, 9.)) else None
        if k == 'news' and self.then == 'hymn' and age > 20 and self.LASTHYMN.search(self._said(now, 6.)): return self._go()
        if k in ('choir', 'news', 'prelude', 'other'): return self._go() if called and age > (20 if k == 'choir' else 5) and (self.speech >= 1 or self.near) else None
        return None

    def _go(self): return 'next', self.next
