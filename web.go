package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const porta = 2830

func escreverJSON(w http.ResponseWriter, codigo int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(valor)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(paginaHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK,
			map[string]any{"ok": true, "agente": "ara283", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		analise, _ := analisar(dadosDemo())
		escreverJSON(w, http.StatusOK, analise)
	})
	mux.HandleFunc("/api/checar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed,
				map[string]string{"erro": "use POST"})
			return
		}
		var entrada Entrada
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&entrada); err != nil {
			escreverJSON(w, http.StatusBadRequest,
				map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		analise, err := analisar(entrada)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, analise)
	})
	return mux
}

func servir() error {
	fmt.Printf("ARA 283 · Saúde em Comunidade em http://127.0.0.1:%d (Ctrl+C para sair)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoMux())
}
