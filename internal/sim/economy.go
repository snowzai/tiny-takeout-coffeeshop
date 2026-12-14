package sim

import (
	"math"
	"time"
)

// UpgradeID 是升級線代號。
type UpgradeID string

const (
	UpgradeMachine   UpgradeID = "machine"
	UpgradeMarketing UpgradeID = "marketing"
	UpgradePricing   UpgradeID = "pricing"
	UpgradeStaff     UpgradeID = "staff"
	UpgradeQueue     UpgradeID = "queue"
	UpgradeWarehouse UpgradeID = "warehouse"
)

// Upgrades 是 UI 列表顯示順序。
var Upgrades = []UpgradeID{UpgradeMachine, UpgradeStaff, UpgradeMarketing, UpgradePricing, UpgradeQueue, UpgradeWarehouse}

// DrinkID 是 Drinks 的索引。
type DrinkID int

// BuyQty 是批次購買選項。
type BuyQty int

const (
	BuyOne BuyQty = 1
	BuyTen BuyQty = 10
	BuyMax BuyQty = -1
)

// Quote 是一次購買的報價。
type Quote struct {
	Levels int
	Cost   float64
}

// Bottleneck 指出目前限制出杯數的是哪一邊。
type Bottleneck int

const (
	BottleneckDemand   Bottleneck = iota // λ < μ：來客不足
	BottleneckCapacity                   // λ ≥ μ：產能不足
)

// RateInfo 是解析收入率與其組成。
type RateInfo struct {
	Lambda     float64
	Mu         float64
	PerSecond  float64
	Bottleneck Bottleneck
}

// Rate 計算穩態解析收入率（docs/SRS.md §2B.4）。
func (s *State) Rate() RateInfo {
	ep, et := s.menuAverages() // 含今日推薦加成
	lam := Lambda(s.MarketingLv)
	mu := float64(s.Baristas()) * Speed(s.MachineLv) / et
	r := RateInfo{Lambda: lam, Mu: mu, PerSecond: math.Min(lam, mu) * ep * PriceMult(s.PricingLv) * s.boostMult()}
	if lam >= mu {
		r.Bottleneck = BottleneckCapacity
	}
	return r
}

// Suggest 回傳狀態列「升級建議」要推薦的升級。
//  1. 瓶頸那一側（產能：員工、咖啡機；來客：行銷）中，還沒滿級、「費用 ÷ 收入增量」最低的一項。
//  2. 那一側都滿級（或升了也不會增加收入）時，改從咖啡機、員工、行銷、定價中挑最划算的。
//  3. 收入已無法再提高時建議倉庫；倉庫也滿級回傳 false（全部升級完成）。
func (s *State) Suggest() (UpgradeID, bool) {
	side := []UpgradeID{UpgradeMarketing}
	if s.Rate().Bottleneck == BottleneckCapacity {
		side = []UpgradeID{UpgradeStaff, UpgradeMachine}
	}
	if id, ok := s.bestPayback(side); ok {
		return id, true
	}
	if id, ok := s.bestPayback([]UpgradeID{UpgradeMachine, UpgradeStaff, UpgradeMarketing, UpgradePricing}); ok {
		return id, true
	}
	if lv, max := s.Level(UpgradeWarehouse); lv < max {
		return UpgradeWarehouse, true
	}
	return "", false
}

// bestPayback 在 ids 中找還沒滿級、升一級後收入確實增加，且回本時間（費用 ÷ 收入增量）最短的升級。
func (s *State) bestPayback(ids []UpgradeID) (UpgradeID, bool) {
	base := s.Rate().PerSecond
	best, bestPay := UpgradeID(""), math.Inf(1)
	for _, id := range ids {
		lv, max := s.Level(id)
		if lv >= max {
			continue
		}
		p := s.levelPtr(id)
		*p++
		gain := s.Rate().PerSecond - base
		*p--
		if gain <= 1e-12 {
			continue
		}
		if pay := StepCost(id, lv) / gain; pay < bestPay {
			best, bestPay = id, pay
		}
	}
	return best, best != ""
}

