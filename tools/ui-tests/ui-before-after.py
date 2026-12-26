#!/usr/bin/env python3
"""고치기 전후 화면을 나란히 붙인 GIF 를 만든다 — 보고서 대신 사용자에게 보내는 그림.

사용: python tools/ui-tests/ui-before-after.py 결과.gif
전제: ui 에서 npm run test:layout:before → 고침 → npm run test:layout 을 돌린 뒤. Pillow 필요

달라진 화면마다 한 장씩 넣는다. 왼쪽(빨강)이 고치기 전 — 깨진 곳이 있었으면 빨간 칸을 그린 그림을 쓴다.
"""
import re
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[2]
BEFORE = ROOT / "ui/e2e/.before"
RESULTS = ROOT / "ui/test-results"
FONT = ImageFont.truetype(str(ROOT / "internal/font/fonts/Pretendard-SemiBold.ttf"), 26)
WIDTH, HEIGHT, TOP = 1600, 760, 60


def pick():
    """화면마다 하나 — 깨져 있던 것 중 창이 가장 넓은 것, 깨진 것이 없었으면 달라진 것 중 가장 넓은 것."""
    best = {}
    for after in sorted(RESULTS.glob("*/*-actual.png")):
        label = after.name.removesuffix("-actual.png")
        before, marked = BEFORE / f"{label}.png", BEFORE / f"깨진-{label}.png"
        if not before.exists():
            continue
        name, width = re.match(r"(.+?)-(\d+)", label).groups()
        rank = (marked.exists(), int(width))
        if name not in best or rank > best[name][0]:
            best[name] = (rank, label, marked if marked.exists() else before, after)
    return [row[1:] for row in best.values()]


def frame(label, before, after):
    title = re.sub(r"-(\d+)", r" · 창 폭 \1", label).replace("-", " ")
    canvas = Image.new("RGB", (WIDTH, HEIGHT), "#111111")
    draw = ImageDraw.Draw(canvas)
    half = WIDTH // 2
    for i, (path, word, color) in enumerate([(before, "고치기 전", "#ff5a5a"), (after, "고친 뒤", "#41d67a")]):
        shot = Image.open(path).convert("RGB")
        shot.thumbnail((half - 24, HEIGHT - TOP - 16))
        x = half * i + (half - shot.width) // 2
        canvas.paste(shot, (x, TOP))
        draw.rectangle([x - 3, TOP - 3, x + shot.width + 2, TOP + shot.height + 2], outline=color, width=3)
        draw.text((half * i + 12, 14), f"{word} · {title}", font=FONT, fill=color)
    return canvas


def main():
    sys.stdout.reconfigure(encoding="utf-8")
    frames = [frame(*row) for row in pick()]
    if not frames:
        sys.exit("달라진 화면이 없다 — test:layout:before 와 test:layout 을 먼저 돌린다")
    frames[0].save(sys.argv[1], save_all=True, append_images=frames[1:], duration=3000, loop=0)
    print(f"{sys.argv[1]}: 화면 {len(frames)}개, {3 * len(frames)}초")


if __name__ == "__main__":
    main()
