package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoValores(t *testing.T) {
	r := RelatorioDemo()
	if len(r.Arquivos) != 2 || r.Adicionadas != 8 || r.Removidas != 2 {
		t.Fatalf("arquivos/linhas: %v +%d/-%d", r.Arquivos, r.Adicionadas, r.Removidas)
	}
	if len(r.Achados) != 7 || r.PorSeveridade["alta"] != 2 || r.PorSeveridade["media"] != 3 || r.PorSeveridade["baixa"] != 2 {
		t.Fatalf("achados: %+v", r.PorSeveridade)
	}
	if r.Nota != 43 || r.Veredito != "pedir mudanças" || r.TemTeste {
		t.Fatalf("nota/veredito: %d %q teste=%v", r.Nota, r.Veredito, r.TemTeste)
	}
}

func TestSegredoMascarado(t *testing.T) {
	for _, a := range RelatorioDemo().Achados {
		if strings.Contains(a.Trecho, "sk-ficticio") {
			t.Fatalf("segredo vazou no trecho: %s", a.Trecho)
		}
	}
}

func TestDemoIgualExemplo(t *testing.T) {
	b, err := os.ReadFile("exemplo/revisao.diff")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != DiffDemo {
		t.Fatal("exemplo/revisao.diff difere da demo embutida")
	}
}

func TestDiffLimpoComTeste(t *testing.T) {
	diff := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1,2 @@\n package a\n+func Soma(a, b int) int { return a + b }\n" +
		"diff --git a/a_test.go b/a_test.go\n--- a/a_test.go\n+++ b/a_test.go\n@@ -1 +1,2 @@\n package a\n+func TestSoma(t *testing.T) {}\n"
	r := AnalisarDiff(diff)
	if r.Nota != 100 || r.Veredito != "aprovado" || !r.TemTeste || len(r.Achados) != 0 {
		t.Fatalf("esperava prova limpa: %+v", r)
	}
}

func TestRegrasSQLCatchAnyLonga(t *testing.T) {
	longa := "+" + strings.Repeat("x", 120)
	diff := "+++ b/q.ts\n@@ -1 +1,4 @@\n+const q = \"SELECT * FROM t WHERE id=\" + id;\n+let v: any = 1;\n" + longa + "\n"
	r := AnalisarDiff(diff)
	regras := map[string]bool{}
	for _, a := range r.Achados {
		regras[a.Regra] = true
	}
	for _, esperada := range []string{"sql-concatenado", "any-explicito", "linha-longa", "sem-teste"} {
		if !regras[esperada] {
			t.Errorf("regra %s não disparou: %v", esperada, regras)
		}
	}
}

func TestLinhasRemovidasNaoMarcam(t *testing.T) {
	diff := "+++ b/a.ts\n@@ -1,2 +1 @@\n-const senha = \"abc12345\";\n const ok = 1;\n"
	r := AnalisarDiff(diff)
	if len(r.Achados) != 0 || r.Removidas != 1 {
		t.Fatalf("linha removida não devia marcar: %+v", r.Achados)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "segredo-no-codigo") {
		t.Fatal("gráfico não determinístico ou sem regras")
	}
	b, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != GraficoSVG() {
		t.Fatal("assets/grafico.svg difere do gerado")
	}
}