// Level 回傳某升級線目前等級與最高等級。
func (s *State) Level(id UpgradeID) (lv, max int) {
	switch id {
	case UpgradeMachine:
		return s.MachineLv, MachineMax
	case UpgradeMarketing:
		return s.MarketingLv, MarketingMax
	case UpgradePricing:
		return s.PricingLv, PricingMax
	case UpgradeStaff:
		return s.StaffLv, StaffMax
	case UpgradeQueue:
		return s.QueueLv, QueueMax
	case UpgradeWarehouse:
		return s.WarehouseLv, WarehouseMax
	}
	return 0, 0
}

func (s *State) levelPtr(id UpgradeID) *int {
	switch id {
	case UpgradeMachine:
		return &s.MachineLv
	case UpgradeMarketing:
		return &s.MarketingLv
	case UpgradePricing:
		return &s.PricingLv
	case UpgradeStaff:
		return &s.StaffLv
	case UpgradeQueue:
		return &s.QueueLv
	case UpgradeWarehouse:
		return &s.WarehouseLv
	}
	return nil
}

// StepCost 是某升級線從 L 升到 L+1 的費用。
func StepCost(id UpgradeID, L int) float64 {
	switch id {
	case UpgradeMachine:
		return MachineCost(L)
	case UpgradeMarketing:
		return MarketingCost(L)
	case UpgradePricing:
		return PricingCost(L)
	case UpgradeStaff:
		return StaffCost[L]
	case UpgradeQueue:
		return QueueCost[L]
	case UpgradeWarehouse:
		return WarehouseCost(L)
	}
	return math.Inf(1)
}

// SingleOnly 表示該升級線只能 ×1 購買。
func SingleOnly(id UpgradeID) bool { return id == UpgradeStaff || id == UpgradeQueue }

// Quote 查詢報價，不改變狀態。金錢不足時仍回傳報價（供 UI 顯示）與 ErrInsufficientFunds。
func (s *State) Quote(id UpgradeID, qty BuyQty) (Quote, error) {
	if s.levelPtr(id) == nil {
		return Quote{}, ErrUnknownUpgrade
	}
	lv, max := s.Level(id)
	remain := max - lv
	if remain <= 0 {
		return Quote{}, ErrMaxLevel
	}
	if SingleOnly(id) {
		qty = BuyOne
	}
	switch qty {
	case BuyMax:
		q := Quote{}
		for q.Levels < remain {
			c := StepCost(id, lv+q.Levels)
			if q.Cost+c > s.Money {
				break
			}
			q.Cost += c
			q.Levels++
		}
		if q.Levels == 0 {
			return Quote{Levels: 1, Cost: StepCost(id, lv)}, ErrInsufficientFunds
		}
		return q, nil
	case BuyTen:
		q := Quote{Levels: min(10, remain)}
		for i := 0; i < q.Levels; i++ {
			q.Cost += StepCost(id, lv+i)
		}
		if q.Cost > s.Money {
			return q, ErrInsufficientFunds
		}
		return q, nil
	default:
		q := Quote{Levels: 1, Cost: StepCost(id, lv)}
		if q.Cost > s.Money {
			return q, ErrInsufficientFunds
		}
		return q, nil
	}
}

// Buy 購買升級。失敗時狀態不變。
func (s *State) Buy(id UpgradeID, qty BuyQty) (Quote, error) {
	q, err := s.Quote(id, qty)
	if err != nil {
		return q, err
	}
	s.Money -= q.Cost
	*s.levelPtr(id) += q.Levels
	s.questAdd(QuestUpgrade, float64(q.Levels))
	return q, nil
}

// UnlockDrink 解鎖飲品，必須依序。
func (s *State) UnlockDrink(id DrinkID) error {
	switch {
	case int(id) < s.DrinksUnlocked:
		return ErrAlreadyUnlocked
	case int(id) >= len(Drinks) || int(id) > s.DrinksUnlocked:
		return ErrLocked
	}
	cost := Drinks[id].Unlock
	if cost > s.Money {
		return ErrInsufficientFunds
	}
	s.Money -= cost
	s.DrinksUnlocked++
	return nil
}

// TipValue 是目前點小費可得的金額。
func (s *State) TipValue() float64 { return math.Max(TipMin, s.Rate().PerSecond*TipSeconds) }

