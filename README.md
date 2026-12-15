# <img src="assets/logo.svg" width="44" align="left" alt="logo"> ARA 559 · Pet Shops & Veterinárias

![demo](assets/demo.gif)

**A carteirinha do pet, com a agenda do banho à consulta.**

Agente local para pet shops e clínicas veterinárias organizarem a agenda de banho, tosa e consultas, a carteirinha de vacinação com os vencimentos informados e os pets mais frequentes — sem mandar dado de cliente para a nuvem.

> **Ressalva honesta:** este agente **não orienta cuidado veterinário**: ele só organiza a agenda e as datas que você informa na carteirinha. Diagnóstico, vacina, remédio e conduta são do veterinário.

## O que faz

- Agenda de banho, tosa e consulta com próximos agendamentos ordenados e receita prevista (cancelados fora da conta)
- Carteirinha de vacinação: vencidas, vencendo em até 30 dias e em dia, a partir das datas informadas
- Receita por serviço e pets mais frequentes
- CLI (`demo`, `analisar`, `grafico`, `serve`), API JSON local e interface web

Tudo roda **na sua máquina**: o servidor escuta só em `127.0.0.1:5590`,
não há rede externa, CDN, telemetria nem dependências — só a biblioteca
padrão de Go. Seus dados ficam nos seus arquivos JSON.

## Demonstração (saída real, determinística e offline)

```console
$ ./bin/ara559 demo
ARA 559 — Pet Shops & Veterinárias · demo (referência 2026-12-15, dados fictícios)
pets na carteirinha: 5 · receita prevista da agenda: R$ 470,00
próximos agendamentos:
  2026-12-16 09:00 · Bidu — banho (R$ 60,00)
  2026-12-16 10:30 · Mel — consulta (R$ 180,00)
  2026-12-17 14:00 · Thor — tosa (R$ 90,00)
  2026-12-18 11:00 · Nina — banho (R$ 55,00)
  2026-12-20 09:30 · Bidu — tosa (R$ 85,00)
carteirinha de vacinação (datas informadas):
  Thor · antirrábica vence 2026-11-30 — vencida
  Mel · V4 vence 2026-12-28 — vence em até 30 dias
  Fred · V10 vence 2027-01-05 — vence em até 30 dias
  Bidu · V10 vence 2027-03-10 — em dia
  Nina · V4 vence 2027-06-01 — em dia
vencidas: 1 · vencendo em até 30 dias: 2
pet mais frequente: Bidu (3 visitas)
ressalva: Não orienta cuidado veterinário: só organiza agenda e as datas informadas na carteirinha. Diagnóstico e conduta são do veterinário.
```

## A interface — a carteirinha de vacinação

![print da interface](assets/print.png)

Cartão creme de papel com borda picotada, coleira vermelha com plaquinha numerada no topo, patinhas carimbadas nas margens, foto do pet e selos de situação das vacinas.

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

Gerado pelo comando `grafico`, byte a byte determinístico (o `make check`
confere com `diff`).

## Como rodar

```console
./bin/ara559 demo
./bin/ara559 analisar exemplo/petshop.json
./bin/ara559 serve   # http://127.0.0.1:5590
```

Requer Go 1.22+ (só biblioteca padrão). Sem instalar nada além disso.

## API local (JSON)

- `GET /api/health` → `{"ok":true,"agente":"ara559","porta":5590}`
- `GET /api/demo` → resumo da demo (agenda, carteirinha, frequentes)
- `POST /api/analisar` com `{"dados": {...}, "referencia": "AAAA-MM-DD"}` → mesmo resumo para os seus dados

## Testes

```console
make check   # go vet + go test + gráfico byte a byte + demo + exemplo
```

Cobrem o núcleo de cálculo/organização, a demo e o gráfico determinísticos
e o servidor (health, demo, POST principal e a página).

## Privacidade

Nada sai da máquina: sem contas, sem nuvem, sem rastreamento. Os dados de
exemplo são fictícios.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE). Família ARA 5xx ·
Agentes de Domínio.
