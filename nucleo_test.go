package main

import (
	"strings"
	"testing"
)

func TestDemoResumoEOrdem(t *testing.T) {
	a, err := analisar(dadosDemo())
	if err != nil {
		t.Fatal(err)
	}
	if a.Resumo.Grupos != 4 || a.Resumo.Membros != 85 || a.Resumo.EncontrosSemana != 3 {
		t.Fatalf("resumo de grupos inesperado: %+v", a.Resumo)
	}
	if a.Resumo.Confiaveis != 2 || a.Resumo.Suspeitas != 2 || a.Resumo.Cautela != 0 {
		t.Fatalf("resumo da checagem inesperado: %+v", a.Resumo)
	}
	if a.Grupos[0].Nome != "Caminhada do bairro" {
		t.Fatalf("grupo mais próximo deveria vir primeiro: %s", a.Grupos[0].Nome)
	}
	// mais suspeitas primeiro, oficial por último
	if a.Informacoes[0].Pontuacao != 0 || a.Informacoes[3].Pontuacao != 95 {
		t.Fatalf("ordem/pontuação inesperada: %+v", a.Informacoes)
	}
	if !strings.Contains(a.Ressalva, "192") || !strings.Contains(relatorio(a), "RESSALVA") {
		t.Fatal("ressalva de saúde ausente")
	}
}

func TestChecarSinais(t *testing.T) {
	boa := checar(Informacao{Titulo: "x", FonteOficial: true,
		AutorIdentificado: true, TemData: true})
	if boa.Pontuacao != 95 || boa.Nivel != "confiável" {
		t.Fatalf("info oficial mal pontuada: %+v", boa)
	}
	ruim := checar(Informacao{Titulo: "x", PromessaMilagrosa: true,
		PedeCompartilhar: true})
	if ruim.Pontuacao != 0 || ruim.Nivel != "suspeito" || len(ruim.Motivos) != 5 {
		t.Fatalf("info suspeita mal pontuada: %+v", ruim)
	}
	media := checar(Informacao{Titulo: "x", AutorIdentificado: true})
	if media.Nivel != "cautela" {
		t.Fatalf("info média deveria ser cautela: %+v", media)
	}
}

func TestMascarar(t *testing.T) {
	if strings.Contains(mascarar("token=abc123 no grupo"), "abc123") {
		t.Fatal("token vazou")
	}
	if strings.Contains(mascarar("escreva para maria@exemplo.com"), "maria@") {
		t.Fatal("e-mail vazou")
	}
}

func TestValidacaoEVazio(t *testing.T) {
	if _, err := analisar(Entrada{Grupos: []Grupo{{Membros: 1}}}); err == nil {
		t.Fatal("grupo sem nome deveria falhar")
	}
	if _, err := analisar(Entrada{Informacoes: []Informacao{{Fonte: "x"}}}); err == nil {
		t.Fatal("informação sem título deveria falhar")
	}
	a, err := analisar(Entrada{})
	if err != nil || a.Resumo.Grupos != 0 {
		t.Fatalf("vazio deveria analisar: %+v %v", a, err)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, _ := analisar(dadosDemo())
	b, _ := analisar(dadosDemo())
	if graficoSVG(a) != graficoSVG(b) {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(graficoSVG(a), "95") {
		t.Fatal("gráfico sem a pontuação oficial")
	}
}
