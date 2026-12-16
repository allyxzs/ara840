package main

// Núcleo do ARA 840 — Stop Motion: plano de captura quadro a quadro
// para animar objetos reais (massinha, bonecos, recortes) na mesa.
// Calcula quadros, poses, onion skin, continuidade do movimento e o
// tempo de captura; desenha o storyboard em SVG. Só biblioteca padrão.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
)

const versao = "1.0.0"

var acoes = []string{"caminhar", "pular", "dancar", "voar"}
var cameras = []string{"fixa", "pan", "zoom"}

type Config struct {
	Titulo            string  `json:"titulo"`
	Acao              string  `json:"acao"`
	DuracaoSegundos   float64 `json:"duracao_segundos"`
	FPS               int     `json:"fps"`
	Largura           int     `json:"largura"`
	Altura            int     `json:"altura"`
	OnionSkin         int     `json:"onion_skin"` // quadros fantasma de referência
	Camera            string  `json:"camera"`
	SegundosPorQuadro int     `json:"segundos_por_quadro"`
}

func configPadrao() Config {
	return Config{
		Titulo: "O boneco atravessa a mesa", Acao: "caminhar",
		DuracaoSegundos: 4, FPS: 12, Largura: 1280, Altura: 720,
		OnionSkin: 2, Camera: "fixa", SegundosPorQuadro: 40,
	}
}

func (c *Config) aplicarPadroes() {
	p := configPadrao()
	if c.Titulo == "" {
		c.Titulo = p.Titulo
	}
	if c.Acao == "" {
		c.Acao = p.Acao
	}
	if c.DuracaoSegundos == 0 {
		c.DuracaoSegundos = p.DuracaoSegundos
	}
	if c.FPS == 0 {
		c.FPS = p.FPS
	}
	if c.Largura == 0 {
		c.Largura = p.Largura
	}
	if c.Altura == 0 {
		c.Altura = p.Altura
	}
	if c.Camera == "" {
		c.Camera = p.Camera
	}
	if c.SegundosPorQuadro == 0 {
		c.SegundosPorQuadro = p.SegundosPorQuadro
	}
}

func contem(lista []string, v string) bool {
	for _, item := range lista {
		if item == v {
			return true
		}
	}
	return false
}

func (c Config) validar() error {
	if !contem(acoes, c.Acao) {
		return fmt.Errorf("ação desconhecida: %s (use %s)", c.Acao, strings.Join(acoes, ", "))
	}
	if !contem(cameras, c.Camera) {
		return fmt.Errorf("câmera desconhecida: %s (use %s)", c.Camera, strings.Join(cameras, ", "))
	}
	if c.DuracaoSegundos < 0.5 || c.DuracaoSegundos > 600 {
		return fmt.Errorf("duracao_segundos deve ficar entre 0.5 e 600")
	}
	if c.FPS < 1 || c.FPS > 30 {
		return fmt.Errorf("fps deve ficar entre 1 e 30 (stop motion clássico: 12 ou 24)")
	}
	if c.Largura < 160 || c.Largura > 7680 || c.Altura < 160 || c.Altura > 7680 {
		return fmt.Errorf("largura/altura devem ficar entre 160 e 7680")
	}
	if c.OnionSkin < 0 || c.OnionSkin > 5 {
		return fmt.Errorf("onion_skin deve ficar entre 0 e 5 quadros fantasma")
	}
	if c.SegundosPorQuadro < 5 || c.SegundosPorQuadro > 600 {
		return fmt.Errorf("segundos_por_quadro deve ficar entre 5 e 600")
	}
	return nil
}

func carregarConfig(caminho string) (Config, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return Config{}, err
	}
	return configDeJSON(dados)
}

func configDeJSON(dados []byte) (Config, error) {
	var c Config
	if err := json.Unmarshal(dados, &c); err != nil {
		return Config{}, fmt.Errorf("configuração inválida: %v", err)
	}
	c.aplicarPadroes()
	if err := c.validar(); err != nil {
		return Config{}, err
	}
	return c, nil
}

