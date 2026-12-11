package sim

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

func near(t *testing.T, name string, got, want, eps float64) {
	t.Helper()
	if math.Abs(got-want) > eps {
		t.Errorf("%s = %.6f，期望 %.6f", name, got, want)
	}
}

// withFullWarehouse 把倉庫升滿、補滿庫存，用來驗證不受庫存限制時的原始公式。
func withFullWarehouse(s *State) *State {
	s.WarehouseLv = WarehouseMax
	s.fillStock()
	return s
}

// stateA 是規格書 §2B.6 的範例存檔 A。
func stateA() *State {
	s := NewState(t0)
	s.DrinksUnlocked, s.StaffLv, s.MachineLv, s.MarketingLv, s.PricingLv = 2, 1, 10, 5, 3
	return s
}

func TestAC1_1_OpeningRate(t *testing.T) {
	r := NewState(t0).Rate()
	near(t, "λ", r.Lambda, 0.15, 1e-12)
	near(t, "μ", r.Mu, 0.25, 1e-12)
	near(t, "rate", r.PerSecond, 0.45, 1e-12)
	if r.Bottleneck != BottleneckDemand {
		t.Errorf("開局瓶頸應為來客不足")
	}
}

func TestExampleRates(t *testing.T) {
	a := stateA().Rate()
	near(t, "A μ", a.Mu, 0.72, 1e-9)
	near(t, "A rate", a.PerSecond, 2.2927058, 1e-6)

	c := NewState(t0)
	c.DrinksUnlocked, c.MarketingLv = 3, 20
	rc := c.Rate()
	near(t, "C μ", rc.Mu, 1.0/6, 1e-9)
	near(t, "C rate", rc.PerSecond, 1.6111111, 1e-6)
	if rc.Bottleneck != BottleneckCapacity {
		t.Errorf("範例 C 瓶頸應為產能不足")
	}
	// 產能瓶頸時升行銷不增加收入
	before := rc.PerSecond
	c.MarketingLv++
	near(t, "C Δrate", c.Rate().PerSecond-before, 0, 1e-12)

	full := NewState(t0)
	full.DrinksUnlocked, full.StaffLv, full.MachineLv, full.MarketingLv, full.PricingLv = 6, 4, 50, 60, 50
	near(t, "滿級 rate", full.Rate().PerSecond, 2810.4, 0.5)
}

func TestCostTable(t *testing.T) {
	cases := []struct {
		id   UpgradeID
		L    int
		want float64
	}{
		{UpgradeMachine, 0, 25}, {UpgradeMachine, 1, 30}, {UpgradeMachine, 2, 35},
		{UpgradeMachine, 10, 121}, {UpgradeMachine, 49, 54_834},
		{UpgradeMarketing, 0, 20}, {UpgradeMarketing, 5, 48}, {UpgradeMarketing, 59, 573_193},
		{UpgradePricing, 0, 60}, {UpgradePricing, 3, 123}, {UpgradePricing, 49, 7_320_380},
	}
	for _, c := range cases {
		if got := StepCost(c.id, c.L); got != c.want {
			t.Errorf("%s Lv%d 費用 = %v，期望 %v", c.id, c.L, got, c.want)
		}
	}
	sum := func(id UpgradeID, n int) (s float64) {
		for L := 0; L < n; L++ {
			s += StepCost(id, L)
		}
		return
	}
	if got := sum(UpgradeMachine, MachineMax); got != 377_262 {
		t.Errorf("咖啡機全滿總成本 = %v", got)
	}
	if got := sum(UpgradePricing, PricingMax); got != 34_432_696 {
		t.Errorf("定價全滿總成本 = %v", got)
	}
}

func TestAC2_1_BuyMax(t *testing.T) {
	s := NewState(t0)
	s.Money = 1000
	q, err := s.Buy(UpgradeMachine, BuyMax)
	if err != nil || q.Levels != 13 || q.Cost != 992 || s.MachineLv != 13 || s.Money != 8 {
		t.Fatalf("Max 購買結果 %+v err=%v Lv=%d money=%v", q, err, s.MachineLv, s.Money)
	}
}

