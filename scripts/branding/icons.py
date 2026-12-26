"""Draws the two 32 px navigation icons that are this project's own pixel art.
Usage: python3 scripts/branding/icons.py <src/assets/pixel/ui/icons>"""
import sys
from pathlib import Path

from PIL import Image, ImageDraw

OUT = Path(sys.argv[1])
EDGE, RED, GOLD, INK = (42, 26, 16, 255), (124, 31, 36, 255), (232, 187, 85, 255), (250, 236, 200, 255)


def commanders() -> Image.Image:
    """A crested helmet."""
    img = Image.new('RGBA', (32, 32), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    d.rectangle((12, 2, 19, 9), fill=RED, outline=EDGE)
    d.polygon(((7, 14), (11, 9), (20, 9), (24, 14), (24, 28), (19, 28), (19, 21), (12, 21), (12, 28), (7, 28)),
              fill=GOLD, outline=EDGE)
    d.rectangle((10, 16, 21, 18), fill=EDGE)
    d.rectangle((15, 18, 16, 24), fill=EDGE)
    return img


def alliance() -> Image.Image:
    """Two banners raised side by side."""
    img = Image.new('RGBA', (32, 32), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    for pole, cloth, left in ((5, RED, 6), (26, GOLD, 16)):
        d.rectangle((pole, 3, pole + 1, 29), fill=INK, outline=EDGE)
        d.polygon(((left, 5), (left + 9, 5), (left + 9, 20), (left + 5, 16), (left, 20)), fill=cloth, outline=EDGE)
    return img


def store() -> Image.Image:
    """A small stack of crowns: coins with a gold rim."""
    img = Image.new('RGBA', (32, 32), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    for x, y in ((3, 20), (3, 15), (3, 10), (16, 22), (16, 17)):
        d.ellipse((x, y, x + 12, y + 7), fill=GOLD, outline=EDGE)
        d.line((x + 4, y + 3, x + 8, y + 3), fill=INK)
    return img


if __name__ == '__main__':
    commanders().save(OUT / 'nav-commanders.png', optimize=True)
    alliance().save(OUT / 'nav-alliance.png', optimize=True)
    store().save(OUT / 'nav-store.png', optimize=True)
