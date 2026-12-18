# ara1952 · Food Truck Menu Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Conheça sua margem antes de abrir a janela.**

## O que faz

Calcula o cardápio de um food truck a partir de preço, custo de ingredientes, minutos de preparo por lote e vendas esperadas por item: margem unitária, % de custo, contribuição, preço sugerido para atingir sua meta de custo, carga total de preparo contra sua janela de capacidade e alertas de itens no prejuízo, custo alto e gargalos de preparo.

## Demo (determinística, offline)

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

![Print da interface](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1952 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1952 serve        # http://127.0.0.1:19520
./bin/ara1952 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês por padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1952","porta":19520}` |
| `GET /api/demo` | resultado determinístico da demo |
| `POST /api/menu` | cálculo principal, corpo JSON como `exemplo/menu.json` |

Todos os endpoints são JSON local; nada sai da sua máquina.

## Testes

```bash
make check
```

Os testes cobrem os cálculos centrais, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Local-first: escuta só em 127.0.0.1, zero dependências, sem CDN, sem telemetria, sem rede externa.

## Limites honestos

Todo número é estimativa a partir dos valores que você digita — preços de ingredientes, desperdício, taxas, mão de obra, aluguel e impostos não entram, e vendas esperadas são chute até o serviço provar. Preços sugeridos só atingem a meta de % de custo; se o cliente paga é questão de mercado, não de cálculo.

## Licença

MIT © 2026 allyxzs. Parte da família ARA (19xx — Comida, Sabor & Origens).
