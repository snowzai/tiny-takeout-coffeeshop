// Package sim 是遊戲的純邏輯層：狀態、數值公式、即時模擬、購買與離線結算。
// 不依賴 Ebitengine，可直接 go test。數值以 docs/SRS.md §2B 為準，
// 調整時請同步重跑 tools/balance_sim.py 更新規格書表格。
package sim

import (
	"math"
	"time"
)

// Drink 是一種飲品。Price 為基礎售價，Prep 為製作秒數（速度倍率 1 時）。
type Drink struct {
	Name   string
	Price  float64
	Prep   float64
	Unlock float64
}

// Drinks 依解鎖順序排列，第 0 種初始就有。
var Drinks = [...]Drink{
	{"美式咖啡", 3, 4, 0},
	{"拿鐵", 8, 6, 400},
	{"卡布奇諾", 18, 8, 5_000},
	{"焦糖瑪奇朵", 40, 10, 80_000},
	{"手沖單品", 90, 13, 1_500_000},
	{"季節特調", 200, 16, 15_000_000},
}

// Ingredient 是原料種類。
type Ingredient int

const (
	Beans Ingredient = iota // 咖啡豆
	Milk                    // 牛奶
	Cups                    // 外帶杯
	NumIngredients
)

// IngredientNames 是原料的顯示名稱。
var IngredientNames = [NumIngredients]string{"咖啡豆", "牛奶", "外帶杯"}

// Recipes[i] 是第 i 種飲品每杯的原料用量（份），順序同 Ingredient。
var Recipes = [len(Drinks)][NumIngredients]int{
	{1, 0, 1}, // 美式咖啡
	{1, 2, 1}, // 拿鐵
	{1, 1, 1}, // 卡布奇諾
	{1, 2, 1}, // 焦糖瑪奇朵
	{2, 0, 1}, // 手沖單品
	{2, 1, 1}, // 季節特調
}

// 庫存與進貨參數。
const (
	WarehouseMax = 20
	// IngredientCostRatio：每杯原料成本平均為已上架飲品基礎售價的 25%。
	IngredientCostRatio = 0.25
	// PartialRestockSets：錢不夠補滿時，至少要付得起 10 杯份才允許「先補一部分」。
	PartialRestockSets = 10
	// EmergencyStock：已休息且錢不夠時，可免費緊急進貨到每種原料這個份數。
	EmergencyStock = 20
	// StockLowSeconds：預估剩不到這麼多秒就提示庫存不足。
	StockLowSeconds = 180.0
)

// ingredientShare 是一杯原料成本在豆、奶、杯之間的分配比例（只算菜單有用到的原料，再正規化）。
var ingredientShare = [NumIngredients]float64{0.5, 0.35, 0.15}

// WarehouseCap 是倉庫 Lv L 時每種原料的上限（份），取到 10 的倍數。
// 成長率 1.387：Lv0 開局約 16 分鐘，Lv20 終局離線（100% 效率）約 8.5 小時。
func WarehouseCap(L int) float64 { return math.Round(150*math.Pow(1.387, float64(L))/10) * 10 }

// WarehouseCost 是倉庫從 L 升到 L+1 的費用。
func WarehouseCost(L int) float64 { return ceilCost(40 * math.Pow(1.75, float64(L))) }

// 升級線上限。
const (
	MachineMax   = 50
	MarketingMax = 60
	PricingMax   = 50
	StaffMax     = 4 // 咖啡師 = 1 + StaffLv
	QueueMax     = 5 // 候位區 = 3 + QueueLv
	BaseQueueCap = 3
	MaxBaristas  = 1 + StaffMax
)

// StaffCost[i] 是從 StaffLv=i 升到 i+1（第 i+2 位咖啡師）的費用。
var StaffCost = [StaffMax]float64{300, 6_000, 150_000, 4_000_000}

// QueueCost[i] 是從 QueueLv=i 升到 i+1 的費用（100 × 6^i）。
var QueueCost = [QueueMax]float64{100, 600, 3_600, 21_600, 129_600}

// 離線與事件參數。時間單位皆為秒。
const (
	OfflineEfficiency = 1.0 // v2.1 起離線與線上同效率；放置時長改由倉庫容量限制
	OfflineCap        = 8 * time.Hour
	OfflineReportMin  = 60 * time.Second

	TipGapMin  = 60.0
	TipGapMax  = 120.0
	TipLife    = 15.0
	TipSeconds = 20.0 // 小費 = 收入率 × 20 秒
	TipMin     = 5.0

	RushGapMin   = 480.0
	RushGapMax   = 720.0
	RushDuration = 60.0
	RushMult     = 2.5

	// VIP 限時訂單與今日推薦（§2B.11）
	VIPGapMin       = 150.0
	VIPGapMax       = 300.0
	VIPLife         = 20.0
	VIPMult         = 5.0  // 報酬至少是售價 × 定價倍率 × 5
	VIPSeconds      = 40.0 // 報酬至少是收入率 × 40 秒
	FeaturedMult    = 1.3
	FeaturedChoices = 3

	// 每日任務與全完成 ×2 加成（§2B.12）
	QuestCount         = 3
	QuestSeconds       = 600.0 // 服務、賺錢任務的目標 = 10 分鐘的量
	QuestRewardSeconds = 180.0
	QuestRewardMin     = 20.0
	QuestServeMin      = 30.0
	QuestEarnMin       = 100.0
	QuestTipTarget     = 3
	QuestVIPTarget     = 1
	QuestRestockTarget = 1
	QuestUpgradeTarget = 5
	BoostMult          = 2.0
	BoostSeconds       = 600.0

	// DecorBonus 是每件店面裝飾的收入加成（§2B.13）。
	DecorBonus = 0.03

	// MaxStep 是 Step 單次可推進的最大秒數，呼叫端需自行切段。
	MaxStep = 0.1
)

// ceilCost 把費用無條件進位成整數；先減 1e-9 避免 25×1.17^0 之類被浮點誤差進位。
func ceilCost(x float64) float64 { return math.Ceil(x - 1e-9) }

// MachineCost 是咖啡機從 L 升到 L+1 的費用。
func MachineCost(L int) float64 { return ceilCost(25 * math.Pow(1.17, float64(L))) }

// MarketingCost 是行銷從 L 升到 L+1 的費用。
func MarketingCost(L int) float64 { return ceilCost(20 * math.Pow(1.19, float64(L))) }

// PricingCost 是定價從 L 升到 L+1 的費用。
func PricingCost(L int) float64 { return ceilCost(60 * math.Pow(1.27, float64(L))) }

// Speed 是咖啡機 Lv L 的製作速度倍率。
func Speed(L int) float64 { return 1 + 0.08*float64(L) }

// Lambda 是行銷 Lv L 的來客率（人/秒，不含尖峰）。
func Lambda(L int) float64 { return 0.15 + 0.04*float64(L) }

// PriceMult 是定價 Lv L 的售價倍率。
func PriceMult(L int) float64 { return math.Pow(1.06, float64(L)) }

// MenuAverages 回傳已解鎖 n 種飲品時的平均售價 E[P] 與平均製作秒數 E[T]。
func MenuAverages(n int) (ep, et float64) {
	n = clamp(n, 1, len(Drinks))
	for i := 0; i < n; i++ {
		ep += Drinks[i].Price
		et += Drinks[i].Prep
	}
	return ep / float64(n), et / float64(n)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
