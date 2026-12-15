package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG desenha, de forma determinística, as barras do resumo da demo.
func GraficoSVG() string {
	r, _ := Analisar(DadosDemo(), DataDemo)
	maior := 0.0
	for _, b := range r.Grafico {
		if b.Valor > maior {
			maior = b.Valor
		}
	}
	var s strings.Builder
	s.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Receita por serviço da demo do ARA 559">` + "\n")
	s.WriteString(`<rect width="820" height="460" fill="#fdf6e3"/>` + "\n")
	s.WriteString(`<text x="40" y="48" font-family="Georgia,serif" font-size="26" fill="#43331f">ARA 559 — Pet Shops & Veterinárias</text>` + "\n")
	s.WriteString(`<text x="40" y="74" font-family="Georgia,serif" font-size="14" fill="#8a6d3a">Receita por serviço (sem cancelados) · dados fictícios da demo</text>` + "\n")
	y := 116
	for _, b := range r.Grafico {
		largura := 0
		if maior > 0 {
			largura = int(b.Valor / maior * 400)
		}
		fmt.Fprintf(&s, `<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#43331f">%s</text>`+"\n", y+14, html.EscapeString(b.Nome))
		fmt.Fprintf(&s, `<rect x="260" y="%d" width="400" height="16" rx="4" fill="#ecd9ac"/>`+"\n", y)
		fmt.Fprintf(&s, `<rect x="260" y="%d" width="%d" height="16" rx="4" fill="#b03a2e"/>`+"\n", y, largura)
		fmt.Fprintf(&s, `<text x="675" y="%d" font-family="Georgia,serif" font-size="13" fill="#43331f">%s</text>`+"\n", y+14, html.EscapeString(b.Rotulo))
		y += 40
	}
	s.WriteString(`<text x="40" y="440" font-family="Georgia,serif" font-size="12" fill="#8a6d3a">Não orienta cuidado veterinário. Gráfico gerado pelo próprio ARA 559 (comando grafico).</text>` + "\n")
	s.WriteString("</svg>\n")
	return s.String()
}
