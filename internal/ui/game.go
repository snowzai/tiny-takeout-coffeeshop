// Package ui 是 Ebitengine 的畫面與輸入層：店面、升級面板、迷你條、對話框與存檔時機。
package ui

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"tinytakeout/internal/platform"
	"tinytakeout/internal/save"
	"tinytakeout/internal/sim"
)

// 邏輯畫面尺寸。
const (
	W         = 320
	H         = 480
	MiniH     = 56
	titleH    = 24
	statusY   = 24
	sceneY    = 56
	sceneH    = 200
	tabsY     = 256
	listY     = 280
	listH     = 176
	bottomY   = 456
	rowH      = 44
	dragSlop  = 4.0
	touchSlop = 10.0 // 手指按下時會抖，觸控用較大的容許位移
	autosave  = 30.0
	debounceS = 2.0
	retryS    = 10.0
)

// Options 是 main 組裝好的依賴。
type Options struct {
	Saver    *save.Manager // nil = 不存檔
	State    *sim.State    // nil = 新遊戲
	LoadInfo save.LoadInfo
	LoadErr  error // save.Load 的錯誤（ErrNoSave 以外）
	LockErr  error // 單一實例鎖失敗
	Font     []byte
	Logf     func(format string, args ...any)
	Version  string // 顯示在設定面板，例如 v1.0.0
}

// Game 實作 ebiten.Game。
type Game struct {
	s       *sim.State
	saver   *save.Manager
	win     platform.Window
	rng     *rand.Rand
	fonts   *fonts
	logf    func(string, ...any)
	version string
	mu      sync.Mutex // wasm 的 pagehide 回呼與 Update 互斥（TryLock）

	k, lh   float64 // 實際像素 / 邏輯像素；目前邏輯高度
	dsf     float64
	last    time.Time
	started bool

	readOnly bool // true = 絕不寫存檔（版本過新、多開、損毀待決定）
	paused   bool // true = 不跑模擬（有阻擋型對話框）
	dialog   *dialog
	settings bool
	quit     bool
	exitIn   float64 // > 0 時倒數後結束

	tab    int
	scroll float64
	flash  sim.UpgradeID
	flashT float64

	// 回饋效果
	fx         fx
	moneyPulse float64 // 買東西後金額放大的剩餘秒數
	glowRow    int     // 剛買下的清單列
	glowT      float64
	questDay   string // watchQuests 上次看到的任務日期與達成數
	questDone  int

	stock stockStatus // 每個 tick 更新的庫存狀態

	sc *scene

	toast  string
	toastT float64

	saveT, debounceT, retryT float64

	press       pressState
	touchMode   bool // 最後一次輸入是觸控：放開後不顯示 hover
	lastMX      int  // 上一個 tick 的滑鼠座標，用來偵測切回滑鼠
	lastMY      int
	touchBuf    []ebiten.TouchID
	ticks       int  // Update 次數
	drawnAt     int  // 上次實際重畫時的 ticks
	forceDraw   bool // 版面尺寸變了，下一次 Draw 一定要畫
	lastK       float64
	lastLH      float64
	pendingSave bool    // SaveFromHost 拿不到鎖時，下一次 Update 補存
	fitT        float64 // 距離上次檢查縮放比例是否放得下的秒數
}

type pressState struct {
	active     bool
	touch      bool // 這次按壓來自觸控（手機瀏覽器的觸控不會變成滑鼠事件）
	id         ebiten.TouchID
	x, y       float64 // 按下時的邏輯座標
	lastY      float64 // 上一個 tick 的 y，觸控拖曳捲動用
	winX, winY int
	moved      bool
	drag       bool
	scroll     bool // 在清單上用手指拖曳捲動
}

