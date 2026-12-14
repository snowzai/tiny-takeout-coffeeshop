package sim

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

// stepUntil 跑即時模擬直到 cond 成立（最多 limit 秒），回傳期間的事件。
func stepUntil(s *State, rng *rand.Rand, limit float64, cond func([]Event) bool) []Event {
	var all []Event
	for t := 0.0; t < limit; t += MaxStep {
		ev := s.Step(MaxStep, rng)
		all = append(all, ev...)
		if cond(ev) {
			break
		}
	}
	return all
}

func hasKind(k EventKind) func([]Event) bool {
	return func(ev []Event) bool {
		return slices.ContainsFunc(ev, func(e Event) bool { return e.Kind == k })
	}
}

func TestVIPSpawnAndReward(t *testing.T) {
	s := NewState(t0)
	rng := rand.New(rand.NewPCG(21, 22))
	stepUntil(s, rng, VIPGapMax+1, hasKind(EvVIPSpawned))
	v, ok := s.CurrentVIP()
	if !ok {
		t.Fatalf("%v 秒內應出現 VIP", VIPGapMax)
	}
	// AC-9.2：新遊戲（收入率 0.45）只有美式 → max(3×5, 0.45×40) = 18
	near(t, "開局 VIP 報酬", v.Reward, 18, 1e-9)
	near(t, "倒數", v.Remain, VIPLife, MaxStep+1e-9)

	a := stateA()
	near(t, "範例 A 拿鐵 VIP", a.VIPReward(1), a.Rate().PerSecond*VIPSeconds, 1e-9)
	near(t, "範例 A 拿鐵 VIP 數值", a.VIPReward(1), 91.708, 0.01)
}

func TestVIPAcceptServeExpire(t *testing.T) {
	s := withFullWarehouse(NewState(t0))
	rng := rand.New(rand.NewPCG(31, 32))
	stepUntil(s, rng, VIPGapMax+1, hasKind(EvVIPSpawned))
	v, _ := s.CurrentVIP()

	// 塞滿候位區，VIP 仍能插到最前面
	for len(s.rt.queue) < s.QueueCap() {
		s.rt.nextID++
		s.rt.queue = append(s.rt.queue, customer{id: s.rt.nextID})
	}
	before := s.Stock
	if err := s.AcceptVIP(v.ID); err != nil {
		t.Fatalf("接單失敗：%v", err)
	}
	if q := s.Queue(); len(q) != s.QueueCap()+1 || q[0].CustomerID != v.ID || !q[0].VIP {
		t.Fatalf("VIP 應在隊首：%+v", q)
	}
	for i, need := range Recipes[v.Drink] {
		near(t, "扣料 "+IngredientNames[i], before[i]-s.Stock[i], float64(need), 1e-9)
	}
	if !errors.Is(s.AcceptVIP(v.ID), ErrVIPExpired) {
		t.Errorf("重複接單應回傳 ErrVIPExpired")
	}

	money := s.Money
	ev := stepUntil(s, rng, 120, func(ev []Event) bool {
		return slices.ContainsFunc(ev, func(e Event) bool { return e.Kind == EvOrderServed && e.CustomerID == v.ID })
	})
	i := slices.IndexFunc(ev, func(e Event) bool { return e.Kind == EvOrderServed && e.CustomerID == v.ID })
	if i < 0 || !ev[i].VIP || ev[i].Amount != v.Reward {
		t.Fatalf("VIP 應以報酬 %v 出杯：%+v", v.Reward, ev)
	}
	if s.Stats.VIPServed != 1 || s.Stats.VIPEarned != v.Reward || s.Money < money+v.Reward-1e-9 {
		t.Errorf("統計或金錢不對：%+v money %v→%v", s.Stats, money, s.Money)
	}

	// 沒接的 VIP 20 秒後離開，不算流失
	stepUntil(s, rng, VIPGapMax+1, hasKind(EvVIPSpawned))
	lost := s.Stats.CustomersLost
	s.rt.queue = nil
	ev = stepUntil(s, rng, VIPLife+1, hasKind(EvVIPExpired))
	if _, ok := s.CurrentVIP(); ok || !hasKind(EvVIPExpired)(ev) {
		t.Fatalf("VIP 應在 %v 秒後離開", VIPLife)
	}
	if s.Stats.CustomersLost != lost {
		t.Errorf("VIP 離開不應算流失")
	}
}

