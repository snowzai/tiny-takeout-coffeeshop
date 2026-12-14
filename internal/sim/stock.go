package sim

import "math"

// 原料庫存與進貨（docs/SRS.md §2B.10）。
//
// 客人進入候位區時就扣掉那杯的原料（保留給他），所以排隊中的單一定做得出來。
// 某種原料不夠時，用到它的飲品暫停供應，客人只會點還做得出來的；
// 一杯都做不出來時店面「休息中」，客人不會進來。

// StockCap 是目前倉庫每種原料的上限（份）。
func (s *State) StockCap() float64 { return WarehouseCap(s.WarehouseLv) }

func (s *State) fillStock() {
	for i := range s.Stock {
		s.Stock[i] = s.StockCap()
	}
}

// CanMake 表示庫存是否足夠做一杯 d。
func (s *State) CanMake(d DrinkID) bool {
	for i, need := range Recipes[d] {
		if s.Stock[i] < float64(need) {
			return false
		}
	}
	return true
}

// Open 表示是否還有任何已上架飲品做得出來（否則店面休息中）。
func (s *State) Open() bool {
	for d := 0; d < s.DrinksUnlocked; d++ {
		if s.CanMake(DrinkID(d)) {
			return true
		}
	}
	return false
}

// Uses 表示目前菜單是否用得到原料 i（例如只有美式時用不到牛奶）。
func (s *State) Uses(i Ingredient) bool {
	for d := 0; d < s.DrinksUnlocked; d++ {
		if Recipes[d][i] > 0 {
			return true
		}
	}
	return false
}

// IngredientUse 回傳已上架 n 種飲品時，每杯平均用量（客人平均分配點各種飲品）。
func IngredientUse(n int) (u [NumIngredients]float64) {
	n = clamp(n, 1, len(Drinks))
	for d := 0; d < n; d++ {
		for i, need := range Recipes[d] {
			u[i] += float64(need)
		}
	}
	for i := range u {
		u[i] /= float64(n)
	}
	return u
}

// UnitPrices 是各原料每份的進貨單價。
//
// 一杯的平均原料成本 = 已上架飲品基礎售價平均 × IngredientCostRatio，
// 依 ingredientShare 分給菜單有用到的原料，再除以每杯平均用量。
// 菜單變高級時單價跟著變高（高價飲品用比較好的原料）；定價升級只提高售價，所以毛利變高。
func (s *State) UnitPrices() (p [NumIngredients]float64) {
	ep, _ := MenuAverages(s.DrinksUnlocked)
	perCup := ep * IngredientCostRatio
	use := IngredientUse(s.DrinksUnlocked)
	var shareSum float64
	for i := range use {
		if use[i] > 0 {
			shareSum += ingredientShare[i]
		}
	}
	for i := range p {
		if use[i] > 0 {
			p[i] = perCup * ingredientShare[i] / shareSum / use[i]
		} else {
			// 菜單用不到的原料（只有美式時的牛奶）：照比例給個單價，實際上不會被消耗。
			p[i] = perCup * ingredientShare[i]
		}
	}
	return p
}

// RestockCost 是把所有原料補到倉庫上限的費用。
func (s *State) RestockCost() float64 {
	price := s.UnitPrices()
	limit := s.StockCap()
	var cost float64
	for i, v := range s.Stock {
		cost += math.Max(0, limit-v) * price[i]
	}
	return ceilCost(cost)
}

// RestockKind 是按下「進貨」會發生的事。
type RestockKind int

const (
	RestockNone      RestockKind = iota // 倉庫已滿，或錢不夠且還在營業
	RestockFull                         // 付錢補滿
	RestockPartial                      // 錢不夠補滿：用身上所有的錢，每種原料補同樣比例
	RestockEmergency                    // 已休息且錢不夠：免費補到每種 EmergencyStock 份
)

// RestockPlan 是「進貨」按鈕的報價，不改變狀態。cost 是會花掉的錢。
func (s *State) RestockPlan() (kind RestockKind, cost float64, err error) {
	full := s.RestockCost()
	if full <= 0 {
		return RestockNone, 0, ErrStockFull
	}
	if s.Money >= full {
		return RestockFull, full, nil
	}
	ep, _ := MenuAverages(s.DrinksUnlocked)
	if s.Money >= PartialRestockSets*ep*IngredientCostRatio {
		return RestockPartial, math.Floor(s.Money), nil
	}
	if !s.Open() && s.emergencyGain() > 0 {
		return RestockEmergency, 0, nil
	}
	return RestockNone, full, ErrInsufficientFunds
}

// emergencyGain 是緊急進貨會補進的總份數。
func (s *State) emergencyGain() float64 {
	target := math.Min(EmergencyStock, s.StockCap())
	var n float64
	for i, v := range s.Stock {
		if s.Uses(Ingredient(i)) {
			n += math.Max(0, target-v)
		}
	}
	return n
}

