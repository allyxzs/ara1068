<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1068" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1068" width="120"></p>

# ARA 1068 — Guardián de Transporte Público

**Matriz de riesgos por línea de transporte — ocupación, mantenimiento, seguridad y puntualidad — con plan de acciones preventivas, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1068/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1068 protege y ayuda a prevenir riesgos en el transporte público. Para cada línea aportas cuatro notas de 0 a 10 (mayor = peor): ocupación, mantenimiento, seguridad y puntualidad. Calcula un riesgo general ponderado y documentado — **0,30·ocupación + 0,30·mantenimiento + 0,25·seguridad + 0,15·puntualidad** —, lo clasifica como bajo (< 3), moderado (< 5,5), alto (< 7,5) o crítico (≥ 7,5), encuentra el factor dominante (los empates resuelven seguridad > mantenimiento > ocupación > puntualidad), sugiere acciones preventivas para ese factor y ordena las líneas de peor a mejor, con riesgo medio, nº alto/crítico y la peor línea.

- Héroe matriz de riesgos: una fila por línea, semáforos por factor, toca una línea para ver su plan
- Códigos de acciones preventivas por factor dominante, traducidos en la interfaz
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1068](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara1068 demo
./bin/ara1068 demo --lang es
./bin/ara1068 assess exemplo/linhas.json
./bin/ara1068 grafico assets/grafico.svg
./bin/ara1068 serve   # http://127.0.0.1:10680
make check
```

## Demo determinista

```text
ARA 1068 — Public Transport Guardian (demo, 2026-12-17)
- Line 5 · Airport Link  risk  9.03  critical dominant crowding    [add_capacity, stagger_demand, platform_flow]
- Line 1 · Central       risk  6.78  high     dominant crowding    [add_capacity, stagger_demand, platform_flow]
- Line 2 · North         risk  6.22  high     dominant maintenance [inspect_fleet, schedule_overhaul, spare_vehicles]
- Line 3 · Harbor        risk  6.20  high     dominant safety      [lighting_cctv, staff_presence, incident_review]
mean risk 5.97 · high/critical 4/6 · worst Line 5 · Airport Link
```

## Ejemplo de entrada

Mira [`exemplo/linhas.json`](exemplo/linhas.json) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión. Cada línea: `{"line": "...", "crowding": 0..10, "maintenance": 0..10, "safety": 0..10, "punctuality": 0..10}`.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1068","porta":10680}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/assess` | evaluar `{"lines":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1:10680`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es un organizador local de las notas que aportas, con pesos y bandas ilustrativos. **No** sustituye al operador de transporte, a los organismos oficiales ni a una inspección de seguridad, y no detecta incidentes reales. En una emergencia, usa los canales oficiales.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
