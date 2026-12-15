package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Achado é uma marca de lápis vermelho do revisor sobre uma linha adicionada.
type Achado struct {
	Arquivo    string `json:"arquivo"`
	Linha      int    `json:"linha"`
	Regra      string `json:"regra"`
	Severidade string `json:"severidade"` // alta, media, baixa
	Mensagem   string `json:"mensagem"`
	Sugestao   string `json:"sugestao"`
	Trecho     string `json:"trecho"`
}

// Relatorio é o resultado completo da revisão de um diff unificado.
type Relatorio struct {
	Arquivos      []string       `json:"arquivos"`
	Adicionadas   int            `json:"linhas_adicionadas"`
	Removidas     int            `json:"linhas_removidas"`
	Achados       []Achado       `json:"achados"`
	PorSeveridade map[string]int `json:"por_severidade"`
	Nota          int            `json:"nota"`
	Veredito      string         `json:"veredito"`
	TemTeste      bool           `json:"tem_teste"`
}

type linhaAdicionada struct {
	arquivo string
	numero  int
	texto   string
}

var (
	reCabecalhoArquivo = regexp.MustCompile(`^\+\+\+ (?:b/)?(.+)$`)
	reHunk             = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)
	reSegredo          = regexp.MustCompile(`(?i)(password|passwd|senha|api[_-]?key|secret|token)\s*[:=]\s*["'][^"'\s]{4,}["']`)
	reEval             = regexp.MustCompile(`\beval\s*\(`)
	reSQL              = regexp.MustCompile(`(?i)\b(select|insert into|update|delete from)\b.*(\+|\$\{|%s|fmt\.Sprintf)`)
	reDebug            = regexp.MustCompile(`\b(console\.log|fmt\.Println|System\.out\.println|print)\s*\(`)
	reTODO             = regexp.MustCompile(`\b(TODO|FIXME|XXX|HACK)\b`)
	reCatchVazio       = regexp.MustCompile(`\bcatch\s*(\([^)]*\))?\s*\{\s*\}`)
	reIgualSolto       = regexp.MustCompile(`[^=!<>]==[^=]`)
	reAny              = regexp.MustCompile(`:\s*any\b`)
	reTeste            = regexp.MustCompile(`(?i)(_test\.|test_|\.test\.|\.spec\.|/tests?/)`)
	reCodigo           = regexp.MustCompile(`\.(go|ts|tsx|js|jsx|py|rs|java|rb|php|c|cpp|cs)$`)
)

// AnalisarDiff revisa um diff unificado (formato git diff) linha a linha.
// Só linhas adicionadas recebem marcas; o contexto serve para localizar.
func AnalisarDiff(diff string) Relatorio {
	rel := Relatorio{Achados: []Achado{}, PorSeveridade: map[string]int{"alta": 0, "media": 0, "baixa": 0}}
	vistos := map[string]bool{}
	arquivoAtual := ""
	linhaNova := 0
	var adicionadas []linhaAdicionada

	for _, linha := range strings.Split(diff, "\n") {
		if m := reCabecalhoArquivo.FindStringSubmatch(linha); m != nil {
			arquivoAtual = strings.TrimSpace(m[1])
			if arquivoAtual != "/dev/null" && !vistos[arquivoAtual] {
				vistos[arquivoAtual] = true
				rel.Arquivos = append(rel.Arquivos, arquivoAtual)
			}
			continue
		}
		if m := reHunk.FindStringSubmatch(linha); m != nil {
			fmt.Sscanf(m[1], "%d", &linhaNova)
			continue
		}
		if strings.HasPrefix(linha, "---") || strings.HasPrefix(linha, "diff --git") || strings.HasPrefix(linha, "index ") {
			continue
		}
		switch {
		case strings.HasPrefix(linha, "+"):
			rel.Adicionadas++
			adicionadas = append(adicionadas, linhaAdicionada{arquivoAtual, linhaNova, linha[1:]})
			linhaNova++
		case strings.HasPrefix(linha, "-"):
			rel.Removidas++
		case strings.HasPrefix(linha, " "):
			linhaNova++
		}
	}
	sort.Strings(rel.Arquivos)

	temCodigo := false
	for _, a := range rel.Arquivos {
		if reTeste.MatchString(a) {
			rel.TemTeste = true
		} else if reCodigo.MatchString(a) {
			temCodigo = true
		}
	}

	for _, la := range adicionadas {
		rel.Achados = append(rel.Achados, revisarLinha(la)...)
	}
	if temCodigo && !rel.TemTeste && rel.Adicionadas > 0 {
		rel.Achados = append(rel.Achados, Achado{
			Arquivo: "(diff)", Linha: 0, Regra: "sem-teste", Severidade: "media",
			Mensagem: "Código novo sem nenhum arquivo de teste no diff",
			Sugestao: "Adicione ou atualize testes cobrindo o comportamento novo",
			Trecho:   fmt.Sprintf("%d arquivo(s) de código, 0 de teste", len(rel.Arquivos)),
		})
	}

	ordem := map[string]int{"alta": 0, "media": 1, "baixa": 2}
	sort.SliceStable(rel.Achados, func(i, j int) bool {
		if ordem[rel.Achados[i].Severidade] != ordem[rel.Achados[j].Severidade] {
			return ordem[rel.Achados[i].Severidade] < ordem[rel.Achados[j].Severidade]
		}
		if rel.Achados[i].Arquivo != rel.Achados[j].Arquivo {
			return rel.Achados[i].Arquivo < rel.Achados[j].Arquivo
		}
		return rel.Achados[i].Linha < rel.Achados[j].Linha
	})
	penalidade := 0
	for _, a := range rel.Achados {
		rel.PorSeveridade[a.Severidade]++
		switch a.Severidade {
		case "alta":
			penalidade += 15
		case "media":
			penalidade += 7
		case "baixa":
			penalidade += 3
		}
	}
	rel.Nota = 100 - penalidade
	if rel.Nota < 0 {
		rel.Nota = 0
	}
	switch {
	case rel.PorSeveridade["alta"] > 0:
		rel.Veredito = "pedir mudanças"
	case rel.Nota >= 85:
		rel.Veredito = "aprovado"
	case rel.Nota >= 60:
		rel.Veredito = "aprovado com ressalvas"
	default:
		rel.Veredito = "pedir mudanças"
	}
	if rel.Arquivos == nil {
		rel.Arquivos = []string{}
	}
	return rel
}

