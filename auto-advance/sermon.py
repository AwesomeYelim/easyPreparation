"""설교를 들으며 그대로 인용하거나 '몇 장 몇 절'로 부른 성경 구절을 찾는다. 확실할 때만 답한다."""
import collections, difflib, gzip, json, math, os, re, unicodedata
import numpy as np
from ear import MODEL, TOK

NAME = {i: s for s, i in TOK.items()}
han = lambda s: ''.join(c for c in s if '가' <= c <= '힣')
jamo = lambda s: unicodedata.normalize('NFD', s)


def alike(a, b): A, B = Bible.cut(a), Bible.cut(b); return len(A & B) > .5 * min(len(A), len(B)) if A and B else False


class Bible:
    """세 글자 조각마다 그 조각이 든 절. 드문 조각일수록 값이 크다"""
    def __init__(self):
        with gzip.open(os.path.join(MODEL, 'bible.json.gz'), 'rt', encoding='utf-8') as f: d = json.load(f)
        self.name = {int(i): n for i, (n, _) in d['books'].items()}; self.order = {int(i): o for i, (_, o) in d['books'].items()}; self.v = [(b, c, v, han(t)) for b, c, v, t in d['verses']]; self.post = collections.defaultdict(list)
        for i, (_, _, _, h) in enumerate(self.v):
            for g in self.cut(h): self.post[g].append(i)
        self.w = {g: math.log(len(self.v) / len(p)) for g, p in self.post.items()}

    @staticmethod
    def cut(h): return {h[k:k + 3] for k in range(len(h) - 2)}

    def ref(self, i): b, c, v, _ = self.v[i]; return f'{self.name[b]} {c}:{v}'

    def obj(self, i): b, c, v, _ = self.v[i]; return f'{self.name[b]}_{self.order[b]}/{c}:{v}'          # 이지프렙이 구절을 적는 방법

    def find(self, text, top):
        h = han(text); S = collections.Counter()
        for g in self.cut(h):
            for i in self.post.get(g, ()): S[i] += self.w[g]
        return [(s, i) for i, s in S.most_common(top)]


