# ara1952 · Food Truck Menu Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Conoce tu margen antes de abrir la ventana.**

## Qué hace

Calcula el menú de un food truck a partir de precio, costo de ingredientes, minutos de preparación por lote y ventas esperadas por ítem: margen unitario, % de costo, contribución, precio sugerido para alcanzar tu meta de costo, carga total de preparación contra tu ventana de capacidad y alertas de ítems con pérdida, costo alto y cuellos de botella.

## Demo (determinista, sin conexión)

```bash
./bin/ara1952 demo
./bin/ara1952 menu exemplo/menu.json
```

```json
{
  "items": [
    {
      "name": "Smash burger",
      "price": 28,
      "cost": 9.5,
      "margin": 18.5,
      "food_cost_pct": 33.93,
      "expected_sales": 60,
      "contribution_total": 1110,
      "prep_total_min": 36,
      "suggested_price": 31.67,
      "flags": []
    },
    {
      "name": "Coxinha (2 pc)",
      "price": 14,
      "cost": 3.2,
      "margin": 10.8,
      "food_cost_pct": 22.86,
      "expected_sales": 80,
      "contribution_total": 864,
      "prep_total_min": 24,
      "suggested_price": 14,
      "flags": []
    },
    {
      "name": "Açaí bowl",
      "price": 22,
      "cost": 8.8,
      "margin": 13.2,
      "food_cost_pct": 40,
      "expected_sales": 45,
      "contribution_total": 594,
      "prep_total_min": 20,
      "suggested_price": 29.33,
      "flags": [
        "food_cost_high"
      ]
    },
    {
      "name": "Lemonade 500ml",
      "price": 10,
      "cost": 1.8,
      "margin": 8.2,
      "food_cost_pct": 18,
      "expected_sales": 70,
      "contribution_total": 574,
      "prep_total_min": 14,
      "suggested_price": 10,
      "flags": []
    },
    {
      "name": "Loaded fries",
      "price": 24,
      "cost": 10.5,
      "margin": 13.5,
      "food_cost_pct": 43.75,
      "expected_sales": 35,
      "contribution_total": 472.5,
      "prep_total_min": 32,
      "suggested_price": 35,
      "flags": [
        "food_cost_high"
      ]
    }
  ],
  "revenue": 5330,
  "ingredient_cost": 1715.5,
  "gross_profit": 3614.5,
  "food_cost_pct": 32.19,
  "target_food_cost_pct": 30,
  "prep_total_min": 126,
  "capacity_min": 300,
  "prep_load_pct": 42,
  "best_item": "Smash burger",
  "warnings": [
    "menu_food_cost_above_target"
  ]
}
```

![Captura de la interfaz](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1952 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1952 serve        # http://127.0.0.1:19520
./bin/ara1952 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1952","porta":19520}` |
| `GET /api/demo` | resultado determinista de la demo |
| `POST /api/menu` | cálculo principal, cuerpo JSON como `exemplo/menu.json` |

Todos los endpoints son JSON local; nada sale de tu máquina.

## Pruebas

```bash
make check
```

Las pruebas cubren los cálculos centrales, la validación, el determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres README.

## Privacidad

Local-first: escucha solo en 127.0.0.1, cero dependencias, sin CDN, sin telemetría, sin red externa.

## Límites honestos

Cada número es una estimación a partir de los valores que escribes: precios de ingredientes, desperdicio, comisiones, mano de obra, alquiler e impuestos no están incluidos, y las ventas esperadas son una suposición hasta que el servicio lo pruebe. Los precios sugeridos solo alcanzan la meta de % de costo; si el cliente los paga es una cuestión de mercado, no de cálculo.

## Licencia

MIT © 2026 allyxzs. Parte de la familia ARA (19xx — Comida, Sabor y Orígenes).
