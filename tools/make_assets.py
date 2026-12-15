#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): mesa de revisor de
jornal com provas marcadas a lápis vermelho; o GIF circula as marcas."""
from PIL import Image, ImageDraw, ImageFont
import os

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
W, H = 820, 460


def fonte(tam, negrito=False):
    nomes = ["/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
             else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
             "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]
    for n in nomes:
        if os.path.exists(n):
            return ImageFont.truetype(n, tam)
    return ImageFont.load_default()


MARCAS = [("alta", "segredo-no-codigo", "pagamento.ts:11"),
          ("alta", "eval", "pagamento.ts:14"),
          ("media", "igualdade-solta", "util.ts:2"),
          ("media", "catch-vazio", "util.ts:3"),
          ("baixa", "debug-esquecido", "pagamento.ts:12")]
CORES = {"alta": (179, 38, 30), "media": (217, 119, 6), "baixa": (91, 122, 58)}


def cena(quadro=0):
    img = Image.new("RGB", (W, H), (74, 56, 38))
    d = ImageDraw.Draw(img)
    # régua
    d.rectangle([40, 18, 780, 46], fill=(232, 217, 174), outline=(169, 143, 87))
    for x in range(55, 780, 16):
        d.line([x, 18, x, 34 if (x // 16) % 5 == 0 else 27], fill=(107, 91, 69), width=2)
    # prova em papel pautado
    d.rectangle([70, 62, 750, 438], fill=(247, 240, 221))
    for y in range(96, 438, 28):
        d.line([70, y, 750, y], fill=(231, 220, 192))
    d.text((410, 92), "O REVISOR", font=fonte(38, True), fill=(43, 33, 24), anchor="mm")
    d.text((410, 122), "ARA 703 · Code Reviewer — nota 43/100 · pedir mudanças",
           font=fonte(16), fill=(107, 91, 69), anchor="mm")
    d.line([100, 140, 720, 140], fill=(43, 33, 24), width=3)
    y = 162
    for i, (sev, regra, local) in enumerate(MARCAS):
        cor = CORES[sev]
        d.rectangle([104, y, 716, y + 42], fill=(255, 252, 240))
        d.line([104, y, 104, y + 42], fill=cor, width=5)
        d.text((122, y + 21), f"{regra}  {local}", font=fonte(17, True), fill=(43, 33, 24), anchor="lm")
        # círculo de lápis vermelho aparece progressivamente no GIF
        if quadro > i:
            margem = max(0, 6 - (quadro - i))
            d.ellipse([618 + margem, y + 4 + margem // 2, 706 - margem, y + 38 - margem // 2],
                      outline=cor, width=3)
            d.text((662, y + 21), sev, font=fonte(14, True), fill=cor, anchor="mm")
        y += 52
    # lápis vermelho desliza sobre a prova ao longo do GIF
    dx = min(quadro, 11) * 4 - 22
    d.polygon([(700 + dx, 420), (772 + dx, 348), (788 + dx, 364),
               (716 + dx, 436), (694 + dx, 440)], fill=(179, 38, 30))
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(quadro=99).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(q) for q in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=220, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
