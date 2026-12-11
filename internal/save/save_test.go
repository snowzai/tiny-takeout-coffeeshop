//go:build !js

package save

import (
	"errors"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tinytakeout/internal/sim"
)

var fixed = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

func newMgr(t *testing.T) (*Manager, string) {
	dir := t.TempDir()
	m := NewDirManager(dir)
	m.now = func() time.Time { return fixed }
	return m, dir
}

func sample() *sim.State {
	s := sim.NewState(fixed.Add(-time.Hour))
	s.Money, s.MachineLv, s.DrinksUnlocked = 8253.74, 10, 2
	s.Settings.WindowPlaced, s.Settings.WindowX, s.Settings.WindowY = true, 1584, 584
	return s
}

func TestRoundTrip(t *testing.T) {
	m, dir := newMgr(t)
	if _, _, err := m.Load(); !errors.Is(err, ErrNoSave) {
		t.Fatalf("空資料夾應為 ErrNoSave，得 %v", err)
	}
	s := sample()
	if err := m.Save(s); err != nil {
		t.Fatal(err)
	}
	if s.LastSavedUnixMs != fixed.UnixMilli() {
		t.Fatalf("Save 應更新 LastSavedUnixMs")
	}
	got, info, err := m.Load()
	if err != nil || info.FromBackup {
		t.Fatalf("Load err=%v info=%+v", err, info)
	}
	if got.Money != s.Money || got.MachineLv != 10 || got.Settings.WindowX != 1584 {
		t.Fatalf("讀回內容不符：%+v", got)
	}
	// 第二次存檔後才有 bak
	if err := m.Save(s); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "save.bak.json")); err != nil {
		t.Fatalf("第二次存檔後應有 bak：%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "save.json.tmp")); err == nil {
		t.Fatalf("tmp 檔不應殘留")
	}
}

func TestAC7_2_CorruptFallsBackToBackup(t *testing.T) {
	m, dir := newMgr(t)
	s := sample()
	m.Save(s)
	s.Money = 99999
	m.Save(s) // 主檔 99999，bak 8253.74
	os.WriteFile(filepath.Join(dir, "save.json"), []byte(`{"version":1,"crc32":1,"payload":{"money":5}}`), 0o644)
	got, info, err := m.Load()
	if err != nil || !info.FromBackup || got.Money != 8253.74 {
		t.Fatalf("應改讀 bak：err=%v info=%+v money=%v", err, info, got)
	}
	// 壞主檔要先改名保留，之後存檔不可把壞檔輪替成 bak、蓋掉好的 bak。
	if !strings.HasSuffix(info.Quarantined, "save.corrupt-20261210090000.json") {
		t.Fatalf("壞主檔應改名保留，Quarantined=%q", info.Quarantined)
	}
	got.Money = 123
	if err := m.Save(got); err != nil {
		t.Fatal(err)
	}
	bak, _ := os.ReadFile(filepath.Join(dir, "save.bak.json"))
	if bs, _, err := Decode(bak); err != nil || bs.Money != 8253.74 {
		t.Fatalf("存檔後 bak 應仍是完好的舊備份：err=%v", err)
	}
}

func TestReadErrorNeverRenames(t *testing.T) {
	m, dir := newMgr(t)
	m.Save(sample())
	m.Save(sample())
	// 主檔換成資料夾：ReadFile 會失敗但不是「不存在」，模擬被鎖住或沒權限。
	main := filepath.Join(dir, "save.json")
	os.Remove(main)
	os.Mkdir(main, 0o755)
	before, _ := os.ReadDir(dir)
	if _, _, err := m.Load(); !errors.Is(err, ErrReadFailed) {
		t.Fatalf("讀取錯誤應回 ErrReadFailed，得 %v", err)
	}
	after, _ := os.ReadDir(dir)
	if len(before) != len(after) {
		t.Fatalf("讀取錯誤時不可改名任何檔案：%d → %d", len(before), len(after))
	}
}

func TestMainAlwaysExistsAfterSave(t *testing.T) {
	m, dir := newMgr(t)
	for i := 0; i < 3; i++ {
		if err := m.Save(sample()); err != nil {
			t.Fatal(err)
		}
		for _, n := range []string{"save.json", "save.bak.json"} {
			if i == 0 && n == "save.bak.json" {
				continue
			}
			if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
				t.Fatalf("第 %d 次存檔後缺少 %s", i+1, n)
			}
		}
	}
	for _, n := range []string{"save.json.tmp", "save.bak.json.tmp"} {
		if _, err := os.Stat(filepath.Join(dir, n)); err == nil {
			t.Fatalf("%s 不應殘留", n)
		}
	}
}