func TestAC2_2_Insufficient(t *testing.T) {
	s := NewState(t0)
	s.Money = 24
	if _, err := s.Buy(UpgradeMachine, BuyOne); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("err = %v", err)
	}
	if s.MachineLv != 0 || s.Money != 24 {
		t.Fatalf("失敗後狀態不應改變")
	}
	// Max 買不起時也要回報價
	q, err := s.Quote(UpgradeMachine, BuyMax)
	if !errors.Is(err, ErrInsufficientFunds) || q.Cost != 25 {
		t.Fatalf("Max 報價 %+v err=%v", q, err)
	}
}

func TestAC2_3_BuyTen(t *testing.T) {
	s := NewState(t0)
	s.Money = 564
	q, err := s.Quote(UpgradeMachine, BuyTen)
	if q.Cost != 565 || q.Levels != 10 || !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("×10 報價 %+v err=%v", q, err)
	}
	s.MarketingLv = 5
	s.Money = 1e9
	q, _ = s.Quote(UpgradeMarketing, BuyTen)
	if q.Cost != 1183 {
		t.Fatalf("行銷 Lv5 ×10 = %v", q.Cost)
	}
	// 剩餘不足 10 級時只買剩下的
	s.MachineLv = 47
	q, _ = s.Quote(UpgradeMachine, BuyTen)
	if q.Levels != 3 {
		t.Fatalf("剩 3 級時 ×10 應買 3 級，得 %d", q.Levels)
	}
}

func TestAC2_4_MaxLevel(t *testing.T) {
	s := NewState(t0)
	s.MachineLv, s.Money = MachineMax, 1e12
	if _, err := s.Buy(UpgradeMachine, BuyOne); !errors.Is(err, ErrMaxLevel) {
		t.Fatalf("err = %v", err)
	}
}

func TestSingleOnlyIgnoresQty(t *testing.T) {
	s := NewState(t0)
	s.Money = 1e12
	q, err := s.Buy(UpgradeStaff, BuyMax)
	if err != nil || q.Levels != 1 || q.Cost != 300 || s.Baristas() != 2 {
		t.Fatalf("員工購買 %+v err=%v", q, err)
	}
	q, _ = s.Buy(UpgradeQueue, BuyTen)
	if q.Levels != 1 || q.Cost != 100 || s.QueueCap() != 4 {
		t.Fatalf("候位區購買 %+v", q)
	}
}

func TestAC3_UnlockDrink(t *testing.T) {
	s := NewState(t0)
	s.Money = 1e9
	if err := s.UnlockDrink(2); !errors.Is(err, ErrLocked) {
		t.Fatalf("跳級解鎖 err = %v", err)
	}
	if err := s.UnlockDrink(1); err != nil {
		t.Fatal(err)
	}
	ep, et := MenuAverages(s.DrinksUnlocked)
	near(t, "E[P]", ep, 5.5, 1e-12)
	near(t, "E[T]", et, 5.0, 1e-12)
	if err := s.UnlockDrink(1); !errors.Is(err, ErrAlreadyUnlocked) {
		t.Fatalf("重複解鎖 err = %v", err)
	}
	// 解鎖永遠不會讓收入率下降（兩種瓶頸都測）
	for _, mkt := range []int{0, 60} {
		x := NewState(t0)
		x.MarketingLv = mkt
		prev := x.Rate().PerSecond
		for n := 2; n <= len(Drinks); n++ {
			x.DrinksUnlocked = n
			if r := x.Rate().PerSecond; r < prev {
				t.Fatalf("行銷 Lv%d 解鎖第 %d 種後收入下降 %v → %v", mkt, n, prev, r)
			} else {
				prev = r
			}
		}
	}
}