// Restock 進貨，回傳實際的種類與花費。失敗時狀態不變。
func (s *State) Restock() (RestockKind, float64, error) {
	kind, cost, err := s.RestockPlan()
	if err != nil {
		return kind, cost, err
	}
	limit := s.StockCap()
	switch kind {
	case RestockFull:
		s.fillStock()
	case RestockPartial:
		f := cost / s.RestockCost()
		for i, v := range s.Stock {
			s.Stock[i] = math.Min(limit, v+(limit-v)*f)
		}
	case RestockEmergency:
		target := math.Min(EmergencyStock, limit)
		for i, v := range s.Stock {
			if s.Uses(Ingredient(i)) {
				s.Stock[i] = math.Max(v, target)
			}
		}
	}
	s.Money -= cost
	s.Stats.RestockSpent += cost
	s.questAdd(QuestRestock, 1)
	return kind, cost, nil
}

// MigrateStockV2 處理 v1 舊存檔（沒有庫存）：倉庫直接給到可撐約 30 分鐘目前出杯量的等級
// （不超過滿級），並補滿。避免舊玩家一讀檔就因為庫存 0 而休息。
func (s *State) MigrateStockV2() {
	r := s.Rate()
	use := IngredientUse(s.DrinksUnlocked)
	need := math.Min(r.Lambda, r.Mu) * math.Max(use[Beans], math.Max(use[Milk], use[Cups])) * 1800
	for s.WarehouseLv < WarehouseMax && WarehouseCap(s.WarehouseLv) < need {
		s.WarehouseLv++
	}
	s.fillStock()
}

// reserve 扣掉一杯 d 的原料。呼叫前需確認 CanMake。
func (s *State) reserve(d DrinkID) {
	for i, need := range Recipes[d] {
		s.Stock[i] -= float64(need)
	}
}

// pickDrink 從目前做得出來的飲品中平均抽一種；都做不出來時回傳 false。
func (s *State) pickDrink(r func(n int) int) (DrinkID, bool) {
	var avail [len(Drinks)]DrinkID
	n := 0
	for d := 0; d < s.DrinksUnlocked; d++ {
		if s.CanMake(DrinkID(d)) {
			avail[n] = DrinkID(d)
			n++
		}
	}
	if n == 0 {
		return 0, false
	}
	return avail[r(n)], true
}

// runAnalytic 用解析模型推進 sec 秒：每秒服務 min(λ, μ)×eff 杯，客人平均分配點做得出來的飲品，
// 依庫存分段——某種原料用完後，用到它的飲品下架，平均售價、製作時間與用量跟著變；
// 全部做不出來就休息。回傳收入、服務杯數與營業秒數。commit=false 時只試算、不扣庫存。
// 尖峰不計入（同既有離線規則）。
func (s *State) runAnalytic(sec, eff float64, commit bool) (gain, cups, open float64) {
	stock := s.Stock
	lam := Lambda(s.MarketingLv)
	speed := Speed(s.MachineLv)
	pm := PriceMult(s.PricingLv)
	remain := sec
	for phase := 0; phase <= int(NumIngredients) && remain > 1e-9; phase++ {
		// 這一段可供應的飲品（連續模型：用到的原料都還有剩就算）
		var n, sumP, sumT float64
		var use [NumIngredients]float64
		for d := 0; d < s.DrinksUnlocked; d++ {
			ok := true
			for i, need := range Recipes[d] {
				if need > 0 && stock[i] <= 1e-9 {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			n++
			sumP += s.DrinkPrice(DrinkID(d)) // 含今日推薦加成
			sumT += Drinks[d].Prep
			for i, need := range Recipes[d] {
				use[i] += float64(need)
			}
		}
		if n == 0 {
			break
		}
		mu := float64(s.Baristas()) * speed / (sumT / n)
		r := math.Min(lam, mu) * eff // 杯/秒
		if r <= 0 {
			break
		}
		// 哪種原料最先用完
		t, out := remain, -1
		for i := range use {
			use[i] /= n
			if use[i] > 0 {
				if ti := stock[i] / (r * use[i]); ti < t {
					t, out = ti, i
				}
			}
		}
		for i := range stock {
			stock[i] = math.Max(0, stock[i]-r*use[i]*t)
		}
		if out >= 0 {
			stock[out] = 0
		}
		gain += r * t * (sumP / n) * pm
		cups += r * t
		open += t
		remain -= t
	}
	if commit {
		s.Stock = stock
	}
	return gain, cups, open
}

// StockSeconds 預估以目前（線上、無尖峰）的出杯速度，還能營業幾秒；上限 24 小時。
func (s *State) StockSeconds() float64 {
	const horizon = 24 * 3600
	_, _, open := s.runAnalytic(horizon, 1, false)
	return open
}

// StockLow 表示還在營業但快沒原料了。
func (s *State) StockLow() bool { return s.Open() && s.StockSeconds() < StockLowSeconds }
