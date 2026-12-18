# ARA 1740 · Badminton Footwork Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Seis esquinas, una base: equilibra la carga de desplazamiento.

## Qué hace

Planificador de patrones de desplazamiento y peloteo de bádminton — Go, local-first, trilingual interface (EN/PT/ES, English by default, preference saved in localStorage), dark premium UI: court footwork corners (accent `#4ade80`).

## Demo (sin conexión, determinista)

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

Seis esquinas (frente/medio/fondo × izquierda/derecha). Trabajo = Σ series·segundos; el equilibrio compara el tiempo izquierda vs derecha; los avisos señalan esquinas sin entrenar, trabajo:descanso mayor que 2:1 y sesiones de más de 60 minutos.

## Captura de la interfaz

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

Cero dependencias, solo biblioteca estándar. El servidor escucha **solo** en `127.0.0.1:17400`.

```console
make demo      # deterministic offline demo
make serve     # http://127.0.0.1:17400/
make check     # tests + deterministic chart diff
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1740","porta":17400}`
- `GET /api/demo` → demo result JSON
- `POST /api/plan` → analysis JSON (`metrics`, `rows`, `warnings`)

## Pruebas

`make check` runs the full suite (core math, validation, deterministic demo/chart, trilingual UI dictionaries with identical keys, README links) in a clean copy.

## Privacidad

Todo funciona localmente: sin nube, sin CDN, sin telemetría, sin llamadas externas. Tus datos nunca salen de tu máquina.

## Límites honestos

Ayuda de planificación con fórmulas fijas y documentadas y datos ficticios de demo (fecha de referencia 2026-12-18). No sustituye a un entrenador, las reglas oficiales de la federación ni el consejo médico: detente y busca atención profesional si sientes dolor. Verifica las reglas oficiales de marcador/hándicap con tu federación.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
