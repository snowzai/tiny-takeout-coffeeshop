package ui

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"tinytakeout/internal/sim"
)

// segDist 是點 p 到線段 ab 的距離。
func segDist(p, a, b pt) float64 {
	dx, dy := b.x-a.x, b.y-a.y
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = clampF(((p.x-a.x)*dx+(p.y-a.y)*dy)/l, 0, 1)
	}
	return math.Hypot(a.x+t*dx-p.x, a.y+t*dy-p.y)
}

// minDist 是從 from 經過 route 的路線，離 spots 每一點最近的距離。
func minDist(from pt, route []pt, spots []pt) float64 {
	best := math.Inf(1)
	for _, p := range route {
		for _, s := range spots {
			best = math.Min(best, segDist(s, from, p))
		}
		from = p
	}
	return best
}

const maxQueue = sim.BaseQueueCap + sim.QueueMax

func queueSpots(from, to int) []pt {
	var out []pt
	for j := from; j < to; j++ {
		x, y := queueSpot(j)
		out = append(out, pt{x, y})
	}
	return out
}

// TestExitRouteAvoidsQueue：拿了杯子的客人從每個櫃台位置出門，都不會穿過排隊的人。
func TestExitRouteAvoidsQueue(t *testing.T) {
	spots := queueSpots(0, maxQueue)
	for i := range sim.MaxBaristas {
		x, y := counterSpot(i)
		from := pt{x, y}
		if d := minDist(from, exitRoute(from), spots); d < 8 {
			t.Errorf("第 %d 站出門的路離排隊的人只有 %.1f px", i, d)
		}
		if r := exitRoute(from); r[len(r)-1] != doorOutside() {
			t.Errorf("第 %d 站出門的路沒有走到門外：%v", i, r)
		}
	}
}

// TestQueueEntryAvoidsQueue：剛進門的客人走到隊尾時，不會擦過前面排隊的人。
func TestQueueEntryAvoidsQueue(t *testing.T) {
	for j := 1; j < maxQueue; j++ {
		x, y := queueSpot(j)
		route := append(queueEntry(j), pt{x, y})
		if d := minDist(doorOutside(), route, queueSpots(0, j)); d < 8 {
			t.Errorf("走到第 %d 位的路離前面的人只有 %.1f px", j+1, d)
		}
	}
}

// TestSceneCustomersLeaveThroughDoor 跑一段滿級的店面：客人都從門進出，走完就消失，不會卡在半路。
func TestSceneCustomersLeaveThroughDoor(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	s := sim.NewState(now)
	s.DrinksUnlocked = len(sim.Drinks)
	s.MachineLv, s.StaffLv, s.QueueLv, s.MarketingLv = sim.MachineMax, sim.StaffMax, sim.QueueMax, sim.MarketingMax
	s.WarehouseLv = sim.WarehouseMax
	for i := range s.Stock {
		s.Stock[i] = s.StockCap()
	}
	rng := rand.New(rand.NewPCG(1, 2))
	sc := newScene()
	const dt = 1.0 / 30
	seen := map[int64]bool{}
	for range 30 * 240 { // 4 分鐘
		sc.handle(s.Step(dt, rng), s)
		sc.update(dt, s)
		for id, a := range sc.actors {
			seen[id] = true
			if math.IsNaN(a.x) || math.IsNaN(a.y) {
				t.Fatalf("客人 %d 位置是 NaN", id)
			}
			if a.x < -40 || a.x > W+40 || a.y < -10 || a.y > sceneH+40 {
				t.Fatalf("客人 %d 走到店外太遠：(%.0f, %.0f) kind=%d", id, a.x, a.y, a.kind)
			}
		}
	}
	if len(seen) < 50 {
		t.Fatalf("4 分鐘只來了 %d 位客人，測試沒跑到", len(seen))
	}
	// 停止營業（清空庫存）後再走一陣子，所有客人都應該出門消失
	for i := range s.Stock {
		s.Stock[i] = 0
	}
	for range 30 * 60 {
		sc.handle(s.Step(dt, rng), s)
		sc.update(dt, s)
	}
	if n := len(sc.actors); n > 0 {
		for _, a := range sc.actors {
			t.Logf("留下來的客人：kind=%d (%.0f, %.0f) → (%.0f, %.0f) path=%v", a.kind, a.x, a.y, a.tx, a.ty, a.path)
		}
		t.Fatalf("休息後還有 %d 位客人沒離開", n)
	}
}
