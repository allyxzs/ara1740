# ARA 1740 · Badminton Footwork Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Six corners, one base: balance the footwork load.

## What it does

Badminton footwork patterns and rally planner — Go, local-first, trilingual interface (EN/PT/ES, English by default, preference saved in localStorage), dark premium UI: court footwork corners (accent `#4ade80`).

## Demo (offline, deterministic)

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

Six corners (front/mid/back × left/right). Work = Σ sets·seconds; balance compares left vs right work time; warnings flag untrained corners, work:rest above 2:1 and sessions over 60 minutes.

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run it

Zero dependencies, standard library only. The server binds **only** to `127.0.0.1:17400`.

```console
make demo      # deterministic offline demo
make serve     # http://127.0.0.1:17400/
make check     # tests + deterministic chart diff
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1740","porta":17400}`
- `GET /api/demo` → demo result JSON
- `POST /api/plan` → analysis JSON (`metrics`, `rows`, `warnings`)

## Tests

`make check` runs the full suite (core math, validation, deterministic demo/chart, trilingual UI dictionaries with identical keys, README links) in a clean copy.

## Privacy

Everything runs locally: no cloud, no CDN, no telemetry, no external network calls. Your data never leaves your machine.

## Honest limits

Planning aid with fixed, documented formulas and fictional demo data (reference date 2026-12-18). It does not replace a coach, official federation rules, or medical advice — stop and seek professional care if you feel pain. Verify official scoring/handicap rules with your federation.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