class Sermon:
    """passage: 그날 본문 '누가복음 16:19-31'"""
    NEED, AHEAD, BACK, SAID, NAMED, OWN, MEMORY, GAP = 60., 25., 14., 70., 25., 10., 25., .25
    APART, LAST, BESIDE, PATIENCE, LOOSE, SOME = 35., 90., 12., 4., 40., 25.

    def __init__(self, bible, passage=''):
        self.B = bible; self.book = {n: i for i, n in bible.name.items()}; self.at = {(b, c, v): i for i, (b, c, v, _) in enumerate(bible.v)}; self.chapter = {}
        for i, (b, c, *_) in enumerate(bible.v): self.chapter.setdefault((b, c), []).append(i)
        self.names = [(jamo(n), b) for n, b in self.book.items()]; m = re.match(r'(\S+) (\d+):(\d+)(?:-(?:(\d+):)?(\d+))?', passage); self.mine = set()
        if m and m[1] in self.book:
            a = self.at.get((self.book[m[1]], int(m[2]), int(m[3]))); z = self.at.get((self.book[m[1]], int(m[4] or m[2]), int(m[5] or m[3])), a)
            if a is not None: self.mine = set(range(a, z + 1))
        self.W, self.on, self.refs, self.loose, self.shown, self.wait = [], None, [], [], {}, None; self.last, self.end, self.part = 0, -9., None

    def hear(self, now, when, letters):
        """새로 들린 글자들 → 띄울 절 번호 또는 None. 잠깐 쉰 데까지를 한 마디로 본다"""
        out = None
        for l, t in zip(letters, when):
            l = int(l)
            if l != 0 and l != self.last and not NAME[l].startswith('<|'):
                if self.part and t - self.end > self.GAP: out = self._said() or out
                self.part = self.part or [float(t), '']; self.part[1] += NAME[l].replace('▁', ' ')
            if l != 0: self.end = t
            self.last = l
        if self.part and len(when) and when[-1] - self.end > self.GAP: out = self._said() or out
        return out

    def _said(self): (t, s), self.part = self.part, None; return self._step(t, s.strip()) if s.strip() else None

    def _spoken(self, text):
        """말한 '책 몇 장 (몇 절)'. 긴 책 이름은 한두 소리 틀려도 알아본다"""
        s = re.sub(r'(\d)0 (\d)(?!\d)', r'\1\2', text).replace(' ', ''); out = []
        for m in re.finditer(r'(\d+)[장편](?:(\d+)절)?', s):
            before = jamo(s[max(0, m.start() - 7):m.start()]); fit = lambda n: difflib.SequenceMatcher(None, n[0], before[-len(n[0]):], autojunk=False).ratio(); best = max(self.names, key=lambda n: (fit(n), len(n[0])))
            if fit(best) >= (.8 if len(best[0]) > 9 else 1.) and (best[1], int(m[1])) in self.chapter: out.append((best[1], int(m[1]), int(m[2]) if m[2] else None))
        return out

    def _step(self, t, s):
        B = self.B; self.W = [x for x in self.W if t - x[0] < self.BACK] + [(t, s)]; text = ' '.join(p for _, p in self.W); said = self._spoken(text)
        for r in said:
            if r not in [q for _, q in self.refs]: self.refs.append((t, r))
        for x in {(int(m[1]), int(m[2])) for m in re.finditer(r'(\d+)[장편](\d+)절', re.sub(r'(\d)0 (\d)(?!\d)', r'\1\2', text).replace(' ', ''))} - {(c, v) for _, c, v in said}:
            if x not in [q for _, q in self.loose]: self.loose.append((t, x))
        self.refs, self.loose = ([(u, r) for u, r in z if t - u < self.MEMORY] for z in (self.refs, self.loose)); S = {i: x for x, i in B.find(text, 40)}; add = {i: self.OWN for i in self.mine}
        for _, (b, c, v) in self.refs:
            for i in self.chapter[b, c]: add[i] = max(add.get(i, 0), self.NAMED)
            if v and (b, c, v) in self.at: add[self.at[b, c, v]] = self.SAID
        for _, x in self.loose:                       # 책 이름을 못 들은 '몇 장 몇 절': 본문도 어느 정도 들린 절만
            for i, sc in S.items():
                if sc >= self.SOME and B.v[i][1:3] == x: add[i] = max(add.get(i, 0), self.LOOSE)
        for i, x in add.items():
            if i in S or x == self.SAID: S[i] = S.get(i, 0.) + x
        top = sorted(S.items(), key=lambda x: -x[1])[:8]; wait, self.wait = self.wait, None
        if not top or top[0][1] < self.NEED: return None
        i, sc = top[0]; other = next((x for q, x in top[1:] if abs(q - i) > 1 and not alike(B.v[q][3], B.v[i][3])), 0.)
        if sc - other < self.AHEAD or i == self.on or t - self.shown.get(i, -1e9) < 60: return None
        if self.on is not None and t - self.shown[self.on] < self.LAST and add.get(i, 0) < self.SAID:          # 방금 띄운 절과 같은 이야기(다른 복음서 등)면, 이 절에만 있는 말이 들려야 한다
            a, b = B.cut(B.v[i][3]), B.cut(B.v[self.on][3]); size = lambda g: sum(B.w[x] for x in g)
            if size(B.cut(han(text)) & a - b) < self.APART and size(a & b) > .25 * size(a): return None
        if sc - max((S.get(q, 0.) for q in (i - 1, i + 1) if q != self.on and self.shown.get(q, -1e9) < t - 60), default=0.) < self.BESIDE:          # 옆 절도 비슷하게 맞는다: 갈라 주는 말을 잠깐 기다린다
            self.wait = wait or t
            if t - self.wait < self.PATIENCE: return None
        self.wait = None; self.on = i; self.shown[i] = t; return i