// CollectTip 領取小費泡泡。
func (s *State) CollectTip(id int64) (float64, error) {
	if s.rt.tip == nil || s.rt.tip.ID != id {
		return 0, ErrTipExpired
	}
	v := s.TipValue()
	s.rt.tip = nil
	s.Money += v
	s.Stats.TipsCollected += v
	s.Stats.TotalEarned += v
	s.questAdd(QuestTip, 1)
	s.questAdd(QuestEarn, v)
	return v, nil
}

// ElapsedMode 是空窗時間的結算方式。
type ElapsedMode int

const (
	ElapsedGap     ElapsedMode = iota // 2~60 秒卡頓：100%，事件計時照走
	ElapsedOffline                    // 離線 / 睡眠：效率 OfflineEfficiency，上限 8 小時
)

// ElapsedReport 是一次結算的結果。
type ElapsedReport struct {
	Requested time.Duration
	Credited  time.Duration
	Gain      float64
	Capped    bool
	Rewound   bool
	// OpenFor 是這段時間內實際營業的長度；原料用完後就休息，不再有收入。
	OpenFor time.Duration
	// RanOut 表示原料在這段時間內用完。
	RanOut bool
}

// ShouldReport 表示是否該跳離線報告。
func (r ElapsedReport) ShouldReport() bool { return r.Credited >= OfflineReportMin }

// ApplyElapsed 以解析收入率結算一段沒有跑即時模擬的時間（docs/SRS.md §2B.6）。
func (s *State) ApplyElapsed(d time.Duration, mode ElapsedMode) ElapsedReport {
	r := ElapsedReport{Requested: d}
	if d <= 0 {
		r.Rewound = d < 0
		return r
	}
	eff := 1.0
	switch mode {
	case ElapsedGap:
		r.Credited = d
		s.advanceTimers(d.Seconds())
	default:
		r.Credited = min(d, OfflineCap)
		r.Capped = d > OfflineCap
		eff = OfflineEfficiency
	}
	sec := r.Credited.Seconds()
	// ×2 加成只作用在前段還在加成內的時間
	bp := math.Min(s.BoostRemain, sec)
	var gain, open float64
	if bp > 0 {
		g, _, o := s.runAnalytic(bp, eff, true)
		gain, open = g*BoostMult, o
	}
	if sec-bp > 1e-9 {
		g, _, o := s.runAnalytic(sec-bp, eff, true)
		gain += g
		open += o
	}
	s.BoostRemain = math.Max(0, s.BoostRemain-sec)
	r.Gain = gain
	r.OpenFor = time.Duration(open * float64(time.Second))
	r.RanOut = open < sec-1e-6
	if mode == ElapsedOffline {
		s.Stats.OfflineEarned += r.Gain
		// 離線回來：清掉泡泡與未接的 VIP、尖峰重新計時。
		s.rt.tip = nil
		s.rt.vip = nil
		s.rt.rushRemain = 0
		if s.rt.ready {
			s.rt.rushTimer = (RushGapMin + RushGapMax) / 2
		}
	}
	s.Money += r.Gain
	s.Stats.TotalEarned += r.Gain
	return r
}

// advanceTimers 讓小費與尖峰計時前進 sec 秒（不產生事件、不模擬客人）。
func (s *State) advanceTimers(sec float64) {
	if !s.rt.ready {
		return
	}
	if s.rt.tip != nil {
		s.rt.tip.Remain -= sec
		if s.rt.tip.Remain <= 0 {
			s.rt.tip = nil
		}
	} else {
		s.rt.tipTimer -= sec
	}
	if s.rt.rushRemain > 0 {
		s.rt.rushRemain -= sec
		if s.rt.rushRemain <= 0 {
			s.rt.rushRemain = 0
			s.rt.rushTimer = (RushGapMin + RushGapMax) / 2
		}
	} else {
		s.rt.rushTimer -= sec
	}
	if s.rt.vip != nil {
		s.rt.vip.Remain -= sec
		if s.rt.vip.Remain <= 0 {
			s.rt.vip = nil
		}
	} else if s.Open() {
		s.rt.vipTimer -= sec
	}
}
