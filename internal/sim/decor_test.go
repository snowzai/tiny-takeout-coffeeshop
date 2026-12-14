package sim

import (
	"errors"
	"testing"
	"time"
)

func TestDecor(t *testing.T) {
	s := NewState(t0)
	s.Money = 299
	if !errors.Is(s.BuyDecor(), ErrInsufficientFunds) || s.DecorOwned != 0 || s.Money != 299 {
		t.Fatalf("錢不夠時狀態不應改變")
	}
	// AC-12.2：買收銀機 → 收入率 0.45 × 1.03
	s.Money = 300
	if err := s.BuyDecor(); err != nil {
		t.Fatal(err)
	}
	near(t, "買後金錢", s.Money, 0, 1e-9)
	near(t, "1 件收入率", s.Rate().PerSecond, 0.4635, 1e-9)
	if i, ok := s.NextDecor(); !ok || i != 1 {
		t.Errorf("下一件應是花瓶：%d %v", i, ok)
	}

	// AC-12.3：8 件 ×1.24，作用在 VIP 報酬與離線結算，不影響進貨單價
	a := stateA()
	base := a.Rate().PerSecond
	vip := a.VIPReward(3)
	cost := a.RestockCost()
	off := *withFullWarehouse(stateA())
	gain := off.ApplyElapsed(time.Hour, ElapsedOffline).Gain
	a.DecorOwned = len(Decors)
	near(t, "8 件收入率", a.Rate().PerSecond, base*1.24, 1e-9)
	near(t, "8 件 VIP 報酬", a.VIPReward(3), vip*1.24, 1e-9)
	near(t, "進貨單價不變", a.RestockCost(), cost, 1e-9)
	off2 := *withFullWarehouse(stateA())
	off2.DecorOwned = len(Decors)
	near(t, "8 件離線", off2.ApplyElapsed(time.Hour, ElapsedOffline).Gain, gain*1.24, 1e-6)

	// AC-12.4：全部買完
	a.Money = 1e12
	if !errors.Is(a.BuyDecor(), ErrMaxLevel) || a.Money != 1e12 {
		t.Errorf("全部買完應回傳 ErrMaxLevel")
	}
	// 價格遞增、Normalize 修正範圍
	for i := 1; i < len(Decors); i++ {
		if Decors[i].Cost <= Decors[i-1].Cost {
			t.Errorf("價格應遞增：%v", Decors[i])
		}
	}
	a.DecorOwned = 99
	a.Normalize()
	if a.DecorOwned != len(Decors) {
		t.Errorf("Normalize 應修正件數：%d", a.DecorOwned)
	}
}
