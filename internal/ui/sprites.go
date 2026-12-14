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

// atlas 是解碼好的圖集。圖集是內嵌檔，壞掉代表建置有問題，所以載入與取格失敗都直接 panic。
type atlas struct {
	sheet *ebiten.Image
	rects map[string]image.Rectangle
	scale float64
}

func loadAtlas(pngData, jsonData []byte) *atlas {
	rects, scale, err := parseAtlas(jsonData)
	if err != nil {
		panic(err)
	}
	src, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		panic(fmt.Errorf("解碼圖集：%w", err))
	}
	// Unmanaged：自己一張貼圖，不放進 Ebitengine 共用的自動圖集（避免共用圖集為了塞進這張圖整個放大）
	sheet := ebiten.NewImageFromImageWithOptions(src, &ebiten.NewImageFromImageOptions{Unmanaged: true})
	return &atlas{sheet: sheet, rects: rects, scale: scale}
}

func (a *atlas) frame(name string) *ebiten.Image {
	r, ok := a.rects[name]
	if !ok {
		panic(fmt.Errorf("圖集缺少 %s", name))
	}
	return a.sheet.SubImage(r).(*ebiten.Image)
}

// drawSprite 把一格畫成腳底中心在 (x, feet)；(ox, oy) 是圖中腳底中心的座標（單位），flip 左右翻轉。
func drawSprite(c canvas, img *ebiten.Image, scale, ox, oy, x, feet float64, flip bool) {
	s := c.k / scale
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear} // 縮小時 Ebitengine 會自動用 mipmap
	op.GeoM.Translate(-ox*scale, -oy*scale)
	if flip {
		op.GeoM.Scale(-s, s)
	} else {
		op.GeoM.Scale(s, s)
	}
	op.GeoM.Translate(x*c.k, feet*c.k)
	c.dst.DrawImage(img, op)
}

// loadBaristaSprites 只在第一次畫咖啡師時解碼圖集。
var loadBaristaSprites = sync.OnceValue(func() *baristaSprites {
	a := loadAtlas(assets.BaristaPNG, assets.BaristaJSON)
	b := &baristaSprites{scale: a.scale}
	for k := range baristaKinds {
		for w := range 2 {
			for f := range baristaFrames {
				b.frames[k][w][f] = a.frame(baristaFrameName(k, w == 1, f))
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
	drawSprite(c, b.frames[idx%baristaKinds][w][frame], b.scale, baristaOX, baristaOY, x, feet, false)
}

// 客人圖集（art/customer.vx.js）：16 種造型 × 站立 4 格 / 走路 6 格。
const (
	customerLooks       = 16
	customerStandFrames = 4
	customerWalkFrames  = 6
	customerOX          = 11 + 0.7
	customerOY          = 39 + 0.7
	customerWalkSpeed   = 12 // 走路一步的相位速度（弧度/秒），配合移動速度
	customerBreathSpeed = 2  // 站著呼吸的相位速度
)

func customerFrameName(look int, walk bool, frame int) string {
	state := "stand"
	if walk {
		state = "walk"
	}
	return fmt.Sprintf("customer%d_%s_%d", look, state, frame)
}

type customerSprites struct {
	stand [customerLooks][customerStandFrames]*ebiten.Image
	walk  [customerLooks][customerWalkFrames]*ebiten.Image
	scale float64
}

var loadCustomerSprites = sync.OnceValue(func() *customerSprites {
	a := loadAtlas(assets.CustomerPNG, assets.CustomerJSON)
	cs := &customerSprites{scale: a.scale}
	for l := range customerLooks {
		for f := range customerStandFrames {
			cs.stand[l][f] = a.frame(customerFrameName(l, false, f))
		}
		for f := range customerWalkFrames {
			cs.walk[l][f] = a.frame(customerFrameName(l, true, f))
		}
	}
	return cs
})

// customerLook 依 id 決定造型，同一位客人每次看起來都一樣。
func customerLook(id int64) int {
	return int((uint64(id) * 2654435761 >> 7) % customerLooks)
}

// customerPose 回傳這一刻的格數與身體上下位移（和 art/customer.vx.js 的 motion 相同公式）。
func customerPose(walking bool, id int64, t float64) (frame int, bob float64) {
	speed, n := float64(customerBreathSpeed), customerStandFrames
	if walking {
		speed, n = customerWalkSpeed, customerWalkFrames
	}
	ph := math.Mod(t*speed+float64(id%1000), 2*math.Pi) / (2 * math.Pi)
	if ph < 0 {
		ph++
	}
	frame = int(ph*float64(n)) % n
	s := math.Sin(2 * math.Pi * float64(frame) / float64(n))
	if walking {
		return frame, math.Abs(s) * 1.2
	}
	return frame, s * 0.4
}

func drawCustomer(c canvas, a *actor, oy, t float64) {
	cs := loadCustomerSprites()
	feet := oy + a.y
	dx := a.tx - a.x
	walking := math.Hypot(dx, a.ty-a.y) > 0.5
	frame, bob := customerPose(walking, a.id, t)
	left := walking && dx < -0.5

	c.ellipse(a.x, feet, 7.5, 2.2, withAlpha(rgb(0, 0, 0), 0.18))
	look := customerLook(a.id)
	var img *ebiten.Image
	if walking {
		img = cs.walk[look][frame]
	} else {
		img = cs.stand[look][frame]
	}
	drawSprite(c, img, cs.scale, customerOX, customerOY, a.x, feet, left)

	// 拿著外帶杯（拿在走路方向那一側）
	if a.cup {
		side := 1.0
		if left {
			side = -1
		}
		drawCup(c, a.x+side*9, feet-bob-8, 9, drinkColors[a.drink], false)
	}
	// VIP 頭上一顆星（等待接單時改畫泡泡，見 drawVIPOffer）
	if a.vip && a.kind != aVIP {
		drawStar(c, a.x, feet-bob-46, 4.5, colGold)
	}
	// 沒位子而離開的客人：紅色對話框
	if a.kind == aLost && !walking {
		c.roundRect(a.x-7, feet-49, 14, 13, 4, colRed)
		c.poly(colRed, a.x-2, feet-36.5, a.x+2, feet-36.5, a.x, feet-33)
		c.textMid(a.x, feet-49, 13, "!", 11, colCream, alignCenter)
	}
}
