package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoNumbers(t *testing.T) {
	r := demo()
	if len(r.Items) != 5 || r.Revenue <= 0 || r.GrossProfit <= 0 {
		t.Fatalf("bad demo: %+v", r)
	}
	if r.Items[0].ContributionTotal < r.Items[len(r.Items)-1].ContributionTotal {
		t.Fatal("items must be sorted by contribution desc")
	}
	if r.BestItem != r.Items[0].Name {
		t.Fatal("best item must be the top contributor")
	}
}

func TestFlagsAndSuggestedPrice(t *testing.T) {
	r, err := planMenu(MenuInput{CapacityMin: 60, TargetFoodCostPct: 30, Items: []ItemInput{
		{Name: "Loss", Price: 10, Cost: 12, PrepMin: 5, ExpectedSales: 10},
		{Name: "Slow", Price: 20, Cost: 9, PrepMin: 15, ExpectedSales: 50},
	}})
	if err != nil {
		t.Fatal(err)
	}
	joined := ""
	for _, it := range r.Items {
		joined += strings.Join(it.Flags, ",")
		if it.Name == "Slow" && it.SuggestedPrice != 30 {
			t.Fatalf("suggested price = %v, want 30", it.SuggestedPrice)
		}
	}
	for _, want := range []string{"losing_money", "food_cost_high", "prep_bottleneck"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing flag %s in %s", want, joined)
		}
	}
	if len(r.Warnings) == 0 {
		t.Fatal("expected capacity/food-cost warnings")
	}
}

func TestValidation(t *testing.T) {
	for _, in := range []MenuInput{
		{},
		{CapacityMin: 10, Items: demoInput().Items},
		{TargetFoodCostPct: 200, Items: demoInput().Items},
		{Items: []ItemInput{{Name: "", Price: 1}}},
		{Items: []ItemInput{{Name: "x", Price: 0}}},
	} {
		if _, err := planMenu(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}

func TestGraficoDeterministicAndCommitted(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico not deterministic")
	}
	committed, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(committed) != graficoSVG() {
		t.Fatal("committed grafico.svg differs")
	}
}

func TestTrilingual(t *testing.T) {
	start := strings.Index(page, "const I18N=")
	end := strings.Index(page, ";\nlet lang")
	if start < 0 || end < 0 {
		t.Fatal("I18N block not found")
	}
	i18n := page[start:end]
	for _, key := range []string{"tagline", "formTitle", "submit", "resultTitle", "capacity", "target", "itemsJson", "revenue", "gross", "foodCost", "prepLoad", "best", "item", "price", "cost", "margin", "fc", "sales", "contribution", "prep", "suggested", "losing_money", "food_cost_high", "prep_bottleneck", "prep_over_capacity", "prep_near_capacity", "menu_food_cost_above_target", "error"} {
		if c := strings.Count(i18n, "\""+key+"\":"); c != 3 {
			t.Fatalf("key %s appears %d times, want 3 (en/pt/es)", key, c)
		}
	}
	if !strings.Contains(page, `data-lang="pt"`) || !strings.Contains(page, "localStorage") {
		t.Fatal("page missing language selector/localStorage")
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(b), other) {
				t.Fatalf("%s must link %s", f, other)
			}
		}
	}
}
