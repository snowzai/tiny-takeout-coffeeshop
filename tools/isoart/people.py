"""角色：約 7 頭身、半寫實的小人（參考樣張與照片的畫風）。

person() 以腳底中心 (x, y) 為原點畫一個人，回傳 SVG 字串。
正面 = 3/4 側面朝左下；背面 = 朝右上（排隊、點餐時面向櫃台）。左右方向在遊戲裡用翻轉處理。
光從左邊窗戶照進來，右側用 #shade 壓暗。
"""
import math

from draw import L, f

SKIN = ["#F5D0AE", "#E2AE82", "#B9825A"]
SKIN_DK = ["#E0B08C", "#C99268", "#9C6A45"]


def person(x, y, top, pants, hair, skin_i=0, facing="front", outfit="tee", hair_style="short",
           inner="#F4F1EA", pose="down", bag=None, glasses=False, shoes="#2A211C", expr=None,
           bob=0.0, feet=((0, 0), (0, 0)), swing=0.0, hands=None, blink=False):
    """feet：左右腳的 (dx, 抬起量)；swing：走路時手臂前後擺；hands：覆寫兩手位置（相對腳底）；bob：上半身位移。"""
    sk, skd = SKIN[skin_i], SKIN_DK[skin_i]
    front = facing == "front"
    g = []
    sh = lambda d: f'<path d="{d}" fill="url(#shade)"></path>'

    # 腿：髖部固定、腳掌依步伐移動
    (lfx, lfl), (rfx, rfl) = feet
    hip = y - 13 + bob
    legs = [((x - 3.1, x - 0.2), (x - 2.7 + lfx, x - 0.7 + lfx), y - 1 - lfl),
            ((x + 0.2, x + 3.1), (x + 0.7 + rfx, x + 2.7 + rfx), y - 1 - rfl)]
    for (h0, h1), (f0, f1), fy in legs:
        d = f"M{f(h0)} {f(hip)} L{f(h1)} {f(hip)} L{f(f1)} {f(fy)} L{f(f0)} {f(fy)} Z"
        g.append(f'<path d="{d}" fill="{pants}"></path>' + sh(d))
    for (sx, fx_, fl) in ((-1.7, lfx, lfl), (1.7, rfx, rfl)):
        ox = (-0.5 if front else 0.4) + fx_
        g.append(f'<ellipse cx="{f(x + sx + ox)}" cy="{f(y - 0.7 - fl)}" rx="1.7" ry="0.9" fill="{shoes}"></ellipse>')
        g.append(f'<ellipse cx="{f(x + sx + ox - 0.5)}" cy="{f(y - 1.1 - fl)}" rx="0.7" ry="0.3" fill="#FFFFFF" opacity="0.25"></ellipse>')

    yb = y + bob  # 上半身
    hy = yb - 28.6
    if front and hair_style == "long":
        g.append(f'<rect x="{f(x - 3.6)}" y="{f(hy - 2.6)}" width="7.6" height="10.4" rx="3" fill="{hair}"></rect>')

    def arm(side, elbow, hand, sleeve_to_hand=True, dark=False):
        s0 = (x + side * 4.6, yb - 22.4)
        g.append(L(s0, elbow, top, 2.5))
        g.append(L(elbow, hand, top if sleeve_to_hand else sk, 2.2))
        if dark:
            g.append(L(s0, elbow, "#1A120C", 2.5, ' opacity="0.22"'))
            g.append(L(elbow, hand, "#1A120C", 2.2, ' opacity="0.18"'))
        g.append(f'<circle cx="{f(hand[0])}" cy="{f(hand[1])}" r="1.05" fill="{sk}"></circle>')

    long_sleeve = outfit != "tee"
    if pose == "counter":  # 手往前搭在櫃台上
        arms = [(-1, (x - 5.6, yb - 17.4), (x - 5.4, yb - 14.2)), (1, (x + 5.4, yb - 17.6), (x + 2.6, yb - 14.6))]
    else:
        arms = [(-1, (x - 5.6 + swing * 0.5, yb - 17.4), (x - 5.4 + swing, yb - 12.6)),
                (1, (x + 5.6 - swing * 0.5, yb - 17.4), (x + 5.4 - swing, yb - 12.6))]
    if hands:
        arms = [(side, e, (x + hands[i][0], y + hands[i][1])) for i, (side, e, _) in enumerate(arms)]
    if not front:
        for side, e, h in arms:
            arm(side, e, h, long_sleeve, dark=side > 0)

    torso = (f"M{f(x - 3.7)} {f(yb - 12.6)} L{f(x - 4.5)} {f(yb - 20.6)} Q{f(x - 5.3)} {f(yb - 23.6)} {f(x - 2.4)} {f(yb - 24)} "
             f"L{f(x + 2.4)} {f(yb - 24)} Q{f(x + 5.3)} {f(yb - 23.6)} {f(x + 4.5)} {f(yb - 20.6)} L{f(x + 3.7)} {f(yb - 12.6)} Z")
    g.append(f'<path d="{torso}" fill="{top}"></path>')
    if front:
        if outfit == "blazer":
            g.append(f'<path d="M{f(x - 1.6)} {f(yb - 24)} L{f(x + 1.6)} {f(yb - 24)} L{f(x)} {f(yb - 17.6)} Z" fill="{inner}"></path>')
            g.append(f'<path d="M{f(x - 1.6)} {f(yb - 24)} L{f(x - 0.2)} {f(yb - 17.6)} L{f(x - 0.9)} {f(yb - 20.4)} Z" fill="#000000" opacity="0.18"></path>')
            g.append(L((x, yb - 17.4), (x - 0.2, yb - 12.8), "#000000", 0.4, ' opacity="0.3"'))
        elif outfit == "hoodie":
            g.append(L((x - 0.9, yb - 23), (x - 1.1, yb - 19.6), "#F4F1EA", 0.4))
            g.append(L((x + 0.9, yb - 23), (x + 1.1, yb - 19.6), "#F4F1EA", 0.4))
            g.append(f'<path d="M{f(x - 2.8)} {f(yb - 16)} L{f(x + 2.8)} {f(yb - 16)} L{f(x + 2.4)} {f(yb - 13.4)} L{f(x - 2.4)} {f(yb - 13.4)} Z" fill="#000000" opacity="0.12"></path>')
        elif outfit == "tee":
            g.append(f'<path d="M{f(x - 1.6)} {f(yb - 24)} Q{f(x)} {f(yb - 22.4)} {f(x + 1.6)} {f(yb - 24)}" fill="none" stroke="#000000" stroke-width="0.4" opacity="0.3"></path>')
        elif outfit == "knit":
            for k in range(3):
                g.append(L((x - 3.4, yb - 19.5 + k * 2.4), (x + 3.4, yb - 19.5 + k * 2.4), "#000000", 0.3, ' opacity="0.08"'))
        if outfit == "apron":
            ap = f"M{f(x - 3.3)} {f(yb - 20.4)} L{f(x + 3.3)} {f(yb - 20.4)} L{f(x + 4.1)} {f(yb - 7.4)} L{f(x - 4.1)} {f(yb - 7.4)} Z"
            g.append(f'<path d="{ap}" fill="#2F5D50"></path>')
            g.append(L((x - 2.7, yb - 20.4), (x - 1.7, yb - 23.8), "#2F5D50", 0.7))
            g.append(L((x + 2.7, yb - 20.4), (x + 1.7, yb - 23.8), "#2F5D50", 0.7))
            g.append(L((x - 4, yb - 15), (x + 4, yb - 15), "#24463C", 0.5))
            g.append(f'<rect x="{f(x - 2.2)}" y="{f(yb - 13.4)}" width="4.4" height="2.4" rx="0.4" fill="none" stroke="#24463C" stroke-width="0.4"></rect>')
            g.append(f'<circle cx="{f(x - 0.4)}" cy="{f(yb - 18.2)}" r="0.75" fill="#F2C14E"></circle>')
            g.append(f'<path d="{ap}" fill="url(#shade)"></path>')
    else:
        if outfit == "hoodie":
            g.append(f'<ellipse cx="{f(x)}" cy="{f(yb - 22.6)}" rx="3.2" ry="1.8" fill="#000000" opacity="0.14"></ellipse>')
        g.append(L((x, yb - 23), (x, yb - 13.6), "#000000", 0.35, ' opacity="0.18"'))
    g.append(f'<path d="{torso}" fill="url(#shade)"></path>')
    g.append(L((x - 3.8, yb - 13.2), (x + 3.8, yb - 13.2), "#000000", 0.5, ' opacity="0.2"'))

    if bag and not front:
        bp = (f"M{f(x - 3.4)} {f(yb - 22.4)} L{f(x + 3.4)} {f(yb - 22.4)} Q{f(x + 4.2)} {f(yb - 15)} {f(x + 3.2)} {f(yb - 13.8)} "
              f"L{f(x - 3.2)} {f(yb - 13.8)} Q{f(x - 4.2)} {f(yb - 15)} {f(x - 3.4)} {f(yb - 22.4)} Z")
        g.append(f'<path d="{bp}" fill="{bag}"></path>')
        g.append(f'<rect x="{f(x - 2.2)}" y="{f(yb - 17.6)}" width="4.4" height="2.6" rx="0.8" fill="#000000" opacity="0.16"></rect>')
        g.append(f'<path d="{bp}" fill="url(#shade)"></path>')

    if front:
        for side, e, h in arms:
            arm(side, e, h, long_sleeve, dark=side > 0)
        if bag:
            g.append(L((x - 3.4, yb - 23.2), (x + 3.2, yb - 14.4), bag, 0.8))

    g.append(f'<rect x="{f(x - 1.1)}" y="{f(yb - 25.8)}" width="2.2" height="2.4" fill="{skd}"></rect>')

    if front:
        g.append(f'<ellipse cx="{f(x + 2.6)}" cy="{f(hy + 0.2)}" rx="0.8" ry="1.1" fill="{skd}"></ellipse>')
        g.append(f'<path d="M{f(x - 3.2)} {f(hy - 0.6)} Q{f(x - 3.2)} {f(hy - 3.6)} {f(x - 0.2)} {f(hy - 3.6)} Q{f(x + 2.8)} {f(hy - 3.6)} {f(x + 2.7)} {f(hy - 0.2)} '
                 f'Q{f(x + 2.5)} {f(hy + 2.6)} {f(x - 0.2)} {f(hy + 3.7)} Q{f(x - 2.4)} {f(hy + 3.4)} {f(x - 3)} {f(hy + 1.4)} Z" fill="{sk}"></path>')
        g.append(f'<path d="M{f(x + 0.9)} {f(hy - 3.2)} Q{f(x + 2.9)} {f(hy - 2.4)} {f(x + 2.7)} {f(hy - 0.2)} Q{f(x + 2.5)} {f(hy + 2.6)} {f(x - 0.2)} {f(hy + 3.7)} '
                 f'Q{f(x + 1.6)} {f(hy + 1.6)} {f(x + 1.5)} {f(hy - 0.4)} Q{f(x + 1.5)} {f(hy - 2.2)} {f(x + 0.9)} {f(hy - 3.2)} Z" fill="{skd}" opacity="0.75"></path>')
        g.append(f'<ellipse cx="{f(x - 0.1)}" cy="{f(hy + 4.3)}" rx="1.5" ry="0.6" fill="#000000" opacity="0.18"></ellipse>')
        face(g, x, hy, expr, blink, hair, skd)
        if glasses:
            for ex in (x - 1.7, x + 0.5):
                g.append(f'<circle cx="{f(ex)}" cy="{f(hy + 0.2)}" r="0.95" fill="none" stroke="#2A2A2A" stroke-width="0.32"></circle>')
            g.append(L((x - 0.75, hy + 0.1), (x - 0.45, hy + 0.1), "#2A2A2A", 0.3))
        if hair_style == "cap":
            g.append(f'<path d="M{f(x - 3.4)} {f(hy - 0.9)} Q{f(x - 3.2)} {f(hy - 4.6)} {f(x + 0.2)} {f(hy - 4.4)} Q{f(x + 3.4)} {f(hy - 4.2)} {f(x + 3.1)} {f(hy - 0.4)} Z" fill="#2F5D50"></path>')
            g.append(f'<path d="M{f(x - 3.4)} {f(hy - 1)} L{f(x - 6)} {f(hy - 0.2)} L{f(x - 3.2)} {f(hy - 0.2)} Z" fill="#24463C"></path>')
            g.append(f'<path d="M{f(x + 2)} {f(hy - 0.6)} Q{f(x + 3.4)} {f(hy + 0.6)} {f(x + 2.6)} {f(hy + 2)} L{f(x + 1.6)} {f(hy + 0.4)} Z" fill="{hair}"></path>')
        else:
            g.append(f'<path d="M{f(x - 3.3)} {f(hy - 0.4)} Q{f(x - 3.6)} {f(hy - 4.6)} {f(x + 0.2)} {f(hy - 4.2)} Q{f(x + 3.8)} {f(hy - 3.8)} {f(x + 3.3)} {f(hy + 1.6)} '
                     f'L{f(x + 1.8)} {f(hy + 0.2)} Q{f(x + 0.4)} {f(hy - 2.2)} {f(x - 2.6)} {f(hy - 1.6)} Z" fill="{hair}"></path>')
            if hair_style == "long":
                g.append(f'<path d="M{f(x + 2.2)} {f(hy - 1)} Q{f(x + 4.2)} {f(hy + 2)} {f(x + 3.6)} {f(hy + 6.4)} L{f(x + 2)} {f(hy + 5.4)} Z" fill="{hair}"></path>')
            if hair_style == "bun":
                g.append(f'<circle cx="{f(x + 1.4)}" cy="{f(hy - 4.6)}" r="1.6" fill="{hair}"></circle>')
            if hair_style == "pony":
                g.append(f'<ellipse cx="{f(x + 3.6)}" cy="{f(hy + 1.6)}" rx="1.1" ry="2.6" fill="{hair}"></ellipse>')
            g.append(f'<ellipse cx="{f(x - 1)}" cy="{f(hy - 3.2)}" rx="1.4" ry="0.5" fill="#FFFFFF" opacity="0.22"></ellipse>')
    else:
        g.append(f'<ellipse cx="{f(x - 2.8)}" cy="{f(hy + 0.3)}" rx="0.8" ry="1.1" fill="{skd}"></ellipse>')
        g.append(f'<ellipse cx="{f(x + 0.2)}" cy="{f(hy)}" rx="3.1" ry="3.5" fill="{sk}"></ellipse>')
        back_h = (f"M{f(x - 2.9)} {f(hy + 1.8)} Q{f(x - 3.6)} {f(hy - 4.4)} {f(x + 0.3)} {f(hy - 4)} Q{f(x + 3.8)} {f(hy - 3.8)} {f(x + 3.3)} {f(hy + 2.6)} "
                  f"Q{f(x + 0.4)} {f(hy + 3.6)} {f(x - 2.9)} {f(hy + 1.8)} Z")
        g.append(f'<path d="{back_h}" fill="{hair}"></path>')
        if hair_style == "long":
            g.append(f'<path d="M{f(x - 3)} {f(hy)} L{f(x + 3.4)} {f(hy)} L{f(x + 3.8)} {f(hy + 7.6)} Q{f(x + 0.4)} {f(hy + 8.6)} {f(x - 3.2)} {f(hy + 7.6)} Z" fill="{hair}"></path>')
        if hair_style == "pony":
            g.append(f'<ellipse cx="{f(x + 0.4)}" cy="{f(hy + 4)}" rx="1.1" ry="2.8" fill="{hair}"></ellipse>')
        if hair_style == "bun":
            g.append(f'<circle cx="{f(x + 0.3)}" cy="{f(hy - 3.6)}" r="1.7" fill="{hair}"></circle>')
        g.append(f'<path d="{back_h}" fill="url(#shade)"></path>')
        g.append(f'<ellipse cx="{f(x - 0.8)}" cy="{f(hy - 2.4)}" rx="1.5" ry="0.6" fill="#FFFFFF" opacity="0.2"></ellipse>')
    return "<g>" + "".join(g) + "</g>"


