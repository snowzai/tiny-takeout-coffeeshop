package ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"

	"tinytakeout/assets"
)

// 等角店面的圖集由 tools/isoart/build.py 產生（assets/sprites/scene.* 與 people.*）。
// JSON 格式：{"scale": 每單位像素數, "frames": {名稱: {x, y, w, h, ox, oy}}}，
// ox/oy 是這一格左上角的座標（單位）：場景素材是場景座標，角色是相對腳底中心的座標。

type atlasFrameJSON struct {
	X, Y, W, H int
	OX         float64 `json:"ox"`
	OY         float64 `json:"oy"`
}

type atlasJSON struct {
	Scale  float64                   `json:"scale"`
	Frames map[string]atlasFrameJSON `json:"frames"`
}

// parseAtlas 解析圖集 JSON。
func parseAtlas(data []byte) (atlasJSON, error) {
	var a atlasJSON
	if err := json.Unmarshal(data, &a); err != nil {
		return a, fmt.Errorf("解析圖集 JSON：%w", err)
	}
	if a.Scale <= 0 {
		return a, fmt.Errorf("圖集 JSON 的 scale 無效：%v", a.Scale)
	}
	return a, nil
}

// sprite 是圖集裡的一格。
type sprite struct {
	img    *ebiten.Image
	ox, oy float64 // 左上角座標（單位）
	scale  float64 // 每單位像素數
}

// atlas 是解碼好的圖集。圖集是內嵌檔，壞掉代表建置有問題，所以載入與取格失敗都直接 panic。
type atlas struct {
	sheet  *ebiten.Image
	frames map[string]atlasFrameJSON
	scale  float64
}

func loadAtlas(pngData, jsonData []byte) *atlas {
	a, err := parseAtlas(jsonData)
	if err != nil {
		panic(err)
	}
	src, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		panic(fmt.Errorf("解碼圖集：%w", err))
	}
	// Unmanaged：自己一張貼圖，不放進 Ebitengine 共用的自動圖集（避免共用圖集為了塞進這張圖整個放大）
	sheet := ebiten.NewImageFromImageWithOptions(src, &ebiten.NewImageFromImageOptions{Unmanaged: true})
	return &atlas{sheet: sheet, frames: a.Frames, scale: a.Scale}
}

func (a *atlas) get(name string) sprite {
	f, ok := a.frames[name]
	if !ok {
		panic(fmt.Errorf("圖集缺少 %s", name))
	}
	img := a.sheet.SubImage(rectI(f.X, f.Y, f.W, f.H)).(*ebiten.Image)
	return sprite{img: img, ox: f.OX, oy: f.OY, scale: a.scale}
}

// draw 把這一格畫在 (x, y)：場景素材的 (x, y) 是場景原點的位置，角色是腳底中心。
// flip 以 x 為軸左右翻轉；alpha 是透明度。
func (sp sprite) draw(c canvas, x, y float64, flip bool, alpha float32) {
	s := c.k / sp.scale
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear} // 縮小時 Ebitengine 會自動用 mipmap
	op.GeoM.Translate(sp.ox*sp.scale, sp.oy*sp.scale)
	if flip {
		op.GeoM.Scale(-s, s)
	} else {
		op.GeoM.Scale(s, s)
	}
	op.GeoM.Translate(x*c.k, y*c.k)
	if alpha < 1 {
		op.ColorScale.ScaleAlpha(alpha)
	}
	c.dst.DrawImage(sp.img, op)
}

// ---- 店面素材 ----

type sceneSprites struct {
	bg, card, counter, lamps, chandeliers sprite
	machine                               [machineTiers]sprite
	register, vase, paintings, garland    sprite
	aboard, pastry, neon                  sprite
}

// loadSceneSprites 只在第一次畫店面時解碼圖集。
var loadSceneSprites = sync.OnceValue(func() *sceneSprites {
	a := loadAtlas(assets.ScenePNG, assets.SceneJSON)
	s := &sceneSprites{
		bg: a.get("bg"), card: a.get("card"), counter: a.get("counter"),
		lamps: a.get("lamps"), chandeliers: a.get("chandeliers"),
		register: a.get("decor_register"), vase: a.get("decor_vase"), paintings: a.get("decor_paintings"),
		garland: a.get("decor_garland"), aboard: a.get("decor_aboard"), pastry: a.get("decor_pastry"),
		neon: a.get("decor_neon"),
	}
	for t := range machineTiers {
		s.machine[t] = a.get(fmt.Sprintf("machine%d", t))
	}
	return s
})

// ---- 角色 ----

// 咖啡師 5 位 × 待機 / 工作 × 4 格；客人 12 種造型 × 正面 / 背面 × 站立 2 格 / 走路 4 格
// （tools/isoart/people.py 的 BARISTAS、CUSTOMERS 要一致）。
const (
	baristaKinds        = 5
	baristaFrames       = 4
	baristaIdleFPS      = 3.0
	baristaWorkFPS      = 8.0
	baristaBlinkFrame   = 3 // 待機第 4 格是眨眼；每 3 輪才用一次，眨眼才不會太頻繁
	baristaBlinkEvery   = 3
	customerLooks       = 12
	customerStandFrames = 2
	customerWalkFrames  = 4
	customerWalkSpeed   = 10 // 走路一步的相位速度（弧度/秒），配合移動速度
	customerBreathSpeed = 2  // 站著呼吸的相位速度
)

