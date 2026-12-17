// Package assets 以 go:embed 提供遊戲資源。
// font.ttf 由 tools/subset_font.py 從 font-full.ttf（Noto Sans TC，SIL OFL 1.1，見 OFL.txt）產生。
package assets

import _ "embed"

//go:embed font.ttf
var Font []byte

// 等角店面圖集：背景、櫃台、吊燈、咖啡機、裝飾、金額卡片。
// 由 tools/isoart/build.py 產生（每單位 3 px），改了 tools/isoart/ 的畫法要重跑。
//
//go:embed sprites/scene.png
var ScenePNG []byte

//go:embed sprites/scene.json
var SceneJSON []byte

// 角色圖集：咖啡師與客人（tools/isoart/people.py，同一支 build.py 產生）。
//
//go:embed sprites/people.png
var PeoplePNG []byte

//go:embed sprites/people.json
var PeopleJSON []byte
