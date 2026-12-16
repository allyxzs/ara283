package main

// Núcleo do ARA 283 — Saúde em Comunidade: grupos de apoio e checagem
// de informação. A checagem é uma triagem de sinais (fonte, autoria,
// data, promessas milagrosas), nunca um diagnóstico nem um veredito médico.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const dataReferencia = "2026-12-16"
const versao = "1.0.0"

const ressalvaSaude = "⚠ RESSALVA DE SAÚDE: este agente organiza grupos e ajuda a " +
	"desconfiar de informação duvidosa — ele NÃO diagnostica, NÃO prescreve e " +
	"NÃO substitui profissionais de saúde. Em emergência, ligue 192 (SAMU). " +
	"Para orientação, procure a unidade de saúde do seu bairro ou o Disque Saúde 136."

type Grupo struct {
	Nome              string `json:"nome"`
	Tema              string `json:"tema"`
	Membros           int    `json:"membros"`
	ProximoEncontroEm int    `json:"proximo_encontro_dias"`
	Moderador         string `json:"moderador"`
	Vagas             int    `json:"vagas"`
}

type Informacao struct {
	Titulo            string `json:"titulo"`
	Fonte             string `json:"fonte"`
	Afirmacao         string `json:"afirmacao"`
	FonteOficial      bool   `json:"fonte_oficial"`
	AutorIdentificado bool   `json:"autor_identificado"`
	TemData           bool   `json:"tem_data"`
	PromessaMilagrosa bool   `json:"promessa_milagrosa"`
	PedeCompartilhar  bool   `json:"pede_compartilhar_urgente"`
}

type Entrada struct {
	Grupos      []Grupo      `json:"grupos"`
	Informacoes []Informacao `json:"informacoes"`
}

type InfoChecada struct {
	Titulo    string   `json:"titulo"`
	Fonte     string   `json:"fonte"`
	Afirmacao string   `json:"afirmacao"`
	Pontuacao int      `json:"pontuacao"`
	Nivel     string   `json:"nivel"` // confiável | cautela | suspeito
	Motivos   []string `json:"motivos"`
}

type Resumo struct {
	Grupos          int `json:"grupos"`
	Membros         int `json:"membros"`
	EncontrosSemana int `json:"encontros_na_semana"`
	Informacoes     int `json:"informacoes"`
	Confiaveis      int `json:"confiaveis"`
	Cautela         int `json:"cautela"`
	Suspeitas       int `json:"suspeitas"`
}

type Analise struct {
	DataReferencia string        `json:"data_referencia"`
	Ressalva       string        `json:"ressalva"`
	Resumo         Resumo        `json:"resumo"`
	Grupos         []Grupo       `json:"grupos"`
	Informacoes    []InfoChecada `json:"informacoes"`
}

var (
	reSegredo = regexp.MustCompile(`(?i)\b(token|senha|password|api[_-]?key)\s*[:=]\s*\S+`)
	reBearer  = regexp.MustCompile(`(?i)\bbearer\s+\S+`)
	reEmail   = regexp.MustCompile(`\b([A-Za-z0-9._%+-])[A-Za-z0-9._%+-]*@`)
	reLongo   = regexp.MustCompile(`\b[A-Za-z0-9_\-]{24,}\b`)
)

// mascarar esconde segredos e e-mails que apareçam nos textos.
func mascarar(texto string) string {
	texto = reSegredo.ReplaceAllString(texto, "$1=•••")
	texto = reBearer.ReplaceAllString(texto, "Bearer •••")
	texto = reEmail.ReplaceAllString(texto, "$1•••@")
	return reLongo.ReplaceAllString(texto, "•••")
}

// checar pontua os sinais de uma informação (0–100) e explica o porquê.
func checar(info Informacao) InfoChecada {
	pontos := 50
	motivos := []string{}
	if info.FonteOficial {
		pontos += 25
		motivos = append(motivos, "+25 fonte oficial (órgão de saúde/universidade)")
	} else {
		motivos = append(motivos, "fonte não oficial — confira no site do órgão de saúde")
	}
	if info.AutorIdentificado {
		pontos += 10
		motivos = append(motivos, "+10 autor identificado")
	} else {
		pontos -= 10
		motivos = append(motivos, "−10 autor anônimo")
	}
	if info.TemData {
		pontos += 10
		motivos = append(motivos, "+10 tem data de publicação")
	} else {
		pontos -= 10
		motivos = append(motivos, "−10 sem data (pode ser antigo/reciclado)")
	}
	if info.PromessaMilagrosa {
		pontos -= 30
		motivos = append(motivos, "−30 promessa milagrosa/cura garantida é sinal clássico de golpe")
	}
	if info.PedeCompartilhar {
		pontos -= 15
		motivos = append(motivos, "−15 pede compartilhar com urgência (pressão emocional)")
	}
	if pontos < 0 {
		pontos = 0
	}
	if pontos > 100 {
		pontos = 100
	}
	nivel := "cautela"
	if pontos >= 70 {
		nivel = "confiável"
	} else if pontos < 40 {
		nivel = "suspeito"
	}
	return InfoChecada{
		Titulo: mascarar(info.Titulo), Fonte: mascarar(info.Fonte),
		Afirmacao: mascarar(info.Afirmacao), Pontuacao: pontos,
		Nivel: nivel, Motivos: motivos,
	}
}

func analisar(entrada Entrada) (Analise, error) {
	grupos := make([]Grupo, 0, len(entrada.Grupos))
	for _, g := range entrada.Grupos {
		if strings.TrimSpace(g.Nome) == "" {
			return Analise{}, fmt.Errorf("cada grupo precisa de 'nome'")
		}
		if g.Membros < 0 || g.Vagas < 0 {
			return Analise{}, fmt.Errorf("membros/vagas negativos no grupo %q", g.Nome)
		}
		g.Nome = mascarar(g.Nome)
		g.Moderador = mascarar(g.Moderador)
		grupos = append(grupos, g)
	}
	sort.SliceStable(grupos, func(i, j int) bool {
		if grupos[i].ProximoEncontroEm != grupos[j].ProximoEncontroEm {
			return grupos[i].ProximoEncontroEm < grupos[j].ProximoEncontroEm
		}
		return grupos[i].Nome < grupos[j].Nome
	})

	infos := make([]InfoChecada, 0, len(entrada.Informacoes))
	for _, info := range entrada.Informacoes {
		if strings.TrimSpace(info.Titulo) == "" {
			return Analise{}, fmt.Errorf("cada informação precisa de 'titulo'")
		}
		infos = append(infos, checar(info))
	}
	// mais suspeitas primeiro: é nelas que a comunidade deve agir
	sort.SliceStable(infos, func(i, j int) bool {
		if infos[i].Pontuacao != infos[j].Pontuacao {
			return infos[i].Pontuacao < infos[j].Pontuacao
		}
		return infos[i].Titulo < infos[j].Titulo
	})

	resumo := Resumo{Grupos: len(grupos), Informacoes: len(infos)}
	for _, g := range grupos {
		resumo.Membros += g.Membros
		if g.ProximoEncontroEm <= 7 {
			resumo.EncontrosSemana++
		}
	}
	for _, info := range infos {
		switch info.Nivel {
		case "confiável":
			resumo.Confiaveis++
		case "cautela":
			resumo.Cautela++
		default:
			resumo.Suspeitas++
		}
	}
	if grupos == nil {
		grupos = []Grupo{}
	}
	if infos == nil {
		infos = []InfoChecada{}
	}
	return Analise{DataReferencia: dataReferencia, Ressalva: ressalvaSaude,
		Resumo: resumo, Grupos: grupos, Informacoes: infos}, nil
}

func relatorio(a Analise) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Saúde em Comunidade — painel de %s\n", a.DataReferencia)
	fmt.Fprintf(&b, "%s\n\n", a.Ressalva)
	r := a.Resumo
	fmt.Fprintf(&b, "Grupos de apoio: %d (%d membros, %d encontros nesta semana)\n",
		r.Grupos, r.Membros, r.EncontrosSemana)
	fmt.Fprintf(&b, "Informações checadas: %d (%d confiáveis, %d cautela, %d suspeitas)\n\n",
		r.Informacoes, r.Confiaveis, r.Cautela, r.Suspeitas)
	b.WriteString("Grupos (próximo encontro primeiro):\n")
	if len(a.Grupos) == 0 {
		b.WriteString("  nenhum grupo cadastrado\n")
	}
	for _, g := range a.Grupos {
		fmt.Fprintf(&b, "  %s [%s] — %d membros, encontro em %dd, moderação de %s, %d vagas\n",
			g.Nome, g.Tema, g.Membros, g.ProximoEncontroEm, g.Moderador, g.Vagas)
	}
	b.WriteString("\nChecagem de informação (mais suspeitas primeiro):\n")
	if len(a.Informacoes) == 0 {
		b.WriteString("  nenhuma informação para checar\n")
	}
	for _, info := range a.Informacoes {
		fmt.Fprintf(&b, "  [%d/100 · %s] %s (%s)\n", info.Pontuacao, info.Nivel,
			info.Titulo, info.Fonte)
		for _, motivo := range info.Motivos {
			fmt.Fprintf(&b, "      %s\n", motivo)
		}
	}
	return b.String()
}
