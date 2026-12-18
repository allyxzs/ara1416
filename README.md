# ARA 1416 — Solar Wind Monitor

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

**Speed, density, Bz and Kp translated into plain language — offline.**

## What it does

Explains solar-wind readings you paste or load from local JSON: stream regime from speed, dynamic pressure from density×speed², what a southward Bz means for coupling, and the Kp geomagnetic scale with its G-storm level and rough aurora latitude. The demo uses fixed fictional readings; no live feed is fetched.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo example

```json
{
  "speed_kms": 620,
  "density_pcm3": 8.5,
  "bz_nt": -12,
  "kp": 6,
  "dynamic_pressure_npa": 5.47,
  "regime": "fast stream",
  "storm": "G2"
}
```

## Run it

```sh
./bin/ara1416 demo
./bin/ara1416 monitor exemplo/leituras.json
./bin/ara1416 grafico assets/grafico.svg
./bin/ara1416 serve   # http://127.0.0.1:14160
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1416","porta":14160}`
- `GET /api/demo` — deterministic offline demo
- `POST /api/monitor` — main calculation (JSON in, JSON out)

## Tests

```sh
make check
```

## Privacy

Local-first and private: the server binds only to 127.0.0.1, there is no account, telemetry, CDN or external network call, and your JSON never leaves this machine. Standard library only, zero dependencies.

## Honest limits

Educational explainer with textbook thresholds — not a space-weather forecast and not for operating satellites, grids or flights. For live conditions use official agencies (e.g. NOAA SWPC).

## License

MIT © 2026 allyxzs
