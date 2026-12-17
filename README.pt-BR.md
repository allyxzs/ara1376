<p align="center"><img src="assets/demo.gif" alt="ARA 1376 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1376 logo" width="120"></p>

# ARA 1376 — Guia de Folclore

**Conte histórias de folclore como uma trilha guiada — com tempo e idade conferidos, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1376/actions/workflows/ci.yml/badge.svg)

## O que faz

Ordena histórias numa trilha narrativa (abertura, meio, clímax, fechamento), soma o tempo de contação contra o seu orçamento e sinaliza histórias acima da idade do público.

- Trilha de contos
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 1376](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1376 demo
./bin/ara1376 route exemplo/dados.json
./bin/ara1376 grafico assets/grafico.svg
./bin/ara1376 serve   # http://127.0.0.1:13760
make check
```

## Demo determinística

```text
ARA 1376 — Folklore Guide (demo, 2026-12-17)
1. The Firefly Lantern              opening  intensity  4.0  Atlantic Forest · 8 min · age 5+
2. Saci's Whirlwind                 middle   intensity  6.0  Southeast · 10 min · age 7+
3. The River Serpent                climax   intensity  9.0  Amazon Basin · 14 min · age 9+
4. The Headless Mule at Midnight    middle   intensity  8.0  Southeast · 12 min · age 12+ · age warning
5. The Talking Drum                 middle   intensity  5.0  Northeast · 9 min · age 6+
6. Stars That Came Down             closing  intensity  3.0  South · 7 min · age 5+
6 stops · total 60/60 min · fits budget true · climax The River Serpent · 1 warnings
```

## Entrada de exemplo

See [`exemplo/dados.json`](exemplo/dados.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1376","porta":13760}` |
| GET | `/api/demo` | resumo determinístico da demo |
| POST | `/api/route` | rodar no seu JSON `{"stories":[...]}` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1:13760`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Planejador local de contação a partir de histórias que você fornece. Não substitui contadores de histórias das comunidades nem mediadores culturais; respeite as comunidades de origem e adapte os contos com cuidado.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
