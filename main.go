package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"
const porta = 7030

func uso() {
	fmt.Print(`ARA 703 — Code Reviewer (mesa de revisor de jornal)
Revisão local de diffs com contexto e sugestões claras. Nada sai da máquina.

Uso:
  ara703 demo                 revisão determinística de exemplo
  ara703 revisar [arquivo]    revisa um diff unificado (sem arquivo: stdin)
  ara703 revisar --json arq   relatório em JSON
  ara703 grafico [arquivo]    gera assets/grafico.svg (ou stdout)
  ara703 serve                interface web em http://127.0.0.1:7030
  ara703 --version | --help
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara703", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print(RelatorioDemo().ResumoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "revisar":
		rest := args[1:]
		jsonOut := false
		if len(rest) > 0 && rest[0] == "--json" {
			jsonOut = true
			rest = rest[1:]
		}
		var dados []byte
		var err error
		if len(rest) > 0 && rest[0] != "-" {
			dados, err = os.ReadFile(rest[0])
		} else {
			dados, err = io.ReadAll(os.Stdin)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler diff:", err)
			os.Exit(1)
		}
		rel := AnalisarDiff(string(dados))
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rel)
		} else {
			fmt.Print(rel.ResumoTexto())
		}
		if rel.Veredito == "pedir mudanças" {
			os.Exit(2)
		}
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}
