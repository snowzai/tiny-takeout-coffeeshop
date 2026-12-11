"""把 assets/font-full.ttf（Noto Sans TC 可變字型，OFL）裁成只含遊戲用字的 assets/font.ttf。

用法（專案根目錄）：
    python tools/subset_font.py

需要 fonttools（pip install fonttools），只在開發期使用。
掃描 cmd/ 與 internal/ 下所有 .go 檔的非 ASCII 字元，再加上全部可列印 ASCII。
改了畫面文字後要重跑，並跑 go test ./assets -run TestFontCoversText 確認沒有缺字。

注意（沿用 go-dungeon 的教訓）：Noto Sans TC 可變字型的 wght 預設是 100（Thin），
必須先 instancer 固定字重，再子集化，否則字會細到看不清楚。
"""
import os
import pathlib
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parent.parent
SRC = ROOT / "assets" / "font-full.ttf"
DST = ROOT / "assets" / "font.ttf"
WEIGHT = 500
DROP = "gvar,fvar,avar,HVAR,STAT,GPOS,GSUB,GDEF,vhea,vmtx,DSIG,BASE"


def collect() -> str:
    chars = {chr(c) for c in range(0x20, 0x7F)}
    chars |= set("，。、：；！？「」（）…—～·×÷→←↑↓●○★☆")
    for d in ("cmd", "internal"):
        for p in (ROOT / d).rglob("*.go"):
            for ch in p.read_text(encoding="utf-8"):
                if ord(ch) > 0x7F and ch not in "﻿":
                    chars.add(ch)
    return "".join(sorted(chars))


def main() -> None:
    text = collect()
    print(f"需要 {len(text)} 個字元")
    # 作者本機習慣把暫存檔放在工作區的 _temp；沒有這個資料夾時用系統暫存目錄。
    tmp_root = ROOT.parent.parent / "_temp"
    with tempfile.TemporaryDirectory(dir=tmp_root if tmp_root.is_dir() else None) as tmp:
        inst = pathlib.Path(tmp) / "instanced.ttf"
        chars = pathlib.Path(tmp) / "chars.txt"
        chars.write_text(text, encoding="utf-8")
        run("fontTools.varLib.instancer", str(SRC), f"wght={WEIGHT}", "-o", str(inst))
        run("fontTools.subset", str(inst), f"--text-file={chars}", f"--output-file={DST}",
            f"--drop-tables+={DROP}", "--no-hinting", "--desubroutinize")
    print(f"{DST.name}: {DST.stat().st_size / 1024:.0f} KB（來源 {SRC.stat().st_size / 1048576:.1f} MB）")


def run(mod: str, *args: str) -> None:
    env = dict(os.environ, PYTHONIOENCODING="utf-8")
    r = subprocess.run([sys.executable, "-m", mod, *args], env=env)
    if r.returncode != 0:
        sys.exit(f"{mod} 失敗（{r.returncode}）")


if __name__ == "__main__":
    main()
