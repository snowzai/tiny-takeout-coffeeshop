"""產生等角店面的圖集：assets/sprites/scene.png/.json 與 people.png/.json。

需要 Google Chrome（用無頭模式把 SVG 轉成 PNG）。在專案根目錄執行：
    python3 tools/isoart/build.py
中間檔（每張圖集的 HTML 與 PNG）放在 tools/isoart/out/，用瀏覽器開 HTML 可以檢查素材。

圖集 JSON：{"scale": 每單位像素數, "frames": {名稱: {x, y, w, h, ox, oy}}}
x/y/w/h 是圖集中的像素範圍；ox/oy 是這一格左上角的座標（單位）：
場景素材是場景座標，角色是相對腳底中心的座標。
"""
import json
import math
import os
import shutil
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)

import people  # noqa: E402
import scene  # noqa: E402
from draw import DEFS, f  # noqa: E402

ROOT = os.path.dirname(os.path.dirname(HERE))
OUT = os.path.join(HERE, "out")
SPRITES = os.path.join(ROOT, "assets", "sprites")
SCALE = 3  # 每單位像素數：100% / 200% 縮放都清楚
CHROME = os.environ.get("CHROME", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")
MAX_W = 2048
PAD = 8  # 縮小時用 mipmap，格子之間留寬一點才不會互相滲色


def aboard_region():
    x, y = scene.P(*scene.ABOARD_UV)
    return (x - 12, y - 29, 26, 32)


def scene_pieces():
    p = [("bg", scene.background(), (0, -scene.BG_TOP, scene.SW, scene.SH + scene.BG_TOP)),
         ("card", scene.card(), (0, 0, scene.CARD_W, scene.CARD_H)),
         ("counter", scene.counter(), scene.counter_region()),
         ("lamps", scene.lamps(), scene.lamps_region()),
         ("chandeliers", scene.lamps(True), scene.lamps_region())]
    for t in range(len(scene.MACHINE_TIERS)):
        p.append((f"machine{t}", scene.machine(t), scene.machine_region()))
    p += [("decor_register", scene.decor_register(), (112, 52, 28, 24)),
          ("decor_vase", scene.decor_vase(), (246, 110, 18, 24)),
          ("decor_paintings", scene.decor_paintings(), (277, 63, 35, 29)),
          ("decor_garland", scene.decor_garland(), (-6, 16, 332, 76)),
          ("decor_aboard", scene.decor_aboard(), aboard_region()),
          ("decor_pastry", scene.decor_pastry(), (196, 94, 46, 33)),
          ("decor_neon", scene.decor_neon(), scene.menu_region(6))]
    return [(n, c.svg(), r) for n, c, r in p]


PERSON_BOX = (-10, -37, 20, 39)


def people_pieces():
    out = []
    for look in range(len(people.CUSTOMERS)):
        for facing in ("front", "back"):
            for k in range(people.STAND_FRAMES):
                out.append((f"c{look}_{facing}_stand_{k}", people.customer_frame(look, facing, False, k), PERSON_BOX))
            for k in range(people.WALK_FRAMES):
                out.append((f"c{look}_{facing}_walk_{k}", people.customer_frame(look, facing, True, k), PERSON_BOX))
    for kind in range(len(people.BARISTAS)):
        for k in range(people.IDLE_FRAMES):
            out.append((f"b{kind}_idle_{k}", people.barista_frame(kind, False, k), PERSON_BOX))
        for k in range(people.WORK_FRAMES):
            out.append((f"b{kind}_work_{k}", people.barista_frame(kind, True, k), PERSON_BOX))
    # 角色也稍微染暖，跟背景的暖色光一致
    return [(n, f'<g filter="url(#warm)">{s}</g>', r) for n, s, r in out]


def pack(pieces):
    """依高度由大到小排成一列一列（shelf packing）。"""
    items = []
    for name, svg, (x, y, w, h) in pieces:
        pw, ph = math.ceil(w * SCALE), math.ceil(h * SCALE)
        items.append(dict(name=name, svg=svg, ox=x, oy=y, pw=pw, ph=ph))
    items.sort(key=lambda it: (-it["ph"], it["name"]))
    x = y = row_h = 0
    width = 0
    for it in items:
        if x + it["pw"] > MAX_W:
            x, y, row_h = 0, y + row_h + PAD, 0
        it["x"], it["y"] = x, y
        x += it["pw"] + PAD
        row_h = max(row_h, it["ph"])
        width = max(width, x)
    return items, width, y + row_h


def render(name, pieces):
    items, w, h = pack(pieces)
    body = []
    for it in items:
        vb = f'{f(it["ox"])} {f(it["oy"])} {f(it["pw"] / SCALE)} {f(it["ph"] / SCALE)}'
        body.append(f'<svg style="position:absolute;left:{it["x"]}px;top:{it["y"]}px" width="{it["pw"]}" height="{it["ph"]}" '
                    f'viewBox="{vb}" xmlns="http://www.w3.org/2000/svg">{it["svg"]}</svg>')
    html = ('<!doctype html><meta charset="utf-8"><body style="margin:0;background:transparent">'
            f'<svg width="0" height="0" style="position:absolute"><defs>{DEFS}</defs></svg>' + "".join(body) + '</body>')
    os.makedirs(OUT, exist_ok=True)
    page = os.path.join(OUT, f"{name}.html")
    with open(page, "w") as fh:
        fh.write(html)
    png = os.path.join(OUT, f"{name}.png")
    prof = os.path.join(OUT, "chrome-profile")
    subprocess.run([CHROME, "--headless=new", "--disable-gpu", "--hide-scrollbars", "--default-background-color=00000000",
                    f"--user-data-dir={prof}", f"--window-size={w},{h}", "--force-device-scale-factor=1",
                    "--virtual-time-budget=3000", f"--screenshot={png}", "file://" + page],
                   check=True, capture_output=True)
    frames = {it["name"]: dict(x=it["x"], y=it["y"], w=it["pw"], h=it["ph"], ox=round(it["ox"], 3), oy=round(it["oy"], 3))
              for it in sorted(items, key=lambda it: it["name"])}
    with open(os.path.join(SPRITES, f"{name}.json"), "w") as fh:
        json.dump(dict(scale=SCALE, frames=frames), fh, indent=1, sort_keys=True)
    shutil.copy(png, os.path.join(SPRITES, f"{name}.png"))
    print(f"{name}: {len(items)} 格，{w}×{h}")


if __name__ == "__main__":
    render("scene", scene_pieces())
    render("people", people_pieces())
