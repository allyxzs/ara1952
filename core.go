package main

import (
	"errors"
	"math"
	"sort"
)

// Menu costing core: margins, food-cost %, prep load vs capacity.
// All money values are estimates typed by the owner; nothing is priced live.

type ItemInput struct {
	Name          string  `json:"name"`
	Price         float64 `json:"price"`
	Cost          float64 `json:"cost"`
	PrepMin       float64 `json:"prep_min"`
	BatchSize     float64 `json:"batch_size"`
	ExpectedSales float64 `json:"expected_sales"`
}

type MenuInput struct {
	Items             []ItemInput `json:"items"`
	CapacityMin       float64     `json:"capacity_min"`
	TargetFoodCostPct float64     `json:"target_food_cost_pct"`
}

type ItemResult struct {
	Name              string   `json:"name"`
	Price             float64  `json:"price"`
	Cost              float64  `json:"cost"`
	Margin            float64  `json:"margin"`
	FoodCostPct       float64  `json:"food_cost_pct"`
	ExpectedSales     float64  `json:"expected_sales"`
	ContributionTotal float64  `json:"contribution_total"`
	PrepTotalMin      float64  `json:"prep_total_min"`
	SuggestedPrice    float64  `json:"suggested_price"`
	Flags             []string `json:"flags"`
}

type MenuResult struct {
	Items          []ItemResult `json:"items"`
	Revenue        float64      `json:"revenue"`
	IngredientCost float64      `json:"ingredient_cost"`
	GrossProfit    float64      `json:"gross_profit"`
	FoodCostPct    float64      `json:"food_cost_pct"`
	TargetPct      float64      `json:"target_food_cost_pct"`
	PrepTotalMin   float64      `json:"prep_total_min"`
	CapacityMin    float64      `json:"capacity_min"`
	PrepLoadPct    float64      `json:"prep_load_pct"`
	BestItem       string       `json:"best_item"`
	Warnings       []string     `json:"warnings"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func planMenu(in MenuInput) (MenuResult, error) {
	if len(in.Items) == 0 || len(in.Items) > 60 {
		return MenuResult{}, errors.New("items must contain 1 to 60 entries")
	}
	if in.CapacityMin == 0 {
		in.CapacityMin = 240
	}
	if in.CapacityMin < 30 || in.CapacityMin > 1440 {
		return MenuResult{}, errors.New("capacity_min must be between 30 and 1440")
	}
	if in.TargetFoodCostPct == 0 {
		in.TargetFoodCostPct = 30
	}
	if in.TargetFoodCostPct < 5 || in.TargetFoodCostPct > 80 {
		return MenuResult{}, errors.New("target_food_cost_pct must be between 5 and 80")
	}
	res := MenuResult{TargetPct: in.TargetFoodCostPct, CapacityMin: in.CapacityMin, Warnings: []string{}}
	bestContribution := math.Inf(-1)
	for _, it := range in.Items {
		if it.Name == "" || it.Price <= 0 || it.Price > 10000 || it.Cost < 0 || it.Cost > 10000 ||
			it.PrepMin < 0 || it.PrepMin > 240 || it.ExpectedSales < 0 || it.ExpectedSales > 100000 ||
			it.BatchSize < 0 || it.BatchSize > 1000 {
			return MenuResult{}, errors.New("each item needs name, price > 0, cost >= 0, prep_min 0-240, expected_sales >= 0")
		}
		margin := it.Price - it.Cost
		fc := 100 * it.Cost / it.Price
		contribution := margin * it.ExpectedSales
		batch := it.BatchSize
		if batch == 0 {
			batch = 10
		}
		prep := it.PrepMin * math.Ceil(it.ExpectedSales/batch)
		flags := []string{}
		if margin < 0 {
			flags = append(flags, "losing_money")
		}
		if fc > in.TargetFoodCostPct+5 {
			flags = append(flags, "food_cost_high")
		}
		if it.PrepMin >= 12 && it.ExpectedSales >= 40 {
			flags = append(flags, "prep_bottleneck")
		}
		suggested := it.Price
		if fc > in.TargetFoodCostPct {
			suggested = round2(it.Cost / (in.TargetFoodCostPct / 100))
		}
		res.Items = append(res.Items, ItemResult{
			Name: it.Name, Price: round2(it.Price), Cost: round2(it.Cost),
			Margin: round2(margin), FoodCostPct: round2(fc),
			ExpectedSales: it.ExpectedSales, ContributionTotal: round2(contribution),
			PrepTotalMin: round2(prep), SuggestedPrice: suggested, Flags: flags,
		})
		res.Revenue += it.Price * it.ExpectedSales
		res.IngredientCost += it.Cost * it.ExpectedSales
		res.PrepTotalMin += prep
		if contribution > bestContribution {
			bestContribution = contribution
			res.BestItem = it.Name
		}
	}
	sort.SliceStable(res.Items, func(i, j int) bool {
		return res.Items[i].ContributionTotal > res.Items[j].ContributionTotal
	})
	res.GrossProfit = round2(res.Revenue - res.IngredientCost)
	if res.Revenue > 0 {
		res.FoodCostPct = round2(100 * res.IngredientCost / res.Revenue)
	}
	res.Revenue = round2(res.Revenue)
	res.IngredientCost = round2(res.IngredientCost)
	res.PrepTotalMin = round2(res.PrepTotalMin)
	res.PrepLoadPct = round2(100 * res.PrepTotalMin / in.CapacityMin)
	if res.PrepLoadPct > 100 {
		res.Warnings = append(res.Warnings, "prep_over_capacity")
	} else if res.PrepLoadPct > 85 {
		res.Warnings = append(res.Warnings, "prep_near_capacity")
	}
	if res.FoodCostPct > in.TargetFoodCostPct {
		res.Warnings = append(res.Warnings, "menu_food_cost_above_target")
	}
	return res, nil
}

func demoInput() MenuInput {
	return MenuInput{
		CapacityMin: 300, TargetFoodCostPct: 30,
		Items: []ItemInput{
			{Name: "Smash burger", Price: 28, Cost: 9.5, PrepMin: 6, ExpectedSales: 60},
			{Name: "Coxinha (2 pc)", Price: 14, Cost: 3.2, PrepMin: 3, ExpectedSales: 80},
			{Name: "Açaí bowl", Price: 22, Cost: 8.8, PrepMin: 4, ExpectedSales: 45},
			{Name: "Loaded fries", Price: 24, Cost: 10.5, PrepMin: 8, ExpectedSales: 35},
			{Name: "Lemonade 500ml", Price: 10, Cost: 1.8, PrepMin: 2, ExpectedSales: 70},
		},
	}
}

func demo() MenuResult {
	r, _ := planMenu(demoInput())
	return r
}