// New 建立遊戲。會套用離線結算並決定要顯示哪個對話框。
func New(o Options) (*Game, error) {
	f, err := newFonts(o.Font)
	if err != nil {
		return nil, fmt.Errorf("載入字型失敗：%w", err)
	}
	logf := o.Logf
	if logf == nil {
		logf = func(string, ...any) {}
	}
	g := &Game{
		saver:   o.Saver,
		rng:     rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 0x7ea)),
		fonts:   f,
		logf:    logf,
		version: o.Version,
		k:       1, lh: H, dsf: 1,
		sc: newScene(),
	}
	now := time.Now()
	switch {
	case o.LockErr != nil:
		g.s = sim.NewState(now)
		g.readOnly, g.paused = true, true
		g.dialog = &dialog{title: "遊戲已在執行中", lines: []string{"請切換到已開啟的視窗。", "這個視窗 3 秒後自動關閉。"}}
		g.exitIn = 3
		if !g.win.Supported() {
			g.exitIn = 0
			g.dialog.lines = []string{"遊戲已在其他分頁開啟。", "請關閉這個分頁。"}
		}
	case errors.Is(o.LoadErr, save.ErrSaveVersionTooNew):
		g.s = sim.NewState(now)
		g.readOnly, g.paused = true, true
		g.dialog = &dialog{title: "需要更新遊戲", lines: []string{"存檔來自較新版本的遊戲，", "請更新後再開啟。存檔不會被修改。"},
			buttons: []dialogButton{{label: "結束", act: g.requestQuit}}}
	case errors.Is(o.LoadErr, save.ErrSaveCorrupt):
		g.s = sim.NewState(now)
		g.readOnly, g.paused = true, true
		lines := []string{"主存檔與備份都無法讀取。", "原檔案已改名保留，沒有刪除："}
		lines = append(lines, wrapPath(o.LoadInfo.Quarantined)...)
		lines = append(lines, "要開新遊戲嗎？")
		g.dialog = &dialog{title: "存檔損毀", lines: lines, buttons: []dialogButton{
			{label: "結束", act: g.requestQuit},
			{label: "開新遊戲", primary: true, act: func() {
				g.readOnly, g.paused, g.dialog = false, false, nil
				g.s = sim.NewState(time.Now())
				g.saveNow()
			}},
		}}
	case o.LoadErr != nil:
		// 讀不到（被鎖住、權限、瀏覽器拒絕儲存）：照常遊玩但不存檔，絕不覆蓋看不到的存檔。
		g.s = sim.NewState(now)
		g.readOnly = true
		g.s.Settings.Mini = false
		g.dialog = &dialog{title: "無法讀取存檔", report: true, lines: []string{
			"存檔可能被其他程式鎖住，或沒有讀取權限。",
			"這次遊玩不會存檔，原存檔不會被修改。",
			"請關閉遊戲，稍後再開啟。"},
			buttons: []dialogButton{{label: "知道了", primary: true, act: func() { g.dialog = nil }}}}
		logf("讀檔失敗：%v", o.LoadErr)
	case o.State != nil:
		g.s = o.State
		g.s.SetToday(localDay(now)) // 離線結算前先設日期，推薦加成才算得對
		rep := g.s.ApplyElapsed(now.Sub(time.UnixMilli(g.s.LastSavedUnixMs)), sim.ElapsedOffline)
		if rep.ShouldReport() {
			g.showReport(rep)
		}
		if o.LoadInfo.FromBackup {
			g.showToast("主存檔損毀，已從備份讀取")
			logf("主存檔損毀，改用備份；壞檔保留於 %s", o.LoadInfo.Quarantined)
		}
	default:
		g.s = sim.NewState(now)
	}
	if g.saver == nil {
		g.readOnly = true
	}
	// 迷你條放不下阻擋型對話框，啟動時先展開。
	if g.dialog != nil && !g.dialog.report {
		g.s.Settings.Mini = false
	}
	return g, nil
}

// WindowSize 回傳目前模式下的視窗大小（DIP），供 main 在 RunGame 前設定。
func (g *Game) WindowSize() (int, int) {
	h := H
	if g.s.Settings.Mini {
		h = MiniH
	}
	return int(W * g.s.Settings.Scale), int(float64(h) * g.s.Settings.Scale)
}

// Pinned 回傳是否置頂。
func (g *Game) Pinned() bool { return g.s.Settings.Pinned }

func (g *Game) requestQuit() { g.quit = true }

func (g *Game) logicalH() float64 {
	if g.s.Settings.Mini {
		return MiniH
	}
	return H
}

// Layout 以原生解析度繪製：回傳「邏輯尺寸 × k」，k 含視窗縮放與螢幕 DPI。
func (g *Game) Layout(ow, oh int) (int, int) {
	w, h := g.LayoutF(float64(ow), float64(oh))
	return int(w), int(h)
}

