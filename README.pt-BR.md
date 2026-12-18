# ARA 1416 — Solar Wind Monitor

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

**Velocidade, densidade, Bz e Kp traduzidos para linguagem simples — offline.**

## O que faz

Explica leituras do vento solar que você cola ou carrega de JSON local: regime da corrente pela velocidade, pressão dinâmica por densidade×velocidade², o que um Bz para sul significa para o acoplamento e a escala geomagnética Kp com nível de tempestade G e latitude aproximada da aurora. A demo usa leituras fictícias fixas; nenhum feed ao vivo é buscado.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Exemplo da demo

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

## Como rodar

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

## Testes

```sh
make check
```

## Privacidade

Local-first e privado: o servidor escuta só em 127.0.0.1, sem conta, telemetria, CDN ou chamada de rede externa, e seu JSON nunca sai desta máquina. Só biblioteca padrão, zero dependências.

## Limites honestos

Explicador educacional com limiares de livro-texto — não é previsão de clima espacial nem serve para operar satélites, redes elétricas ou voos. Para condições ao vivo, use órgãos oficiais (ex.: NOAA SWPC).

## Licença

MIT © 2026 allyxzs
