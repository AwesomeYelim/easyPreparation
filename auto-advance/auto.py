"""이지프렙 자동 넘김: 폰 리모컨처럼 이지프렙에 접속해 지금 순서를 보고 움직인다. 찬양 가사가 떠 있으면 노래를 들으며 가사를 넘기고, 말씀이 떠 있으면 설교에서 나온 성경 구절을 띄웠다가 되돌리고, 나머지 순서는 찬송·교독문 쪽을 넘기다가 끝나면 다음 순서로 간다. 셋은 따로 켜고 끈다. "기록만"이면 이지프렙 화면은 건드리지 않고, 들은 소리와 넘겼을 자리만 적는다."""
import ctypes, json, os, sys, threading, time, traceback, urllib.request
import numpy as np
from ear import Ear, Stream, HOP, RATE
from order import NAME, Order
from record import HOME, Record
from sermon import Bible, Sermon
from turner import Turner, han, lines


class Remote:
    """이지프렙과 주고받는 일은 따로 돈다. 앱이 늦게 답해도 듣기를 막지 않는다."""
    real = say = None                                  # 이지프렙이 마지막으로 답한 그대로, 순서 패널에 보일 상태 한 줄
    def __init__(self, url, every=.25):
        self.url, self.every, self.state, self.error, self.todo, self.stop = url.rstrip('/'), every, None, '', None, False; self.sent = 0.; self.wake = threading.Event(); threading.Thread(target=self._run, daemon=True).start()

    def _ask(self, path, body=None):
        with urllib.request.urlopen(urllib.request.Request(self.url + path, json.dumps(body).encode() if body else None, {'Content-Type': 'application/json'}), timeout=2) as r: d = json.load(r)
        if body is None: self.real = d
        return d

    def _run(self):
        good = said = 0.
        while not self.stop:
            try:
                if self.todo: f, self.todo = self.todo, None; f(); self.sent = time.monotonic()
                d = self._ask('/display/status'); self.state = (d['items'] or [], d['idx'], d['subPageIdx'], time.monotonic()); self.error = ''; good = time.monotonic()
                if self.say and good - said > 2: said = good; self._tell()
            except (OSError, ValueError, KeyError) as e:
                self.error = str(e)
                if time.monotonic() - good > 5: self.state = None
            self.wake.wait(self.every); self.wake.clear()

    def _tell(self):
        """순서 패널에 보일 상태만 알린다. 화면은 움직이지 않고, 이것을 모르는 이지프렙이면 그냥 넘어간다"""
        try: Remote._ask(self, '/display/auto-status', self.say)
        except (OSError, ValueError): pass

    def _do(self, f): self.todo = f; self.sent = time.monotonic(); self.wake.set()

    def jump(self, place): self._do(lambda: self._ask('/display/jump', dict(index=place[0], subPageIdx=place[1])))

    def _sermon(self):
        """(말씀 항목의 자리, 순서, 지금 자리). 지금 말씀이나 여기서 띄운 구절이 떠 있지 않으면 None"""
        d = self._ask('/display/status'); items, i = d['items'] or [], d['idx']
        while 0 <= i < len(items) and items[i].get('auto'): i -= 1
        return (i, items, d['idx']) if 0 <= i < len(items) and sermon(items[i]) else None

    def _clear(self, keep=-1):
        """띄웠던 구절을 순서에서 뺀다. 지금 떠 있는 항목은 건드리지 않는다"""
        d = self._ask('/display/status')
        for i in reversed(range(len(d['items'] or []))):
            if d['items'][i].get('auto') and i not in (keep, d['idx']): self._ask('/display/remove', dict(index=i))

    def verse(self, obj):
        def f():
            if not (s := self._sermon()): return                                # 그사이 사람이 다른 순서로 갔다
            self._ask('/display/append', dict(items=[dict(title='성경', info='b_edit', obj=obj, auto=True)], source='bible', afterIdx=s[0])); self._ask('/display/jump', dict(index=s[0] + 1, subPageIdx=0)); self._clear(s[0] + 1)
        self._do(f)

    def back(self):
        def f():
            s = self._sermon()
            if s and s[2] != s[0]: self._ask('/display/jump', dict(index=s[0], subPageIdx=0))
            self._clear()
        self._do(f)


class Watch(Remote):
    """기록만: 이지프렙에는 묻기와 상태 알리기만 하고 화면을 움직이는 것은 보내지 않는다. 보낸 셈 친 결과는 혼자 들고 있다가, 사람이 화면을 움직이면 버리고 그 자리를 따른다"""
    mine = None

    def _ask(self, path, body=None):
        if body is None:
            at = lambda d: d and (d['idx'], d['subPageIdx'], d['items']); was = at(self.real); d = super()._ask(path)
            if at(d) != was: self.mine = d
            return self.mine
        m, k = self.mine, body.get('index'); items = m['items'] or []
        if path == '/display/jump': self.mine = dict(m, idx=k, subPageIdx=body['subPageIdx'])
        elif path == '/display/append': k = body['afterIdx'] + 1; self.mine = dict(m, items=items[:k] + body['items'] + items[k:])
        elif path == '/display/remove': self.mine = dict(m, items=items[:k] + items[k + 1:], idx=m['idx'] - (k < m['idx']))


sermon = lambda item: (item.get('title') or '').strip() in ('말씀', '설교', '말씀선포')


def praise(items, idx):
    """지금 떠 있는 찬양과 바로 이어진 찬양들의 가사 쪽: [(항목, 쪽, 글자)]. 지금 항목이 찬양 가사가 아니면 빈 목록"""
    song = lambda i: items[i].get('info') == 'lyrics_display'; shown = [i for i in range(len(items)) if not items[i].get('hidden')]
    if idx not in shown or not song(idx): return []
    a = b = shown.index(idx)
    while a and song(shown[a - 1]): a -= 1
    while b + 1 < len(shown) and song(shown[b + 1]): b += 1
    return [(i, p, x) for i in shown[a:b + 1] for p, x in enumerate(items[i].get('pages') or []) if lines(x)]


