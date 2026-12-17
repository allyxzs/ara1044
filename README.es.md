![ARA 1044 demo](assets/demo.gif)

# ARA 1044 — Laboratorio de Energía Eólica

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![logo](assets/logo.svg)

**Gira escenarios en un túnel de viento violeta.** Go · local/private · `127.0.0.1:10440` · EN/PT/ES

## Qué hace

ARA 1044 simula escenarios de turbina eólica: velocidad del viento, número de palas, diámetro del rotor y potencia nominal se convierten en curva de potencia, energía del periodo y factor de capacidad, con un modelo simplificado transparente (Cp 0,42, cut-in 3 m/s, cut-out 25 m/s).

## Cómo ejecutarlo

Demo determinista sin conexión:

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

Comando principal con el ejemplo incluido:

```sh
./bin/ara1044 simulate exemplo/cenario.json
```

Interfaz web (inglés por defecto, selector EN/PT/ES, preferencia guardada):

```sh
./bin/ara1044 serve   # http://127.0.0.1:10440
```

Captura:

![print](assets/print.png)

Gráfico generado por el propio código (comando `grafico`):

![grafico](assets/grafico.svg)

## API (solo local)

- `GET /api/health` → `{"ok":true,"agente":"ara1044","porta":10440}`
- `GET /api/demo`
- `POST /api/simulate` with the same JSON shape as `exemplo/cenario.json`

## Pruebas

```sh
make check
```

`make check` ejecuta las pruebas (incluida la cobertura trilingüe de UI/READMEs), regenera `assets/grafico.svg` y lo compara, y ejecuta la demo y el comando principal con el ejemplo.

## Privacidad

Corre solo en `127.0.0.1:10440`. Sin nube, sin telemetría, sin peticiones externas, solo biblioteca estándar, cero dependencias. Tus datos nunca salen de tu máquina.

## Límites honestos

Modelo simplificado para aprender y comparar a grandes rasgos. No es certificación de ingeniería, estudio de sitio/recurso eólico ni garantía de producción. El CO2 usa un factor ilustrativo (0,40 kg/kWh) que varía mucho según la red y la hora.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
