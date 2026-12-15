# ARA 703 — Code Reviewer

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo ARA 703">

**Revisão de código com contexto e sugestões claras — marcas de lápis vermelho sobre o seu diff, sem nada sair da máquina.**

O ARA 703 lê um diff unificado (`git diff`), examina só as linhas adicionadas e devolve achados ordenados por severidade, cada um com arquivo:linha, explicação e sugestão de correção — além de nota 0–100 e veredito. É uma ferramenta local e determinística (regras explícitas, sem IA e sem nuvem): o mesmo diff sempre produz o mesmo relatório. Segredos encontrados aparecem **mascarados** (`"••••"`), nunca em texto claro.

![print da mesa de revisor](assets/print.png)

## O que ele marca

| Regra | Severidade | O que procura |
|---|---|---|
| `segredo-no-codigo` | alta | senha/token/api-key escritos direto no código |
| `eval` | alta | `eval()` executando texto como código |
| `sql-concatenado` | alta | SQL montado por concatenação/interpolação |
| `catch-vazio` | média | erro engolido em `catch {}` |
| `igualdade-solta` | média | `==` em JS/TS em vez de `===` |
| `sem-teste` | média | código novo sem nenhum arquivo de teste no diff |
| `debug-esquecido` | baixa | `console.log`/`fmt.Println`/`print` esquecidos |
| `todo-pendente` | baixa | TODO/FIXME entrando no código |
| `any-explicito` | baixa | `: any` desligando a checagem de tipos |
| `linha-longa` | baixa | linha com mais de 100 caracteres |

Nota: 100 − 15 por achado alto − 7 por médio − 3 por baixo. Qualquer achado alto força o veredito **pedir mudanças**; sem altos, ≥85 é **aprovado** e ≥60 **aprovado com ressalvas**.

## Exemplo real (demo)

`./bin/ara703 demo` revisa `exemplo/revisao.diff` (2 arquivos, +8/−2 linhas):

```text
Revisão: 2 arquivo(s), +8/-2 linhas
Nota 43/100 — pedir mudanças (2 alta, 3 média, 2 baixa)
  [alta] src/pagamento.ts:11 segredo-no-codigo — Segredo escrito direto no código
      → Mova para variável de ambiente/cofre e rotacione o valor exposto
      | const apiKey = "••••";
  [alta] src/pagamento.ts:14 eval — eval() executa texto como código
  [media] (diff) sem-teste — Código novo sem nenhum arquivo de teste no diff
  [media] src/util.ts:2 igualdade-solta — == compara com coerção de tipo
  [media] src/util.ts:3 catch-vazio — Erro engolido em catch vazio
  [baixa] src/pagamento.ts:12 debug-esquecido
  [baixa] src/pagamento.ts:13 todo-pendente
```

![gráfico de marcas por regra](assets/grafico.svg)

## Como rodar (CLI)

Requer Go 1.22+ (só biblioteca padrão). O lançador compila na primeira chamada.

```bash
./bin/ara703 demo                          # revisão determinística de exemplo
git diff | ./bin/ara703 revisar            # revisa o diff do stdin
./bin/ara703 revisar meu.diff              # exit 2 se o veredito for "pedir mudanças"
./bin/ara703 revisar --json meu.diff       # relatório em JSON (CI/scripts)
./bin/ara703 grafico assets/grafico.svg    # regenera o gráfico (determinístico)
./bin/ara703 serve                         # interface web local
./bin/ara703 --version
```

## Interface web

`./bin/ara703 serve` abre a **mesa de revisor de jornal** em <http://127.0.0.1:7030>: prova em papel pautado sob a régua, carimbo do veredito e cada achado circulado de lápis vermelho. Cole outro diff no formulário para revisar na hora.

API JSON (só localhost):

- `GET /api/health` → `{"ok":true,"agente":"ara703","versao":"1.0.0","porta":7030}`
- `GET /api/demo` → relatório da demo
- `POST /api/revisar` com `{"diff":"..."}` → relatório completo

## Testes

```bash
make test    # go vet + go test ./... (núcleo, regras, mascaramento, servidor)
make check   # testes + gráfico byte a byte + demo
```

## Privacidade

Tudo roda localmente: sem rede externa, sem CDN, sem telemetria, sem dependências além da stdlib do Go. O servidor escuta só em `127.0.0.1:7030`. O código revisado nunca sai da sua máquina — e segredos detectados são mascarados em qualquer saída.

## Licença

MIT © 2026 allyxzs. Família ARA 7xx — Engenharia & Qualidade.