func TestAC7_2_BothCorruptQuarantined(t *testing.T) {
	m, dir := newMgr(t)
	os.WriteFile(filepath.Join(dir, "save.json"), []byte("{broken"), 0o644)
	os.WriteFile(filepath.Join(dir, "save.bak.json"), []byte("also broken"), 0o644)
	_, info, err := m.Load()
	if !errors.Is(err, ErrSaveCorrupt) {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(info.Quarantined, "save.corrupt-20261210090000.json") {
		t.Fatalf("Quarantined = %q", info.Quarantined)
	}
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	want := []string{"save.bak.corrupt-20261210090000.json", "save.corrupt-20261210090000.json"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("損毀檔案應改名保留，資料夾內容 = %v", names)
	}
}

func TestMainMissingUsesBackup(t *testing.T) {
	m, dir := newMgr(t)
	s := sample()
	m.Save(s)
	m.Save(s)
	os.Remove(filepath.Join(dir, "save.json")) // 模擬改名中途斷電
	_, info, err := m.Load()
	if err != nil || !info.FromBackup {
		t.Fatalf("主檔不見時應讀 bak：err=%v info=%+v", err, info)
	}
}

func TestAC7_4_VersionTooNew(t *testing.T) {
	m, dir := newMgr(t)
	s := sample()
	b, _ := Encode(s)
	b = []byte(strings.Replace(string(b), fmt.Sprintf(`{"version":%d,`, sim.SaveVersion), `{"version":99,`, 1))
	p := filepath.Join(dir, "save.json")
	os.WriteFile(p, b, 0o644)
	if _, _, err := m.Load(); !errors.Is(err, ErrSaveVersionTooNew) {
		t.Fatalf("err = %v", err)
	}
	if after, _ := os.ReadFile(p); string(after) != string(b) {
		t.Fatalf("版本過新時不可動到存檔")
	}
}

func TestVersionCheckedBeforeCRC(t *testing.T) {
	// 未來版本可能改了 CRC 計算方式：舊程式要回「版本過新」，不能當成損毀。
	b := []byte(`{"version":7,"crc32":1,"payload":{"money":1},"newField":true}`)
	if _, v, err := Decode(b); !errors.Is(err, ErrSaveVersionTooNew) || v != 7 {
		t.Fatalf("err=%v v=%d", err, v)
	}
}

func TestCRCDetectsTamper(t *testing.T) {
	b, _ := Encode(sample())
	bad := []byte(strings.Replace(string(b), `"money":8253.74`, `"money":9253.74`, 1))
	if _, _, err := Decode(bad); !errors.Is(err, ErrSaveCorrupt) {
		t.Fatalf("CRC 應不符，err = %v", err)
	}
}

func TestReset(t *testing.T) {
	m, dir := newMgr(t)
	m.Save(sample())
	where, err := m.Reset()
	if err != nil || !strings.HasSuffix(where, "save.reset-20261210090000.json") {
		t.Fatalf("Reset where=%q err=%v", where, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "save.json")); err == nil {
		t.Fatalf("重置後主檔應已改名")
	}
}

// v1 存檔沒有庫存：讀檔後倉庫給到可撐約 30 分鐘目前出杯量的等級，並補滿。
func TestMigrateV1Stock(t *testing.T) {
	m, dir := newMgr(t)
	// 範例 A 的經營狀況：出杯 min(0.35, 0.72) = 0.35 杯/秒，每杯最多用 1 份 → 30 分鐘要 630 份 → Lv5（770 份）
	payload := `{"version":1,"money":10,"drinksUnlocked":2,"machineLv":10,"marketingLv":5,"pricingLv":3,"staffLv":1,"queueLv":0,` +
		`"stats":{},"settings":{"pinned":true,"scale":1,"buyQty":1},"createdUnixMs":1,"lastSavedUnixMs":1}`
	env := fmt.Sprintf(`{"version":1,"crc32":%d,"payload":%s}`, crc32.ChecksumIEEE([]byte(payload)), payload)
	if err := os.WriteFile(filepath.Join(dir, "save.json"), []byte(env), 0o644); err != nil {
		t.Fatal(err)
	}
	s, info, err := m.Load()
	if err != nil {
		t.Fatalf("讀 v1 失敗：%v", err)
	}
	if info.MigratedFrom != 1 || s.Version != sim.SaveVersion {
		t.Fatalf("應標示自 v1 遷移：%+v version=%d", info, s.Version)
	}
	if s.WarehouseLv != 5 || sim.WarehouseCap(5) != 770 {
		t.Fatalf("倉庫應給到 Lv5（770 份），得 Lv%d", s.WarehouseLv)
	}
	for i, v := range s.Stock {
		if v != 770 {
			t.Fatalf("%s 應補滿 770，得 %v", sim.IngredientNames[i], v)
		}
	}
	if !s.Open() {
		t.Fatal("遷移後應可營業")
	}
}
