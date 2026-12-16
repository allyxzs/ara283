#!/usr/bin/env python3
"""Gera print.png, demo.gif e logo.svg do ARA 283 (verde escuro/branco)."""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "assets")
FUNDO, VERDE, TEXTO, SUAVE = "#06231a", "#34d399", "#eafff5", "#9fd8c0"


def fonte(tamanho, negrito=False):
    nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    caminho = "/usr/share/fonts/truetype/dejavu/" + nome
    return ImageFont.truetype(caminho, tamanho) if os.path.exists(caminho) \
        else ImageFont.load_default()


def quadro(progresso=1.0):
    img = Image.new("RGB", (1200, 750), FUNDO)
    d = ImageDraw.Draw(img, "RGBA")
    d.ellipse([720, -280, 1400, 320], fill=(5, 150, 105, 80))
    d.ellipse([-260, 440, 340, 920], fill=(13, 148, 136, 70))
    x = 48
    for i, rotulo in enumerate(["Grupos de apoio", "Checagem de informação"]):
        larg = 34 + len(rotulo) * 9
        d.rounded_rectangle([x, 36, x + larg, 72], 18,
                            fill="white" if i == 0 else (255, 255, 255, 30))
        d.text((x + 17, 45), rotulo, font=fonte(16, i == 0),
               fill="#064e3b" if i == 0 else TEXTO)
        x += larg + 12
    d.text((48, 92), "Saúde ", font=fonte(46, True), fill=TEXTO)
    d.text((48 + d.textlength("Saúde ", font=fonte(46, True)), 92),
           "em Comunidade", font=fonte(46, True), fill=VERDE)
    d.text((48, 152), "Grupos de apoio e informação confiável, cuidados pela comunidade.",
           font=fonte(19), fill=SUAVE)
    # ressalva
    d.rounded_rectangle([48, 192, 1152, 246], 16, fill="#fef3c7")
    d.text((70, 206), "⚠ Não diagnostica nem prescreve — emergência: 192 (SAMU) · Disque Saúde 136",
           font=fonte(18, True), fill="#78350f")
    numeros = [("4", "grupos de apoio"), ("85", "membros"),
               ("3", "encontros na semana"), ("2", "informações suspeitas")]
    for i, (valor, rotulo) in enumerate(numeros):
        x = 48 + i * 278
        d.rounded_rectangle([x, 266, x + 258, 368], 22, fill="white")
        d.text((x + 22, 282), valor, font=fonte(42, True),
               fill="#e11d48" if i == 3 else "#064e3b")
        d.text((x + 22, 334), rotulo, font=fonte(15), fill="#3f7d68")
    # grupos (cartões brancos)
    d.text((48, 392), "Grupos de apoio", font=fonte(21, True), fill=TEXTO)
    grupos = [("ATIVIDADE FÍSICA", "Caminhada do bairro", "34 membros · encontro em 2d"),
              ("MATERNIDADE", "Mães e bebês", "18 membros · encontro em 4d"),
              ("CESSAÇÃO DO TABAGISMO", "Viver sem cigarro", "12 membros · encontro em 6d")]
    for i, (tema, nome, detalhe) in enumerate(grupos):
        y = 428 + i * 92
        d.rounded_rectangle([48, y, 520, y + 80], 18, fill="white")
        d.text((70, y + 10), tema, font=fonte(12, True), fill="#059669")
        d.text((70, y + 28), nome, font=fonte(19, True), fill="#064e3b")
        d.text((70, y + 54), detalhe, font=fonte(14), fill="#3f7d68")
    # checagem
    d.text((556, 392), "Checagem de informação", font=fonte(21, True), fill=TEXTO)
    infos = [("Chá milagroso cura tudo em 7 dias", 0, "suspeito", "#e11d48"),
             ("Remédio caseiro substitui tratamento", 0, "suspeito", "#e11d48"),
             ("Mutirão de exames no posto", 70, "confiável", "#059669"),
             ("Calendário de vacinação atualizado", 95, "confiável", "#059669")]
    for i, (titulo, pontos, nivel, cor) in enumerate(infos):
        y = 428 + i * 70
        d.rounded_rectangle([556, y, 1152, y + 60], 16, fill=(10, 53, 39, 235),
                            outline=(255, 255, 255, 40))
        d.text((576, y + 8), titulo, font=fonte(16, True), fill=TEXTO)
        d.rounded_rectangle([1010, y + 8, 1132, y + 34], 13, fill=cor)
        d.text((1022, y + 12), f"{int(pontos * progresso)}/100", font=fonte(14, True),
               fill="white")
        d.rounded_rectangle([576, y + 40, 1132, y + 50], 5, fill=(255, 255, 255, 40))
        if pontos:
            d.rounded_rectangle([576, y + 40, 576 + int(556 * pontos / 100 * progresso),
                                 y + 50], 5, fill=cor)
    return img


def main():
    os.makedirs(RAIZ, exist_ok=True)
    quadro().save(os.path.join(RAIZ, "print.png"))
    quadros = [quadro(p / 10) for p in range(11)] + [quadro()] * 5
    quadros[0].save(os.path.join(RAIZ, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=240, loop=0)
    logo = """<svg xmlns="http://www.w3.org/2000/svg" width="120" height="120" viewBox="0 0 120 120">
<rect width="120" height="120" rx="28" fill="#06231a"/>
<circle cx="42" cy="48" r="17" fill="#ffffff"/>
<circle cx="78" cy="48" r="17" fill="#34d399"/>
<path d="M42 40 v16 M34 48 h16" stroke="#064e3b" stroke-width="6" stroke-linecap="round"/>
<path d="M70 48 l6 6 l11 -12" fill="none" stroke="#04281c" stroke-width="5" stroke-linecap="round"/>
<text x="60" y="104" text-anchor="middle" font-family="sans-serif" font-size="15"
 font-weight="700" fill="#eafff5">283</text></svg>
"""
    with open(os.path.join(RAIZ, "logo.svg"), "w", encoding="utf-8") as fh:
        fh.write(logo)
    print("assets gerados: print.png, demo.gif, logo.svg")


if __name__ == "__main__":
    main()
