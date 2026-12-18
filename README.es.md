# ARA 1416 — Solar Wind Monitor

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

**Velocidad, densidad, Bz y Kp traducidos a lenguaje claro, sin conexión.**

## Qué hace

Explica lecturas del viento solar que pegas o cargas desde JSON local: régimen de la corriente por velocidad, presión dinámica por densidad×velocidad², qué significa un Bz hacia el sur para el acoplamiento y la escala geomagnética Kp con nivel de tormenta G y latitud aproximada de la aurora. La demo usa lecturas ficticias fijas; no se busca ninguna fuente en vivo.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Ejemplo de la demo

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

## Cómo ejecutarlo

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

## Pruebas

```sh
make check
```

## Privacidad

Local-first y privado: el servidor escucha solo en 127.0.0.1, sin cuenta, telemetría, CDN ni llamadas de red externas, y tu JSON nunca sale de esta máquina. Solo biblioteca estándar, cero dependencias.

## Límites honestos

Explicador educativo con umbrales de libro de texto: no es un pronóstico del clima espacial ni sirve para operar satélites, redes eléctricas o vuelos. Para condiciones en vivo usa agencias oficiales (p. ej. NOAA SWPC).

## Licencia

MIT © 2026 allyxzs
