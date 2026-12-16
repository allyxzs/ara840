package main

// Storyboard e gráfico do ARA 840, gerados pelo próprio código.
// Determinísticos byte a byte; `make check` faz o diff do gráfico.

import (
	"fmt"
	"math"
	"strings"
)

// bonecoSVG desenha o personagem de massinha centrado em (cx, base),
// com altura h, rotação, squash e ângulo de braço; opacidade p/ onion.
func bonecoSVG(cx, base, h, rot, escalaY, braco, opacidade float64) string {
	troncoH := h * 0.52 * escalaY
	cabecaR := h * 0.17
	cabecaY := base - troncoH - cabecaR*1.7
	ombroY := base - troncoH + 4
	rad := braco * math.Pi / 180
	maoX := cx + math.Sin(rad)*h*0.34
	maoY := ombroY + math.Cos(rad)*h*0.34
	mao2X := cx - math.Sin(rad)*h*0.34
	mao2Y := ombroY - math.Cos(rad)*h*0.20
	return fmt.Sprintf(
		"<g opacity=\"%.2f\" transform=\"rotate(%.1f %.1f %.1f)\">"+
			"<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"#3a6ea8\" stroke-width=\"%.1f\" stroke-linecap=\"round\"/>"+
			"<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"#3a6ea8\" stroke-width=\"%.1f\" stroke-linecap=\"round\"/>"+
			"<ellipse cx=\"%.1f\" cy=\"%.1f\" rx=\"%.1f\" ry=\"%.1f\" fill=\"#3a6ea8\"/>"+
			"<circle cx=\"%.1f\" cy=\"%.1f\" r=\"%.1f\" fill=\"#f0b48a\"/>"+
			"<circle cx=\"%.1f\" cy=\"%.1f\" r=\"%.1f\" fill=\"#2b2620\"/>"+
			"<path d=\"M%.1f,%.1f q%.1f,%.1f %.1f,0\" fill=\"none\" stroke=\"#2b2620\" stroke-width=\"2\"/>"+
			"<ellipse cx=\"%.1f\" cy=\"%.1f\" rx=\"%.1f\" ry=\"%.1f\" fill=\"#ce4030\"/>"+
			"</g>",
		opacidade, rot, cx, base,
		cx, ombroY, maoX, maoY, h*0.09,
		cx, ombroY, mao2X, mao2Y, h*0.09,
		cx, base-troncoH/2, h*0.20, troncoH/2,
		cx, cabecaY, cabecaR,
		cx+cabecaR*0.35, cabecaY-cabecaR*0.15, cabecaR*0.14,
		cx+cabecaR*0.1, cabecaY+cabecaR*0.35, cabecaR*0.4, cabecaR*0.35, cabecaR*0.8,
		cx, cabecaY-cabecaR*0.92, cabecaR*0.85, cabecaR*0.42,
	)
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;")
	return r.Replace(s)
}

// storyboardSVG: 6 painéis (3×2) com as poses-chave, fantasma onion
// da pose anterior e a nota de captura de cada painel.
func storyboardSVG(c Config) string {
	a, _ := analisar(c)
	larg, alt := 980.0, 640.0
	painelL, painelA := 300.0, 238.0
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%.0f\" height=\"%.0f\" "+
		"viewBox=\"0 0 %.0f %.0f\" role=\"img\" aria-label=\"Storyboard do ARA 840: %s\">\n",
		larg, alt, larg, alt, escaparXML(c.Titulo))
	b.WriteString("<rect width=\"980\" height=\"640\" fill=\"#f4ecd8\"/>\n")
	fmt.Fprintf(&b, "<text x=\"30\" y=\"40\" font-family=\"Georgia,serif\" font-size=\"24\" "+
		"fill=\"#2b2620\">ARA 840 · Stop Motion — %s</text>\n", escaparXML(c.Titulo))
	fmt.Fprintf(&b, "<text x=\"30\" y=\"64\" font-family=\"Georgia,serif\" font-size=\"14\" "+
		"fill=\"#6b5f4a\">%s · %d quadros a %d fps (%.1f s) · câmera %s · onion skin %d · "+
		"captura estimada %s</text>\n",
		c.Acao, a.Quadros, c.FPS, c.DuracaoSegundos, c.Camera, c.OnionSkin, a.TempoCapturaTexto)
	for i, pose := range a.PosesChave {
		col, lin := i%3, i/3
		x0 := 30 + float64(col)*(painelL+20)
		y0 := 84 + float64(lin)*(painelA+34)
		fmt.Fprintf(&b, "<g><rect x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\" "+
			"fill=\"#cfe0e8\" stroke=\"#2b2620\" stroke-width=\"2.5\"/>\n", x0, y0, painelL, painelA)
		// cenário de papelão: montanha pintada + tampo da mesa
		fmt.Fprintf(&b, "<polygon points=\"%.0f,%.0f %.0f,%.0f %.0f,%.0f %.0f,%.0f\" fill=\"#7d9b76\"/>",
			x0, y0+painelA*0.62, x0+painelL*0.3, y0+painelA*0.3,
			x0+painelL*0.62, y0+painelA*0.52, x0+painelL, y0+painelA*0.62)
		fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\" fill=\"#a87c50\"/>",
			x0, y0+painelA*0.82, painelL, painelA*0.18)
		cx := x0 + painelL*pose.XPct/100
		base := y0 + painelA*pose.YPct/100 + 34
		if i > 0 && c.OnionSkin > 0 {
			ant := a.PosesChave[i-1]
			b.WriteString(bonecoSVG(x0+painelL*ant.XPct/100,
				y0+painelA*ant.YPct/100+34, 96, ant.Rotacao, ant.EscalaY, ant.Braco, 0.30))
		}
		b.WriteString(bonecoSVG(cx, base, 96, pose.Rotacao, pose.EscalaY, pose.Braco, 1))
		fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%.0f\" width=\"118\" height=\"24\" fill=\"#2b2620\"/>"+
			"<text x=\"%.0f\" y=\"%.0f\" font-family=\"Georgia,serif\" font-size=\"13\" "+
			"fill=\"#f4ecd8\">quadro %d · %.2f s</text>\n",
			x0+8, y0+8, x0+16, y0+25, pose.Quadro, pose.TempoS)
		fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%.0f\" font-family=\"Georgia,serif\" font-size=\"11.5\" "+
			"fill=\"#4a4033\">%s</text></g>\n", x0+2, y0+painelA+18, escaparXML(pose.Nota))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