// Pose é a posição do boneco num quadro, em % da tela.
type Pose struct {
	Quadro   int     `json:"quadro"`
	TempoS   float64 `json:"tempo_s"`
	XPct     float64 `json:"x_pct"`
	YPct     float64 `json:"y_pct"`
	Rotacao  float64 `json:"rotacao_graus"`
	EscalaY  float64 `json:"escala_y"`
	Braco    float64 `json:"braco_graus"`
	Nota     string  `json:"nota,omitempty"`
}

func suave(t float64) float64 { return t * t * (3 - 2*t) }
func arred(v float64, casas int) float64 {
	f := math.Pow(10, float64(casas))
	return math.Round(v*f) / f
}

func (c Config) quadros() int {
	return int(math.Round(c.DuracaoSegundos * float64(c.FPS)))
}

// poseEm devolve a pose no progresso p ∈ [0,1] da cena.
func (c Config) poseEm(p float64) (x, y, rot, escalaY, braco float64) {
	switch c.Acao {
	case "pular":
		x = 14 + 72*p
		y = 78 - 46*math.Sin(math.Pi*p)
		rot = 14 * math.Sin(2*math.Pi*p)
		// squash nas pontas (agacha antes e depois do salto)
		escalaY = 1 - 0.32*math.Pow(math.Abs(math.Cos(math.Pi*p)), 6)
		braco = -120 * math.Sin(math.Pi*p)
	case "dancar":
		x = 50 + 19*math.Sin(4*math.Pi*p)
		y = 78 - 9*math.Abs(math.Sin(6*math.Pi*p))
		rot = 17 * math.Sin(4*math.Pi*p)
		escalaY = 1 - 0.14*math.Abs(math.Cos(6*math.Pi*p))
		braco = 80 * math.Sin(6*math.Pi*p)
	case "voar":
		x = 8 + 84*p
		y = 72 - 40*math.Sin(math.Pi*p)
		rot = -16 + 26*p
		escalaY = 1
		braco = -70 + 24*math.Sin(8*math.Pi*p)
	default: // caminhar
		x = 8 + 84*suave(p)
		passos := math.Max(2, math.Round(c.DuracaoSegundos*2))
		y = 78 - 2.4*math.Abs(math.Sin(math.Pi*passos*p))
		rot = 4.5 * math.Sin(2*math.Pi*passos*p)
		escalaY = 1 - 0.06*math.Abs(math.Cos(math.Pi*passos*p))
		braco = 42 * math.Sin(2*math.Pi*passos*p)
	}
	// movimento de câmera desloca o enquadramento, não o boneco
	switch c.Camera {
	case "pan":
		x -= 6 * (p - 0.5)
	case "zoom":
		x = 50 + (x-50)*(1+0.22*p)
		y = 62 + (y-62)*(1+0.22*p)
	}
	return
}

func notaDaPose(acao string, p float64) string {
	fases := []struct {
		ate  float64
		nota string
	}{
		{0.02, "pose inicial: marque com fita no cenário"},
		{0.22, "antecipação: recue antes do movimento"},
		{0.62, "ação principal: avance em incrementos iguais"},
		{0.85, "desaceleração: incrementos menores"},
		{1.01, "pose final: segure 4 quadros iguais"},
	}
	_ = acao
	for _, f := range fases {
		if p <= f.ate {
			return f.nota
		}
	}
	return ""
}

// PosesChave: 6 poses do storyboard (0%, 20%, …, 100%).
func (c Config) posesChave() []Pose {
	total := c.quadros()
	poses := make([]Pose, 0, 6)
	for i := 0; i < 6; i++ {
		p := float64(i) / 5
		quadro := int(math.Round(p * float64(total-1)))
		x, y, rot, esc, braco := c.poseEm(p)
		poses = append(poses, Pose{
			Quadro: quadro, TempoS: arred(float64(quadro)/float64(c.FPS), 2),
			XPct: arred(x, 1), YPct: arred(y, 1), Rotacao: arred(rot, 1),
			EscalaY: arred(esc, 2), Braco: arred(braco, 0),
			Nota: notaDaPose(c.Acao, p),
		})
	}
	return poses
}