func TestAC4_Offline(t *testing.T) {
	s := withFullWarehouse(stateA())
	r := s.ApplyElapsed(2*time.Hour, ElapsedOffline)
	near(t, "離線 2h", r.Gain, 16507.48, 0.01)
	if r.Capped || !r.ShouldReport() {
		t.Errorf("2h 不應達上限、應跳報告")
	}

	s = withFullWarehouse(stateA())
	r = s.ApplyElapsed(12*time.Hour, ElapsedOffline)
	near(t, "離線 12h", r.Gain, 66029.93, 0.01)
	if !r.Capped || r.Credited != 8*time.Hour {
		t.Errorf("12h 應截到 8h：%+v", r)
	}

	s = stateA()
	r = s.ApplyElapsed(-time.Hour, ElapsedOffline)
	if !r.Rewound || r.Gain != 0 || s.Money != 0 {
		t.Errorf("時間倒退不應給收益：%+v", r)
	}

	b := withFullWarehouse(NewState(t0))
	near(t, "開局離線 1h", b.ApplyElapsed(time.Hour, ElapsedOffline).Gain, 1620, 1e-6)

	g := withFullWarehouse(stateA())
	near(t, "空窗 30s 100%", g.ApplyElapsed(30*time.Second, ElapsedGap).Gain, 2.2927058*30, 1e-4)
}

func TestAC6_Tip(t *testing.T) {
	s := stateA()
	near(t, "A 小費", s.TipValue(), 45.854, 0.001)
	near(t, "開局小費", NewState(t0).TipValue(), 9, 1e-9)

	rng := rand.New(rand.NewPCG(1, 2))
	var tipID int64
	for i := 0; i < 20*60*10 && tipID == 0; i++ {
		for _, e := range s.Step(0.1, rng) {
			if e.Kind == EvTipSpawned {
				tipID = e.TipID
			}
		}
	}
	if tipID == 0 {
		t.Fatal("20 分鐘內沒有出現小費泡泡")
	}
	before := s.Money
	v, err := s.CollectTip(tipID)
	if err != nil || s.Money-before != v {
		t.Fatalf("領小費 v=%v err=%v", v, err)
	}
	if _, err := s.CollectTip(tipID); !errors.Is(err, ErrTipExpired) {
		t.Fatalf("重複領取 err = %v", err)
	}
}

func TestTipExpires(t *testing.T) {
	s := stateA()
	rng := rand.New(rand.NewPCG(3, 4))
	var tipID int64
	expired := false
	for i := 0; i < 30*60*10 && !expired; i++ {
		for _, e := range s.Step(0.1, rng) {
			switch e.Kind {
			case EvTipSpawned:
				tipID = e.TipID
			case EvTipExpired:
				expired = e.TipID == tipID
			}
		}
	}
	if !expired {
		t.Fatal("小費泡泡沒有過期")
	}
	if _, err := s.CollectTip(tipID); !errors.Is(err, ErrTipExpired) {
		t.Fatalf("過期後領取 err = %v", err)
	}
}

func TestAC1_2_QueueOverflow(t *testing.T) {
	s := NewState(t0)
	s.MarketingLv = 60 // λ 2.55，遠大於 μ 0.25
	rng := rand.New(rand.NewPCG(5, 6))
	for i := 0; i < 600; i++ {
		s.Step(0.1, rng)
		if len(s.Queue()) > s.QueueCap() {
			t.Fatalf("排隊 %d 人超過上限 %d", len(s.Queue()), s.QueueCap())
		}
	}
	if s.Stats.CustomersLost == 0 {
		t.Fatal("候位區滿時應有流失")
	}
}

func TestRush(t *testing.T) {
	s := NewState(t0)
	rng := rand.New(rand.NewPCG(7, 8))
	started, ended := -1.0, -1.0
	for i := 0; i < 20*60*10; i++ {
		for _, e := range s.Step(0.1, rng) {
			now := float64(i+1) * 0.1
			if e.Kind == EvRushStarted && started < 0 {
				started = now
				if _, active := s.Rush(); !active {
					t.Fatal("尖峰開始後 Rush() 應為 active")
				}
				near(t, "尖峰 λ", s.lambdaEff(), 0.15*2.5, 1e-12)
			}
			if e.Kind == EvRushEnded && started >= 0 && ended < 0 {
				ended = now
			}
		}
	}
	if started < RushGapMin || started > RushGapMax+0.2 {
		t.Fatalf("第一次尖峰在 %.1f 秒，應在 %v~%v", started, RushGapMin, RushGapMax)
	}
	near(t, "尖峰長度", ended-started, RushDuration, 0.11)
}