// LayoutF 實作 ebiten.LayoutFer。
func (g *Game) LayoutF(ow, oh float64) (float64, float64) {
	dsf := 1.0
	if m := ebiten.Monitor(); m != nil {
		dsf = m.DeviceScaleFactor()
	}
	lh := g.logicalH()
	k := min(ow/W, oh/lh) * dsf
	if k <= 0 {
		k = 1
	}
	if k != g.lastK || lh != g.lastLH {
		g.forceDraw = true
		g.lastK, g.lastLH = k, lh
	}
	g.k, g.lh, g.dsf = k, lh, dsf
	return W * k, lh * k
}

// Update 每個 tick 呼叫。
func (g *Game) Update() error {
	if !g.mu.TryLock() {
		return nil
	}
	defer g.mu.Unlock()

	g.ticks++
	now := time.Now()
	g.s.SetToday(localDay(now)) // 今日推薦以本機日期判斷是否還有效
	if !g.started {
		g.started = true
		g.last = now
		g.onStart()
	}
	// 單調時鐘在 macOS / Linux（與部分瀏覽器）睡眠時會停，另外用牆鐘算一次取較大值，
	// 睡眠時間才會被當成離線結算。牆鐘被往回調時取單調時鐘的值。
	dt := max(now.Sub(g.last).Seconds(), now.Round(0).Sub(g.last.Round(0)).Seconds(), 0)
	g.last = now
	g.adjustTPS()
	if g.pendingSave {
		g.pendingSave = false
		g.saveNow()
	}

	if g.exitIn > 0 {
		g.exitIn -= dt
		if g.exitIn <= 0 {
			g.quit = true
		}
	}
	if g.quit {
		return ebiten.Termination
	}

	// 只有存檔狀態未定（多開、版本過新、損毀待決定）時暫停；
	// 其他對話框（離線報告、重置確認、存檔失敗）開著時遊戲照跑，時間不會被丟掉。
	if !g.paused {
		g.advance(dt)
	}
	g.sc.update(dt, g.s)
	if g.dialog != nil {
		g.dialog.update(dt)
	}
	g.tickTimers(dt)
	g.handleInput()

	if ebiten.IsWindowBeingClosed() {
		g.logf("關閉：系統要求關閉視窗（Alt+F4、工作列或登出）")
		g.tryClose()
	}
	if g.quit {
		return ebiten.Termination
	}
	return nil
}

// onStart 在主迴圈第一個 tick 執行（此時 Monitor 才有值）。
func (g *Game) onStart() {
	if !g.win.Supported() {
		return
	}
	set := &g.s.Settings
	if mw, mh := g.win.ScreenSize(); !scaleFits(set.Scale, mw, mh) {
		old := set.Scale
		set.Scale = fitScale(old, mw, mh)
		w, h := g.WindowSize()
		g.win.Resize(w, h)
		g.showToast(fmt.Sprintf("螢幕放不下 %d%%，已改為 %d%%", int(old*100), int(set.Scale*100)))
		g.markDirty()
	}
	w, h := g.WindowSize()
	set.WindowX, set.WindowY = g.win.Place(set.WindowPlaced, set.WindowX, set.WindowY, w, h)
	set.WindowPlaced = true
	g.win.SetPinned(set.Pinned)
}

// fitToScreen 檢查縮放比例放不放得進目前螢幕（例如視窗被拖到較小的螢幕），
// 放不下就降到放得下的最大比例。
func (g *Game) fitToScreen() {
	if !g.win.Supported() {
		return
	}
	mw, mh := g.win.ScreenSize()
	if scaleFits(g.s.Settings.Scale, mw, mh) {
		return
	}
	old := g.s.Settings.Scale
	g.setScale(fitScale(old, mw, mh))
	g.showToast(fmt.Sprintf("這個螢幕放不下 %d%%，已改為 %d%%", int(old*100), int(g.s.Settings.Scale*100)))
}

func (g *Game) adjustTPS() {
	want := 60
	if !ebiten.IsFocused() || g.s.Settings.Mini {
		want = 30
	}
	if ebiten.TPS() != want {
		ebiten.SetTPS(want)
	}
}

