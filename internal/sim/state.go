package sim

import (
	"errors"
	"math"
	"math/rand/v2"
	"time"
)

// SaveVersion 是目前的存檔格式版本。
// v2：加入倉庫等級、原料庫存與進貨支出。
const SaveVersion = 2

// 錯誤（docs/SRS.md §4.1）。
var (
	ErrInsufficientFunds = errors.New("金錢不足")
	ErrMaxLevel          = errors.New("已達最高等級")
	ErrLocked            = errors.New("需先解鎖前一種飲品")
	ErrAlreadyUnlocked   = errors.New("飲品已解鎖")
	ErrTipExpired        = errors.New("小費已過期")
	ErrUnknownUpgrade    = errors.New("未知的升級項目")
	ErrStockFull         = errors.New("倉庫已滿")
	ErrVIPExpired        = errors.New("VIP 已離開")
	ErrVIPNoStock        = errors.New("原料不夠，接不了這單")
	ErrFeaturedChosen    = errors.New("今天已經選過推薦")
	ErrNotCandidate      = errors.New("不是今天的推薦候選")
	ErrQuestNotDone      = errors.New("任務還沒完成")
	ErrQuestClaimed      = errors.New("已經領過了")
)

// State 是一局遊戲的完整狀態。匯出欄位會存檔；runtime 只在記憶體中。
type State struct {
	Version        int     `json:"version"`
	Money          float64 `json:"money"`
	DrinksUnlocked int     `json:"drinksUnlocked"`
	MachineLv      int     `json:"machineLv"`
	MarketingLv    int     `json:"marketingLv"`
	PricingLv      int     `json:"pricingLv"`
	StaffLv        int     `json:"staffLv"`
	QueueLv        int     `json:"queueLv"`
	WarehouseLv    int     `json:"warehouseLv"`
	// Stock 是各原料庫存（份），順序同 Ingredient；離線結算會留下小數。
	Stock [NumIngredients]float64 `json:"stock"`
	// Featured 是今日推薦飲品，FeaturedDay 是選它的本機日期（"2006-01-02"）；只在同一天生效。
	Featured    DrinkID `json:"featured"`
	FeaturedDay string  `json:"featuredDay"`
	// Quests 是 QuestDay 那天的每日任務；QuestBonusClaimed 表示當天的 ×2 加成已領。
	Quests            []Quest `json:"quests"`
	QuestDay          string  `json:"questDay"`
	QuestBonusClaimed bool    `json:"questBonus"`
	// BoostRemain 是 ×2 加成剩餘秒數（即時、空窗、離線都會倒數）。
	BoostRemain float64 `json:"boostRemain"`
	// DecorOwned 是已買的店面裝飾件數（依 Decors 順序）。
	DecorOwned      int      `json:"decor"`
	Stats           Stats    `json:"stats"`
	Settings        Settings `json:"settings"`
	CreatedUnixMs   int64    `json:"createdUnixMs"`
	LastSavedUnixMs int64    `json:"lastSavedUnixMs"`

	rt runtimeState
}

// Stats 是累計統計。
type Stats struct {
	TotalEarned     float64 `json:"totalEarned"`
	CustomersServed int64   `json:"customersServed"`
	CustomersLost   int64   `json:"customersLost"`
	TipsCollected   float64 `json:"tipsCollected"`
	OfflineEarned   float64 `json:"offlineEarned"`
	RestockSpent    float64 `json:"restockSpent"`
	VIPServed       int64   `json:"vipServed"`
	VIPEarned       float64 `json:"vipEarned"`
	QuestsDone      int64   `json:"questsDone"`
	PlaySeconds     float64 `json:"playSeconds"`
}

// Settings 是玩家設定與視窗狀態。
type Settings struct {
	Pinned       bool    `json:"pinned"`
	Mini         bool    `json:"mini"`
	Scale        float64 `json:"scale"`
	WindowPlaced bool    `json:"windowPlaced"` // false = 尚未記錄位置，啟動時放右下角
	WindowX      int     `json:"windowX"`
	WindowY      int     `json:"windowY"`
	BuyQty       int     `json:"buyQty"`
}

// NewState 建立新遊戲。
func NewState(now time.Time) *State {
	ms := now.UnixMilli()
	s := &State{
		Version:         SaveVersion,
		DrinksUnlocked:  1,
		CreatedUnixMs:   ms,
		LastSavedUnixMs: ms,
		Settings: Settings{
			Pinned: true,
			Scale:  1,
			BuyQty: int(BuyOne),
		},
	}
	s.fillStock() // 開店時倉庫是滿的
	return s
}

