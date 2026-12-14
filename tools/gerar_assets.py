#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída REAL
da demo: roda `go run . demo`, lê as linhas de senha/carimbo e desenha o
guichê (placa, vidro, senha de papel, formulário pautado, carimbo) com PIL.
Uso: python3 tools/gerar_assets.py
"""
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
VERDE = (46, 70, 52)
VERDE_OK = (30, 107, 60)
VERMELHO = (160, 44, 34)
PAPEL = (247, 241, 220)
CREME = (243, 236, 217)
MADEIRA = (90, 70, 50)
OURO = (201, 180, 88)
TINTA = (43, 43, 38)
CINZA = (107, 93, 67)


def fonte(nome, tamanho):
    caminhos = [
        f"/usr/share/fonts/truetype/dejavu/{nome}",
        f"/usr/share/fonts/truetype/liberation/{nome}",
    ]
    for c in caminhos:
        if Path(c).exists():
            return ImageFont.truetype(c, tamanho)
    return ImageFont.load_default()


SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)
SERIF = lambda t: fonte("DejaVuSerif.ttf", t)
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)
MONO_B = lambda t: fonte("DejaVuSansMono-Bold.ttf", t)


def ler_demo():
    saida = subprocess.run(
        ["go", "run", ".", "demo"], cwd=RAIZ, capture_output=True, text=True, check=True
    ).stdout
    docs = []
    for linha in saida.splitlines():
        m = re.match(r"senha (\d+) · (.+?)\s{2,}(\S.*?)\s{2,}(VÁLIDO|INVÁLIDO)$", linha)
        if m:
            docs.append((m.group(1), m.group(2).strip(), m.group(3).strip(), m.group(4)))
    movimento = next((l for l in saida.splitlines() if l.startswith("movimento:")), "")
    if len(docs) < 8:
        sys.exit(f"demo inesperada: só {len(docs)} documentos lidos")
    return docs, movimento


def carimbo(base, texto, centro, cor, escala=1.0):
    """Carimbo de borracha girado, com borda dupla."""
    f = MONO_B(int(30 * escala))
    tmp = Image.new("RGBA", (340, 110), (0, 0, 0, 0))
    d = ImageDraw.Draw(tmp)
    caixa = d.textbbox((0, 0), texto, font=f)
    tw, th = caixa[2] - caixa[0], caixa[3] - caixa[1]
    x, y = (340 - tw) // 2, (110 - th) // 2
    d.rounded_rectangle([x - 16, y - 12, x + tw + 16, y + th + 14], 8, outline=cor + (225,), width=4)
    d.rounded_rectangle([x - 10, y - 6, x + tw + 10, y + th + 8], 6, outline=cor + (200,), width=2)
    d.text((x - caixa[0], y - caixa[1]), texto, font=f, fill=cor + (225,))
    tmp = tmp.rotate(9, expand=True, resample=Image.BICUBIC)
    base.paste(tmp, (centro[0] - tmp.width // 2, centro[1] - tmp.height // 2), tmp)


def cena(docs, movimento, ate, destaque=None):
    img = Image.new("RGB", (L, A), (216, 207, 180))
    d = ImageDraw.Draw(img, "RGBA")
    # placa da repartição
    d.rectangle([0, 0, L, 78], fill=VERDE)
    d.rectangle([0, 78, L, 84], fill=(138, 109, 59))
    d.ellipse([26, 12, 80, 66], outline=OURO, width=3)
    d.text((53, 39), "489", font=MONO_B(19), fill=(232, 217, 138), anchor="mm")
    d.text((98, 16), "VALIDADOR BR", font=SERIF_B(30), fill=CREME)
    d.text((100, 52), "guichê de conferência de documentos — sem fila e sem nuvem",
           font=SERIF(15), fill=(207, 216, 189))
    # senha de papel picotado
    d.rectangle([688, 98, 796, 196], fill=(255, 253, 244), outline=(179, 165, 130))
    for x in range(694, 792, 16):
        d.ellipse([x, 96, x + 7, 103], fill=(216, 207, 180))
    d.text((742, 118), "SUA SENHA", font=MONO(12), fill=CINZA, anchor="mm")
    d.text((742, 150), "A-489", font=MONO_B(34), fill=VERDE, anchor="mm")
    d.text((742, 182), "aguarde o carimbo", font=MONO(9), fill=CINZA, anchor="mm")
    # vidro com abertura
    d.rectangle([688, 212, 796, 330], fill=(205, 224, 214), outline=MADEIRA, width=6)
    d.polygon([(700, 330), (760, 212), (790, 212), (730, 330)], fill=(255, 255, 255, 70))
    d.pieslice([704, 262, 780, 338], 180, 360, fill=(61, 49, 37), outline=MADEIRA, width=4)
    d.rectangle([704, 299, 780, 330], fill=(205, 224, 214))
    d.text((742, 240), "GUICHÊ 489", font=SERIF_B(12), fill=VERDE, anchor="mm")
    # formulário pautado com a fila real da demo
    d.rectangle([24, 98, 668, 402], fill=PAPEL, outline=(179, 165, 130), width=2)
    for y in range(148, 402, 28):
        d.line([24, y, 668, y], fill=(201, 191, 163))
    d.text((42, 110), "Requerimento de conferência", font=SERIF_B(20), fill=VERDE)
    d.text((42, 134), "form. 489-A · documentos fictícios de teste da demo", font=MONO(12), fill=CINZA)
    visiveis = docs[:ate][-8:]
    for i, (senha, tipo, valor, selo) in enumerate(visiveis):
        y = 152 + i * 28
        cor = VERDE_OK if selo == "VÁLIDO" else VERMELHO
        if destaque is not None and i == len(visiveis) - 1:
            d.rectangle([30, y - 3, 662, y + 24], fill=(255, 250, 220, 160))
        d.text((42, y), senha, font=MONO(14), fill=CINZA)
        d.text((82, y), tipo[:17], font=MONO(14), fill=TINTA)
        d.text((268, y), valor[:34], font=MONO(14), fill=TINTA)
        d.text((648, y), selo, font=MONO_B(14), fill=cor, anchor="ra")
    if movimento:
        d.text((42, 382), movimento, font=MONO_B(14), fill=VERDE)
    # balcão de madeira
    for x in range(0, L, 92):
        d.rectangle([x, 424, x + 90, A], fill=(107, 78, 46))
    d.rectangle([0, 418, L, 424], fill=(138, 109, 59))
    d.text((24, 434), "127.0.0.1:4890 · nenhum documento sai desta máquina",
           font=MONO(13), fill=CREME)
    return img


def main():
    docs, movimento = ler_demo()
    # print: fila completa (últimos 8) + carimbo VÁLIDO do CNPJ alfanumérico
    print_img = cena(docs, movimento, len(docs))
    carimbo(print_img, "VÁLIDO", (742, 368), VERDE_OK, escala=0.82)
    destino = RAIZ / "assets"
    destino.mkdir(exist_ok=True)
    print_img.save(destino / "print.png")
    # gif: a fila anda senha a senha, o carimbo bate a cada documento
    quadros = []
    escolhidos = [0, 1, 3, 4, 6, 9, 11, 13, 14, 15, 16]
    for idx in escolhidos:
        img = cena(docs, movimento if idx == escolhidos[-1] else "", idx + 1, destaque=idx)
        selo = docs[idx][3]
        carimbo(img, selo, (742, 368), VERDE_OK if selo == "VÁLIDO" else VERMELHO, escala=0.82)
        quadros.append(img)
    quadros.append(quadros[-1].copy())
    quadros[0].save(destino / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=750, loop=0)
    print(f"print.png e demo.gif gerados ({L}x{A}, {len(quadros)} quadros) de {len(docs)} documentos da demo")


if __name__ == "__main__":
    main()
