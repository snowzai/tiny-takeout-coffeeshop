// Package save 負責存檔的編碼、CRC 檢查、版本遷移、主檔 / 備份 / 損毀處理。
// 實際讀寫位置由 build tag 切換：桌面為設定資料夾的 JSON 檔，wasm 為 localStorage。
package save

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"time"

	"tinytakeout/internal/sim"
)

// 錯誤（docs/SRS.md §4.1）。
var (
	ErrNoSave            = errors.New("沒有存檔")
	ErrSaveCorrupt       = errors.New("存檔損毀")
	ErrSaveVersionTooNew = errors.New("存檔來自較新版本")
	errNotFound          = errors.New("not found")
)

// store 是平台儲存層。找不到檔案時回傳 errNotFound。
type store interface {
	ReadMain() ([]byte, error)
	ReadBackup() ([]byte, error)
	// WriteAtomic 寫入新主檔，並把舊主檔保留為備份。
	WriteAtomic(b []byte) error
	// Quarantine 把主檔與備份改名保留（不刪除），回傳說明位置的文字。
	Quarantine(tag string) (string, error)
	// QuarantineMain 只把主檔改名保留。
	QuarantineMain(tag string) (string, error)
	// Location 回傳給玩家看的存檔位置說明。
	Location() string
}

// LoadInfo 說明讀檔的來源。
type LoadInfo struct {
	FromBackup   bool
	MigratedFrom int
	Quarantined  string // ErrSaveCorrupt 時，損毀檔案被改名到哪
}

var timeNow = time.Now

// Manager 是存檔的進入點。
type Manager struct {
	st  store
	now func() time.Time
}

// New 建立使用平台預設儲存位置的 Manager。
func New() (*Manager, error) {
	st, err := defaultStore()
	if err != nil {
		return nil, err
	}
	return &Manager{st: st, now: timeNow}, nil
}

// Location 回傳存檔位置說明。
func (m *Manager) Location() string { return m.st.Location() }

type envelope struct {
	Version int             `json:"version"`
	CRC32   uint32          `json:"crc32"`
	Payload json.RawMessage `json:"payload"`
}

// Encode 把狀態編成存檔位元組。
func Encode(s *sim.State) ([]byte, error) {
	payload, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return json.Marshal(envelope{Version: sim.SaveVersion, CRC32: crc32.ChecksumIEEE(payload), Payload: payload})
}

// migrations[v] 把版本 v 的 payload 升到 v+1。
var migrations = map[int]func(map[string]any) error{
	// v1 → v2：新增 warehouseLv、stock、stats.restockSpent。JSON 缺欄位會解成 0，
	// 庫存的初始值要看存檔的經營狀況，解碼後由 sim.State.MigrateStockV2 處理。
	1: func(map[string]any) error { return nil },
}

// Decode 解析存檔、驗證 CRC、執行遷移並夾值。回傳原始版本號。
// 先只讀 version：版本過新時直接回 ErrSaveVersionTooNew，不做 CRC 檢查，
// 避免未來版本改了信封格式時，舊程式把新版存檔誤判成損毀而改名。
func Decode(b []byte) (*sim.State, int, error) {
	var head struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(b, &head); err != nil {
		return nil, 0, fmt.Errorf("%w：%v", ErrSaveCorrupt, err)
	}
	if head.Version > sim.SaveVersion {
		return nil, head.Version, ErrSaveVersionTooNew
	}
	var env envelope
	if err := json.Unmarshal(b, &env); err != nil {
		return nil, 0, fmt.Errorf("%w：%v", ErrSaveCorrupt, err)
	}
	if len(env.Payload) == 0 {
		return nil, 0, fmt.Errorf("%w：缺少 payload", ErrSaveCorrupt)
	}
	if crc32.ChecksumIEEE(env.Payload) != env.CRC32 {
		return nil, 0, fmt.Errorf("%w：CRC 不符", ErrSaveCorrupt)
	}
	if env.Version < 1 {
		return nil, env.Version, fmt.Errorf("%w：版本 %d 不合法", ErrSaveCorrupt, env.Version)
	}
	payload := []byte(env.Payload)
	if env.Version < sim.SaveVersion {
		var m map[string]any
		if err := json.Unmarshal(payload, &m); err != nil {
			return nil, env.Version, fmt.Errorf("%w：%v", ErrSaveCorrupt, err)
		}
		for v := env.Version; v < sim.SaveVersion; v++ {
			mig, ok := migrations[v]
			if !ok {
				return nil, env.Version, fmt.Errorf("%w：缺少 v%d 的遷移", ErrSaveCorrupt, v)
			}
			if err := mig(m); err != nil {
				return nil, env.Version, fmt.Errorf("%w：遷移 v%d 失敗：%v", ErrSaveCorrupt, v, err)
			}
		}
		var err error
		if payload, err = json.Marshal(m); err != nil {
			return nil, env.Version, err
		}
	}
	var s sim.State
	dec := json.NewDecoder(bytes.NewReader(payload))
	if err := dec.Decode(&s); err != nil {
		return nil, env.Version, fmt.Errorf("%w：%v", ErrSaveCorrupt, err)
	}
	s.Normalize()
	if env.Version < 2 {
		s.MigrateStockV2()
	}
	return &s, env.Version, nil
}

