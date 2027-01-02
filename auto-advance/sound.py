"""PC 의 소리 입력(마이크·라인·PC 에서 나는 소리)을 16 kHz 한 줄로 받는다."""
import json, os, queue, re, time, winreg
import numpy as np, pyaudiowpatch as pa, soxr
from ear import RATE


def _list(p):
    host = p.get_host_api_info_by_type(pa.paWASAPI)['index']
    return [(d['name'], d['index']) for d in (p.get_device_info_by_index(i) for i in range(p.get_device_count())) if d['hostApi'] == host and d['maxInputChannels']]


def devices():
    """들을 수 있는 소리의 이름. '[Loopback]' 은 이 PC 스피커로 나가는 소리"""
    p = pa.PyAudio()
    try: return [n for n, _ in _list(p)]
    finally: p.terminate()


def speaker():
    """지금 소리가 나오는 스피커의 이름. 모르면 None"""
    p = pa.PyAudio()
    try: return p.get_default_wasapi_loopback()['name']
    except (OSError, LookupError): return None
    finally: p.terminate()


def obs_mic():
    """OBS 가 쓰는 마이크의 이름. OBS 의 설정 파일만 읽으므로 OBS 가 꺼져 있어도 된다. 못 찾으면 None"""
    try:
        home = os.path.join(os.environ['APPDATA'], 'obs-studio'); ini = next(p for p in (os.path.join(home, n) for n in ('user.ini', 'global.ini')) if os.path.exists(p))          # OBS 31 부터 user.ini
        now = re.search(r'^SceneCollectionFile=(.+?)(\.json)?\s*$', open(ini, encoding='utf-8-sig').read(), re.M)[1]; d = json.load(open(os.path.join(home, 'basic', 'scenes', now + '.json'), encoding='utf-8'))
        mic = min((s for s in [v for k, v in d.items() if k.startswith('AuxAudioDevice')] + d['sources'] if s['id'] == 'wasapi_input_capture'), key=lambda s: bool(s.get('muted')))['settings'].get('device_id', 'default')          # 여럿이면 음소거하지 않은 것부터
        if mic == 'default':
            p = pa.PyAudio()
            try: return p.get_device_info_by_index(p.get_host_api_info_by_type(pa.paWASAPI)['defaultInputDevice'])['name']
            finally: p.terminate()
        with winreg.OpenKey(winreg.HKEY_LOCAL_MACHINE, r'SOFTWARE\Microsoft\Windows\CurrentVersion\MMDevices\Audio\Capture' + '\\' + mic.split('}.')[-1] + r'\Properties') as k:
            name = '%s(%s)' % tuple(winreg.QueryValueEx(k, v)[0] for v in ('{a45c254e-df1c-4efd-8020-67d146a850e0},2', '{b3f8fa53-0004-438e-9003-51a46e139bfc},6'))
        return next(n for n in devices() if n.replace(' ', '') == name.replace(' ', ''))
    except (OSError, LookupError, ValueError, TypeError, StopIteration): return None


class Input:
    """이름으로 연다. 끊기면 스스로 다시 잇고(12-27 에 USB 마이크가 여러 번 끊겼다), 소리가 없는 동안은 무음으로 채워 시각이 밀리지 않게 한다."""
    RETRY, SILENT = 2., 5.                                       # 다시 이어 보는 간격, 마이크에서 아무것도 안 오면 끊긴 것으로 보는 초
    def __init__(self, name):
        self.name, self.q, self.p, self.s, self.error, self.lost = name, queue.Queue(), None, None, '', False; self.came = self.filled = self.tried = time.monotonic(); self._open()

    def _open(self):
        self.close(); self.tried = time.monotonic()
        try:
            self.p = pa.PyAudio(); d = self.p.get_device_info_by_index(dict(_list(self.p))[self.name]); ch, rate = d['maxInputChannels'], int(d['defaultSampleRate']); self.down = soxr.ResampleStream(rate, RATE, 1, dtype='float32')

            def got(data, n, at, status):
                self.q.put(np.frombuffer(data, np.float32).reshape(-1, ch).mean(1)); return None, pa.paContinue
            self.s = self.p.open(format=pa.paFloat32, channels=ch, rate=rate, input=True, input_device_index=d['index'], frames_per_buffer=rate // 10, stream_callback=got); self.error = ''
        except (OSError, LookupError) as e: self.error = repr(e)

    def _dead(self, now): return not (self.s and self.s.is_active()) or '[Loopback]' not in self.name and now - self.came > self.SILENT          # 스피커 소리는 아무것도 틀지 않으면 원래 안 온다

    def read(self):
        """지난번 뒤로 들어온 소리"""
        now = time.monotonic(); x = []
        while not self.q.empty(): x.append(self.q.get())
        if x: self.came = self.filled = now; self.lost = False; return self.down.resample_chunk(np.concatenate(x))
        if self._dead(now):
            self.lost = True
            if now - self.tried > self.RETRY: self._open()
        if now - self.filled < .5: return np.zeros(0, np.float32)
        n = int((now - self.filled) * RATE); self.filled = now; return np.zeros(n, np.float32)

    def close(self):
        try:
            if self.s: self.s.close()
        except OSError: pass                                        # 빠진 장치는 닫히지 않을 수 있다
        if self.p: self.p.terminate()
        self.s = self.p = None