class Auto:
    """tick() 을 되풀이해 부른다. 이지프렙에서 사람이 넘기면(PC·폰 모두) 그 자리를 따르고, 몇 초 쉰 뒤 거기서부터 다시 듣는다."""
    REST, STAY = 3., 25.                              # 사람이 넘긴 뒤 쉬는 초, 구절을 띄워 두는 초
    LONG, FEW, LOUD = 60., 15, -12.                   # 노래 1분에 들린 글자가 이보다 적으면 못 듣는 것(지난 예배는 보통 50~118자, 찌그러진 두 번은 0자), 그때 이보다 크면(dB) 찌그러진 것
    def __init__(self, ear, sound, remote, record, use=('songs', 'order', 'sermon')):
        self.sound, self.remote, self.rec = sound, remote, record; self.stream = Stream(ear); self.f = None; self.texts = []; self.places = []; self.level = 0.; self.heard = time.monotonic(); self.turned = self.person = 0; self.off = 0; self.looked = 0.; self.bible = Bible(); self.word = None; self.until = None; self.verses = 0; self.showing = ''; self.use = use; self.order = Order(); self.shape = None; self.sending = False; self.moved = self.away = 0; self.shown = self.listed = None; self.lost = False; self.minute = []; self.deaf = ''

    def _real(self, t):
        """화면에 실제로 떠 있던 자리와 순서를 적는다. 이것과 소리만 있으면 나중에 같은 예배를 다시 돌려 볼 수 있다"""
        d = self.remote.real
        if d['items'] != self.listed: self.listed = d['items']; self.rec.note(t, 'order', items=self.listed)
        if (at := (d['idx'], d['subPageIdx'])) != self.shown: self.shown = at; self.rec.note(t, 'shown', idx=at[0], page=at[1])

    def _look(self, t):
        s = self.remote.state
        if not s: self.f, self.places, self.texts = None, [], []; return
        items, idx, sub, when = s
        if when == self.looked: return
        self.looked = when; self._real(t); self._preach(t, items, idx) if 'sermon' in self.use else None; self._follow(t, items, idx, sub, when) if 'order' in self.use else None; self.places = praise(items, idx) if 'songs' in self.use else []; texts = [x for _, _, x in self.places]; here = next((k for k, (i, p, _) in enumerate(self.places) if (i, p) == (idx, sub)), None)
        if texts != self.texts: self.texts, self.f = texts, None; self.rec.note(t, 'slides', texts=texts)
        if here is None: return
        if self.f is None: self.f = Turner([lines(x) for x in texts], here) if len(texts) > 1 else None; self.off = 0; self.rec.note(t, 'start', slide=here + 1); return
        self.off = self.off + 1 if here != self.f.cur and when - self.remote.sent > .8 and not self.remote.todo else 0          # 방금 보낸 것이 아직 화면에 안 닿은 동안은 기다린다
        if self.off >= 2: self.f.move(self.stream.last + self.REST - self.f.HOLD, here); self.off = 0; self.person += 1; self.rec.note(t, 'person', slide=here + 1)

    def _follow(self, t, items, idx, sub, when):
        """예배 순서: 지금 항목이 바뀌었으면 거기서부터 듣는다"""
        o = self.order
        while 0 <= idx < len(items) and items[idx].get('auto'): idx -= 1
        if not 0 <= idx < len(items): o.at = None; return
        name = (items[idx].get('title'), items[idx].get('obj')); shape = (idx, name, len(items))
        if self.sending and shape == self.shape and when - self.remote.sent < 3: return          # 보낸 것이 아직 화면에 안 닿았다
        if self.shape is None or shape[1] != self.shape[1] or o.at is None or shape[0] != self.shape[0] and shape[2] == self.shape[2]:
            if self.shape and not self.sending: self.person += 1
            o.enter(self.stream.last, items, idx, sub); self.rec.note(t, 'item', title=name[0]); self.away = 0
        elif shape != self.shape: o.aim(items, idx)                                    # 구절을 끼우거나 빼서 자리만 달라졌다
        elif o.f and sub != o.sub and when - self.remote.sent > .8 and not self.remote.todo:
            self.away += 1
            if self.away >= 2: o.turned(self.stream.last, sub); self.away = 0; self.person += 1; self.rec.note(t, 'person page', page=sub)
        else: self.away = 0
        self.shape = shape; self.sending = False

    def _preach(self, t, items, idx):
        here = 0 <= idx < len(items) and (sermon(items[idx]) or bool(items[idx].get('auto')))
        if here and not self.word:
            own = next((i.get('obj') or '' for i in items if (i.get('title') or '').strip() == '성경봉독'), ''); self.word = Sermon(self.bible, own); self.rec.note(t, 'sermon', passage=own)
        elif not here and self.word and time.monotonic() - self.remote.sent > .8: self.word = None; self.showing = ''; self.until and self.remote.back(); self.until = None; self.rec.note(t, 'sermon over')
        elif here and self.until and sermon(items[idx]) and time.monotonic() - self.remote.sent > .8: self.until = None; self.showing = ''; self.remote.back(); self.rec.note(t, 'person back')          # 사람이 구절을 먼저 내렸다

    def _listen(self, now):
        i = self.word.hear(now, *self.stream.said) if self.stream.said else None
        if i is not None: self.remote.verse(self.bible.obj(i)); self.until = now + self.STAY; self.verses += 1; self.showing = self.bible.ref(i); self.rec.note(now, 'verse', ref=self.showing)
        elif self.until and now > self.until: self.until = None; self.showing = ''; self.remote.back(); self.rec.note(now, 'back')

    def _deaf(self, now, talk):
        """노래가 떠 있고 소리도 나는데 노랫말이 안 들리나: '' | 'words' | 'loud'"""
        if not (self.f or self.order.at is not None and self.order.kind == 'hymn'): self.minute = []
        elif self.stream.said: self.minute = (self.minute + [(talk < -1., len(han(''.join(NAME[int(l)] for l, k in zip(self.stream.said[1], np.append(-1, self.stream.said[1])) if l != k))), float(np.mean(self.stream.buf ** 2)))])[-round(self.LONG / HOP):]
        full = len(self.minute) == round(self.LONG / HOP); m = np.array(self.minute, float) if full else None; was = self.deaf
        self.deaf = '' if not full or m[:, 0].mean() < .8 or m[:, 1].sum() >= self.FEW else 'loud' if 10 * np.log10(m[:, 2].mean() + 1e-9) > self.LOUD else 'words'
        if self.deaf != was: self.rec.note(now, 'deaf', how=self.deaf)

    def line(self):
        """순서 패널에 보일 한 줄과, 손봐야 할 일인지"""
        if self.lost: return '소리가 끊겼어요', True
        if self.f and self.level < 1e-4: return '소리가 안 들려요', True
        if self.deaf: return '소리가 너무 커서 찌그러져요' if self.deaf == 'loud' else '노랫말이 안 들려요', True
        if self.word: return f'설교 듣는 중 · {self.showing}' if self.showing else '설교 듣는 중', False
        if self.f: return f'가사 {self.f.cur + 1}/{self.f.n}장 듣는 중' if self.f.begun else '첫 소절 기다리는 중', False
        if self.order.at is None: return '맡은 순서를 기다리는 중', False
        o = self.order; return f"{o.item.get('title')} {o.sub + 1}쪽 듣는 중" if o.f else f"{o.item.get('title')} 듣는 중", False

    def tick(self):
        x = self.sound.read()
        if len(x): self.stream.feed(x); self.rec.sound(x); self.level = float(np.sqrt(np.mean(x ** 2))); self.heard = time.monotonic()
        if self.sound.lost != self.lost: self.lost = self.sound.lost; self.rec.note(self.stream.end / RATE, 'sound lost' if self.lost else 'sound back', why=self.sound.error)
        self._look(self.stream.end / RATE); text, warn = self.line(); self.remote.say = dict(live=not isinstance(self.remote, Watch), text=text, warn=warn); t0 = time.perf_counter(); h = self.stream.hear()
        if not h: return
        self._deaf(h[0], h[2])
        if self.word: self._listen(h[0])
        if 'order' in self.use and self.order.at is not None and self.stream.said:
            r = self.order.hear(h[0], *self.stream.said, *h[1:])
            if r and r[0] == 'page': self.remote.jump((self.order.at, r[1])); self.turned += 1; self.rec.note(h[0], 'page', page=r[1])
            elif r: self.remote.jump((r[1], 0)); self.order.at = None; self.sending = True; self.moved += 1; self.rec.note(h[0], 'next', item=r[1])
        j = self.f.step(*h) if self.f else None
        if j is not None: self.remote.jump(self.places[j][:2]); self.turned += 1; self.rec.note(h[0], 'turn', slide=j + 1)
        self.rec.note(h[0], 'hop', ms=round(1000 * (time.perf_counter() - t0)), talk=round(h[2], 1), song=round(h[3], 1), level=round(self.level, 4))


