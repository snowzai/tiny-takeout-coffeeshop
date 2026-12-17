package ui

import (
	"image"

	"tinytakeout/internal/sim"
)

// 等角店面的版面（要和 tools/isoart/scene.py 一致）。
// 地面座標 (u, v)：u 沿右牆（吧台方向）、v 沿左牆（往畫面左下）；z 是高度。
// 場景座標 x = isoCX + 2u - 2v，y = isoCY + u + v - z。
const (
	isoCX, isoCY = 148.0, 44.0

	stationU0, stationDU = 14.0, 13.6 // 第 0 站咖啡機左緣、站距
	machDU, machDV       = 10.4, 6.0  // 咖啡機寬、深
	machV, machZ, machH  = 1.5, 16.2, 11.6
	baristaV             = 15.0 // 咖啡師站的 v（兩排吧台之間）
	counterSpotV         = 34.0 // 點餐客人站的 v（前櫃台前）
	counterV             = 22.0 // 前櫃台後緣
	counterTopZ          = 16.4
	lampV, lampZ         = 25.5, 56.0

	machineTiers = 4
	queueTurn    = 5 // 排隊第 5 位起轉彎，沿 u 往右排
)

// 吊燈的 u（在咖啡師之間，不擋臉）。
var lampUs = [...]float64{36.5, 50.1, 63.7, 77.3}

func isoP(u, v, z float64) (x, y float64) { return isoCX + 2*u - 2*v, isoCY + u + v - z }

// isoUV 把地面上的場景座標換回 (u, v)。
func isoUV(x, y float64) (u, v float64) {
	a, b := (x-isoCX)/2, y-isoCY
	return (b + a) / 2, (b - a) / 2
}

// stationU 是第 i 站的中心 u（咖啡機、咖啡師、點餐位置都對齊這裡）。
func stationU(i int) float64 { return stationU0 + stationDU*float64(i) + machDU/2 }

func baristaPos(i int) (x, y float64)  { return isoP(stationU(i), baristaV, 0) }
func counterSpot(i int) (x, y float64) { return isoP(stationU(i), counterSpotV, 0) }

// machineOffset 是第 i 站相對第 0 站的位移（咖啡機圖只畫第 0 站）。
func machineOffset(i int) (dx, dy float64) {
	return 2 * stationDU * float64(i), stationDU * float64(i)
}

// queueSpot 是排隊第 j 位的腳底：先沿左側往前排，第 queueTurn 位起轉彎往右排。
func queueSpot(j int) (x, y float64) {
	if j < queueTurn {
		return isoP(8, 39+6.5*float64(j), 0)
	}
	return isoP(14+7*float64(j-queueTurn), 69, 0)
}

// spawnPoint 是新客人進場的位置（畫面左外側）。
func spawnPoint() (x, y float64) { return isoP(8, 110, 0) }

// exitPoint 是從 (x, y) 拿了杯子往畫面下方離開的終點。
func exitPoint(x, y float64) (float64, float64) {
	u, _ := isoUV(x, y)
	return isoP(u, 135, 0)
}

// machineTier 依咖啡機等級選外觀：基本、不鏽鋼（10+）、紅銅（30+）、金色（滿級）。
func machineTier(lv int) int {
	switch {
	case lv >= sim.MachineMax:
		return 3
	case lv >= 30:
		return 2
	case lv >= 10:
		return 1
	}
	return 0
}

func rectI(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }
