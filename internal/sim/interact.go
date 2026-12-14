package sim

import (
	"hash/fnv"
	"math"
	"math/rand/v2"
	"slices"
)

// 偶爾操作的互動：VIP 限時訂單與今日推薦（docs/SRS.md §2B.11）。

// ---- 今日推薦 ----

// SetToday 設定本機日期（"2006-01-02"），由 UI 每個 tick 呼叫；空字串表示未知，推薦不生效。
// 換日時抽新的每日任務。
func (s *State) SetToday(day string) {
	s.rt.today = day
	if day != "" && s.QuestDay != day {
		s.rollQuests(day)
	}
}

// FeaturedActive 表示今日推薦是否生效（選的是今天，且飲品已上架）。
func (s *State) FeaturedActive() bool {
	return s.rt.today != "" && s.FeaturedDay == s.rt.today && int(s.Featured) < s.DrinksUnlocked
}

// NeedFeatured 表示今天還沒選今日推薦。
func (s *State) NeedFeatured() bool { return s.rt.today != "" && s.FeaturedDay != s.rt.today }

// DrinkPrice 是飲品 d 目前的售價（含今日推薦加成，不含定價倍率）。
func (s *State) DrinkPrice(d DrinkID) float64 {
	p := Drinks[d].Price
	if d == s.Featured && s.FeaturedActive() {
		p *= FeaturedMult
	}
	return p
}

// menuAverages 同 MenuAverages，但平均售價含今日推薦加成。
func (s *State) menuAverages() (ep, et float64) {
	n := clamp(s.DrinksUnlocked, 1, len(Drinks))
	for d := 0; d < n; d++ {
		ep += s.DrinkPrice(DrinkID(d))
		et += Drinks[d].Prep
	}
	return ep / float64(n), et / float64(n)
}

// FeaturedCandidates 回傳今天的候選飲品（依日期固定抽出，由便宜到貴）；日期未知時回傳 nil。
func (s *State) FeaturedCandidates() []DrinkID {
	if s.rt.today == "" {
		return nil
	}
	h := fnv.New64a()
	h.Write([]byte(s.rt.today))
	r := rand.New(rand.NewPCG(h.Sum64(), 0x7469_6e79)) // 同一天、同樣的已上架數 → 同樣的候選
	n := clamp(s.DrinksUnlocked, 1, len(Drinks))
	perm := r.Perm(n)[:min(FeaturedChoices, n)]
	out := make([]DrinkID, len(perm))
	for i, d := range perm {
		out[i] = DrinkID(d)
	}
	slices.Sort(out)
	return out
}

// ChooseFeatured 選今天的推薦飲品；一天只能選一次。
func (s *State) ChooseFeatured(d DrinkID) error {
	if s.rt.today == "" {
		return ErrNotCandidate
	}
	if s.FeaturedDay == s.rt.today {
		return ErrFeaturedChosen
	}
	if !slices.Contains(s.FeaturedCandidates(), d) {
		return ErrNotCandidate
	}
	s.Featured, s.FeaturedDay = d, s.rt.today
	return nil
}

// ---- VIP 限時訂單 ----

// VIPOffer 是店門口等待接單的 VIP。Reward 在出現時決定。
type VIPOffer struct {
	ID     int64
	Drink  DrinkID
	Remain float64
	Reward float64
}

// CurrentVIP 回傳等待接單的 VIP。
func (s *State) CurrentVIP() (VIPOffer, bool) {
	if s.rt.vip == nil {
		return VIPOffer{}, false
	}
	return *s.rt.vip, true
}

// VIPReward 是指定飲品 d 的 VIP 報酬：max(售價 × 定價倍率 × VIPMult, 收入率 × VIPSeconds)。
func (s *State) VIPReward(d DrinkID) float64 {
	return math.Max(s.DrinkPrice(d)*PriceMult(s.PricingLv)*VIPMult, s.Rate().PerSecond*VIPSeconds)
}

// AcceptVIP 接下 VIP 訂單：扣原料，插到隊伍最前面（候位區滿也能插）。
// 原料不夠時回傳 ErrVIPNoStock，VIP 留著直到倒數結束。
func (s *State) AcceptVIP(id int64) error {
	v := s.rt.vip
	if v == nil || v.ID != id {
		return ErrVIPExpired
	}
	if !s.CanMake(v.Drink) {
		return ErrVIPNoStock
	}
	s.reserve(v.Drink)
	s.questAdd(QuestVIP, 1)
	c := customer{id: v.ID, drink: v.Drink, vip: true, reward: v.Reward}
	s.rt.queue = append([]customer{c}, s.rt.queue...)
	s.rt.vip = nil
	return nil
}

// stepVIP 推進 VIP 計時：等待中的倒數，或營業中倒數到下一位 VIP 出現。
func (s *State) stepVIP(dt float64, rng *rand.Rand) []Event {
	if v := s.rt.vip; v != nil {
		v.Remain -= dt
		if v.Remain <= 0 {
			s.rt.vip = nil
			return []Event{{Kind: EvVIPExpired, CustomerID: v.ID}}
		}
		return nil
	}
	if !s.Open() {
		return nil // 休息中不倒數，開店後接著數
	}
	s.rt.vipTimer -= dt
	if s.rt.vipTimer > 0 {
		return nil
	}
	s.rt.vipTimer = uniform(rng, VIPGapMin, VIPGapMax)
	d, ok := s.pickDrink(rng.IntN)
	if !ok {
		return nil
	}
	s.rt.nextID++
	s.rt.vip = &VIPOffer{ID: s.rt.nextID, Drink: d, Remain: VIPLife, Reward: s.VIPReward(d)}
	return []Event{{Kind: EvVIPSpawned, CustomerID: s.rt.nextID, Drink: d, Amount: s.rt.vip.Reward}}
}
