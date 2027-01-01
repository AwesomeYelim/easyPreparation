"""소리를 받아 0.6초마다 '지금 소리가 어떤 글자에 가까운가'를 낸다. 지금까지 들은 소리만 쓴다."""
import os, re
os.environ.setdefault('OPENBLAS_NUM_THREADS', '1')
import numpy as np, onnxruntime as ort, kaldi_native_fbank as knf

MODEL = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'model')
with open(os.path.join(MODEL, 'tokens.txt'), encoding='utf-8') as f:
    TOK = {l.rsplit(' ', 1)[0]: int(l.rsplit(' ', 1)[1]) for l in f.read().split('\n') if l}
CHURCH = np.load(os.path.join(MODEL, 'church.npz'))                 # 지난 예배 녹화로 가르친 작은 층과 노래/말 판정기
COL = {int(t): i for i, t in enumerate(CHURCH['columns'])}           # 한글 조각만 쓴다
TAGS = [TOK[t] for t in ('<|Speech|>', '<|Speech_Noise|>', '<|BGM|>', '<|Sing|>')]
RATE, WINDOW, LAG, HOP = 16000, 8.0, .6, .6


class Ear:
    def __init__(self, threads=2):                                    # 방송 프로그램과 같이 도는 PC 라 적게 쓴다
        o = ort.SessionOptions(); o.intra_op_num_threads = threads
        self.m = ort.InferenceSession(os.path.join(MODEL, 'model.int8.onnx'), o, providers=['CPUExecutionProvider'])
        md = self.m.get_modelmeta().custom_metadata_map
        self.mean, self.std = (np.array([float(x) for x in md[k].split(',')], np.float32) for k in ('neg_mean', 'inv_stddev'))
        self.columns, self.letters, self.bias = CHURCH['columns'], CHURCH['letters'], CHURCH['bias']
        self.f = knf.FbankOptions(); self.f.frame_opts.dither = 0; self.f.frame_opts.window_type = 'hamming'
        self.f.frame_opts.samp_freq = RATE; self.f.mel_opts.num_bins = 80

    def logp(self, x):
        """(글자별 로그 확률, 모델 속 신호, 말소리가 노래·반주보다 얼마나 더 그럴듯한가)"""
        fb = knf.OnlineFbank(self.f); fb.accept_waveform(RATE, (x * 32768).tolist()); fb.input_finished()
        a = np.stack([fb.get_frame(i) for i in range(fb.num_frames_ready)])
        n = (len(a) - 7) // 6 + 1
        y = np.stack([a[i * 6:i * 6 + 7].reshape(-1) for i in range(n)]).astype(np.float32)
        y = (y + self.mean) * self.std
        z, h = self.m.run(None, {'x': y[None], 'x_length': np.array([n], np.int32), 'language': np.array([12], np.int32), 'text_norm': np.array([15], np.int32)})
        z, h = z[0], h[0][4:]
        self.best = z[4:].argmax(1)                                    # 설교를 글로 적을 때 쓰는, 모든 글자 가운데 가장 그럴듯한 것
        tag = z[2, TAGS]; z = z[4:, self.columns] + h @ self.letters + self.bias
        z = z - z.max(1, keepdims=True)
        return z - np.log(np.exp(z).sum(1, keepdims=True)), h, float(tag[:2].max() - tag[2:].max())


class Stream:
    """feed() 로 소리를 넣고 hear() 로 새로 들린 부분을 꺼낸다. 처리가 밀리면 밀린 만큼 한 번에 듣고 지금으로 따라붙는다."""
    def __init__(self, ear):
        self.ear, self.buf, self.start, self.end, self.last = ear, np.zeros(0, np.float32), 0, 0, 0.
        self.inner = np.zeros((0, 512), np.float32); self.said = None

    def feed(self, x):
        self.buf = np.concatenate([self.buf, x]); self.end += len(x)

    def hear(self):
        """새로 들을 것이 없으면 None, 있으면 (시각, 글자 확률, 말소리 정도, 노래 정도)"""
        hops = int((self.end / RATE - self.last) / HOP + 1e-6)
        if hops < 1: return None
        if hops * HOP > WINDOW - LAG: self.last += (hops - 10) * HOP; hops = 10          # 창보다 오래 밀렸으면 옛 소리는 버린다
        now = self.last + hops * HOP; lo = max(0., now - WINDOW)
        x = self.buf[int(lo * RATE) - self.start:int(now * RATE) - self.start]
        rows, talk = np.zeros((0, len(COL)), np.float32), 0.; self.said = None
        if now - lo > .5:
            z, h, talk = self.ear.logp(x); at = lo + np.arange(len(z)) * .06 + .0425
            new = (at > self.last - LAG) & (at <= now - LAG); rows = z[new]; self.said = at[new], self.ear.best[new]; self.inner = np.concatenate([self.inner, h[new]])[-50:]      # 최근 3초
        self.last = now
        cut = max(0, int((now - WINDOW) * RATE) - RATE - self.start); self.buf = self.buf[cut:]; self.start += cut
        song = float(self.inner.mean(0) @ CHURCH['song'] + CHURCH['song_bias']) if len(self.inner) else -9.
        return now, rows, talk, song
