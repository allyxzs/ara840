package main

// Servidor da mesa de animação: escuta SÓ em 127.0.0.1, sem log de
// acesso, Cache-Control: no-store.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/plano", apiPlano)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 840 — mesa de animação em http://127.0.0.1:%d (só nesta máquina; Ctrl+C apaga a luz)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "quadro não encontrado nesta mesa")
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		erroJSON(w, http.StatusMethodNotAllowed, "use GET nesta rota")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML))
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ara840", "porta": 8400,
		"nome": "Stop Motion", "versao": versao,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	escreverJSON(w, http.StatusOK, demo())
}

func apiPlano(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		erroJSON(w, http.StatusMethodNotAllowed, "use POST nesta rota")
		return
	}
	corpo, err := io.ReadAll(io.LimitReader(r.Body, 65536))
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "corpo ilegível")
		return
	}
	cfg, err := configDeJSON(corpo)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	analise, err := analisar(cfg)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, analise)
}

// portaDeArg lê a porta opcional do comando serve.
func portaDeArg(args []string) (int, error) {
	if len(args) < 2 {
		return 8400, nil
	}
	p, err := strconv.Atoi(args[1])
	if err != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("porta inválida: %s", args[1])
	}
	return p, nil
}