// ErrReadFailed 表示存檔存在但讀不到（權限、被其他程式鎖住）。
// 這種情況絕不改名或覆寫任何檔案，UI 進入唯讀模式。
var ErrReadFailed = errors.New("無法讀取存檔")

// Load 讀檔：主檔 → 備份 → 都壞則改名保留並回傳 ErrSaveCorrupt。
//   - 版本過新：回 ErrSaveVersionTooNew，不碰任何檔案。
//   - 檔案存在但讀不到：回 ErrReadFailed，不碰任何檔案。
//   - 主檔壞、備份好：先把壞主檔改名保留，避免下次存檔時壞檔被輪替成備份、蓋掉唯一完好的備份。
//   - 改名失敗：回傳包裝 ErrReadFailed 的錯誤（不能安全寫檔），不是 ErrSaveCorrupt。
func (m *Manager) Load() (*sim.State, LoadInfo, error) {
	var info LoadInfo
	mainB, mainErr := m.st.ReadMain()
	bakB, bakErr := m.st.ReadBackup()
	mainMissing, bakMissing := errors.Is(mainErr, errNotFound), errors.Is(bakErr, errNotFound)
	if mainMissing && bakMissing {
		return nil, info, ErrNoSave
	}
	if mainErr != nil && !mainMissing {
		return nil, info, fmt.Errorf("%w：主存檔：%v", ErrReadFailed, mainErr)
	}
	tag := "corrupt-" + m.now().Format("20060102150405")
	mainBad := false
	if mainErr == nil {
		s, v, err := Decode(mainB)
		if err == nil {
			if v < sim.SaveVersion {
				info.MigratedFrom = v
			}
			return s, info, nil
		}
		if errors.Is(err, ErrSaveVersionTooNew) {
			return nil, info, err
		}
		mainBad = true
	}
	if bakErr != nil && !bakMissing {
		return nil, info, fmt.Errorf("%w：備份：%v", ErrReadFailed, bakErr)
	}
	if bakErr == nil {
		s, v, err := Decode(bakB)
		if errors.Is(err, ErrSaveVersionTooNew) {
			return nil, info, err
		}
		if err == nil {
			if mainBad {
				where, qerr := m.st.QuarantineMain(tag)
				if qerr != nil {
					return nil, info, fmt.Errorf("%w：無法保留損毀的主存檔：%v", ErrReadFailed, qerr)
				}
				info.Quarantined = where
			}
			info.FromBackup = true
			if v < sim.SaveVersion {
				info.MigratedFrom = v
			}
			return s, info, nil
		}
	}
	where, qerr := m.st.Quarantine(tag)
	if qerr != nil {
		return nil, info, fmt.Errorf("%w：存檔損毀且無法改名保留：%v", ErrReadFailed, qerr)
	}
	info.Quarantined = where
	return nil, info, ErrSaveCorrupt
}

// Save 寫入存檔，並把 LastSavedUnixMs 更新為現在。
func (m *Manager) Save(s *sim.State) error {
	prev := s.LastSavedUnixMs
	s.LastSavedUnixMs = m.now().UnixMilli()
	b, err := Encode(s)
	if err == nil {
		err = m.st.WriteAtomic(b)
	}
	if err != nil {
		s.LastSavedUnixMs = prev
		return err
	}
	return nil
}

// Reset 把目前的存檔改名保留（不刪除），之後由呼叫端建立新遊戲並存檔。
func (m *Manager) Reset() (string, error) {
	return m.st.Quarantine("reset-" + m.now().Format("20060102150405"))
}