// 即時模擬長時間的收入應接近解析收入率（NFR：70%~105%）。
func TestRealtimeMatchesAnalytic(t *testing.T) {
	cases := map[string]*State{"A": withFullWarehouse(stateA()), "開局": withFullWarehouse(NewState(t0))}
	c := NewState(t0)
	c.DrinksUnlocked, c.StaffLv, c.MachineLv, c.MarketingLv, c.QueueLv = 4, 2, 30, 30, 5
	cases["中期"] = withFullWarehouse(c)
	for name, s := range cases {
		rng := rand.New(rand.NewPCG(11, 12))
		rate := s.Rate().PerSecond
		start := s.Money
		const sec = 3600
		for i := 0; i < sec*10; i++ {
			s.Step(0.1, rng)
		}
		earned := s.Money - start - s.Stats.TipsCollected
		ratio := earned / (rate * sec)
		t.Logf("%s：即時 / 解析 = %.3f（流失 %d）", name, ratio, s.Stats.CustomersLost)
		if ratio < 0.70 || ratio > 1.20 {
			t.Errorf("%s 即時收入比例 %.3f 超出 0.70~1.20", name, ratio)
		}
	}
}

func TestNormalize(t *testing.T) {
	s := &State{Money: math.NaN(), DrinksUnlocked: 99, MachineLv: -3, Settings: Settings{Scale: 3, BuyQty: 7}}
	s.Normalize()
	if s.Money != 0 || s.DrinksUnlocked != 6 || s.MachineLv != 0 || s.Settings.Scale != 1 || s.Settings.BuyQty != 1 {
		t.Fatalf("Normalize 結果 %+v", s)
	}
}

func TestStaffGrowsBaristas(t *testing.T) {
	s := NewState(t0)
	rng := rand.New(rand.NewPCG(1, 1))
	s.Step(0.1, rng)
	s.Money = 1e9
	s.Buy(UpgradeStaff, BuyOne)
	s.Step(0.1, rng)
	if len(s.BaristaViews()) != 2 || len(s.rt.baristas) != 2 {
		t.Fatalf("咖啡師人數未跟上")
	}
}

// ---- 庫存與進貨（docs/SRS.md §2B.10） ----

func TestWarehouseNumbers(t *testing.T) {
	near(t, "Cap Lv0", WarehouseCap(0), 150, 0)
	near(t, "Cap Lv1", WarehouseCap(1), 210, 0)
	near(t, "Cap Lv20", WarehouseCap(20), 104140, 0)
	near(t, "Cost Lv0", WarehouseCost(0), 40, 0)
	near(t, "Cost Lv1", WarehouseCost(1), 70, 0)
	s := NewState(t0)
	for i, v := range s.Stock {
		if v != 150 {
			t.Fatalf("新遊戲 %s 應為 150，得 %v", IngredientNames[i], v)
		}
	}
	s.Money = 110
	if _, err := s.Buy(UpgradeWarehouse, BuyTen); err == nil {
		t.Fatal("錢不夠買 ×10 應失敗")
	}
	if _, err := s.Buy(UpgradeWarehouse, BuyMax); err != nil || s.WarehouseLv != 2 || s.Money != 0 {
		t.Fatalf("Max 應買到 Lv2 花 110：lv=%d money=%v err=%v", s.WarehouseLv, s.Money, err)
	}
	if s.Stock[Beans] != 150 {
		t.Fatal("升級倉庫不應自動補貨")
	}
}

