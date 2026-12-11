// Package assets 以 go:embed 提供遊戲資源。
// font.ttf 由 tools/subset_font.py 從 font-full.ttf（Noto Sans TC，SIL OFL 1.1，見 OFL.txt）產生。
package assets

import _ "embed"

//go:embed font.ttf
var Font []byte

// 咖啡師圖集：art/barista.vx.js 用 vex 產生（每單位 2 px），見該檔開頭的重建方式。
//
//go:embed sprites/barista.png
var BaristaPNG []byte

//go:embed sprites/barista.json
var BaristaJSON []byte

// 客人圖集：art/customer.vx.js 用 vex 產生（每單位 2 px）。
//
//go:embed sprites/customer.png
var CustomerPNG []byte

//go:embed sprites/customer.json
var CustomerJSON []byte