func TestVIPNoStockAndClosed(t *testing.T) {
	s := NewState(t0)
	rng := rand.New(rand.NewPCG(41, 42))
	stepUntil(s, rng, VIPGapMax+1, hasKind(EvVIPSpawned))
	v, _ := s.CurrentVIP()
	s.Stock = [NumIngredients]float64{} // 原料用完
	if !errors.Is(s.AcceptVIP(v.ID), ErrVIPNoStock) {
		t.Fatalf("原料不夠應回傳 ErrVIPNoStock")
	}
	if _, ok := s.CurrentVIP(); !ok {
		t.Fatalf("原料不夠時 VIP 應留著")
	}
	// 休息中：現有的 VIP 倒數結束後不會再出現新的
	stepUntil(s, rng, VIPLife+1, hasKind(EvVIPExpired))
	if ev := stepUntil(s, rng, 2*VIPGapMax, hasKind(EvVIPSpawned)); hasKind(EvVIPSpawned)(ev) {
		t.Fatalf("休息中不應出現 VIP")
	}

	// 離線回來清掉未接的 VIP
	o := NewState(t0)
	stepUntil(o, rand.New(rand.NewPCG(43, 44)), VIPGapMax+1, hasKind(EvVIPSpawned))
	o.ApplyElapsed(time.Hour, ElapsedOffline)
	if _, ok := o.CurrentVIP(); ok {
		t.Errorf("離線回來應清掉 VIP")
	}
}

func TestFeatured(t *testing.T) {
	s := NewState(t0)
	if s.NeedFeatured() || s.FeaturedCandidates() != nil {
		t.Fatalf("日期未知時不應要求選推薦")
	}
	s.SetToday("2026-12-14")
	if !s.NeedFeatured() {
		t.Fatalf("今天還沒選")
	}
	if c := s.FeaturedCandidates(); !slices.Equal(c, []DrinkID{0}) {
		t.Fatalf("只有美式時候選應只有美式：%v", c)
	}
	// AC-10.2：選美式 → 收入率 0.45 → 0.585
	if err := s.ChooseFeatured(0); err != nil {
		t.Fatal(err)
	}
	near(t, "推薦後收入率", s.Rate().PerSecond, 0.585, 1e-9)
	if !errors.Is(s.ChooseFeatured(0), ErrFeaturedChosen) {
		t.Errorf("同一天不能改選")
	}
	// 離線結算也用推薦售價：開局 1h，150 份豆在 1000 秒用完 → 0.15×1000×3×1.3
	o := *s
	near(t, "推薦生效時離線", o.ApplyElapsed(time.Hour, ElapsedOffline).Gain, 0.15*1000*3*1.3, 1e-6)

	// AC-10.3：隔天失效、可重選
	s.SetToday("2026-12-15")
	if s.FeaturedActive() || !s.NeedFeatured() {
		t.Fatalf("隔天推薦應失效")
	}
	near(t, "隔天收入率", s.Rate().PerSecond, 0.45, 1e-9)

	// 全菜單：候選 3 種、依日期固定、由便宜到貴；不是候選的不能選
	f := NewState(t0)
	f.DrinksUnlocked = len(Drinks)
	f.SetToday("2026-12-14")
	c1 := f.FeaturedCandidates()
	if len(c1) != FeaturedChoices || !slices.IsSorted(c1) || !slices.Equal(c1, f.FeaturedCandidates()) {
		t.Fatalf("候選應為固定的 3 種且排序：%v", c1)
	}
	for d := DrinkID(0); int(d) < len(Drinks); d++ {
		if !slices.Contains(c1, d) {
			if !errors.Is(f.ChooseFeatured(d), ErrNotCandidate) {
				t.Errorf("非候選 %d 應被拒", d)
			}
			break
		}
	}
	diff := false
	for day := 15; day < 25 && !diff; day++ {
		f.SetToday(time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC).Format("2006-01-02"))
		diff = !slices.Equal(c1, f.FeaturedCandidates())
	}
	if !diff {
		t.Errorf("不同日期的候選應會變化")
	}
	// 推薦的飲品即時出杯也用加成售價
	f.SetToday("2026-12-14")
	f.ChooseFeatured(c1[0])
	near(t, "推薦售價", f.DrinkPrice(c1[0]), Drinks[c1[0]].Price*FeaturedMult, 1e-9)
}