def face(g, x, hy, expr, blink, hair, skd):
    """五官（3/4 側臉，朝左下）：小而含蓄，跟照片一樣靠陰影帶出立體感。"""
    brow, eye, lip = "#3A2A20", "#2A1C14", "#A8645A"
    if blink:
        for ex, ey in ((x - 1.8, hy + 0.3), (x + 0.4, hy + 0.45)):
            g.append(L((ex - 0.45, ey), (ex + 0.45, ey + 0.05), eye, 0.3))
        lift = 0.25 if expr in ("smile", "laugh") else 0
        brows = [((x - 2.5, hy - 1.2 - lift), (x - 1.1, hy - 1.35 - lift)), ((x - 0.2, hy - 1.3 - lift), (x + 1.0, hy - 1.15 - lift))]
    elif expr == "focus":  # 專心看手上：眼睛半闔往下看
        for ex, ey in ((x - 1.8, hy + 0.45), (x + 0.4, hy + 0.6)):
            g.append(f'<ellipse cx="{f(ex)}" cy="{f(ey + 0.1)}" rx="0.38" ry="0.22" fill="{eye}"></ellipse>')
            g.append(L((ex - 0.5, ey - 0.15), (ex + 0.45, ey - 0.1), eye, 0.28, ' opacity="0.8"'))
        brows = [((x - 2.5, hy - 0.9), (x - 1.1, hy - 0.8)), ((x - 0.2, hy - 0.75), (x + 1.0, hy - 0.85))]
    else:
        squint = 0.36 if expr == "laugh" else 0.48
        for ex, ey in ((x - 1.8, hy + 0.1), (x + 0.4, hy + 0.25)):
            g.append(f'<ellipse cx="{f(ex)}" cy="{f(ey)}" rx="0.36" ry="{squint}" fill="{eye}"></ellipse>')
            g.append(L((ex - 0.5, ey - squint - 0.05), (ex + 0.45, ey - squint), eye, 0.24, ' opacity="0.7"'))
            if expr == "laugh":  # 笑的時候下眼瞼微微推起
                g.append(f'<path d="M{f(ex - 0.45)} {f(ey + 0.55)} Q{f(ex)} {f(ey + 0.3)} {f(ex + 0.45)} {f(ey + 0.55)}" fill="none" stroke="{skd}" stroke-width="0.3"></path>')
        lift = 0.25 if expr in ("smile", "laugh") else 0
        brows = [((x - 2.5, hy - 1.2 - lift), (x - 1.1, hy - 1.35 - lift)), ((x - 0.2, hy - 1.3 - lift), (x + 1.0, hy - 1.15 - lift))]
    for a_, b_ in brows:
        g.append(L(a_, b_, brow, 0.3, ' opacity="0.85"'))
    g.append(f'<path d="M{f(x - 0.6)} {f(hy + 0.6)} Q{f(x - 1.3)} {f(hy + 1.5)} {f(x - 0.6)} {f(hy + 1.7)}" fill="none" stroke="{skd}" stroke-width="0.35"></path>')
    g.append(f'<ellipse cx="{f(x - 0.6)}" cy="{f(hy + 1.85)}" rx="0.45" ry="0.18" fill="#000000" opacity="0.12"></ellipse>')
    if expr == "laugh":
        g.append(f'<path d="M{f(x - 1.75)} {f(hy + 2.35)} Q{f(x - 0.85)} {f(hy + 3.35)} {f(x + 0.05)} {f(hy + 2.35)} Z" fill="#7A3A32"></path>')
        g.append(f'<path d="M{f(x - 1.55)} {f(hy + 2.4)} L{f(x - 0.1)} {f(hy + 2.4)} L{f(x - 0.25)} {f(hy + 2.7)} L{f(x - 1.4)} {f(hy + 2.7)} Z" fill="#F4EEE6"></path>')
    elif expr == "smile":
        g.append(f'<path d="M{f(x - 1.65)} {f(hy + 2.3)} Q{f(x - 0.85)} {f(hy + 2.85)} {f(x - 0.05)} {f(hy + 2.25)}" fill="none" stroke="{lip}" stroke-width="0.38" stroke-linecap="round"></path>')
    else:
        g.append(f'<path d="M{f(x - 1.4)} {f(hy + 2.45)} Q{f(x - 0.85)} {f(hy + 2.6)} {f(x - 0.3)} {f(hy + 2.4)}" fill="none" stroke="{lip}" stroke-width="0.36" stroke-linecap="round"></path>')
    g.append(f'<ellipse cx="{f(x - 0.85)}" cy="{f(hy + 3.05)}" rx="0.5" ry="0.16" fill="#FFFFFF" opacity="0.12"></ellipse>')