// advance 依實際經過時間推進模擬（規格書 §2B.5）。
func (g *Game) advance(dt float64) {
	switch {
	case dt <= 2:
		for dt > 1e-9 {
			step := min(dt, sim.MaxStep)
			g.sc.handle(g.s.Step(step, g.rng), g.s)
			dt -= step
		}
	case dt <= 60:
		g.s.ApplyElapsed(time.Duration(dt*float64(time.Second)), sim.ElapsedGap)
	default:
		rep := g.s.ApplyElapsed(time.Duration(dt*float64(time.Second)), sim.ElapsedOffline)
		if rep.ShouldReport() && g.dialog == nil {
			g.showReport(rep)
		}
		g.saveNow()
	}
}

func (g *Game) tickTimers(dt float64) {
	if g.toastT > 0 {
		g.toastT -= dt
	}
	if g.flashT > 0 {
		g.flashT -= dt
	}
	if g.moneyPulse > 0 {
		g.moneyPulse = math.Max(0, g.moneyPulse-dt)
	}
	if g.glowT > 0 {
		g.glowT -= dt
	}
	g.fx.update(dt)
	g.updateStock()
	g.watchQuests()
	// 每 2 秒檢查一次縮放比例放不放得進目前螢幕。不在放開滑鼠時立刻檢查：
	// Ebitengine 會把「目前螢幕」快取約 1 秒，剛拖到另一個螢幕時還讀得到舊螢幕。
	g.fitT += dt
	if g.fitT >= 2 && !(g.press.active && g.press.drag) {
		g.fitT = 0
		g.fitToScreen()
	}
	if g.readOnly {
		return
	}
	g.saveT += dt
	if g.saveT >= autosave {
		g.saveNow()
	}
	if g.debounceT > 0 {
		g.debounceT -= dt
		if g.debounceT <= 0 {
			g.saveNow()
		}
	}
	if g.retryT > 0 {
		g.retryT -= dt
		if g.retryT <= 0 {
			g.saveNow()
		}
	}
}

// markDirty 在購買或設定變更後 2 秒存檔。
func (g *Game) markDirty() { g.debounceT = debounceS }

// saveNow 立即存檔；失敗時 10 秒後重試。回傳是否成功。
func (g *Game) saveNow() bool {
	if g.readOnly || g.saver == nil {
		return true
	}
	g.saveT, g.debounceT, g.retryT = 0, 0, 0
	if err := g.saver.Save(g.s); err != nil {
		g.logf("存檔失敗：%v", err)
		g.showToast("存檔失敗，10 秒後重試")
		g.retryT = retryS
		return false
	}
	return true
}

// SaveFromHost 供 wasm 的 pagehide / visibilitychange 回呼使用。
// 拿不到鎖（Update 進行中）時標記，下一次 Update 補存。
func (g *Game) SaveFromHost() {
	if !g.mu.TryLock() {
		g.pendingSave = true
		return
	}
	defer g.mu.Unlock()
	g.saveNow()
}

// tryClose 處理關閉：存檔成功才結束，失敗則詢問。
func (g *Game) tryClose() {
	if g.saveNow() {
		g.quit = true
		return
	}
	if g.dialog != nil && g.dialog.title == "存檔失敗" {
		return
	}
	g.setMini(false)
	g.dialog = &dialog{title: "存檔失敗", lines: []string{"無法寫入存檔，關閉會遺失最近的進度。", "位置：" + g.saver.Location()}, buttons: []dialogButton{
		{label: "仍要關閉", act: g.requestQuit},
		{label: "重試", primary: true, act: func() {
			g.dialog = nil
			g.tryClose()
		}},
	}}
}

func (g *Game) showToast(s string) { g.toast, g.toastT = s, 4 }

func (g *Game) showReport(rep sim.ElapsedReport) {
	if g.s.Settings.Mini {
		msg := fmt.Sprintf("離線 %s，獲得 $%s", DurationText(rep.Requested), Money(rep.Gain))
		if rep.RanOut {
			msg += "（原料已用完）"
		}
		g.showToast(msg)
		return
	}
	lines := []string{
		"離線 " + DurationText(rep.Requested),
		"獲得 $" + Money(rep.Gain),
	}
	if rep.Capped {
		lines = append(lines, fmt.Sprintf("已達離線上限 %d 小時", int(sim.OfflineCap.Hours())))
	}
	if rep.RanOut {
		lines = append(lines, "營業 "+DurationText(rep.OpenFor)+" 後原料用完，之後休息")
	}
	g.dialog = &dialog{title: "歡迎回來！", lines: lines, report: true,
		buttons: []dialogButton{{label: "收下", primary: true, act: func() { g.dialog = nil }}}}
}

