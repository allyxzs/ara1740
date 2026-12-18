# ARA 1740 · Badminton Footwork Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Seis cantos, uma base: equilibre a carga do footwork.

## O que faz

Planejador de padrões de footwork e rally de badminton — Go, local-first, trilingual interface (EN/PT/ES, English by default, preference saved in localStorage), dark premium UI: court footwork corners (accent `#4ade80`).

## Demo (offline, determinística)

```console
$ ./bin/ara1740 demo
{
  "agent": "ara1740",
  "headline": "770 s of corner work, 550 s rest, 6/6 corners covered.",
  "metrics": {
    "m1": "770",
    "m2": "6/6",
    "m3": "100%"
  },
```

Input example ([exemplo/treino.json](exemplo/treino.json)):

```json
{
 "drills": [
  {
   "corner": "front-left",
   "sets": 4,
   "reps": 12,
   "seconds": 30,
   "rest": 20
  },
  {
   "corner": "front-right",
   "sets": 4,
   "reps": 12,
   "seconds": 30,
   "rest": 20
  },
  {
   "corner": "mid-left",
   "sets": 3,
   "reps": 14,
   "seconds": 35,
   "rest": 25
  },
  {
   "corner": "mid-right",
   "sets": 3,
   "reps": 14,
   "seconds": 35,
   "rest": 25
  },
  {
   "corner": "back-left",
   "sets": 4,
   "reps": 10,
   "seconds": 40,
   "rest": 30
  },
  {
   "corner": "back-right",
   "sets": 4,
   "reps": 10,
   "seconds": 40,
   "rest": 30
  }
 ]
}
```

```console
$ ./bin/ara1740 plan exemplo/treino.json
```

Seis cantos (frente/meio/fundo × esquerda/direita). Trabalho = Σ séries·segundos; o equilíbrio compara o tempo esquerda vs direita; avisos apontam cantos não treinados, trabalho:descanso acima de 2:1 e sessões acima de 60 minutos.

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

Zero dependências, só biblioteca padrão. O servidor escuta **somente** em `127.0.0.1:17400`.

```console
make demo      # deterministic offline demo
make serve     # http://127.0.0.1:17400/
make check     # tests + deterministic chart diff
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1740","porta":17400}`
- `GET /api/demo` → demo result JSON
- `POST /api/plan` → analysis JSON (`metrics`, `rows`, `warnings`)

## Testes

`make check` runs the full suite (core math, validation, deterministic demo/chart, trilingual UI dictionaries with identical keys, README links) in a clean copy.

## Privacidade

Tudo roda localmente: sem nuvem, sem CDN, sem telemetria, sem chamadas externas. Seus dados nunca saem da sua máquina.

## Limites honestos

Apoio de planejamento com fórmulas fixas e documentadas e dados fictícios de demo (data de referência 2026-12-18). Não substitui treinador, regras oficiais da federação nem orientação médica — pare e procure cuidado profissional se sentir dor. Confira regras oficiais de placar/handicap na sua federação.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
