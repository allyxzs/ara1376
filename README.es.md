<p align="center"><img src="assets/demo.gif" alt="ARA 1376 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1376 logo" width="120"></p>

# ARA 1376 — Guía de Folclore

**Cuenta historias de folclore como un sendero guiado — con tiempo y edad verificados, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1376/actions/workflows/ci.yml/badge.svg)

## Qué hace

Ordena historias en un sendero narrativo (apertura, medio, clímax, cierre), suma el tiempo de narración contra tu presupuesto y marca historias por encima de la edad del público.

- Sendero de cuentos
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 1376](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1376 demo
./bin/ara1376 route exemplo/dados.json
./bin/ara1376 grafico assets/grafico.svg
./bin/ara1376 serve   # http://127.0.0.1:13760
make check
```

## Demo determinista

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

## Entrada de ejemplo

See [`exemplo/dados.json`](exemplo/dados.json) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1376","porta":13760}` |
| GET | `/api/demo` | resumen determinista de la demo |
| POST | `/api/route` | ejecutar con tu JSON `{"stories":[...]}` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1:13760`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Planificador local de narración a partir de historias que aportas. No sustituye a narradores de las comunidades ni a mediadores culturales; respeta a las comunidades de origen y adapta los cuentos con cuidado.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