// Normalize 把讀檔進來的值夾回合法範圍（手改存檔或舊版資料）。
func (s *State) Normalize() {
	s.Version = SaveVersion
	if math.IsNaN(s.Money) || math.IsInf(s.Money, 0) || s.Money < 0 {
		s.Money = 0
	}
	s.DrinksUnlocked = clamp(s.DrinksUnlocked, 1, len(Drinks))
	s.MachineLv = clamp(s.MachineLv, 0, MachineMax)
	s.MarketingLv = clamp(s.MarketingLv, 0, MarketingMax)
	s.PricingLv = clamp(s.PricingLv, 0, PricingMax)
	s.StaffLv = clamp(s.StaffLv, 0, StaffMax)
	s.QueueLv = clamp(s.QueueLv, 0, QueueMax)
	s.WarehouseLv = clamp(s.WarehouseLv, 0, WarehouseMax)
	for i, v := range s.Stock {
		if math.IsNaN(v) || v < 0 {
			v = 0
		}
		s.Stock[i] = math.Min(v, s.StockCap())
	}
	if math.IsNaN(s.Stats.RestockSpent) || s.Stats.RestockSpent < 0 {
		s.Stats.RestockSpent = 0
	}
	if math.IsNaN(s.Stats.VIPEarned) || s.Stats.VIPEarned < 0 {
		s.Stats.VIPEarned = 0
	}
	if s.Stats.VIPServed < 0 {
		s.Stats.VIPServed = 0
	}
	if s.Stats.QuestsDone < 0 {
		s.Stats.QuestsDone = 0
	}
	s.DecorOwned = clamp(s.DecorOwned, 0, len(Decors))
	if math.IsNaN(s.BoostRemain) || s.BoostRemain < 0 {
		s.BoostRemain = 0
	}
	s.BoostRemain = math.Min(s.BoostRemain, BoostSeconds)
	for _, q := range s.Quests {
		bad := q.Kind < 0 || q.Kind >= NumQuestKinds || len(s.Quests) > QuestCount
		for _, v := range []float64{q.Target, q.Progress, q.Reward} {
			bad = bad || math.IsNaN(v) || math.IsInf(v, 0) || v < 0
		}
		if bad { // 壞掉就重抽當天任務
			s.Quests, s.QuestDay, s.QuestBonusClaimed = nil, "", false
			break
		}
	}
	if s.Featured < 0 || int(s.Featured) >= len(Drinks) || len(s.FeaturedDay) > 10 {
		s.Featured, s.FeaturedDay = 0, ""
	}
	switch s.Settings.Scale {
	case 1, 1.5, 2:
	default:
		s.Settings.Scale = 1
	}
	switch BuyQty(s.Settings.BuyQty) {
	case BuyOne, BuyTen, BuyMax:
	default:
		s.Settings.BuyQty = int(BuyOne)
	}
}

// Baristas 是目前咖啡師人數。
func (s *State) Baristas() int { return 1 + s.StaffLv }

// QueueCap 是候位區可排隊人數（不含製作中）。
func (s *State) QueueCap() int { return BaseQueueCap + s.QueueLv }

// ---- runtime（不存檔） ----

type customer struct {
	id     int64
	drink  DrinkID
	vip    bool
	reward float64 // VIP 報酬（取代一般售價）
}

type barista struct {
	busy   bool
	cust   customer
	remain float64
	total  float64
}

type runtimeState struct {
	ready       bool
	queue       []customer
	baristas    []barista
	nextArrival float64
	nextID      int64
	tip         *Tip
	tipTimer    float64
	rushRemain  float64
	rushTimer   float64
	vip         *VIPOffer
	vipTimer    float64
	today       string // 本機日期，由 UI 設定
}

// Tip 是畫面上的小費泡泡。
type Tip struct {
	ID     int64
	Remain float64
}

// QueueView / BaristaView 供 UI 繪製，不可回寫。
type QueueView struct {
	CustomerID int64
	Drink      DrinkID
	VIP        bool
}

type BaristaView struct {
	Busy       bool
	CustomerID int64
	Drink      DrinkID
	Progress   float64 // 0..1
	VIP        bool
}

func uniform(rng *rand.Rand, lo, hi float64) float64 { return lo + rng.Float64()*(hi-lo) }

// ensureRuntime 在第一次 Step 時初始化 runtime，並讓咖啡師人數跟上等級。
func (s *State) ensureRuntime(rng *rand.Rand) {
	if !s.rt.ready {
		s.rt.ready = true
		s.rt.nextArrival = s.sampleArrival(rng)
		s.rt.tipTimer = uniform(rng, TipGapMin, TipGapMax)
		s.rt.rushTimer = uniform(rng, RushGapMin, RushGapMax)
		s.rt.vipTimer = uniform(rng, VIPGapMin, VIPGapMax)
	}
	for len(s.rt.baristas) < s.Baristas() {
		s.rt.baristas = append(s.rt.baristas, barista{})
	}
}

// Queue 回傳排隊中的客人（隊首在前）。
func (s *State) Queue() []QueueView {
	out := make([]QueueView, len(s.rt.queue))
	for i, c := range s.rt.queue {
		out[i] = QueueView{c.id, c.drink, c.vip}
	}
	return out
}

// BaristaViews 回傳每位咖啡師的狀態，長度 = Baristas()。
func (s *State) BaristaViews() []BaristaView {
	out := make([]BaristaView, s.Baristas())
	for i := range out {
		if i >= len(s.rt.baristas) {
			continue
		}
		b := s.rt.baristas[i]
		if b.busy && b.total > 0 {
			out[i] = BaristaView{true, b.cust.id, b.cust.drink, 1 - b.remain/b.total, b.cust.vip}
		}
	}
	return out
}

// CurrentTip 回傳目前的小費泡泡。
func (s *State) CurrentTip() (Tip, bool) {
	if s.rt.tip == nil {
		return Tip{}, false
	}
	return *s.rt.tip, true
}

// Rush 回傳尖峰剩餘秒數；不在尖峰時 active = false。
func (s *State) Rush() (remain float64, active bool) {
	return s.rt.rushRemain, s.rt.rushRemain > 0
}