# ---------------------------------------------------------------- 造型表

# 客人 12 種造型（internal/ui/iso.go 的 customerLooks 要一致）。
CUSTOMERS = [
    dict(top="#2F4A6E", pants="#3A3F4B", hair="#4A3424", skin_i=0, outfit="blazer", hair_style="long", bag="#8A5A34"),
    dict(top="#B5603E", pants="#3A3F4B", hair="#C9A05A", skin_i=0, outfit="tee", hair_style="short", shoes="#F2EFE8"),
    dict(top="#6E7A45", pants="#2F3540", hair="#2E1F16", skin_i=2, outfit="hoodie", hair_style="short", bag="#2A211C"),
    dict(top="#7D8794", pants="#4A3A30", hair="#5A3820", skin_i=1, outfit="blazer", hair_style="pony"),
    dict(top="#C99A3A", pants="#5B4A3A", hair="#2E1F16", skin_i=1, outfit="knit", hair_style="short", glasses=True),
    dict(top="#E2D5BE", pants="#6B5444", hair="#2E1F16", skin_i=2, outfit="knit", hair_style="bun"),
    dict(top="#4F6E8E", pants="#2F3540", hair="#7A5030", skin_i=0, outfit="hoodie", hair_style="short", shoes="#F2EFE8"),
    dict(top="#2E2E33", pants="#4A4A52", hair="#1E1612", skin_i=0, outfit="tee", hair_style="long", bag="#B5603E"),
    dict(top="#7A2E3A", pants="#2F3540", hair="#4A3424", skin_i=1, outfit="blazer", hair_style="bun", glasses=True, inner="#F2E6D8"),
    dict(top="#F2EEE6", pants="#3F4D63", hair="#5A3820", skin_i=1, outfit="tee", hair_style="short"),
    dict(top="#2F7A78", pants="#3A3F4B", hair="#C9A05A", skin_i=0, outfit="knit", hair_style="pony"),
    dict(top="#B88A5A", pants="#4A3A30", hair="#8A8A90", skin_i=0, outfit="blazer", hair_style="short", glasses=True),
]