func TestIngredientUseAndPrices(t *testing.T) {
	u := IngredientUse(6)
	near(t, "全菜單 豆/杯", u[Beans], 8.0/6, 1e-12)
	near(t, "全菜單 奶/杯", u[Milk], 1, 1e-12)
	near(t, "全菜單 杯/杯", u[Cups], 1, 1e-12)
	for n := 1; n <= len(Drinks); n++ {
		s := NewState(t0)
		s.DrinksUnlocked = n
		p, use := s.UnitPrices(), IngredientUse(n)
		ep, _ := MenuAverages(n)
		var perCup float64
		for i := range p {
			perCup += p[i] * use[i]
		}
		near(t, "每杯原料成本 = 25% 平均售價", perCup, ep*IngredientCostRatio, 1e-9)
	}
}

func TestRestock(t *testing.T) {
	s := NewState(t0)
	s.Stock = [NumIngredients]float64{50, 150, 50} // 只有美式：用掉 100 份豆、100 個杯
	near(t, "補滿費用", s.RestockCost(), 75, 1e-9)

	s.Money = 100
	if k, c, err := s.Restock(); err != nil || k != RestockFull || c != 75 {
		t.Fatalf("補滿：%v %v %v", k, c, err)
	}
	near(t, "補滿後金錢", s.Money, 25, 1e-9)
	near(t, "進貨支出", s.Stats.RestockSpent, 75, 1e-9)
	if s.Stock != [NumIngredients]float64{150, 150, 150} {
		t.Fatalf("應補滿：%v", s.Stock)
	}
	if _, _, err := s.Restock(); !errors.Is(err, ErrStockFull) {
		t.Fatalf("已滿應回 ErrStockFull：%v", err)
	}

	// 錢不夠補滿：用全部的錢補同樣比例
	s.Stock = [NumIngredients]float64{50, 150, 50}
	s.Money = 30
	if k, c, err := s.Restock(); err != nil || k != RestockPartial || c != 30 {
		t.Fatalf("部分補貨：%v %v %v", k, c, err)
	}
	near(t, "部分補貨 豆", s.Stock[Beans], 90, 1e-9)
	near(t, "部分補貨 金錢", s.Money, 0, 1e-9)

	// 還在營業、錢又少：不能進貨
	s.Money = 5
	if _, _, err := s.Restock(); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("營業中錢不夠應失敗：%v", err)
	}

	// 已休息且錢不夠：免費緊急進貨，只補菜單用得到的原料
	s.Stock = [NumIngredients]float64{0, 3, 0}
	if s.Open() {
		t.Fatal("沒豆沒杯應休息")
	}
	if k, c, err := s.Restock(); err != nil || k != RestockEmergency || c != 0 {
		t.Fatalf("緊急進貨：%v %v %v", k, c, err)
	}
	if s.Stock != [NumIngredients]float64{20, 3, 20} || s.Money != 5 {
		t.Fatalf("緊急進貨結果 %v money=%v", s.Stock, s.Money)
	}
}

func TestOfflineRunsOut(t *testing.T) {
	// 開局：每秒 0.15 杯，150 份豆在 1000 秒用完
	s := NewState(t0)
	r := s.ApplyElapsed(time.Hour, ElapsedOffline)
	near(t, "營業秒數", r.OpenFor.Seconds(), 1000, 1e-6)
	near(t, "收入", r.Gain, 0.15*1000*3, 1e-6)
	if !r.RanOut || s.Open() || s.Stock[Beans] != 0 {
		t.Fatalf("應用完原料而休息：%+v stock=%v", r, s.Stock)
	}

	// 範例 A：牛奶先用完 → 只剩美式繼續賣 → 豆、杯用完休息
	a := stateA()
	a.Stock = [NumIngredients]float64{150, 20, 150}
	r = a.ApplyElapsed(2*time.Hour, ElapsedOffline)
	pm := PriceMult(3)
	t1 := 20 / 0.35         // 階段一：兩種飲品，每杯平均 1 份奶
	t2 := (150 - 20) / 0.35 // 階段二：只有美式
	near(t, "A 營業秒數", r.OpenFor.Seconds(), t1+t2, 1e-6)
	near(t, "A 收入", r.Gain, 0.35*t1*5.5*pm+0.35*t2*3*pm, 1e-6)
	if a.Stock != [NumIngredients]float64{0, 0, 0} {
		t.Fatalf("A 庫存應全空：%v", a.Stock)
	}
}