type Analise struct {
	Titulo               string   `json:"titulo"`
	Acao                 string   `json:"acao"`
	Camera               string   `json:"camera"`
	DuracaoS             float64  `json:"duracao_s"`
	FPS                  int      `json:"fps"`
	Quadros              int      `json:"quadros"`
	Largura              int      `json:"largura"`
	Altura               int      `json:"altura"`
	OnionSkin            int      `json:"onion_skin"`
	DeslocamentoMaxPct   float64  `json:"deslocamento_max_pct_por_quadro"`
	DeslocamentoMedioPct float64  `json:"deslocamento_medio_pct_por_quadro"`
	Continuidade         string   `json:"continuidade"`
	TempoCapturaMin      float64  `json:"tempo_captura_min"`
	TempoCapturaTexto    string   `json:"tempo_captura_texto"`
	PosesChave           []Pose   `json:"poses_chave"`
	Checklist            []string `json:"checklist"`
	Avisos               []string `json:"avisos"`
}

func formatarDuracao(minutos float64) string {
	if minutos < 60 {
		return fmt.Sprintf("%.0f min", minutos)
	}
	h := int(minutos) / 60
	m := int(math.Round(minutos)) % 60
	if m == 0 {
		return fmt.Sprintf("%d h", h)
	}
	return fmt.Sprintf("%d h %02d min", h, m)
}

func analisar(c Config) (Analise, error) {
	if err := c.validar(); err != nil {
		return Analise{}, err
	}
	total := c.quadros()
	maximo, soma := 0.0, 0.0
	px, py, _, _, _ := c.poseEm(0)
	for i := 1; i < total; i++ {
		x, y, _, _, _ := c.poseEm(float64(i) / float64(total-1))
		d := math.Hypot(x-px, y-py)
		maximo = math.Max(maximo, d)
		soma += d
		px, py = x, y
	}
	medio := 0.0
	if total > 1 {
		medio = soma / float64(total-1)
	}
	continuidade := "suave"
	avisos := []string{}
	switch {
	case maximo > 9:
		continuidade = "picotada"
		avisos = append(avisos, "salto grande entre quadros: aumente o fps ou a duração, ou encurte o trajeto")
	case maximo > 5.5:
		continuidade = "aceitável"
		avisos = append(avisos, "movimento rápido: confira no onion skin se o olho acompanha")
	}
	if c.FPS < 8 {
		avisos = append(avisos, "abaixo de 8 fps o movimento vira apresentação de slides")
	}
	if c.OnionSkin == 0 {
		avisos = append(avisos, "sem onion skin é fácil perder a continuidade: ligue 1–2 quadros fantasma")
	}
	if c.Camera != "fixa" {
		avisos = append(avisos, "câmera em movimento exige trilho/marcações: desloque em incrementos medidos")
	}
	capturaMin := float64(total*c.SegundosPorQuadro) / 60
	return Analise{
		Titulo: c.Titulo, Acao: c.Acao, Camera: c.Camera,
		DuracaoS: c.DuracaoSegundos, FPS: c.FPS, Quadros: total,
		Largura: c.Largura, Altura: c.Altura, OnionSkin: c.OnionSkin,
		DeslocamentoMaxPct:   arred(maximo, 2),
		DeslocamentoMedioPct: arred(medio, 2),
		Continuidade:         continuidade,
		TempoCapturaMin:      arred(capturaMin, 1),
		TempoCapturaTexto:    formatarDuracao(capturaMin),
		PosesChave:           c.posesChave(),
		Checklist: []string{
			"tripé travado e câmera no modo manual (foco, exposição e balanço de branco fixos)",
			"luz constante: feche a cortina e use a mesma lâmpada do início ao fim",
			"disparador remoto ou temporizador para não tremer o quadro",
			"marque a posição dos pés/objetos com fita crepe no cenário",
			fmt.Sprintf("onion skin ligado com %d quadro(s) fantasma de referência", c.OnionSkin),
			"fotografe 2 quadros de segurança da pose inicial e da final",
			"anote na claquete: cena, quadro e qualquer objeto que cair",
		},
		Avisos: avisos,
	}, nil
}

func demoConfig() Config { return configPadrao() }

func demo() Analise {
	a, _ := analisar(demoConfig())
	return a
}
