package sim

// 店面裝飾（docs/SRS.md §2B.13）：依序購買，每件收入 +3%。

// Decor 是一件店面裝飾。
type Decor struct {
	Name string
	Cost float64
}

// Decors 依購買順序排列；DecorOwned 是已買件數。
var Decors = [...]Decor{
	{"收銀機", 300},
	{"花瓶", 2_000},
	{"掛畫", 12_000},
	{"彩旗", 70_000},
	{"黑板立牌", 450_000},
	{"甜點櫃", 2_800_000},
	{"霓虹招牌", 17_000_000},
	{"金色吊燈", 100_000_000},
}

// DecorMult 是裝飾帶來的收入倍率：1 + 0.03 × 已買件數。
func (s *State) DecorMult() float64 { return 1 + DecorBonus*float64(s.DecorOwned) }

// priceMult 是售價倍率：定價升級 × 裝飾加成（不含今日推薦與 ×2 加成）。
func (s *State) priceMult() float64 { return PriceMult(s.PricingLv) * s.DecorMult() }

// NextDecor 回傳下一件可買的裝飾編號；全部買完回傳 false。
func (s *State) NextDecor() (int, bool) { return s.DecorOwned, s.DecorOwned < len(Decors) }

// BuyDecor 買下一件裝飾。失敗時狀態不變。
func (s *State) BuyDecor() error {
	i, ok := s.NextDecor()
	if !ok {
		return ErrMaxLevel
	}
	if Decors[i].Cost > s.Money {
		return ErrInsufficientFunds
	}
	s.Money -= Decors[i].Cost
	s.DecorOwned++
	return nil
}