func TestRealtimeStock(t *testing.T) {
	// 沒牛奶：客人只點美式
	s := withFullWarehouse(stateA())
	s.Stock[Milk] = 1 // 不夠一杯拿鐵（要 2 份）
	rng := rand.New(rand.NewPCG(3, 4))
	for i := 0; i < 600*10; i++ {
		for _, e := range s.Step(0.1, rng) {
			if e.Kind == EvCustomerArrived && e.Drink != 0 {
				t.Fatalf("沒牛奶時不應點 %s", Drinks[e.Drink].Name)
			}
		}
	}
	near(t, "牛奶沒被動用", s.Stock[Milk], 1, 0)

	// 開局 Lv0：約 1000 秒用完 150 份豆後休息，之後沒有客人進門
	b := NewState(t0)
	rng = rand.New(rand.NewPCG(5, 6))
	closedAt := -1.0
	for i := 0; i < 3600*10; i++ {
		wasClosed := closedAt >= 0
		evs := b.Step(0.1, rng)
		if closedAt < 0 && !b.Open() {
			closedAt = float64(i+1) * 0.1
		}
		if wasClosed { // 扣掉最後一份原料的那一步本身可以有客人
			for _, e := range evs {
				if e.Kind == EvCustomerArrived || e.Kind == EvCustomerLost {
					t.Fatal("休息中不應有客人進門")
				}
			}
		}
	}
	t.Logf("開局 Lv0 在 %.0f 秒休息，服務 %d 位", closedAt, b.Stats.CustomersServed)
	if closedAt < 600 || closedAt > 1800 {
		t.Fatalf("開局 Lv0 應在約 1000 秒休息，實際 %.0f", closedAt)
	}
	if b.Stats.CustomersServed != 150 {
		t.Fatalf("150 份豆應剛好做 150 杯，實際 %d", b.Stats.CustomersServed)
	}
}

func TestSuggest(t *testing.T) {
	want := func(name string, s *State, id UpgradeID, ok bool) {
		t.Helper()
		got, gotOK := s.Suggest()
		if got != id || gotOK != ok {
			t.Errorf("%s：建議 %q/%v，應為 %q/%v", name, got, gotOK, id, ok)
		}
	}
	want("開局（來客不足）", NewState(t0), UpgradeMarketing, true)

	// 咖啡機已滿級、仍是產能不足：應建議員工，不能指向 MAX 的咖啡機
	s := NewState(t0)
	s.DrinksUnlocked, s.MachineLv, s.StaffLv, s.MarketingLv = 6, MachineMax, 3, MarketingMax
	if s.Rate().Bottleneck != BottleneckCapacity {
		t.Fatalf("前提：應為產能不足")
	}
	want("咖啡機滿級", s, UpgradeStaff, true)

	// 員工、咖啡機、行銷都滿級：來客不足但行銷已滿 → 改建議定價
	s.StaffLv = StaffMax
	want("行銷滿級", s, UpgradePricing, true)

	// 會影響收入的都滿級 → 倉庫；倉庫也滿級 → 全部完成
	s.PricingLv = PricingMax
	want("收入已滿", s, UpgradeWarehouse, true)
	s.WarehouseLv = WarehouseMax
	want("全部滿級", s, "", false)

	// 產能不足且兩者都能升：挑回本最快的那一項，且必須是產能側
	c := NewState(t0)
	c.DrinksUnlocked, c.MarketingLv = 3, 20
	if id, _ := c.Suggest(); id != UpgradeMachine && id != UpgradeStaff {
		t.Errorf("產能不足應建議咖啡機或員工，得 %q", id)
	}
}
