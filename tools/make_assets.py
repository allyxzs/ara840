#!/usr/bin/env python3
"""Gera assets/logo.svg, print.png e demo.gif do ARA 840 com PIL:
a mesa de animação com cenário de papelão, boneco de massinha
atravessando (com fantasmas de onion skin), câmera em tripé e
claquete. No GIF o boneco anda quadro a quadro, sem interpolar."""
import math
import os
from PIL import Image, ImageDraw, ImageFont

W, H = 960, 640
FUNDO, MESA, MESA2 = (36, 26, 18), (138, 104, 68), (125, 95, 61)
CREME, TINTA, VERMELHO, AZUL = (244, 236, 216), (43, 38, 32), (206, 64, 48), (58, 110, 168)

LOGO = """<svg xmlns="http://www.w3.org/2000/svg" width="240" height="240" viewBox="0 0 240 240" role="img" aria-label="Boneco de massinha e câmera em tripé — ARA 840 Stop Motion">
  <rect x="14" y="14" width="212" height="212" rx="16" fill="#241a12"/>
  <rect x="30" y="52" width="128" height="112" fill="#cfe0e8" stroke="#4a3520" stroke-width="4"/>
  <polygon points="30,122 68,84 108,110 158,122 158,164 30,164" fill="#7d9b76"/>
  <rect x="30" y="146" width="128" height="18" fill="#a87c50"/>
  <g opacity="0.35">
    <ellipse cx="66" cy="128" rx="13" ry="17" fill="#3a6ea8"/>
    <circle cx="66" cy="102" r="11" fill="#f0b48a"/>
  </g>
  <ellipse cx="94" cy="128" rx="13" ry="17" fill="#3a6ea8"/>
  <circle cx="94" cy="102" r="11" fill="#f0b48a"/>
  <ellipse cx="94" cy="92" rx="10" ry="5" fill="#ce4030"/>
  <g stroke="#45403a" stroke-width="6" stroke-linecap="round">
    <line x1="192" y1="118" x2="172" y2="182"/>
    <line x1="192" y1="118" x2="192" y2="184"/>
    <line x1="192" y1="118" x2="212" y2="182"/>
  </g>
  <rect x="166" y="78" width="54" height="40" rx="6" fill="#2b2620"/>
  <rect x="150" y="88" width="18" height="20" fill="#171310"/>
  <circle cx="210" cy="88" r="4" fill="#ff5a4a"/>
  <text x="120" y="212" text-anchor="middle" font-family="Georgia,serif" font-size="16" fill="#f4ecd8">ARA 840 · stop motion</text>
</svg>
"""


def fonte(tamanho, negrito=False):
    caminho = ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
               else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
    if os.path.exists(caminho):
        return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def boneco(dr, cx, base, h, braco, opacidade=1.0):
    def mistura(cor):
        fundo = (168, 124, 80)
        return tuple(int(fundo[i] + (cor[i] - fundo[i]) * opacidade) for i in range(3))
    tronco = h * 0.52
    cab_r = h * 0.17
    cab_y = base - tronco - cab_r * 1.7
    ombro = base - tronco + 4
    rad = math.radians(braco)
    for sinal in (1, -1):
        mx = cx + sinal * math.sin(rad) * h * 0.34
        my = ombro + math.cos(rad) * h * 0.34 * (1 if sinal > 0 else -0.6)
        dr.line([cx, ombro, mx, my], fill=mistura(AZUL), width=max(3, int(h * 0.09)))
    for sinal in (1, -1):  # perninhas de massinha
        dr.line([cx + sinal * h * 0.07, base - h * 0.16,
                 cx + sinal * h * 0.10, base], fill=mistura((46, 74, 107)),
                width=max(3, int(h * 0.08)))
    dr.ellipse([cx - h * 0.165, base - tronco, cx + h * 0.165, base - h * 0.10],
               fill=mistura(AZUL))
    dr.ellipse([cx - cab_r, cab_y - cab_r, cx + cab_r, cab_y + cab_r],
               fill=mistura((240, 180, 138)))
    dr.ellipse([cx - cab_r * 0.85, cab_y - cab_r * 1.34, cx + cab_r * 0.85,
                cab_y - cab_r * 0.5], fill=mistura(VERMELHO))
    dr.ellipse([cx + cab_r * 0.2, cab_y - cab_r * 0.3, cx + cab_r * 0.5,
                cab_y], fill=mistura(TINTA))


