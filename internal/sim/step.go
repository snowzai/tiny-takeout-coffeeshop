package sim

import (
	"math"
	"math/rand/v2"
)

// EventKind 是即時模擬產生的事件種類，供 UI 播動畫。
type EventKind int

const (
	EvCustomerArrived EventKind = iota
	EvCustomerLost
	EvOrderStarted
	EvOrderServed
	EvTipSpawned
	EvTipExpired
	EvRushStarted
	EvRushEnded
	EvVIPSpawned // CustomerID = VIP 的 ID，Amount = 報酬
	EvVIPExpired
)

// Event 是一筆模擬事件。
type Event struct {
	Kind       EventKind
	CustomerID int64
	BaristaIdx int
	Drink      DrinkID
	TipID      int64
	Amount     float64
	VIP        bool
}

func (s *State) lambdaEff() float64 {
	l := Lambda(s.MarketingLv)
	if s.rt.rushRemain > 0 {
		l *= RushMult
	}
	return l
}

// sampleArrival 抽下一位客人的到達間隔（指數分布）。
func (s *State) sampleArrival(rng *rand.Rand) float64 {
	return -math.Log(1-rng.Float64()) / s.lambdaEff()
}

// Step 推進即時模擬 dt 秒（0 < dt ≤ MaxStep，超過會被夾住），回傳本段事件。
func (s *State) Step(dt float64, rng *rand.Rand) []Event {
	if dt <= 0 {
		return nil
	}
	dt = math.Min(dt, MaxStep)
	s.ensureRuntime(rng)
	var ev []Event

	// 1. 尖峰計時
	if s.rt.rushRemain > 0 {
		s.rt.rushRemain -= dt
		if s.rt.rushRemain <= 0 {
			s.rt.rushRemain = 0
			s.rt.rushTimer = uniform(rng, RushGapMin, RushGapMax)
			ev = append(ev, Event{Kind: EvRushEnded})
		}
	} else {
		s.rt.rushTimer -= dt
		if s.rt.rushTimer <= 0 {
			s.rt.rushRemain = RushDuration
			// 尖峰開始時用新的 λ 重抽下一位的到達間隔（指數分布無記憶性，直接重抽即可）。
			s.rt.nextArrival = s.sampleArrival(rng)
			ev = append(ev, Event{Kind: EvRushStarted})
		}
	}

	// 2. 客人到達：只點做得出來的飲品；都做不出來（休息中）就不進門。
	//    進入候位區時先扣原料，排隊中的單一定做得出來。
	s.rt.nextArrival -= dt
	for s.rt.nextArrival <= 0 {
		s.rt.nextArrival += s.sampleArrival(rng)
		d, ok := s.pickDrink(rng.IntN)
		if !ok {
			continue
		}
		s.rt.nextID++
		c := customer{id: s.rt.nextID, drink: d}
		if len(s.rt.queue) < s.QueueCap() {
			s.reserve(d)
			s.rt.queue = append(s.rt.queue, c)
			ev = append(ev, Event{Kind: EvCustomerArrived, CustomerID: c.id, Drink: c.drink})
		} else {
			s.Stats.CustomersLost++
			ev = append(ev, Event{Kind: EvCustomerLost, CustomerID: c.id, Drink: c.drink})
		}
	}

	// 3. 咖啡師接單與製作（同一段時間內做完一杯可以接著做下一杯）
	speed := Speed(s.MachineLv)
	pm := PriceMult(s.PricingLv)
	for i := range s.rt.baristas {
		if i >= s.Baristas() {
			break
		}
		b := &s.rt.baristas[i]
		t := dt
		for {
			if !b.busy {
				if len(s.rt.queue) == 0 {
					break
				}
				c := s.rt.queue[0]
				s.rt.queue = s.rt.queue[1:]
				b.busy, b.cust = true, c
				b.total = Drinks[c.drink].Prep / speed
				b.remain = b.total
				ev = append(ev, Event{Kind: EvOrderStarted, CustomerID: c.id, BaristaIdx: i, Drink: c.drink})
			}
			if t <= 0 {
				break
			}
			if b.remain > t {
				b.remain -= t
				break
			}
			t -= b.remain
			amount := s.DrinkPrice(b.cust.drink) * pm * s.boostMult()
			if b.cust.vip {
				amount = b.cust.reward
				s.Stats.VIPServed++
				s.Stats.VIPEarned += amount
			}
			s.Money += amount
			s.Stats.TotalEarned += amount
			s.Stats.CustomersServed++
			s.questAdd(QuestServe, 1)
			s.questAdd(QuestEarn, amount)
			ev = append(ev, Event{Kind: EvOrderServed, CustomerID: b.cust.id, BaristaIdx: i, Drink: b.cust.drink, Amount: amount, VIP: b.cust.vip})
			if s.rt.tip == nil && s.rt.tipTimer <= 0 {
				s.rt.nextID++
				s.rt.tip = &Tip{ID: s.rt.nextID, Remain: TipLife}
				s.rt.tipTimer = uniform(rng, TipGapMin, TipGapMax)
				ev = append(ev, Event{Kind: EvTipSpawned, TipID: s.rt.tip.ID, CustomerID: b.cust.id})
			}
			b.busy = false
		}
	}

	// 4. 小費泡泡計時
	if s.rt.tip != nil {
		s.rt.tip.Remain -= dt
		if s.rt.tip.Remain <= 0 {
			ev = append(ev, Event{Kind: EvTipExpired, TipID: s.rt.tip.ID})
			s.rt.tip = nil
		}
	} else {
		s.rt.tipTimer -= dt
	}

	// 5. VIP 限時訂單
	ev = append(ev, s.stepVIP(dt, rng)...)

	s.BoostRemain = math.Max(0, s.BoostRemain-dt)
	s.Stats.PlaySeconds += dt
	return ev
}
