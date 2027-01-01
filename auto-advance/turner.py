"""아는 가사 가운데 지금 어디를 부르는지 확률로 셈해 언제 어느 장으로 넘길지 정한다."""
import re
import numpy as np
from ear import COL, TOK

han = lambda s: ''.join(c for c in s if '가' <= c <= '힣')


def lines(text):
    """부르는 줄만: 한글 두 글자 이상, 간주 표시는 뺀다"""
    return [han(p) for p in re.split(r'[/\r\n\v]', text) if len(han(p)) > 1 and '간주' not in p]


def pieces(line):
    """줄을 모델의 글자 조각으로 적는 모든 방법: (시작 글자, 끝 글자, 조각의 열 번호)"""
    return [(p, p + n, COL[TOK[x]]) for p in range(len(line)) for n in range(1, 6) if p + n <= len(line) for x in (line[p:p + n], '▁' + line[p:p + n]) if x in TOK]


class Turner:
    """slides: 장마다 부르는 줄 목록(빈 장 없음), 파일에 있는 순서대로"""
    AGAIN, WENT, TARGET, SEEN, NEW, ON = 1.5, 2., 2., 2.5, 6., 0.        # 장 끝에서 가는 값: 같은 장 다시, 지난번에 간 곳, 전에 뛰어간 적 있는 곳, 부른 적 있는 장, 처음 가는 장, 다음 장
    MIDSRC, MIDHEAD, J = 2., 1.5, 4.                                    # 장 가운데서 떠날 때, 장 가운데 줄로 갈 때, 줄 가운데서 떠날 때 더하는 값
    SKIP, FLOOR, BLANK = 1., 8., 8.
    TAU, SURE, FAR = 1.5, .2, .05                                         # 확률을 얼마나 무르게 볼지, 다른 장이 얼마나 더 그럴듯해야 넘길지, 다음 장이 아니면 더 필요한 만큼
    AHEAD, FIRST, ONCE, JUMPED, STAY = .9, .6, .95, 0., .45               # 앞을 내다보는 초, 다음 장으로 이어질 확률(처음 온 장, 지난번에 이어진 장, 지난번에 뛴 장), 장 끝에 머무는 값어치
    TRUST, HOLD, LOCK, SONG, CLEAR, PLAIN, PACE = -3.9, 1.1, 4., -1., -2.6, .5, .6

    def __init__(self, slides, start=0):
        F, T, K, first, last, ln, size, owner, words = [], [], [], [], [], [], [], [], []; p = 0; self.start, self.end = [], []
        for i, sl in enumerate(slides):
            first.append(len(owner))
            for l in sl:
                for a, b, t in pieces(l): F.append(p + a); T.append(p + b); K.append(t)
                self.start.append(p); self.end.append(p + len(l)); ln += [len(owner)] * (len(l) + 1); size += [len(l) - x for x in range(len(l) + 1)]; p += len(l) + 1; owner.append(i); words.append(l)
            last.append(len(owner) - 1)
        o = np.argsort(T, kind='stable'); self.F, T, self.K = (np.array(x)[o] for x in (F, T, K)); self.into, self.cut = np.unique(T, return_index=True)
        self.start, self.end, self.owner, self.first, self.last, self.ln, self.rest = map(np.array, (self.start, self.end, owner, first, last, ln, size)); self.n, self.L = len(slides), len(owner)
        self.wall = [np.where(self.ln[g:] == self.ln[:-g], 0., 1e4) for g in range(1, 7)]; ids = {w: i for i, w in enumerate(dict.fromkeys(words))}; self.word = np.array([ids[w] for w in words]); self.has = np.zeros((self.n, len(ids)))
        for l, s in enumerate(owner): self.has[s, self.word[l]] = 1
        self.text = np.array([next(j for j in range(self.n) if slides[j] == slides[i]) for i in range(self.n)]); self.islast = np.zeros(self.L, bool); self.islast[self.last] = True; self.head = np.zeros(self.L, bool); self.head[self.first] = True
        self.V = np.full(p, -8.); self.V[self.start[self.first[start]]] = 0.; self.B = self.V.copy(); self.A = np.full(len(F), -1e3); self.cur = self.begin = start; self.begun = False; self.left = -1e9; self.words = 0; self.top = 0.; self.hist, self.trail = [], []
        self.went, self.targets, self.sung, self.came = {}, set(), {start}, None; self._prices()

    def _prices(self):
        k = np.arange(self.n); base = np.array([self.TARGET if self.text[i] in self.targets else self.SEEN if i in self.sung else self.NEW for i in k], float); D = np.tile(base, (self.n, 1)); D[k, k] = self.AGAIN
        for i in k:
            w = self.went.get(self.text[i])
            if w is not None and w != 'on': D[i, self.text == self.text[w]] = min(self.WENT, self.AGAIN if w == i else 9)
        self.D = D[self.owner][:, self.owner] + self.MIDSRC * ~self.islast[:, None] + self.MIDHEAD * ~self.head[None]; self.on = np.where(self.islast[:-1], self.ON, 0.)
        self.D1 = self.D[self.last[self.cur]] + self.J; self.D1[self.first[min(self.cur + 1, self.n - 1)]] = self.J + 1.

    def _frame(self, x):
        V, A = self.V, self.A; self.words += x[0] < -1; prev = self.B.copy(); prev[self.into] = np.maximum(prev[self.into], np.maximum.reduceat(A, self.cut))
        A = self.A = np.maximum(A, V[self.F]) + np.maximum(x[self.K], -self.FLOOR); B = prev + max(x[0], -self.BLANK); V = B.copy(); V[self.into] = np.maximum(V[self.into], np.maximum.reduceat(A, self.cut)); V0 = V.copy()
        for g in range(1, 7): V[g:] = np.maximum(V[g:], V0[:-g] - self.SKIP * g - self.wall[g - 1])      # 못 들은 글자는 건너뛴다
        self.top = float(V.max()); e = V[self.end]; k = np.flatnonzero(e > self.top - 9.); st = self.top - self.D1; st[1:] = np.maximum(st[1:], e[:-1] - self.on)
        if len(k): st = np.maximum(st, (e[k, None] - self.D[k]).max(0))
        V[self.start] = np.maximum(V[self.start], st); self.V, self.B = V, np.maximum(B, V - .01)

    def _chances(self, pace):
        """장마다, 잠시 뒤 부를 줄이 그 장에 있을 확률"""
        w = np.exp((self.V - self.V.max()) / self.TAU); w /= w.sum(); m = np.add.reduceat(w, self.start); z = np.add.reduceat(w * (self.rest * pace <= self.AHEAD), self.start) * self.islast; q = m - z
        for s in np.flatnonzero(z[self.last] > .01):
            x = z[self.last[s]]; k = self.went.get(self.text[s]); on = 0. if s + 1 >= self.n else self.FIRST if k is None else self.ONCE if k == 'on' else self.JUMPED
            if s + 1 < self.n: q[self.first[s + 1]] += on * x
            q[self.last[s]] += (1 - on) * self.STAY * x
        return self.has @ np.bincount(self.word, q, self.has.shape[1])

    def _turn(self, t, j, early=False):
        src = self.cur if self.came is None or j == self.cur + 1 else self.came; self.went[self.text[src]] = 'on' if j == src + 1 else j
        if j != src + 1: self.targets.add(self.text[j])
        self.came = self.cur if early else None; self.sung.add(j); self.cur, self.left = j, t; self._prices()

    def step(self, t, rows, talk, song):
        """새로 들린 부분을 반영한다. 넘겨야 하면 갈 장 번호, 아니면 None"""
        if not len(rows): return None
        if talk < -1.:                                # 말소리가 더 그럴듯하면 듣지 않은 것으로 친다
            for x in rows - rows.max(1, keepdims=True): self._frame(x)
        self.hist = (self.hist + [(self.top, self.words)])[-11:]; top0, words0 = self.hist[0]; heard = self.words - words0; fit = (self.top - top0) / max(1, heard); q = int(self.V.argmax()); c = self.cur
        self.trail = (self.trail + [(t, q)])[-14:]; sung = [x for x in self.trail if self.ln[x[1]] == self.ln[q] and x[1] <= q]; pace = self.PACE
        if len(sung) > 3 and q - sung[0][1] >= 4: pace = float(np.clip((t - sung[0][0]) / (q - sung[0][1]), .25, 1.2))
        P = self.P = self._chances(pace)
        if not self.begun: self.begun = bool(heard >= self.LOCK and fit > -2.2 and P[self.begin] > .3); return None      # 첫 장을 실제로 부르기 전에는 넘기지 않는다
        if t - self.left < self.HOLD or heard < 2 or fit <= self.TRUST: return None
        more = np.full(self.n, self.SURE + self.FAR); more[min(c + 1, self.n - 1)] = self.SURE; more[c] = 0.; j = int((P - more).argmax())
        if j == c or P[j] - P[c] <= more[j] or j == self.came and self.ln[q] == self.last[j] and self.rest[q] <= 2: return None
        if song < self.SONG and (fit <= self.CLEAR or P[j] - P[c] <= self.PLAIN): return None          # 노래가 아닌 것 같다: 가사가 아주 잘 맞을 때만 넘긴다
        self._turn(t, j, j == c + 1 and self.owner[self.ln[q]] == c); return j

    def move(self, t, j):
        """사람이 넘겼다: 그 장의 첫머리에 있는 것으로 믿고 거기서부터 다시 따라간다"""
        self._turn(t, j); self.begin = j; self.V = self.V - 6.; self.B = self.B - 6.; self.A = self.A - 6.; s = self.start[self.first[j]]; self.V[s] = self.B[s] = self.top; self.hist, self.trail = [], []