// setMini 切換迷你條模式，視窗維持下緣位置。
func (g *Game) setMini(on bool) {
	if g.s.Settings.Mini == on {
		return
	}
	g.s.Settings.Mini = on
	w, h := g.WindowSize()
	g.win.Resize(w, h)
	g.s.Settings.WindowX, g.s.Settings.WindowY = g.win.Position()
	g.markDirty()
}

func (g *Game) setScale(v float64) {
	if g.s.Settings.Scale == v {
		return
	}
	g.s.Settings.Scale = v
	w, h := g.WindowSize()
	g.win.Resize(w, h)
	g.s.Settings.WindowX, g.s.Settings.WindowY = g.win.Position()
	g.markDirty()
}

func (g *Game) togglePin() {
	g.s.Settings.Pinned = !g.s.Settings.Pinned
	g.win.SetPinned(g.s.Settings.Pinned)
	g.markDirty()
}

// cursor 回傳游標的邏輯座標。
func (g *Game) cursor() (float64, float64) {
	x, y := ebiten.CursorPosition()
	return float64(x) / g.k, float64(y) / g.k
}

func (g *Game) touchPos(id ebiten.TouchID) (float64, float64) {
	x, y := ebiten.TouchPosition(id)
	return float64(x) / g.k, float64(y) / g.k
}

// pointer 回傳畫 hover／按下效果用的指標座標。觸控放開後回傳 (-1, -1)，
// 不然最後點過的按鈕會一直停在 hover 狀態。
func (g *Game) pointer() (float64, float64) {
	if p := &g.press; p.active && p.touch {
		return g.touchPos(p.id)
	}
	if g.touchMode {
		return -1, -1
	}
	return g.cursor()
}