func revisarLinha(la linhaAdicionada) []Achado {
	var achados []Achado
	trecho := strings.TrimSpace(la.texto)
	if len(trecho) > 110 {
		trecho = trecho[:107] + "..."
	}
	add := func(regra, sev, msg, sug string) {
		t := trecho
		if regra == "segredo-no-codigo" {
			t = mascararSegredo(t)
		}
		achados = append(achados, Achado{la.arquivo, la.numero, regra, sev, msg, sug, t})
	}
	if reSegredo.MatchString(la.texto) {
		add("segredo-no-codigo", "alta", "Segredo escrito direto no código", "Mova para variável de ambiente/cofre e rotacione o valor exposto")
	}
	if reEval.MatchString(la.texto) {
		add("eval", "alta", "eval() executa texto como código", "Troque por parsing explícito ou tabela de funções permitidas")
	}
	if reSQL.MatchString(la.texto) {
		add("sql-concatenado", "alta", "SQL montado por concatenação/interpolação", "Use parâmetros vinculados (placeholders) do driver")
	}
	if reCatchVazio.MatchString(la.texto) {
		add("catch-vazio", "media", "Erro engolido em catch vazio", "Registre o erro ou trate/re-lance com contexto")
	}
	if reIgualSolto.MatchString(la.texto) && (strings.HasSuffix(la.arquivo, ".ts") || strings.HasSuffix(la.arquivo, ".js") || strings.HasSuffix(la.arquivo, ".tsx") || strings.HasSuffix(la.arquivo, ".jsx")) {
		add("igualdade-solta", "media", "== compara com coerção de tipo", "Use === (e !==) para comparação estrita")
	}
	if reDebug.MatchString(la.texto) && !reTeste.MatchString(la.arquivo) {
		add("debug-esquecido", "baixa", "Impressão de depuração esquecida", "Remova ou troque pelo logger do projeto")
	}
	if reTODO.MatchString(la.texto) {
		add("todo-pendente", "baixa", "TODO/FIXME entrando no código", "Vincule a uma issue com dono ou resolva agora")
	}
	if reAny.MatchString(la.texto) {
		add("any-explicito", "baixa", "any desliga a checagem de tipos", "Descreva o tipo real ou use unknown com estreitamento")
	}
	if len([]rune(la.texto)) > 100 {
		add("linha-longa", "baixa", fmt.Sprintf("Linha com %d caracteres (limite 100)", len([]rune(la.texto))), "Quebre em linhas nomeando as partes intermediárias")
	}
	return achados
}

var reValorSegredo = regexp.MustCompile(`(["'])[^"']*(["'])`)

// mascararSegredo nunca devolve o valor do segredo no relatório.
func mascararSegredo(trecho string) string {
	return reValorSegredo.ReplaceAllString(trecho, "$1••••$2")
}

// ResumoTexto monta o relatório em texto puro para o terminal.
func (r Relatorio) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Revisão: %d arquivo(s), +%d/-%d linhas\n", len(r.Arquivos), r.Adicionadas, r.Removidas)
	fmt.Fprintf(&b, "Nota %d/100 — %s (%d alta, %d média, %d baixa)\n",
		r.Nota, r.Veredito, r.PorSeveridade["alta"], r.PorSeveridade["media"], r.PorSeveridade["baixa"])
	for _, a := range r.Achados {
		local := a.Arquivo
		if a.Linha > 0 {
			local = fmt.Sprintf("%s:%d", a.Arquivo, a.Linha)
		}
		fmt.Fprintf(&b, "  [%s] %s %s — %s\n      → %s\n      | %s\n",
			a.Severidade, local, a.Regra, a.Mensagem, a.Sugestao, a.Trecho)
	}
	if len(r.Achados) == 0 {
		b.WriteString("  Nenhuma marca de lápis vermelho. Prova limpa!\n")
	}
	return b.String()
}
