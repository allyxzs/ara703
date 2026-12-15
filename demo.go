package main

// DiffDemo é idêntico a exemplo/revisao.diff (conferido em teste).
const DiffDemo = `diff --git a/src/pagamento.ts b/src/pagamento.ts
--- a/src/pagamento.ts
+++ b/src/pagamento.ts
@@ -10,6 +10,10 @@ export function cobrar(valor: number) {
   const taxa = valor * 0.03;
-  return valor + taxa;
+  const apiKey = "sk-ficticio-1234567890";
+  console.log("cobrando", valor, apiKey);
+  // TODO: tratar moeda estrangeira
+  const desconto = eval(formulaDoCliente);
+  return valor + taxa - desconto;
 }
diff --git a/src/util.ts b/src/util.ts
--- a/src/util.ts
+++ b/src/util.ts
@@ -1,3 +1,6 @@
 export function vazio(v: unknown): boolean {
-  return v === null;
+  if (v == null || v == "") return true;
+  try { JSON.parse(String(v)); } catch (e) {}
+  return false;
 }
`

func RelatorioDemo() Relatorio { return AnalisarDiff(DiffDemo) }
