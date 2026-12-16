package main

import (
	"strings"
	"testing"
)

func TestDemoConferida(t *testing.T) {
	a := demo()
	if a.Quadros != 48 || a.FPS != 12 || a.DuracaoS != 4 {
		t.Fatalf("demo inesperada: %+v", a)
	}
	if a.Continuidade != "suave" {
		t.Fatalf("continuidade = %s, esperado suave (máx %.2f)", a.Continuidade, a.DeslocamentoMaxPct)
	}
	if a.TempoCapturaMin != 32 || a.TempoCapturaTexto != "32 min" {
		t.Fatalf("captura = %.1f min (%s), esperado 32 min", a.TempoCapturaMin, a.TempoCapturaTexto)
	}
	if len(a.PosesChave) != 6 || len(a.Checklist) != 7 {
		t.Fatalf("poses %d checklist %d", len(a.PosesChave), len(a.Checklist))
	}
}

func TestPosesChave(t *testing.T) {
	poses := demoConfig().posesChave()
	if poses[0].Quadro != 0 || poses[5].Quadro != 47 {
		t.Fatalf("quadros extremos: %d..%d", poses[0].Quadro, poses[5].Quadro)
	}
	if poses[0].XPct >= poses[5].XPct {
		t.Fatalf("boneco não atravessa: %.1f -> %.1f", poses[0].XPct, poses[5].XPct)
	}
	for i := 1; i < len(poses); i++ {
		if poses[i].Quadro <= poses[i-1].Quadro {
			t.Fatalf("poses fora de ordem no índice %d", i)
		}
	}
}

func TestAcoes(t *testing.T) {
	for _, acao := range acoes {
		c := demoConfig()
		c.Acao = acao
		a, err := analisar(c)
		if err != nil {
			t.Fatalf("%s: %v", acao, err)
		}
		if a.DeslocamentoMaxPct <= 0 {
			t.Fatalf("%s não se move", acao)
		}
		// pose dentro da tela em toda a cena
		for i := 0; i <= 20; i++ {
			x, y, _, esc, _ := c.poseEm(float64(i) / 20)
			if x < 0 || x > 100 || y < 0 || y > 100 || esc <= 0 {
				t.Fatalf("%s fora da tela em p=%.2f: x=%.1f y=%.1f esc=%.2f",
					acao, float64(i)/20, x, y, esc)
			}
		}
	}
}

func TestContinuidadePicotada(t *testing.T) {
	c := demoConfig()
	c.Acao = "voar"
	c.DuracaoSegundos = 1
	c.FPS = 6
	a, err := analisar(c)
	if err != nil {
		t.Fatal(err)
	}
	if a.Continuidade != "picotada" {
		t.Fatalf("continuidade = %s (máx %.2f), esperado picotada",
			a.Continuidade, a.DeslocamentoMaxPct)
	}
	achou := false
	for _, aviso := range a.Avisos {
		if strings.Contains(aviso, "salto grande") {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("sem aviso de salto: %v", a.Avisos)
	}
}

func TestValidacao(t *testing.T) {
	ruins := []Config{
		{Acao: "correr"},
		{Camera: "drone"},
		{DuracaoSegundos: 0.1},
		{FPS: 60},
		{OnionSkin: 9},
		{SegundosPorQuadro: 1},
	}
	for _, ruim := range ruins {
		c := demoConfig()
		if ruim.Acao != "" {
			c.Acao = ruim.Acao
		}
		if ruim.Camera != "" {
			c.Camera = ruim.Camera
		}
		if ruim.DuracaoSegundos != 0 {
			c.DuracaoSegundos = ruim.DuracaoSegundos
		}
		if ruim.FPS != 0 {
			c.FPS = ruim.FPS
		}
		if ruim.OnionSkin != 0 {
			c.OnionSkin = ruim.OnionSkin
		}
		if ruim.SegundosPorQuadro != 0 {
			c.SegundosPorQuadro = ruim.SegundosPorQuadro
		}
		if err := c.validar(); err == nil {
			t.Fatalf("config ruim aceita: %+v", c)
		}
	}
}

func TestConfigExemplo(t *testing.T) {
	c, err := carregarConfig("exemplo/cena.json")
	if err != nil {
		t.Fatal(err)
	}
	if c.Acao != "caminhar" || c.quadros() != 48 || c.OnionSkin != 2 {
		t.Fatalf("exemplo inesperado: %+v", c)
	}
}

func TestStoryboardEGrafico(t *testing.T) {
	svg := storyboardSVG(demoConfig())
	if svg != storyboardSVG(demoConfig()) {
		t.Fatal("storyboard não determinístico")
	}
	for _, trecho := range []string{"ARA 840", "quadro 0", "quadro 47", "onion skin 2"} {
		if !strings.Contains(svg, trecho) {
			t.Fatalf("storyboard sem %q", trecho)
		}
	}
	g := graficoSVG()
	if g != graficoSVG() || !strings.Contains(g, "trajetória") {
		t.Fatal("gráfico não determinístico ou sem título")
	}
}

func TestFormatarDuracao(t *testing.T) {
	casos := map[float64]string{32: "32 min", 60: "1 h", 95: "1 h 35 min", 125: "2 h 05 min"}
	for min, esperado := range casos {
		if got := formatarDuracao(min); got != esperado {
			t.Fatalf("formatarDuracao(%.0f) = %s, esperado %s", min, got, esperado)
		}
	}
}