func baristaFrameName(kind int, work bool, frame int) string {
	state := "idle"
	if work {
		state = "work"
	}
	return fmt.Sprintf("b%d_%s_%d", kind, state, frame)
}

func customerFrameName(look int, back, walk bool, frame int) string {
	facing, state := "front", "stand"
	if back {
		facing = "back"
	}
	if walk {
		state = "walk"
	}
	return fmt.Sprintf("c%d_%s_%s_%d", look, facing, state, frame)
}

type peopleSprites struct {
	barista [baristaKinds][2][baristaFrames]sprite // [咖啡師][0 待機 / 1 工作][格]
	stand   [customerLooks][2][customerStandFrames]sprite
	walk    [customerLooks][2][customerWalkFrames]sprite // [造型][0 正面 / 1 背面][格]
}

var loadPeopleSprites = sync.OnceValue(func() *peopleSprites {
	a := loadAtlas(assets.PeoplePNG, assets.PeopleJSON)
	p := &peopleSprites{}
	for k := range baristaKinds {
		for w := range 2 {
			for f := range baristaFrames {
				p.barista[k][w][f] = a.get(baristaFrameName(k, w == 1, f))
			}
		}
	}
	for l := range customerLooks {
		for b := range 2 {
			for f := range customerStandFrames {
				p.stand[l][b][f] = a.get(customerFrameName(l, b == 1, false, f))
			}
			for f := range customerWalkFrames {
				p.walk[l][b][f] = a.get(customerFrameName(l, b == 1, true, f))
			}
		}
	}
	return p
})

// drawBarista 畫一位咖啡師，腳底中心在 (x, feet)。t 是各自錯開的動畫時間（秒）。
func drawBarista(c canvas, x, feet float64, idx int, busy bool, t float64) {
	p := loadPeopleSprites()
	fps, w := baristaIdleFPS, 0
	if busy {
		fps, w = baristaWorkFPS, 1
	}
	n := int(math.Floor(math.Max(0, t) * fps))
	frame := n % baristaFrames
	if !busy && frame == baristaBlinkFrame && (n/baristaFrames)%baristaBlinkEvery != 0 {
		frame = baristaBlinkFrame - 1
	}
	c.ellipse(x+2, feet, 6, 2, withAlpha(rgb(0x2A, 0x1A, 0x0E), 0.22))
	p.barista[idx%baristaKinds][w][frame].draw(c, x, feet, false, 1)
}

// customerLook 依 id 決定造型，同一位客人每次看起來都一樣。
func customerLook(id int64) int {
	return int((uint64(id) * 2654435761 >> 7) % customerLooks)
}

// customerPose 回傳這一刻的格數。
func customerPose(walking bool, id int64, t float64) int {
	speed, n := float64(customerBreathSpeed), customerStandFrames
	if walking {
		speed, n = customerWalkSpeed, customerWalkFrames
	}
	ph := math.Mod(t*speed+float64(id%1000), 2*math.Pi) / (2 * math.Pi)
	if ph < 0 {
		ph++
	}
	return int(ph*float64(n)) % n
}

// customerFacing 決定客人朝向：back = 背對畫面（朝右上），flip = 左右翻轉。
// 走路時看移動方向；站著時，排隊與點餐面向櫃台，其他（VIP、沒位子的客人）面向店內。
func customerFacing(a *actor, walking bool) (back, flip bool) {
	dx, dy := a.tx-a.x, a.ty-a.y
	if walking {
		back = dy < -0.05
		if back {
			return true, dx < 0
		}
		return false, dx > 0
	}
	switch a.kind {
	case aQueue, aCounter:
		return true, a.turn
	case aLost: // 剛進門，往店裡看
		return false, true
	}
	return false, false
}

func drawCustomer(c canvas, a *actor, oy, t float64) {
	p := loadPeopleSprites()
	feet := oy + a.y
	walking := math.Hypot(a.tx-a.x, a.ty-a.y) > 0.5
	back, flip := customerFacing(a, walking)
	frame := customerPose(walking, a.id, t)
	look := customerLook(a.id)
	b := 0
	if back {
		b = 1
	}
	c.ellipse(a.x+1.5, feet, 6, 2.2, withAlpha(rgb(0x2A, 0x1A, 0x0E), 0.24))
	if walking {
		p.walk[look][b][frame].draw(c, a.x, feet, flip, 1)
	} else {
		p.stand[look][b][frame].draw(c, a.x, feet, flip, 1)
	}

	// 拿著外帶杯（正面時在右手、翻轉時在左手）
	if a.cup {
		side := 1.0
		if flip {
			side = -1
		}
		if back {
			side = -side
		}
		drawCup(c, a.x+side*5.6, feet-11, 6, drinkColors[a.drink], false)
	}
	// VIP 頭上一顆星（等待接單時改畫泡泡，見 drawVIPOffer）
	if a.vip && a.kind != aVIP {
		drawStar(c, a.x, feet-40, 4, colGold)
	}
	// 沒位子而離開的客人：紅色對話框
	if a.kind == aLost && !walking {
		c.roundRect(a.x-7, feet-51, 14, 13, 4, colRed)
		c.poly(colRed, a.x-2, feet-38.5, a.x+2, feet-38.5, a.x, feet-35)
		c.textMid(a.x, feet-51, 13, "!", 11, colCream, alignCenter)
	}
}
