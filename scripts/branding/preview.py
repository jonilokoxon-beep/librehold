"""Composes the link-preview images (Open Graph cards) from this project's own emblem and lettering.
Usage: python3 scripts/branding/preview.py <public/account/og>

No third-party artwork goes in: the emblem is drawn here (the same shapes as src/branding/emblem.svg) and the
lettering uses the OFL Cinzel font the site already ships. Output is deterministic."""
import json
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

OUT = Path(sys.argv[1])
ROOT = Path(__file__).resolve().parents[2]
FONT = ROOT / 'src' / 'assets' / 'fonts' / 'cinzel-latin.woff2'
CATALOG = ROOT / 'src' / 'i18n' / 'catalog' / 'en'
NAME = json.loads((CATALOG / 'common.json').read_text())['app']['name']

W, H = 1200, 630
NIGHT, RED, GOLD, INK = (34, 22, 16), (124, 31, 36), (232, 187, 85), (250, 236, 200)


def emblem(size: int) -> Image.Image:
    """The shield, keep and crown, drawn four times larger and scaled down for smooth edges."""
    k = size * 4 / 64
    img = Image.new('RGBA', (size * 4, size * 4), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)

    def pts(*xy: tuple[float, float]) -> list[tuple[float, float]]:
        return [(x * k, y * k) for x, y in xy]

    shield = pts((8, 6), (56, 6), (56, 36), (52, 46), (44, 54), (32, 60), (20, 54), (12, 46), (8, 36))
    d.polygon(shield, fill=RED)
    d.line(shield + shield[:2], fill=GOLD, width=int(4 * k), joint='curve')
    d.polygon(pts((19, 44), (19, 27), (24, 27), (24, 32), (29, 32), (29, 27), (35, 27), (35, 32), (40, 32), (40, 27),
                  (45, 27), (45, 44), (36, 44), (36, 36), (28, 36), (28, 44)), fill=INK)
    d.polygon(pts((21, 22), (19, 13), (26, 17), (32, 10), (38, 17), (45, 13), (43, 22)), fill=GOLD)
    return img.resize((size, size), Image.LANCZOS)


def fitted(text: str, size: int, max_width: int) -> ImageFont.FreeTypeFont:
    font = ImageFont.truetype(str(FONT), size)
    while font.getlength(text) > max_width:
        size -= 2
        font = ImageFont.truetype(str(FONT), size)
    return font


def card(subtitle: str | None) -> Image.Image:
    img = Image.new('RGB', (W, H), NIGHT)
    d = ImageDraw.Draw(img)
    d.rectangle((24, 24, W - 25, H - 25), outline=GOLD, width=4)
    mark = emblem(260)
    img.paste(mark, ((W - mark.width) // 2, 70), mark)
    title = subtitle or NAME
    d.text((W // 2, 430), title, font=fitted(title, 100, W - 120), fill=INK, anchor='mm')
    if subtitle:
        d.text((W // 2, 535), NAME, font=fitted(NAME, 48, W - 120), fill=GOLD, anchor='mm')
    return img


def names() -> dict[str, str]:
    """File stem to card title, using the names players see in the game."""
    out = {'home': None}
    game = json.loads((CATALOG / 'game.json').read_text())
    for kind in ('unit', 'building'):
        for ident, title in game[kind].items():
            out[f'{kind}-{ident}'] = title
    return out


def main() -> None:
    for stem, title in names().items():
        card(title).save(OUT / f'{stem}.png', optimize=True)


if __name__ == '__main__':
    main()
