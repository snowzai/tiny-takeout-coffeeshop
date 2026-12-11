// Package assets 以 go:embed 提供遊戲資源。
// font.ttf 由 tools/subset_font.py 從 font-full.ttf（Noto Sans TC，SIL OFL 1.1，見 OFL.txt）產生。
package assets

import _ "embed"

//go:embed font.ttf
var Font []byte
