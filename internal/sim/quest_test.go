package sim

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func TestQuestRoll(t *testing.T) {
	s := NewState(t0)
	// AC-11.2：新遊戲（出杯 0.15/s、收入率 0.45/s）
	want := map[QuestKind]float64{QuestServe: 90, QuestEarn: 270, QuestTip: 3, QuestVIP: 1, QuestRestock: 1, QuestUpgrade: 5}
	for k, w := range want {
		near(t, "目標", s.questTarget(k), w, 1e-9)
	}
	a := stateA()
	near(t, "範例 A 賺錢目標", a.questTarget(QuestEarn), 1400, 1e-9) // 2.2927×600 = 1375.6 → 1400

	s.SetToday("2026-12-14")
	if len(s.Quests) != QuestCount || s.QuestDay != "2026-12-14" {
		t.Fatalf("應抽 %d 個任務：%+v", QuestCount, s.Quests)
	}
	kinds := make([]QuestKind, len(s.Quests))
	for i, q := range s.Quests {
		kinds[i] = q.Kind
		near(t, "獎勵", q.Reward, 81, 1e-9) // max(0.45×180, 20)
		near(t, "目標", q.Target, want[q.Kind], 1e-9)
	}
	if !slices.IsSorted(kinds) || len(slices.Compact(slices.Clone(kinds))) != QuestCount {
		t.Fatalf("任務應不重複且排序：%v", kinds)
	}
	// 同一天固定；不同天會變
	o := NewState(t0)
	o.SetToday("2026-12-14")
	if !slices.Equal(o.Quests, s.Quests) {
		t.Errorf("同一天應抽到一樣的任務")
	}
	diff := false
	for d := 15; d < 30 && !diff; d++ {
		o.SetToday(time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC).Format("2006-01-02"))
		diff = !slices.Equal(o.Quests, s.Quests)
	}
	if !diff {
		t.Errorf("不同日期的任務應會變化")
	}
	// ×2 加成中抽的任務不會變難
	b := NewState(t0)
	b.BoostRemain = BoostSeconds
	b.SetToday("2026-12-14")
	if !slices.Equal(b.Quests, s.Quests) {
		t.Errorf("加成中抽任務應與平常相同：%+v", b.Quests)
	}
	// 全部滿級時不抽升級任務
	m := NewState(t0)
	for _, id := range Upgrades {
		_, mx := m.Level(id)
		*m.levelPtr(id) = mx
	}
	if slices.Contains(m.questEligible(), QuestUpgrade) {
		t.Errorf("全部滿級不應抽升級任務")
	}
}

func TestQuestProgressAndClaim(t *testing.T) {
	s := withFullWarehouse(NewState(t0))
	s.SetToday("2026-12-14")
	s.Quests = []Quest{
		{Kind: QuestServe, Target: 2, Reward: 10},
		{Kind: QuestEarn, Target: 1e9, Reward: 10},
		{Kind: QuestTip, Target: 1, Reward: 10},
		{Kind: QuestVIP, Target: 1, Reward: 10},
		{Kind: QuestRestock, Target: 1, Reward: 10},
		{Kind: QuestUpgrade, Target: 2, Reward: 10},
	}
	rng := rand.New(rand.NewPCG(51, 52))
	earned := 0.0
	stepUntil(s, rng, VIPGapMax+TipGapMax+60, func(ev []Event) bool {
		for _, e := range ev {
			switch e.Kind {
			case EvOrderServed:
				earned += e.Amount
			case EvTipSpawned:
				v, _ := s.CollectTip(e.TipID)
				earned += v
			case EvVIPSpawned:
				s.AcceptVIP(e.CustomerID)
			}
		}
		return s.Quests[2].Done() && s.Quests[3].Done()
	})
	if !s.Quests[0].Done() || s.Quests[0].Progress != 2 {
		t.Errorf("服務客人進度應封頂在目標：%+v", s.Quests[0])
	}
	near(t, "賺錢進度", s.Quests[1].Progress, earned, 1e-6)
	if !s.Quests[2].Done() || !s.Quests[3].Done() {
		t.Fatalf("小費、VIP 任務應完成：%+v", s.Quests)
	}
	s.Stock[0] -= 10
	s.Money += 1e6
	if _, _, err := s.Restock(); err != nil || !s.Quests[4].Done() {
		t.Fatalf("進貨任務應完成：%v %+v", err, s.Quests[4])
	}
	s.Buy(UpgradeMachine, BuyTen)
	if !s.Quests[5].Done() {
		t.Fatalf("升級任務應完成：%+v", s.Quests[5])
	}

	// 離線結算不算進度
	before := s.Quests[1].Progress
	s.ApplyElapsed(time.Hour, ElapsedOffline)
	s.ApplyElapsed(30*time.Second, ElapsedGap)
	if s.Quests[1].Progress != before {
		t.Errorf("離線與空窗不應算進度：%v → %v", before, s.Quests[1].Progress)
	}

	// 領取
	if _, err := s.ClaimQuest(1); !errors.Is(err, ErrQuestNotDone) {
		t.Errorf("沒達成不能領：%v", err)
	}
	money, total := s.Money, s.Stats.TotalEarned
	if v, err := s.ClaimQuest(0); err != nil || v != 10 {
		t.Fatalf("領取失敗：%v", err)
	}
	near(t, "領取後金錢", s.Money, money+10, 1e-9)
	near(t, "累計收入", s.Stats.TotalEarned, total+10, 1e-9)
	if _, err := s.ClaimQuest(0); !errors.Is(err, ErrQuestClaimed) {
		t.Errorf("不能重複領：%v", err)
	}
	if s.Stats.QuestsDone != 1 || s.QuestClaimable() != 4 {
		t.Errorf("統計或可領數不對：%d %d", s.Stats.QuestsDone, s.QuestClaimable())
	}
}