// graficoSVG: trajetória x/y do boneco + deslocamento por quadro.
func graficoSVG() string {
	c := demoConfig()
	a := demo()
	total := c.quadros()
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"440\" " +
		"viewBox=\"0 0 760 440\" role=\"img\" aria-label=\"Trajetória e deslocamento " +
		"por quadro do ARA 840\">\n")
	b.WriteString("<rect width=\"760\" height=\"440\" fill=\"#f4ecd8\"/>\n")
	b.WriteString("<text x=\"36\" y=\"38\" font-family=\"Georgia,serif\" font-size=\"21\" " +
		"fill=\"#2b2620\">ARA 840 · Stop Motion — trajetória do boneco</text>\n")
	fmt.Fprintf(&b, "<text x=\"36\" y=\"60\" font-family=\"Georgia,serif\" font-size=\"13\" "+
		"fill=\"#6b5f4a\">demo: %s, %d quadros a %d fps, continuidade %s</text>\n",
		c.Acao, total, c.FPS, a.Continuidade)
	// painel da trajetória
	x0, y0, larg, alt := 56.0, 84.0, 300.0, 225.0
	fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\" "+
		"fill=\"#cfe0e8\" stroke=\"#b7a67e\"/>\n", x0, y0, larg, alt)
	fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\" fill=\"#a87c50\"/>\n",
		x0, y0+alt*0.82, larg, alt*0.18)
	var pontos []string
	desloc := make([]float64, 0, total-1)
	px, py, _, _, _ := c.poseEm(0)
	for i := 0; i < total; i++ {
		x, y, _, _, _ := c.poseEm(float64(i) / float64(total-1))
		pontos = append(pontos, fmt.Sprintf("%.1f,%.1f", x0+larg*x/100, y0+alt*y/100))
		if i > 0 {
			desloc = append(desloc, math.Hypot(x-px, y-py))
		}
		px, py = x, y
	}
	fmt.Fprintf(&b, "<polyline points=\"%s\" fill=\"none\" stroke=\"#ce4030\" "+
		"stroke-width=\"2.5\" stroke-dasharray=\"6 4\"/>\n", strings.Join(pontos, " "))
	for _, pose := range a.PosesChave {
		b.WriteString(bonecoSVG(x0+larg*pose.XPct/100, y0+alt*pose.YPct/100+16,
			52, pose.Rotacao, pose.EscalaY, pose.Braco, 0.9))
	}
	fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%.0f\" font-family=\"Georgia,serif\" font-size=\"12.5\" "+
		"fill=\"#6b5f4a\">poses-chave sobre a trajetória (tracejado)</text>\n", x0, y0+alt+24)
	// painel do deslocamento
	x1, y1, larg1, alt1 := 420.0, 84.0, 300.0, 225.0
	fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\" "+
		"fill=\"#fffdf4\" stroke=\"#b7a67e\"/>\n", x1, y1, larg1, alt1)
	teto := 0.01
	for _, d := range desloc {
		teto = math.Max(teto, d)
	}
	passo := larg1 / float64(len(desloc))
	for i, d := range desloc {
		h := alt1 * d / teto
		fmt.Fprintf(&b, "<rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" fill=\"#3a6ea8\"/>\n",
			x1+float64(i)*passo+0.5, y1+alt1-h, passo-1, h)
	}
	fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%.0f\" font-family=\"Georgia,serif\" font-size=\"12.5\" "+
		"fill=\"#6b5f4a\">deslocamento por quadro (%% da tela)</text>\n", x1, y1+alt1+24)
	fmt.Fprintf(&b, "<text x=\"36\" y=\"404\" font-family=\"Georgia,serif\" font-size=\"13.5\" "+
		"fill=\"#2b2620\">máximo %.2f%%/quadro · médio %.2f%%/quadro · captura estimada %s "+
		"(%d s por quadro)</text>\n</svg>\n",
		a.DeslocamentoMaxPct, a.DeslocamentoMedioPct, a.TempoCapturaTexto, c.SegundosPorQuadro)
	return b.String()
}
