package main

import (
	"fmt"
	"sort"
	"strings"
)

// GraficoSVG desenha as marcas da demo por regra (determinístico).
func GraficoSVG() string {
	rel := RelatorioDemo()
	porRegra := map[string]int{}
	sevRegra := map[string]string{}
	for _, a := range rel.Achados {
		porRegra[a.Regra]++
		sevRegra[a.Regra] = a.Severidade
	}
	regras := make([]string, 0, len(porRegra))
	for r := range porRegra {
		regras = append(regras, r)
	}
	sort.Strings(regras)
	cores := map[string]string{"alta": "#b3261e", "media": "#d97706", "baixa": "#5b7a3a"}
	var b strings.Builder
	altura := 70 + len(regras)*34
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="720" height="%d" viewBox="0 0 720 %d">`+"\n", altura, altura)
	b.WriteString(`<rect width="720" height="100%" fill="#f7f0dd"/>` + "\n")
	fmt.Fprintf(&b, `<text x="24" y="34" font-family="Georgia,serif" font-size="20" fill="#2b2118">ARA 703 — marcas de lápis vermelho por regra (demo)</text>`+"\n")
	fmt.Fprintf(&b, `<text x="24" y="56" font-family="Georgia,serif" font-size="13" fill="#6b5b45">nota %d/100 · %s · %d achados em +%d linhas</text>`+"\n",
		rel.Nota, rel.Veredito, len(rel.Achados), rel.Adicionadas)
	for i, r := range regras {
		y := 78 + i*34
		largura := porRegra[r] * 160
		fmt.Fprintf(&b, `<text x="24" y="%d" font-family="monospace" font-size="13" fill="#2b2118">%s</text>`+"\n", y+15, r)
		fmt.Fprintf(&b, `<rect x="250" y="%d" width="%d" height="20" fill="%s"/>`+"\n", y, largura, cores[sevRegra[r]])
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="#2b2118">%d (%s)</text>`+"\n", 258+largura, y+15, porRegra[r], sevRegra[r])
	}
	b.WriteString("</svg>\n")
	return b.String()
}
