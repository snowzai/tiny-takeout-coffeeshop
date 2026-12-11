package assets

import (
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/image/font/sfnt"
)

// TestFontCoversText 確認 cmd/ 與 internal/ 的 Go 原始碼（不含測試檔）的字串常值裡，
// 每個非 ASCII 字元在子集化後的 font.ttf 都有字形。缺字時畫面上只會留空白，肉眼很難發現。
// 只看字串常值：註解裡的符號（例如 📌）不會畫到畫面上，原字型也沒有。
// 失敗時執行 python tools/subset_font.py 重新產生字型。
func TestFontCoversText(t *testing.T) {
	f, err := sfnt.Parse(Font)
	if err != nil {
		t.Fatal(err)
	}
	var buf sfnt.Buffer
	missing := map[rune][]string{}
	for _, dir := range []string{"../cmd", "../internal"} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			var sc scanner.Scanner
			fset := token.NewFileSet()
			sc.Init(fset.AddFile(path, -1, len(src)), src, nil, 0)
			for {
				_, tok, lit := sc.Scan()
				if tok == token.EOF {
					break
				}
				if tok != token.STRING && tok != token.CHAR {
					continue
				}
				text := lit
				if u, err := strconv.Unquote(lit); err == nil {
					text = u
				}
				for _, r := range text {
					if r <= 0x7F || r == 0xFEFF {
						continue
					}
					if gi, err := f.GlyphIndex(&buf, r); err != nil || gi == 0 {
						missing[r] = append(missing[r], filepath.ToSlash(path))
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for r, files := range missing {
		t.Errorf("字型缺少 %q（出現在 %s）", r, files[0])
	}
	if len(missing) > 0 {
		t.Log("請執行 python tools/subset_font.py 重新產生 assets/font.ttf")
	}
}
