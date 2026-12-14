package sim

import (
	"hash/fnv"
	"math"
	"math/rand/v2"
	"slices"
)

// 每日任務與 ×2 加成（docs/SRS.md §2B.12）。

// QuestKind 是任務種類；數值會寫進存檔，只能往後加。
type QuestKind int

const (
	QuestServe   QuestKind = iota // 服務客人 N 位
	QuestEarn                     // 賺 $N
	QuestTip                      // 點小費 N 次
	QuestVIP                      // 接 VIP N 單
	QuestRestock                  // 進貨 N 次
	QuestUpgrade                  // 升級 N 級
	NumQuestKinds
)

// Quest 是一個每日任務。Target 與 Reward 在抽任務時決定。
type Quest struct {
	Kind     QuestKind `json:"kind"`
	Target   float64   `json:"target"`
	Progress float64   `json:"progress"`
	Reward   float64   `json:"reward"`
	Claimed  bool      `json:"claimed"`
}

// Done 表示任務已達成（不論是否已領取）。
func (q Quest) Done() bool { return q.Progress >= q.Target }

// boostMult 是 ×2 加成目前的收入倍率。
func (s *State) boostMult() float64 {
	if s.BoostRemain > 0 {
		return BoostMult
	}
	return 1
}

// Boost 回傳 ×2 加成剩餘秒數與是否生效。
func (s *State) Boost() (remain float64, active bool) { return s.BoostRemain, s.BoostRemain > 0 }

// niceRound 取 2 位有效數字（任務目標用，好讀好記）。
func niceRound(x float64) float64 {
	if x <= 0 {
		return 0
	}
	mag := math.Pow(10, math.Floor(math.Log10(x))-1)
	return math.Round(x/mag) * mag
}

// questEligible 回傳今天可以抽的任務種類。
func (s *State) questEligible() []QuestKind {
	out := []QuestKind{QuestServe, QuestEarn, QuestTip, QuestVIP, QuestRestock}
	remain := 0
	for _, id := range Upgrades {
		lv, mx := s.Level(id)
		remain += mx - lv
	}
	if remain >= QuestUpgradeTarget {
		out = append(out, QuestUpgrade)
	}
	return out
}

// rollQuests 依日期抽今天的任務；目標與獎勵用不含 ×2 加成的收入率計算。
func (s *State) rollQuests(day string) {
	h := fnv.New64a()
	h.Write([]byte("quest:" + day))
	r := rand.New(rand.NewPCG(h.Sum64(), 0x7175_6573))
	kinds := s.questEligible()
	r.Shuffle(len(kinds), func(i, j int) { kinds[i], kinds[j] = kinds[j], kinds[i] })
	kinds = kinds[:min(QuestCount, len(kinds))]
	slices.Sort(kinds)

	reward := math.Max(s.Rate().PerSecond/s.boostMult()*QuestRewardSeconds, QuestRewardMin)
	s.Quests = make([]Quest, len(kinds))
	for i, k := range kinds {
		s.Quests[i] = Quest{Kind: k, Target: s.questTarget(k), Reward: reward}
	}
	s.QuestDay, s.QuestBonusClaimed = day, false
}

// questTarget 是任務 k 依目前狀態（不含 ×2 加成）的目標。
func (s *State) questTarget(k QuestKind) float64 {
	ri := s.Rate()
	switch k {
	case QuestServe:
		return math.Max(niceRound(math.Min(ri.Lambda, ri.Mu)*QuestSeconds), QuestServeMin)
	case QuestEarn:
		return math.Max(niceRound(ri.PerSecond/s.boostMult()*QuestSeconds), QuestEarnMin)
	case QuestTip:
		return QuestTipTarget
	case QuestVIP:
		return QuestVIPTarget
	case QuestRestock:
		return QuestRestockTarget
	default:
		return QuestUpgradeTarget
	}
}

// questAdd 累加任務進度（只由即時操作呼叫；離線與空窗結算不算）。
func (s *State) questAdd(k QuestKind, n float64) {
	if s.QuestDay == "" || s.QuestDay != s.rt.today {
		return
	}
	for i := range s.Quests {
		q := &s.Quests[i]
		if q.Kind == k && !q.Claimed {
			q.Progress = math.Min(q.Target, q.Progress+n)
		}
	}
}

// ClaimQuest 領取第 i 個任務的獎勵。
func (s *State) ClaimQuest(i int) (float64, error) {
	if i < 0 || i >= len(s.Quests) {
		return 0, ErrQuestNotDone
	}
	q := &s.Quests[i]
	switch {
	case q.Claimed:
		return 0, ErrQuestClaimed
	case !q.Done():
		return 0, ErrQuestNotDone
	}
	q.Claimed = true
	s.Money += q.Reward
	s.Stats.TotalEarned += q.Reward
	s.Stats.QuestsDone++
	return q.Reward, nil
}

// QuestBonusReady 表示今天的任務都已領取、×2 加成還沒領。
func (s *State) QuestBonusReady() bool {
	if s.QuestBonusClaimed || len(s.Quests) == 0 {
		return false
	}
	for _, q := range s.Quests {
		if !q.Claimed {
			return false
		}
	}
	return true
}

// ClaimQuestBonus 領取全完成的 ×2 加成（已在加成中則重設為完整 10 分鐘）。
func (s *State) ClaimQuestBonus() error {
	if s.QuestBonusClaimed {
		return ErrQuestClaimed
	}
	if !s.QuestBonusReady() {
		return ErrQuestNotDone
	}
	s.QuestBonusClaimed = true
	s.BoostRemain = BoostSeconds
	return nil
}

// QuestClaimable 回傳可以領取的數量（任務獎勵與加成），用於分頁提示點。
func (s *State) QuestClaimable() int {
	n := 0
	for _, q := range s.Quests {
		if q.Done() && !q.Claimed {
			n++
		}
	}
	if s.QuestBonusReady() {
		n++
	}
	return n
}