def cena(fase):
    im = Image.new("RGB", (W, H), FUNDO)
    dr = ImageDraw.Draw(im)
    dr.text((W // 2, 36), "Mesa de Animação · ARA 840", font=fonte(28, True),
            fill=CREME, anchor="mm")
    dr.text((W // 2, 66), "Stop Motion — quadro a quadro, com objetos reais · 127.0.0.1:8400",
            font=fonte(15), fill=(201, 185, 143), anchor="mm")
    # tampo da mesa
    dr.rounded_rectangle([40, 92, W - 40, 566], 10, fill=MESA, outline=(74, 53, 32), width=5)
    for x in range(170, W - 40, 130):
        dr.line([x, 96, x, 562], fill=MESA2, width=4)
    # cenário de papelão
    cx0, cy0, cx1, cy1 = 78, 126, 700, 470
    dr.rectangle([cx0, cy0, cx1, cy1], fill=(207, 224, 232), outline=(74, 53, 32), width=3)
    dr.ellipse([cx1 - 96, cy0 + 26, cx1 - 44, cy0 + 78], fill=(242, 196, 76))
    dr.polygon([(cx0, cy0 + 216), (cx0 + 187, cy0 + 104), (cx0 + 386, cy0 + 180),
                (cx1, cy0 + 216), (cx1, cy1), (cx0, cy1)], fill=(125, 155, 118))
    dr.rectangle([cx0, cy1 - 62, cx1, cy1], fill=(168, 124, 80))
    for fx in (cx0 + 60, cx1 - 94):  # fitas de marcação
        dr.rectangle([fx, cy1 - 52, fx + 34, cy1 - 43], fill=CREME)
    # boneco atravessando (suave) com fantasmas onion
    def pose(p):
        x = 8 + 84 * (p * p * (3 - 2 * p))
        y = 78 - 2.4 * abs(math.sin(math.pi * 8 * p))
        braco = 42 * math.sin(2 * math.pi * 8 * p)
        return (cx0 + (cx1 - cx0) * x / 100,
                cy0 + (cy1 - cy0) * y / 100 + 34, braco)
    for atraso, op in ((0.045, 0.30), (0.022, 0.45)):
        if fase >= atraso:
            x, base, braco = pose(fase - atraso)
            boneco(dr, x, base, 150, braco, op)
    x, base, braco = pose(fase)
    boneco(dr, x, base, 150, braco, 1.0)
    # câmera em tripé
    dr.rounded_rectangle([742, 210, 866, 292], 10, fill=(43, 38, 32),
                         outline=(69, 64, 58), width=3)
    dr.rectangle([712, 232, 744, 270], fill=(23, 19, 16), outline=AZUL, width=4)
    dr.rectangle([758, 224, 812, 262], fill=(16, 24, 32), outline=(69, 64, 58))
    quadro = round(fase * 47)
    dr.text((785, 243), f"Q {quadro}/47", font=fonte(13), fill=(143, 195, 221), anchor="mm")
    dr.text((852, 226), "● REC", font=fonte(12, True), fill=(255, 90, 74), anchor="ra")
    for dx in (-52, 0, 52):
        dr.line([804, 292, 804 + dx, 452], fill=(69, 64, 58), width=8)
    # claquete
    dr.rounded_rectangle([78, 492, 330, 548], 6, fill=(23, 19, 16))
    for i in range(7):
        dr.polygon([(78 + i * 36, 492), (96 + i * 36, 492),
                    (86 + i * 36, 510), (68 + i * 36, 510)], fill=CREME)
    dr.text((92, 518), "O boneco atravessa a mesa", font=fonte(14, True), fill=CREME)
    dr.text((92, 536), "cena 1 · 12 fps · câmera fixa", font=fonte(12), fill=CREME)
    # prancheta com o plano
    dr.rounded_rectangle([356, 492, 882, 548], 4, fill=(255, 253, 244),
                         outline=(201, 185, 143), width=2)
    dr.text((372, 506), "Plano: 48 quadros a 12 fps · continuidade suave",
            font=fonte(15, True), fill=(140, 42, 30))
    dr.text((372, 528), "tempo de mesa estimado: 32 min a 40 s por quadro",
            font=fonte(13), fill=TINTA)
    return im


def main():
    raiz = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
    assets = os.path.join(raiz, "assets")
    os.makedirs(assets, exist_ok=True)
    with open(os.path.join(assets, "logo.svg"), "w", encoding="utf-8") as f:
        f.write(LOGO)
    cena(0.42).save(os.path.join(assets, "print.png"))
    quadros = [cena(i / 16) for i in range(16)]
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets gerados: logo.svg, print.png, demo.gif")


if __name__ == "__main__":
    main()