func TestQuestBonusBoost(t *testing.T) {
	s := NewState(t0)
	s.SetToday("2026-12-14")
	if err := s.ClaimQuestBonus(); !errors.Is(err, ErrQuestNotDone) {
		t.Fatalf("任務沒領完不能領加成：%v", err)
	}
	for i := range s.Quests {
		s.Quests[i].Progress = s.Quests[i].Target
		if _, err := s.ClaimQuest(i); err != nil {
			t.Fatal(err)
		}
	}
	if !s.QuestBonusReady() || s.QuestClaimable() != 1 {
		t.Fatalf("任務領完應可領加成")
	}
	if err := s.ClaimQuestBonus(); err != nil {
		t.Fatal(err)
	}
	if err := s.ClaimQuestBonus(); !errors.Is(err, ErrQuestClaimed) {
		t.Errorf("加成一天只能領一次：%v", err)
	}
	// AC-11.5：收入率 ×2，即時出杯 ×2
	near(t, "加成中收入率", s.Rate().PerSecond, 0.9, 1e-9)
	rng := rand.New(rand.NewPCG(61, 62))
	ev := stepUntil(s, rng, 60, hasKind(EvOrderServed))
	i := slices.IndexFunc(ev, func(e Event) bool { return e.Kind == EvOrderServed })
	if i < 0 || ev[i].Amount != 6 {
		t.Fatalf("加成中美式應賣 $6：%+v", ev)
	}
	// 換日：任務重抽、加成照常倒數
	remain := s.BoostRemain
	s.SetToday("2026-12-15")
	if s.BoostRemain != remain || s.QuestBonusClaimed || s.QuestClaimable() != 0 {
		t.Errorf("換日後加成應保留、任務重抽")
	}

	// 離線：前 600 秒 ×2。開局豆子 150 份在 1000 秒用完 → 0.15×600×3×2 + 0.15×400×3
	o := NewState(t0)
	o.BoostRemain = BoostSeconds
	rep := o.ApplyElapsed(time.Hour, ElapsedOffline)
	near(t, "加成中離線收益", rep.Gain, 540+180, 1e-6)
	if o.BoostRemain != 0 || !rep.RanOut {
		t.Errorf("離線後加成應用完：%v", o.BoostRemain)
	}
	// 加成剩餘時間長於空窗：整段 ×2，剩餘時間扣掉空窗
	g := NewState(t0)
	g.BoostRemain = BoostSeconds
	near(t, "空窗 ×2", g.ApplyElapsed(10*time.Second, ElapsedGap).Gain, 0.45*10*2, 1e-9)
	near(t, "加成剩餘", g.BoostRemain, BoostSeconds-10, 1e-9)

	// 壞掉的存檔資料
	n := NewState(t0)
	n.BoostRemain = 1e9
	n.Quests = []Quest{{Kind: 99, Target: 1}}
	n.QuestDay = "2026-12-14"
	n.Normalize()
	if n.BoostRemain != BoostSeconds || n.Quests != nil || n.QuestDay != "" {
		t.Errorf("Normalize 應修正加成與壞掉的任務：%+v", n)
	}
}
