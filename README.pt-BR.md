<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1068" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1068" width="120"></p>

# ARA 1068 — Guardião de Transporte Público

**Matriz de riscos por linha de transporte — lotação, manutenção, segurança e pontualidade — com plano de ações preventivas, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1068/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1068 protege e ajuda a prevenir riscos no transporte público. Para cada linha você informa quatro notas de 0 a 10 (maior = pior): lotação, manutenção, segurança e pontualidade. Ele calcula um risco geral ponderado e documentado — **0,30·lotação + 0,30·manutenção + 0,25·segurança + 0,15·pontualidade** —, classifica como baixo (< 3), moderado (< 5,5), alto (< 7,5) ou crítico (≥ 7,5), encontra o fator dominante (empates resolvem segurança > manutenção > lotação > pontualidade), sugere ações preventivas para esse fator e ordena as linhas da pior para a melhor, com risco médio, nº alto/crítico e a pior linha.

- Herói matriz de riscos: uma linha por linha de transporte, semáforos por fator, toque numa linha para ver o plano
- Códigos de ações preventivas por fator dominante, traduzidos na interface
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1068](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Go, só biblioteca padrão.

```bash
./bin/ara1068 demo
./bin/ara1068 demo --lang pt
./bin/ara1068 assess exemplo/linhas.json
./bin/ara1068 grafico assets/grafico.svg
./bin/ara1068 serve   # http://127.0.0.1:10680
make check
```

## Demo determinística

```text
ARA 1068 — Public Transport Guardian (demo, 2026-12-17)
- Line 5 · Airport Link  risk  9.03  critical dominant crowding    [add_capacity, stagger_demand, platform_flow]
- Line 1 · Central       risk  6.78  high     dominant crowding    [add_capacity, stagger_demand, platform_flow]
- Line 2 · North         risk  6.22  high     dominant maintenance [inspect_fleet, schedule_overhaul, spare_vehicles]
- Line 3 · Harbor        risk  6.20  high     dominant safety      [lighting_cctv, staff_presence, incident_review]
mean risk 5.97 · high/critical 4/6 · worst Line 5 · Airport Link
```

## Exemplo de entrada

Veja [`exemplo/linhas.json`](exemplo/linhas.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline. Cada linha: `{"line": "...", "crowding": 0..10, "maintenance": 0..10, "safety": 0..10, "punctuality": 0..10}`.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1068","porta":10680}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/assess` | avaliar `{"lines":[...]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1:10680`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É um organizador local das notas que você fornece, com pesos e faixas ilustrativos. **Não** substitui a operadora de transporte, órgãos oficiais nem inspeção de segurança, e não detecta incidentes reais. Em emergência, use os canais oficiais.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
