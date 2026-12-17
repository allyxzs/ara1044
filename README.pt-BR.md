![ARA 1044 demo](assets/demo.gif)

# ARA 1044 — Laboratório de Energia Eólica

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![logo](assets/logo.svg)

**Gire cenários num túnel de vento violeta.** Go · local/private · `127.0.0.1:10440` · EN/PT/ES

## O que faz

ARA 1044 simula cenários de turbina eólica: velocidade do vento, número de pás, diâmetro do rotor e potência nominal viram curva de potência, energia do período e fator de capacidade, com modelo simplificado transparente (Cp 0,42, cut-in 3 m/s, cut-out 25 m/s).

## Como rodar

Demo determinística offline:

```sh
./bin/ara1044 demo
```

```json
{
  "scenario": {
    "wind_ms": 8.5,
    "blades": 3,
    "rotor_m": 82,
    "rated_kw": 2000,
    "hours": 24,
    "air_density": 1.225
  },
  "status": "producing",
  "power_kw": 834.31,
  "energy_kwh": 20023.55,
  "capacity_factor": 0.4172,
  "swept_area_m2": 5281.02,
  "co2_avoided_kg_illustrative": 8009.42,
  "curve": [
    {
      "wind_ms": 0,
      "power_kw": 0
    },
    {
      "wind_ms": 1,
  ...
```

Comando principal com o exemplo incluso:

```sh
./bin/ara1044 simulate exemplo/cenario.json
```

Interface web (inglês padrão, seletor EN/PT/ES, preferência salva):

```sh
./bin/ara1044 serve   # http://127.0.0.1:10440
```

Print:

![print](assets/print.png)

Gráfico gerado pelo próprio código (comando `grafico`):

![grafico](assets/grafico.svg)

## API (só local)

- `GET /api/health` → `{"ok":true,"agente":"ara1044","porta":10440}`
- `GET /api/demo`
- `POST /api/simulate` with the same JSON shape as `exemplo/cenario.json`

## Testes

```sh
make check
```

`make check` roda os testes (incluindo cobertura trilíngue de UI/READMEs), regenera `assets/grafico.svg` e compara, e executa a demo e o comando principal no exemplo.

## Privacidade

Roda só em `127.0.0.1:10440`. Sem nuvem, sem telemetria, sem requisições externas, só biblioteca padrão, zero dependências. Seus dados nunca saem da sua máquina.

## Limites honestos

Modelo simplificado para aprender e comparar por alto. Não é certificação de engenharia, estudo de sítio/recurso eólico nem garantia de produção. O CO2 usa fator ilustrativo (0,40 kg/kWh), que varia muito por rede e horário.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
