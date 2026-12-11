package ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"

	"tinytakeout/assets"
)

// 咖啡師圖集（art/barista.vx.js）：5 位咖啡師 × 待機 / 工作 × 8 格。
const (
	baristaKinds   = 5
	baristaFrames  = 8
	baristaIdleFPS = 4.0
	baristaWorkFPS = 10.0
	// 圖集座標（單位）中，咖啡師中心 x 與腳底 y；外框 0.7 讓整張圖往右下多 0.7。
	baristaOX = 16 + 0.7
	baristaOY = 46 + 0.7
	// 待機動畫第 5 格是眨眼；每 3 輪才用一次，其餘輪用第 4 格代替，眨眼才不會太頻繁。
	baristaBlinkFrame = 5
	baristaBlinkEvery = 3
)

// atlasJSON 是 vex 圖集 JSON（TexturePacker hash 格式）中用得到的欄位。
type atlasJSON struct {
	Frames map[string]struct {
		Frame struct{ X, Y, W, H int } `json:"frame"`
	} `json:"frames"`
	Meta struct {
		Scale json.Number `json:"scale"` // vex 寫成字串，例如 "3"
	} `json:"meta"`
}

// parseAtlas 解析圖集 JSON，回傳每格在圖集中的範圍與每單位像素數。
func parseAtlas(data []byte) (map[string]image.Rectangle, float64, error) {
	var a atlasJSON
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, 0, fmt.Errorf("解析圖集 JSON：%w", err)
	}
	scale, err := a.Meta.Scale.Float64()
	if err != nil || scale <= 0 {
		return nil, 0, fmt.Errorf("圖集 JSON 的 meta.scale 無效：%q", a.Meta.Scale)
	}
	rects := make(map[string]image.Rectangle, len(a.Frames))
	for name, f := range a.Frames {
		rects[name] = image.Rect(f.Frame.X, f.Frame.Y, f.Frame.X+f.Frame.W, f.Frame.Y+f.Frame.H)
	}
	return rects, scale, nil
}

func baristaFrameName(kind int, work bool, frame int) string {
	state := "idle"
	if work {
		state = "work"
	}
	return fmt.Sprintf("barista%d_%s_%d", kind, state, frame)
}

type baristaSprites struct {
	frames [baristaKinds][2][baristaFrames]*ebiten.Image // [咖啡師][0 待機 / 1 工作][格]
	scale  float64
}

// loadBaristaSprites 只在第一次畫咖啡師時解碼圖集；圖集是內嵌檔，壞掉代表建置有問題，直接 panic。
var loadBaristaSprites = sync.OnceValue(func() *baristaSprites {
	rects, scale, err := parseAtlas(assets.BaristaJSON)
	if err != nil {
		panic(err)
	}
	src, err := png.Decode(bytes.NewReader(assets.BaristaPNG))
	if err != nil {
		panic(fmt.Errorf("解碼咖啡師圖集：%w", err))
	}
	// Unmanaged：自己一張貼圖，不放進 Ebitengine 共用的自動圖集（避免共用圖集為了塞進這張圖整個放大）
	sheet := ebiten.NewImageFromImageWithOptions(src, &ebiten.NewImageFromImageOptions{Unmanaged: true})
	b := &baristaSprites{scale: scale}
	for k := range baristaKinds {
		for w := range 2 {
			for f := range baristaFrames {
				name := baristaFrameName(k, w == 1, f)
				r, ok := rects[name]
				if !ok {
					panic(fmt.Errorf("咖啡師圖集缺少 %s", name))
				}
				b.frames[k][w][f] = sheet.SubImage(r).(*ebiten.Image)
			}
		}
	}
	return b
})

// drawBarista 畫一位咖啡師，腳底中心在 (x, feet)。t 是各自錯開的動畫時間（秒）。
func drawBarista(c canvas, x, feet float64, idx int, busy bool, t float64) {
	b := loadBaristaSprites()
	fps, w := baristaIdleFPS, 0
	if busy {
		fps, w = baristaWorkFPS, 1
	}
	n := int(math.Floor(math.Max(0, t) * fps))
	frame := n % baristaFrames
	if !busy && frame == baristaBlinkFrame && (n/baristaFrames)%baristaBlinkEvery != 0 {
		frame = baristaBlinkFrame - 1
	}
	s := c.k / b.scale
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear} // 縮小時 Ebitengine 會自動用 mipmap
	op.GeoM.Scale(s, s)
	op.GeoM.Translate((x-baristaOX)*c.k, (feet-baristaOY)*c.k)
	c.dst.DrawImage(b.frames[idx%baristaKinds][w][frame], op)
}
