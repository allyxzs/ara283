package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const ajuda = `ARA 283 · Saúde em Comunidade — grupos de apoio e informação confiável

Uso:
  ara283 demo                     comunidade fictícia determinística (offline)
  ara283 checar <arquivo.json>    checa grupos/informações do arquivo
  ara283 grafico [saida.svg]      gráfico da checagem (padrão: stdout)
  ara283 serve                    página local em http://127.0.0.1:2830
  ara283 --version                versão
`

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "-h", "--help", "ajuda":
		fmt.Print(ajuda)
	case "--version":
		fmt.Printf("ara283 %s\n", versao)
	case "demo":
		analise, err := analisar(dadosDemo())
		if err != nil {
			return err
		}
		fmt.Print(relatorio(analise))
	case "checar":
		if len(args) < 2 {
			return fmt.Errorf("uso: ara283 checar <arquivo.json>")
		}
		conteudo, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var entrada Entrada
		if err := json.Unmarshal(conteudo, &entrada); err != nil {
			return fmt.Errorf("JSON inválido: %w", err)
		}
		analise, err := analisar(entrada)
		if err != nil {
			return err
		}
		fmt.Print(relatorio(analise))
	case "grafico":
		analise, err := analisar(dadosDemo())
		if err != nil {
			return err
		}
		svg := graficoSVG(analise)
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				return err
			}
			fmt.Printf("gráfico salvo em %s\n", args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		return servir()
	default:
		return fmt.Errorf("comando desconhecido: %s\n%s", args[0], ajuda)
	}
	return nil
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