def window(ear=None, sound=None):
    import tkinter as tk
    from tkinter import ttk
    from sound import Input, devices, obs_mic, speaker
    path = os.path.join(HOME, 'auto.json'); saved = json.load(open(path, encoding='utf-8')) if os.path.exists(path) else {}; names = devices() if sound is None else ['시험용 소리']; S = dict(run=None, stop=False, error=None, ear=ear, thread=None)
    root = tk.Tk(); root.title('이지프렙 자동 넘김'); root.geometry('560x450'); root.minsize(520, 420); font = lambda n, w='normal': ('맑은 고딕', n, w); f = ttk.Frame(root, padding=18); f.pack(fill='both', expand=True)
    def line(label): r = ttk.Frame(f); r.pack(fill='x', pady=4); ttk.Label(r, text=label, font=font(11), width=14).pack(side='left'); return r
    url = ttk.Entry(r := line('이지프렙 주소'), font=font(11)); url.pack(side='left', fill='x', expand=True); url.insert(0, saved.get('url', 'http://127.0.0.1:8080'))
    dev = ttk.Combobox(line('들을 소리'), values=names, state='readonly', font=font(11)); dev.pack(side='left', fill='x', expand=True)
    mic = obs_mic() if sound is None else None; first = next((n for n in (saved.get('sound'), mic, speaker() if sound is None else None, *names) if n in names), '')          # 사람이 고른 것, 없으면 OBS 와 같은 마이크
    dev.set(first)
    meter = ttk.Progressbar(line('들리는 크기'), maximum=60); meter.pack(side='left', fill='x', expand=True)
    does = line('자동으로 할 일'); picks = {}
    for k, x in (('songs', '찬양 가사'), ('order', '예배 순서'), ('sermon', '말씀 구절')): picks[k] = tk.BooleanVar(value=saved.get(k, True)); ttk.Checkbutton(does, text=x, variable=picks[k]).pack(side='left', padx=(0, 12))
    how = line('화면'); live = tk.BooleanVar(value=False)                        # 켤 때마다 기록만에서 시작한다
    for k, x in ((False, '기록만'), (True, '직접 넘기기')): ttk.Radiobutton(how, text=x, variable=live, value=k).pack(side='left', padx=(0, 12))
    row = ttk.Frame(f); row.pack(side='bottom', fill='x'); go = ttk.Button(row, text='켜기'); go.pack(side='right', ipadx=14, ipady=6)
    state = tk.Label(f, font=font(13, 'bold'), anchor='w', justify='left', wraplength=500, text='이지프렙을 켠 뒤 눌러 주세요. 순서는 이지프렙에서 읽어요.\n' + ('OBS 와 같은 마이크를 골라 두었어요.' if first and first == mic else '' if first and first == saved.get('sound') else 'OBS 의 마이크를 찾지 못했어요. 들을 소리를 확인해 주세요.')); state.pack(fill='x', pady=(16, 4)); what = tk.Label(f, font=font(12), fg='#555', anchor='nw', justify='left', wraplength=500); what.pack(fill='both', expand=True)

    def work(address, name, use, live):
        src = rec = rem = None
        try:
            S['ear'] = S['ear'] or Ear(); rem = (Remote if live else Watch)(address); src = sound or Input(name); rec = Record(HOME); rec.note(0, 'begin', clock=time.strftime('%Y-%m-%d %H:%M:%S'), live=live, use=use, sound=name); S['run'] = a = Auto(S['ear'], src, rem, rec, use)
            while not S['stop']: a.tick(); time.sleep(.05)
        except Exception as e:
            S['error'] = str(e)
            with open(os.path.join(HOME, 'error.txt'), 'w', encoding='utf-8') as g: traceback.print_exc(file=g)
        finally:
            if rem: rem.stop = True
            if src: src.close()
            if rec: rec.close()

    def press():
        if S['thread']: finish(); return
        if not names: state['text'] = '들을 수 있는 소리 장치를 찾지 못했어요.'; return
        address = url.get().strip(); address = address if '://' in address else 'http://' + address; address = address if address.count(':') > 1 else address + ':8080'
        use = [k for k, v in picks.items() if v.get()]
        if not use: state['text'] = '자동으로 할 일을 하나는 골라 주세요.'; return
        json.dump(dict(url=address, sound=dev.get() if dev.get() != first else saved.get('sound'), **{k: v.get() for k, v in picks.items()}), open(path, 'w', encoding='utf-8'), ensure_ascii=False); S.update(run=None, stop=False, error=None, thread=threading.Thread(target=work, args=(address, dev.get(), use, live.get()), daemon=True)); S['thread'].start(); go['text'] = '끄기'; url['state'] = 'disabled'; dev['state'] = 'disabled'; [c.configure(state='disabled') for c in does.winfo_children()[1:] + how.winfo_children()[1:]]

    def finish():
        S['stop'] = True; S['thread'].join(10); a = S['run']; S['thread'] = None; go['text'] = '켜기'; url['state'] = 'normal'; dev['state'] = 'readonly'; meter['value'] = 0; [c.configure(state='normal') for c in does.winfo_children()[1:] + how.winfo_children()[1:]]; state['text'] = S['error'] or '껐어요. 이지프렙은 평소대로 손으로 넘기면 돼요.'
        what['text'] = '' if not a else f'쪽을 {a.turned}번, 순서를 {a.moved}번 넘기고 구절을 {a.verses}번 띄웠어요. 사람이 넘긴 것은 {a.person}번이에요.' if live.get() else f'화면은 건드리지 않았어요. 넘겼다면 쪽 {a.turned}번, 순서 {a.moved}번, 구절 {a.verses}번이에요.\n기록: {a.rec.dir}'

    def draw():
        if S['thread']:
            a = S['run']; meter['value'] = max(0., 20 * np.log10(max(a.level, 1e-6)) + 60) if a else 0
            if S['error']: finish()
            elif not a: state['text'] = '준비하는 중…'; what['text'] = ''
            elif not a.remote.state: state['text'] = '이지프렙에 연결하지 못했어요. 이지프렙이 켜져 있는지, 주소가 맞는지 확인해 주세요.' if a.remote.error else '이지프렙에 연결하는 중…'; what['text'] = ''
            elif a.lost or time.monotonic() - a.heard > 3: state['text'] = '소리가 끊겼어요. 다시 잇는 중이에요.'; what['text'] = '계속 이러면 들을 소리를 바꿔 주세요.'
            elif a.deaf: state['text'] = '소리가 너무 커서 찌그러져요.' if a.deaf == 'loud' else '소리는 나는데 노랫말이 안 들려요.'; what['text'] = '이대로는 노래를 따라가지 못해요. 믹서나 마이크의 소리를 줄여 주세요.' if a.deaf == 'loud' else '노래를 부르는 중이라면 마이크와 믹서를 확인해 주세요.'
            elif a.word: state['text'] = '설교를 들으며 성경 구절을 찾는 중'; what['text'] = f'찾은 구절  {a.showing}' if a.showing else f'지금까지 {a.verses}번 찾았어요.'
            elif not a.f and a.order.at is not None: o = a.order; state['text'] = f"{o.item.get('title')} 순서를 듣는 중"; what['text'] = (f'{o.sub + 1}쪽이에요. ' if o.f else '') + ('끝나면 다음 순서로 넘어가요.' if live.get() and o.next is not None and o.then != 'end' else '')
            elif not a.f: state['text'] = '연결됐어요. 맡은 순서가 되면 움직여요.'; what['text'] = ''
            else: c = a.f.cur; state['text'] = '소리가 안 들려요. 들을 소리를 확인해 주세요.' if a.level < 1e-4 else '노래를 따라가는 중' if a.f.begun else '첫 소절을 기다리는 중'; what['text'] = f'{c + 1} / {a.f.n}장\n' + a.texts[c]
        root.after(150, draw)

    def leave():
        S['stop'] = True; S['thread'] and S['thread'].join(10); root.destroy()
    go['command'] = press; root.protocol('WM_DELETE_WINDOW', leave); draw(); root.auto = dict(S=S, press=press, state=state, what=what, go=go, url=url, live=live); return root


if __name__ == '__main__':
    k = ctypes.windll.kernel32; k.GetCurrentProcess.restype = ctypes.c_void_p; k.SetPriorityClass(ctypes.c_void_p(k.GetCurrentProcess()), 0x4000); window().mainloop()
