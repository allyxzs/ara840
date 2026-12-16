package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const ajuda = `ARA 840 — Stop Motion
A mesa de animação acende e o boneco de massinha anda quadro a
quadro: plano de captura, storyboard e continuidade, 100% local
(Go, só biblioteca padrão).

Uso:
  ara840 demo [--json]                    demonstração determinística
  ara840 plano <cena.json> [--json]       quadros, poses, continuidade, tempo
  ara840 storyboard <cena.json> <saida.svg>
                                          6 painéis com poses-chave e onion skin
  ara840 grafico [arquivo]                trajetória + deslocamento (SVG)
                                          (padrão: assets/grafico.svg)
  ara840 serve [porta]                    mesa de animação em http://127.0.0.1:8400
  ara840 --version | --help

Ações: caminhar, pular, dancar, voar. Câmeras: fixa, pan, zoom.
Nada é enviado para a rede: o servidor escuta só em 127.0.0.1.
`

func falhar(codigo int, formato string, args ...any) {
	fmt.Fprintf(os.Stderr, "erro: "+formato+"\n", args...)
	os.Exit(codigo)
}

func imprimirAnalise(a Analise) {
	fmt.Printf("%s · %s · câmera %s\n", a.Titulo, a.Acao, a.Camera)
	fmt.Printf("%d quadros a %d fps = %.1f s de filme (%dx%d) · onion skin %d\n",
		a.Quadros, a.FPS, a.DuracaoS, a.Largura, a.Altura, a.OnionSkin)
	fmt.Printf("continuidade %s: deslocamento máx. %.2f%% e médio %.2f%% da tela por quadro\n",
		a.Continuidade, a.DeslocamentoMaxPct, a.DeslocamentoMedioPct)
	fmt.Printf("tempo de captura estimado: %s\n", a.TempoCapturaTexto)
	fmt.Println("poses-chave:")
	for _, p := range a.PosesChave {
		fmt.Printf("  quadro %3d (%4.2f s) x=%5.1f%% y=%5.1f%% rot=%5.1f° — %s\n",
			p.Quadro, p.TempoS, p.XPct, p.YPct, p.Rotacao, p.Nota)
	}
	for _, aviso := range a.Avisos {
		fmt.Printf("aviso: %s\n", aviso)
	}
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 840 Stop Motion %s\n", versao)
	case "demo":
		a := demo()
		if len(args) > 1 && args[1] == "--json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(a)
		} else {
			fmt.Println("ARA 840 · Stop Motion — demo determinística (2026-12-16)")
			imprimirAnalise(a)
		}
	case "plano":
		if len(args) < 2 {
			falhar(2, "uso: ara840 plano <cena.json> [--json]")
		}
		cfg, err := carregarConfig(args[1])
		if err != nil {
			falhar(1, "%v", err)
		}
		a, err := analisar(cfg)
		if err != nil {
			falhar(1, "%v", err)
		}
		if len(args) > 2 && args[2] == "--json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(a)
		} else {
			imprimirAnalise(a)
			fmt.Println("checklist de captura:")
			for _, item := range a.Checklist {
				fmt.Printf("  □ %s\n", item)
			}
		}
	case "storyboard":
		if len(args) != 3 {
			falhar(2, "uso: ara840 storyboard <cena.json> <saida.svg>")
		}
		cfg, err := carregarConfig(args[1])
		if err != nil {
			falhar(1, "%v", err)
		}
		svg := storyboardSVG(cfg)
		if err := os.WriteFile(args[2], []byte(svg), 0o644); err != nil {
			falhar(1, "%v", err)
		}
		fmt.Printf("storyboard gravado em %s (%d bytes, 6 painéis)\n", args[2], len(svg))
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(1, "%v", err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta, err := portaDeArg(args)
		if err != nil {
			falhar(2, "%v", err)
		}
		if err := servir(porta); err != nil {
			falhar(1, "%v", err)
		}
	default:
		falhar(2, "comando desconhecido: %s\n\n%s", args[0], ajuda)
	}
}
