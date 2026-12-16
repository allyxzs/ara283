package main

import (
	"fmt"
	"strings"
)

// graficoSVG desenha a pontuação de cada informação checada (determinístico).
func graficoSVG(a Analise) string {
	infos := a.Informacoes
	if len(infos) == 0 {
		infos = []InfoChecada{{Titulo: "—", Pontuacao: 0, Nivel: "cautela"}}
	}
	altura := 96 + 52*len(infos)
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"720\" height=\"%d\" viewBox=\"0 0 720 %d\" font-family=\"sans-serif\">\n", altura, altura)
	fmt.Fprintf(&b, "<rect width=\"720\" height=\"%d\" rx=\"18\" fill=\"#06231a\"/>\n", altura)
	b.WriteString("<text x=\"28\" y=\"40\" fill=\"#ffffff\" font-size=\"20\" font-weight=\"700\">Checagem de informação — Saúde em Comunidade</text>\n")
	fmt.Fprintf(&b, "<text x=\"28\" y=\"62\" fill=\"#9fd8c0\" font-size=\"13\">pontuação de sinais 0–100 · %s · ARA 283</text>\n", a.DataReferencia)
	for i, info := range infos {
		y := 84 + 52*i
		largura := 300 * info.Pontuacao / 100
		cor := "#fbbf24"
		if info.Nivel == "confiável" {
			cor = "#34d399"
		} else if info.Nivel == "suspeito" {
			cor = "#f43f5e"
		}
		titulo := info.Titulo
		if len([]rune(titulo)) > 34 {
			titulo = string([]rune(titulo)[:33]) + "…"
		}
		fmt.Fprintf(&b, "<text x=\"28\" y=\"%d\" fill=\"#eafff5\" font-size=\"13\">%s</text>\n", y+17, escaparXML(titulo))
		fmt.Fprintf(&b, "<rect x=\"320\" y=\"%d\" width=\"300\" height=\"24\" rx=\"12\" fill=\"#ffffff\" opacity=\"0.14\"/>\n", y)
		fmt.Fprintf(&b, "<rect x=\"320\" y=\"%d\" width=\"%d\" height=\"24\" rx=\"12\" fill=\"%s\"/>\n", y, largura, cor)
		fmt.Fprintf(&b, "<text x=\"632\" y=\"%d\" fill=\"#ffffff\" font-size=\"14\" font-weight=\"700\">%d</text>\n", y+17, info.Pontuacao)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;")
	return r.Replace(s)
}
