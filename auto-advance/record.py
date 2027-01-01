"""예배 하나의 기록: record/날짜_시각/ 에 들은 소리와 그때 있었던 일. 나중에 이 둘만으로 같은 예배를 다시 돌려 볼 수 있다."""
import datetime, json, os, wave
import numpy as np
from ear import RATE

HOME = os.path.dirname(os.path.abspath(__file__))


class Record:
    """sound.wav 와 log.jsonl. 시각은 모두 녹음 시작부터 센 초"""
    def __init__(self, home):
        self.dir = os.path.join(home, 'record', datetime.datetime.now().strftime('%Y-%m-%d_%H%M%S')); os.makedirs(self.dir)
        self.log = open(os.path.join(self.dir, 'log.jsonl'), 'w', encoding='utf-8')
        self.wav = wave.open(os.path.join(self.dir, 'sound.wav'), 'wb'); self.wav.setparams((1, 2, RATE, 0, 'NONE', ''))

    def note(self, t, kind, **k): self.log.write(json.dumps(dict(t=round(t, 2), kind=kind, **k), ensure_ascii=False) + '\n'); self.log.flush()

    def sound(self, x): self.wav.writeframes((np.clip(x, -1, 1) * 32767).astype(np.int16).tobytes())

    def close(self): self.wav.close(); self.log.close()