func (g *Game) handleInput() {
	// 滑鼠有移動或按下就切回滑鼠模式（平板接滑鼠、觸控筆電）。
	if mx, my := ebiten.CursorPosition(); mx != g.lastMX || my != g.lastMY {
		g.lastMX, g.lastMY = mx, my
		if !(g.press.active && g.press.touch) {
			g.touchMode = false
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !(g.press.active && g.press.touch) {
		g.touchMode = false
		x, y := g.cursor()
		g.beginPress(x, y)
	} else if !g.press.active {
		if ids := inpututil.AppendJustPressedTouchIDs(g.touchBuf[:0]); len(ids) > 0 {
			g.touchBuf = ids
			g.touchMode = true
			x, y := g.touchPos(ids[0])
			g.beginPress(x, y)
			g.press.touch, g.press.id = true, ids[0]
		}
	}

	if p := &g.press; p.active {
		var x, y float64
		var held, released bool
		if p.touch {
			released = inpututil.IsTouchJustReleased(p.id)
			if released {
				// 放開後 TouchPosition 回傳 (0,0)，改用上一個 tick 的位置。
				tx, ty := inpututil.TouchPositionInPreviousTick(p.id)
				x, y = float64(tx)/g.k, float64(ty)/g.k
			} else {
				x, y = g.touchPos(p.id)
				held = true
			}
		} else {
			x, y = g.cursor()
			held = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
			released = inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft)
		}
		if held {
			g.movePress(x, y)
		}
		if released {
			g.endPress(x, y)
		}
	}

	if _, wy := ebiten.Wheel(); wy != 0 && g.canScroll() {
		g.scrollBy(wheelDelta(wy, runtime.GOOS == "js"))
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		switch {
		case g.settings:
			g.settings = false
		case g.dialog != nil && g.dialog.report:
			g.dialog = nil
		}
	}
}

func (g *Game) canScroll() bool { return !g.s.Settings.Mini && g.dialog == nil && !g.settings }

func (g *Game) beginPress(x, y float64) {
	p := &g.press
	*p = pressState{active: true, x: x, y: y, lastY: y}
	p.winX, p.winY = g.win.Position()
	if g.dialog == nil && g.inDragArea(x, y) {
		p.drag = true
		s := g.s.Settings.Scale
		g.win.BeginDrag(x*s, y*s)
	}
}

func (g *Game) slop() float64 {
	if g.press.touch {
		return touchSlop
	}
	return dragSlop
}

func (g *Game) movePress(x, y float64) {
	p := &g.press
	if p.drag {
		s := g.s.Settings.Scale
		g.win.UpdateDrag(x*s, y*s)
	}
	if abs(x-p.x) > g.slop() || abs(y-p.y) > g.slop() {
		p.moved = true
		// 手機沒有滾輪：在清單上按下後拖曳就捲動清單。
		if p.touch && !p.scroll && p.y >= listY && p.y < listY+listH && g.canScroll() {
			p.scroll = true
			p.lastY = y
		}
	}
	if p.scroll {
		g.scrollBy(p.lastY - y)
		p.lastY = y
	}
}

func (g *Game) endPress(x, y float64) {
	p := &g.press
	p.active = false
	// 放開的位置也要檢查：游標可能在兩個 tick 之間移開（快速甩動、移出視窗），
	// 這時要當成取消，不能在放開的位置觸發另一個按鈕。
	if abs(x-p.x) > g.slop() || abs(y-p.y) > g.slop() {
		p.moved = true
	}
	if p.drag {
		g.win.EndDrag()
		wx, wy := g.win.Position()
		if wx != p.winX || wy != p.winY {
			p.moved = true
			g.s.Settings.WindowX, g.s.Settings.WindowY = wx, wy
			g.markDirty()
		}
	}
	if !p.moved {
		g.click(x, y)
	}
}

func (g *Game) inDragArea(x, y float64) bool {
	if !g.win.Supported() {
		return false
	}
	if g.s.Settings.Mini {
		return true
	}
	return y < titleH && x < titleButtonsX
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// Draw 繪製畫面。畫面不會每幀清除（SetScreenClearedEveryFrame(false)），所以可以跳過：
// 沒有新的 Update 就不重畫；失焦時每 2 個 tick 才重畫一次（30 TPS → 約 15 FPS）。
func (g *Game) Draw(screen *ebiten.Image) {
	if !g.forceDraw {
		since := g.ticks - g.drawnAt
		if since == 0 || (!ebiten.IsFocused() && since < 2) {
			return
		}
	}
	g.forceDraw = false
	g.drawnAt = g.ticks
	c := canvas{dst: screen, k: g.k, f: g.fonts}
	c.mx, c.my = g.pointer()
	c.down = g.press.active && !g.press.moved && !g.press.drag
	screen.Fill(colBG)
	if g.s.Settings.Mini {
		g.drawMini(c)
	} else {
		g.drawTitle(c)
		g.sc.draw(c, g.s, sceneY)
		g.drawStatus(c) // 金額卡片疊在店面上緣
		g.drawTabs(c)
		g.drawList(c)
		g.drawBottom(c)
		g.fx.draw(c)
		if g.settings {
			g.drawSettings(c)
		}
	}
	if g.dialog != nil {
		g.dialog.draw(c, g.lh)
	}
	if g.toastT > 0 && g.toast != "" {
		y := g.lh - 22
		switch {
		case g.s.Settings.Mini:
		case g.tab == tabStock:
			y = sceneY + sceneH - 22 // 庫存分頁的進貨按鈕在清單底部，提示改放店面下緣
		default:
			y = bottomY - 24
		}
		a := clampF(g.toastT/0.3, 0, 1) // 最後 0.3 秒淡出
		c.roundRect(8, y, W-16, 18, 9, withAlpha(rgb(0x20, 0x10, 0x0A), 0.92*a))
		c.textMid(W/2, y, 18, g.toast, 11, withAlpha(colGold, a), alignCenter)
	}
}

// wheelDelta 把滑鼠滾輪的量換成清單要捲動的邏輯像素。
// 桌面版每格回報 1；網頁版 Ebitengine 直接傳瀏覽器的 deltaY 像素（Chrome 每格約 100），
// 若一樣乘 22，一格就捲過頭，中間的列（例如裝飾分頁的「彩旗」）永遠看不到。
// 網頁版每格約捲一列，且單次最多捲一列，避免跳過任何一列。
func wheelDelta(wy float64, pixels bool) float64 {
	if !pixels {
		return -wy * 22
	}
	return clampF(-wy*0.44, -rowH, rowH)
}
