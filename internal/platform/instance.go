package platform

import "errors"

// ErrInstanceLocked 表示已有另一個實例（或分頁）在執行。
var ErrInstanceLocked = errors.New("遊戲已在執行中")