# 咖啡師 5 位：髮型、膚色、待機表情各不同（工作時都是專心的表情）。
BARISTAS = [
    dict(hair="#2E1F16", skin_i=0, hair_style="short", idle="smile"),
    dict(hair="#8A5A2E", skin_i=2, hair_style="bun", idle="smile", glasses=True),
    dict(hair="#55555F", skin_i=1, hair_style="cap", idle="laugh"),
    dict(hair="#5A3820", skin_i=0, hair_style="pony", idle="smile"),
    dict(hair="#C9A05A", skin_i=1, hair_style="long", idle="laugh"),
]

STAND_FRAMES = 2
WALK_FRAMES = 4
IDLE_FRAMES = 4
WORK_FRAMES = 4
BLINK_FRAME = 3


def walk_anim(k):
    s = math.sin(2 * math.pi * k / WALK_FRAMES + math.pi / 4)
    return dict(feet=((s * 1.5, max(0, s) * 0.9), (-s * 1.5, max(0, -s) * 0.9)), swing=-s * 1.3, bob=-abs(s) * 0.5)


def customer_frame(look, facing, walk, k):
    d = dict(CUSTOMERS[look])
    anim = walk_anim(k) if walk else dict(bob=[0, -0.35][k])
    return person(0, 0, facing=facing, **d, **anim)


def barista_frame(kind, work, k):
    b = BARISTAS[kind]
    common = dict(top="#F3E5C8", pants="#3A2E28", hair=b["hair"], skin_i=b["skin_i"], facing="front", outfit="apron",
                  hair_style=b["hair_style"], pose="counter", glasses=b.get("glasses", False))
    if work:
        hands = [(-5.4, -14.2 + [0, -1.2, -0.4, 0.6][k]), (2.6 + [0, 1, 1.6, 0.6][k], -14.6 + [0, -0.6, 0, 0.4][k])]
        return person(0, 0, expr="focus", hands=hands, bob=[0, -0.2, -0.3, -0.1][k], **common)
    return person(0, 0, expr=b["idle"], bob=[0, -0.3, -0.4, -0.2][k], blink=k == BLINK_FRAME, **common)
