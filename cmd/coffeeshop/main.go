// Command coffeeshop 是「Tiny Takeout 咖啡外帶」：桌面角落置頂的小視窗咖啡店放置遊戲。
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"tinytakeout/assets"
	"tinytakeout/internal/platform"
	"tinytakeout/internal/save"
	"tinytakeout/internal/ui"
)

const title = "Tiny Takeout 咖啡外帶"

// version 由發布流程以 -ldflags "-X main.version=v1.2.3" 注入；本機建置為 dev。
var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	logf, closeLog := setupLog()
	defer closeLog()

	opts := ui.Options{Font: assets.Font, Logf: logf}
	if version != "dev" {
		opts.Version = version // 本機與網頁版建置不顯示版本
	}
	release, lockErr := platform.AcquireInstanceLock(appDir())
	if release == nil {
		release = func() {}
	}
	if lockErr != nil && !errors.Is(lockErr, platform.ErrInstanceLocked) {
		// 鎖機制本身壞掉（不是有人在跑）：記錄後照常啟動，不誤報多開。
		logf("無法建立單一實例鎖：%v", lockErr)
		lockErr = nil
	}
	if lockErr != nil {
		// 另一個實例在跑：不讀也不寫存檔，只顯示訊息。
		opts.LockErr = lockErr
		logf("單一實例鎖：%v", lockErr)
	} else {
		defer release()
		saver, err := save.New()
		if err != nil {
			opts.LoadErr = err
		} else {
			opts.Saver = saver
			st, info, err := saver.Load()
			switch {
			case errors.Is(err, save.ErrNoSave):
			case err != nil:
				opts.LoadErr = err
				logf("讀檔：%v（%+v）", err, info)
			default:
				opts.State = st
				if info.MigratedFrom > 0 {
					logf("存檔由 v%d 遷移", info.MigratedFrom)
				}
			}
			opts.LoadInfo = info
		}
	}

	g, err := ui.New(opts)
	if err != nil {
		return err
	}
	w, h := g.WindowSize()
	ebiten.SetWindowTitle(title)
	ebiten.SetWindowSize(w, h)
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(g.Pinned())
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetRunnableOnUnfocused(true)
	// 畫面不每幀清除，失焦時 Draw 可以跳過以省 CPU。
	ebiten.SetScreenClearedEveryFrame(false)
	hookHost(g, release)

	if err := ebiten.RunGameWithOptions(g, &ebiten.RunGameOptions{}); err != nil && !errors.Is(err, ebiten.Termination) {
		return err
	}
	return nil
}
