"""店面素材：背景、前櫃台、吊燈、咖啡機與裝飾。每個函式回傳一個 Canvas。

版面常數要和 internal/ui/iso.go 一致（工作站、櫃台、吊燈的位置）。
"""
import math
import random

from draw import CX, CY, SW, SH, P, Canvas, L, f, pts, face_u, face_v, S5

# 工作站：咖啡機左緣 u、寬度；咖啡師腳底 (u + MACH_DU/2, BARISTA_V)
STATION_U0, STATION_DU = 14.0, 13.6
MACH_DU, MACH_DV, MACH_V, MACH_Z, MACH_H = 10.4, 6.0, 1.5, 16.2, 11.6
BAR = (12, 0, 72, 9, 15)          # 後吧台 u, v, du, dv, h
COUNTER = (8, 22, 76, 7, 15)      # 前櫃台
COUNTER_TOP = 16.4
LAMP_US = (36.5, 50.1, 63.7, 77.3)
LAMP_V, LAMP_Z = 25.5, 56.0
MENU_U, MENU_Z = 34.0, 47.0       # 菜單板左上角（右牆上）
MENU_W, MENU_H = 67.0, 15.0
DOOR_V0, DOOR_V1, DOOR_H = 62.0, 72.0, 26.0  # 左牆的玻璃門（客人進出），要和 iso.go 的 doorV 一致
ABOARD_UV = (3, 29)                            # A 字板：前櫃台左端旁邊，不擋門與排隊


BG_TOP = 32  # 背景往上多畫 32，延伸到金額卡片後面（狀態列）


def station_u(i):
    return STATION_U0 + STATION_DU * i


# ---------------------------------------------------------------- 背景（不透明，整個場景）

CITY_COLS = ["#B79A84", "#C9B39A", "#D4B48C", "#B5806A", "#A39A9A", "#DCC6A6", "#A8A08A"]


def city(c, clip, x0, x1, base_fn, seed):
    r = random.Random(seed)
    g = [f'<g clip-path="url(#{clip})" filter="url(#haze)">']
    x = x0
    while x < x1:
        w = r.uniform(10, 22)
        top = r.uniform(-30, 20)
        g.append(f'<rect x="{f(x)}" y="{f(top)}" width="{f(w)}" height="{f(base_fn(x) - top + 4)}" fill="{r.choice(CITY_COLS)}" opacity="0.55"></rect>')
        x += w + r.uniform(-3, 2)
    x = x0 - 6
    while x < x1:
        w = r.uniform(16, 30)
        top = r.uniform(-8, 34)
        col = r.choice(CITY_COLS)
        bot = base_fn(x + w / 2) + 6
        g.append(f'<rect x="{f(x)}" y="{f(top)}" width="{f(w)}" height="{f(bot - top)}" fill="{col}"></rect>')
        g.append(f'<rect x="{f(x + w - 4)}" y="{f(top)}" width="4" height="{f(bot - top)}" fill="#7F6E5C" opacity="0.22"></rect>')
        for wy in range(int(top) + 3, int(bot), 4):
            g.append(f'<rect x="{f(x + 2)}" y="{wy}" width="{f(w - 6)}" height="1.4" fill="#FFE6B8" opacity="0.6"></rect>')
        x += w + r.uniform(4, 12)
    for _ in range(6):
        tx = r.uniform(x0, x1)
        ty = base_fn(tx) - r.uniform(2, 6)
        g.append(f'<ellipse cx="{f(tx)}" cy="{f(ty)}" rx="4" ry="3.2" fill="#9AA478" opacity="0.8"></ellipse>')
    g.append('</g>')
    c.out.extend(g)


def plant(c, u, v, h=30):
    px, py = P(u, v)
    c.shadow(px + 2, py + 0.5, 6, 2.4, 0.22)
    c.add(f'<path d="M{f(px - 5)} {f(py - 9)} L{f(px + 5)} {f(py - 9)} L{f(px + 3.8)} {f(py - 0.5)} Q{f(px)} {f(py + 1.3)} {f(px - 3.8)} {f(py - 0.5)} Z" fill="#F2F2EE"></path>')
    c.add(f'<path d="M{f(px + 1.2)} {f(py - 9)} L{f(px + 5)} {f(py - 9)} L{f(px + 3.8)} {f(py - 0.5)} Q{f(px + 2.5)} {f(py + 0.5)} {f(px + 0.8)} {f(py + 0.7)} Z" fill="#CFCFC8"></path>')
    c.add(f'<ellipse cx="{f(px)}" cy="{f(py - 9)}" rx="5" ry="2" fill="#FAFAF7"></ellipse>')
    c.add(f'<ellipse cx="{f(px)}" cy="{f(py - 9)}" rx="4.1" ry="1.5" fill="#4A3424"></ellipse>')
    c.add(f'<path d="M{f(px - 0.5)} {f(py - 9)} Q{f(px - 1.4)} {f(py - h * 0.6)} {f(px + 0.4)} {f(py - h)}" stroke="#6E7A45" stroke-width="1.6" fill="none"></path>')
    tx, ty = px + 0.4, py - h
    for i in range(14):
        ang = -170 + i * (160 / 13) + random.Random(i).uniform(-6, 6)
        ln = 10 + (i % 3) * 2
        col = ["#3E7A3C", "#5FA85A", "#4C9448", "#2F6A36"][i % 4]
        cx_ = tx + math.cos(math.radians(ang)) * ln / 2
        cy_ = ty + math.sin(math.radians(ang)) * ln / 2 + 3
        c.add(f'<ellipse cx="{f(cx_)}" cy="{f(cy_)}" rx="{f(ln / 2)}" ry="1.3" fill="{col}" transform="rotate({f(ang)} {f(cx_)} {f(cy_)})"></ellipse>')


FAB = ("#A39A90", "#8C8379", "#776E65")
FAB_LT = ("#B0A79D", "#978E84", "#82796F")
OAK = ("#8A6244", "#6E4C34", "#5A3D2A")


def armchair(c, u, v, face):
    c.floor_shadow(u, v, 8, 8, 1.6, 0.24)
    for du, dv in ((0.6, 0.6), (0.6, 7.4), (7.4, 0.6), (7.4, 7.4)):
        c.line(P(u + du, v + dv, 0), P(u + du, v + dv, 3.4), OAK[2], 1)
    c.box(u, v, 8, 8, 1, 3.2, *OAK)
    if face == "back":
        arm_far, arm_near = (u, v + 0.8, 1, 7.2), (u + 7, v + 0.8, 1, 7.2)
        c.tilted(u + 1, u + 7, v + 0.2, v + 2.4, 4.2, 13.6, "v", 1.4, *FAB_LT)
        seat = (u + 1, v + 2.2, 6, 5.6)
    else:
        arm_far, arm_near = (u + 0.8, v, 7.2, 1), (u + 0.8, v + 7, 7.2, 1)
        c.tilted(u + 0.2, u + 2.4, v + 1, v + 7, 4.2, 13.6, "u", 1.4, *FAB_LT)
        seat = (u + 2.2, v + 1, 5.6, 6)

    def wood_arm(a):
        uu, vv, du_, dv_ = a
        for (pu, pv) in ((uu + du_ - 0.5, vv + dv_ - 0.5), (uu + 0.5, vv + 0.5)):
            c.line(P(pu, pv, 4.2), P(pu, pv, 8.6), OAK[1], 0.9)
        c.box(uu, vv, du_, dv_, 0.9, 8.6, *OAK)

    wood_arm(arm_far)
    su, sv, sdu, sdv = seat
    c.box(su, sv, sdu, sdv, 2.6, 4.2, *FAB)
    c.line(P(su, sv + sdv, 6.8), P(su + sdu, sv + sdv, 6.8), "#C4BCB2", 0.6)
    c.line(P(su + sdu, sv, 6.8), P(su + sdu, sv + sdv, 6.8), "#B3AAA0", 0.5)
    wood_arm(arm_near)


def side_table(c, u, v):
    tx, ty = P(u, v)
    c.shadow(tx + 2, ty + 0.5, 8, 3.2, 0.22)
    c.add(f'<rect x="{f(tx - 0.8)}" y="{f(ty - 9)}" width="1.6" height="9" fill="#4A3424"></rect>')
    c.add(f'<ellipse cx="{f(tx)}" cy="{f(ty)}" rx="4" ry="1.6" fill="#4A3424"></ellipse>')
    c.add(f'<ellipse cx="{f(tx)}" cy="{f(ty - 9)}" rx="8.4" ry="4.2" fill="#5A3B28"></ellipse>')
    c.add(f'<ellipse cx="{f(tx)}" cy="{f(ty - 10)}" rx="8.4" ry="4.2" fill="#7A5234"></ellipse>')
    c.add(f'<rect x="{f(tx - 5)}" y="{f(ty - 12.4)}" width="6" height="3.4" rx="0.4" fill="#F3E5C8" transform="rotate(18 {f(tx - 2)} {f(ty - 10.7)})"></rect>')
    c.add(f'<rect x="{f(tx - 4.4)}" y="{f(ty - 12)}" width="4" height="0.8" fill="#E0604F" transform="rotate(18 {f(tx - 2)} {f(ty - 10.7)})"></rect>')
    c.cup(tx + 3.4, ty - 10.4, 0.9)


def door(c):
    """左牆的玻璃門：深木框、玻璃、踢腳板、推把與 OPEN 牌。"""
    w = (DOOR_V1 - DOOR_V0) * S5
    h = DOOR_H
    c.add(f'<g transform="{face_v(0, DOOR_V0, DOOR_H)}">'
          # 門框（蓋掉後面的直框與橫框）
          f'<rect x="-1.6" y="-2.4" width="{f(w + 3.2)}" height="{f(h + 2.4)}" fill="#4A3020"></rect>'
          # 玻璃：看得到窗外，稍微暖一點、亮一點
          f'<rect x="1.4" y="1.2" width="{f(w - 2.8)}" height="{f(h - 6.4)}" fill="#FFF1DC" opacity="0.18"></rect>'
          f'<rect x="1.4" y="1.2" width="{f(w - 2.8)}" height="{f(h - 6.4)}" fill="url(#sky)" opacity="0.55"></rect>'
          f'<polygon points="3,{f(h - 6)} 7,{f(h - 6)} {f(w * 0.55)},1.2 {f(w * 0.55 - 4)},1.2" fill="#FFFFFF" opacity="0.2"></polygon>'
          # 踢腳板與門縫
          f'<rect x="1.4" y="{f(h - 5.2)}" width="{f(w - 2.8)}" height="5.2" fill="#6B4A30"></rect>'
          f'<line x1="{f(w / 2)}" y1="0" x2="{f(w / 2)}" y2="{f(h)}" stroke="#2E1E14" stroke-width="0.7"></line>'
          # 推把
          f'<rect x="{f(w / 2 - 2.6)}" y="{f(h * 0.38)}" width="0.9" height="7" rx="0.45" fill="#D9AE52"></rect>'
          f'<rect x="{f(w / 2 + 1.7)}" y="{f(h * 0.38)}" width="0.9" height="7" rx="0.45" fill="#D9AE52"></rect>'
          # OPEN 牌
          f'<line x1="{f(w / 2 - 3)}" y1="5.6" x2="{f(w / 2)}" y2="3.4" stroke="#3A2A20" stroke-width="0.3"></line>'
          f'<line x1="{f(w / 2 + 3)}" y1="5.6" x2="{f(w / 2)}" y2="3.4" stroke="#3A2A20" stroke-width="0.3"></line>'
          f'<rect x="{f(w / 2 - 5)}" y="5.6" width="10" height="4.2" rx="0.8" fill="#2F6A4A" stroke="#F3E5C8" stroke-width="0.3"></rect>'
          f'<text x="{f(w / 2)}" y="8.9" text-anchor="middle" font-size="3.1" font-weight="700" fill="#F3E5C8" '
          'font-family="Helvetica Neue, Arial, sans-serif">OPEN</text>'
          '</g>')
    # 門楣上的小雨遮
    a, b = P(0, DOOR_V0 - 1.5, DOOR_H + 1), P(0, DOOR_V1 + 1.5, DOOR_H + 1)
    c.poly([a, b, P(3.4, DOOR_V1 + 1.5, DOOR_H - 1), P(3.4, DOOR_V0 - 1.5, DOOR_H - 1)], "#2F6A4A")
    c.add(L(P(3.4, DOOR_V0 - 1.5, DOOR_H - 1), P(3.4, DOOR_V1 + 1.5, DOOR_H - 1), "#F3E5C8", 0.6))


def background():
    """不透明的店面背景：玻璃牆與城市、木牆板、地板、後吧台、冷藏櫃、盆栽、等候區。"""
    c = Canvas()
    L_end = P(0, 76)                  # 左牆底線到畫面左緣
    R_end = P(88, 0)                  # 右牆底線到畫面右緣
    left_wall = [P(0, 0), L_end, (L_end[0], -BG_TOP - 2), (CX, -BG_TOP - 2)]
    right_wall = [P(0, 0), R_end, (R_end[0], -BG_TOP - 2), (CX, -BG_TOP - 2)]
    floor = [P(0, 0), L_end, (-2, SH + 2), (SW + 2, SH + 2), R_end]
    c.add(f'<defs><clipPath id="cwL"><polygon points="{pts(*left_wall)}"></polygon></clipPath>'
          f'<clipPath id="cwR"><polygon points="{pts(*right_wall)}"></polygon></clipPath></defs>')

    # 玻璃牆與窗外城市
    c.poly(left_wall, "url(#sky)")
    c.poly(right_wall, "url(#sky)")
    city(c, "cwL", -4, CX + 2, lambda x: CY + (CX - x) / 2, 3)
    city(c, "cwR", CX - 2, SW + 4, lambda x: CY + (x - CX) / 2, 11)
    c.add(f'<polygon points="{pts(*left_wall)}" fill="#FFF1DC" opacity="0.14"></polygon>')
    # 右牆下半部是木牆板（吧台後方），上半部仍是玻璃
    panel = [P(0, 0), P(88, 0), P(88, 0, 46), P(0, 0, 46)]
    c.poly(panel, "url(#panel)")
    c.add(L(P(0, 0, 46), P(88, 0, 46), "#5A3A22", 1.4))
    c.add(L(P(0, 0, 45.2), P(88, 0, 45.2), "#C08A58", 0.5))
    for k in range(0, 77, 12):  # 左牆直框
        c.add(L(P(0, k), P(0, k, 140), "#FBF3E6", 1.6))
    for k in range(12, 89, 12):  # 右牆上半部直框
        c.add(L(P(k, 0, 46), P(k, 0, 140), "#FBF3E6", 1.6))
    c.add(f'<polyline points="{pts(P(0, 76, 5), P(0, 0, 5))}" fill="none" stroke="#FBF3E6" stroke-width="2.2"></polyline>')
    c.add(f'<polyline points="{pts(P(0, 76, 44), P(0, 0, 44))}" fill="none" stroke="#FBF3E6" stroke-width="1.2"></polyline>')
    c.add(L(P(0, 0), P(0, 0, 140), "#FFF8EE", 2.6))
    for (k0, k1) in ((6, 14), (40, 46), (62, 68)):
        c.poly([P(0, k0, 10), P(0, k0 + 4, 10), P(0, k1 + 4, 60), P(0, k1, 60)], "#FFFFFF", ' opacity="0.16"')
    door(c)

    # 地板
    c.poly(floor, "url(#planks)")
    c.poly(floor, "url(#floorLight)")
    c.add(f'<polyline points="{pts(P(0, 76), P(0, 0), P(88, 0))}" fill="none" stroke="#5A3E26" stroke-width="2.4" opacity="0.35" filter="url(#soft)"></polyline>')
    for k in (10, 34, 58):
        c.poly([P(3, k), P(3, k + 9), P(24, k + 9), P(24, k)], "#FFD999", ' opacity="0.28" filter="url(#soft)"')
    # 門口地墊
    c.poly([P(0.6, DOOR_V0 + 0.8), P(0.6, DOOR_V1 - 0.8), P(6, DOOR_V1 - 0.8), P(6, DOOR_V0 + 0.8)], "#5A3A2A")
    c.poly([P(1.2, DOOR_V0 + 1.5), P(1.2, DOOR_V1 - 1.5), P(5.4, DOOR_V1 - 1.5), P(5.4, DOOR_V0 + 1.5)], "none",
           ' stroke="#8A5E40" stroke-width="0.5"')

    # 右牆上的菜單板
    c.add(f'<g transform="{face_u(MENU_U, 0, MENU_Z)}">'
          f'<rect x="0" y="0" width="{f(MENU_W)}" height="{f(MENU_H)}" rx="1.5" fill="#24201D"></rect>'
          f'<rect x="1.2" y="1.2" width="{f(MENU_W - 2.4)}" height="{f(MENU_H - 2.4)}" rx="1" fill="none" stroke="#5E4A3A" stroke-width="0.6"></rect>'
          f'<text x="{f(MENU_W / 2)}" y="6.2" text-anchor="middle" font-size="4.6" font-weight="700" fill="#F3E5C8" '
          'font-family="Helvetica Neue, Arial, sans-serif" letter-spacing="0.6">TINY TAKEOUT</text>'
          + "".join(f'<rect x="{f(6 + i * 10.5)}" y="9" width="7" height="1.1" rx="0.5" fill="#BFA98A" opacity="0.8"></rect>'
                    f'<circle cx="{f(9.5 + i * 10.5)}" cy="11.6" r="0.8" fill="{col}"></circle>'
                    for i, col in enumerate(["#6B4226", "#C89B6A", "#E6D2B0", "#D48A3A", "#8A4A2A", "#D05A7A"]))
          + '</g>')

    # 左牆冷藏櫃
    c.floor_shadow(0, 40, 6, 12)
    c.box(0, 40, 6, 12, 26, 0, "#F1E8DA", "#D8CBB8", "#C3B39C")
    gx = [P(6, 41, 3), P(6, 51, 3), P(6, 51, 23), P(6, 41, 23)]
    c.poly(gx, "#2E3A44")
    for row, z in enumerate((6, 12, 18)):
        for k in range(4):
            bx, by = P(6, 42.4 + k * 2.2, z)
            col = ["#E0604F", "#F2C14E", "#6DBE6A", "#F3E5C8", "#C89B6A"][(k + row) % 5]
            c.add(f'<rect x="{f(bx - 1.6)}" y="{f(by - 4)}" width="1.6" height="4" rx="0.5" fill="{col}"></rect>')
    c.poly(gx, "#BFE3F2", ' opacity="0.22"')
    c.poly([P(6, 41, 23), P(6, 43.5, 23), P(6, 48.5, 3), P(6, 46, 3)], "#FFFFFF", ' opacity="0.18"')
    c.add(L(P(6, 40.6, 20), P(6, 40.6, 8), "#8F98A6", 0.6))

    # 牆角的盆栽
    plant(c, 3, 10, 26)

    # 後吧台（靠右牆）
    bu, bv, bdu, bdv, bh = BAR
    c.floor_shadow(bu, bv, bdu, bdv)
    c.box(bu, bv, bdu, bdv, bh, 0, "#EDE6DA", "#3F5E52", "#2F4A40")
    c.box(bu, bv, bdu, bdv, 1.2, bh, "#F3E3C6", "#D4BE9C", "#BFA784")
    for u in range(int(bu) + 6, int(bu + bdu), 9):
        c.add(L(P(u, bv + bdv, 2), P(u, bv + bdv, 13), "#2A4238", 0.6))
        c.add(L(P(u - 4.5, bv + bdv, 12.4), P(u - 1.5, bv + bdv, 12.4), "#C9CED6", 0.6))
    for k in range(4):  # 杯塔
        cx_, cy_ = P(81, 3.4, 16.2 + k * 2.2)
        c.add(f'<rect x="{f(cx_ - 1.8)}" y="{f(cy_ - 2.4)}" width="3.6" height="2.4" rx="0.4" fill="#F7F2E8" stroke="#D9CFBF" stroke-width="0.3"></rect>')

    # 前櫃台在地上的影子（櫃台本體另外畫，才能蓋住咖啡師）
    cu, cv, cdu, cdv, ch = COUNTER
    c.floor_shadow(cu, cv, cdu, cdv, 1.6, 0.22)

    # 等候區：兩張扶手椅與小圓桌
    armchair(c, 90, 28, "back")
    side_table(c, 95, 44)
    armchair(c, 80, 52, "left")

    # 整體暖色光（multiply）
    c.add(f'<rect x="0" y="{-BG_TOP}" width="{SW}" height="{SH + BG_TOP}" fill="url(#warmbg)" style="mix-blend-mode: multiply"></rect>')
    return c


# ---------------------------------------------------------------- 前櫃台（蓋在咖啡師前面）

def counter():
    c = Canvas()
    c.add('<g filter="url(#warm)">')
    cu, cv, cdu, cdv, ch = COUNTER
    c.box(cu, cv, cdu, cdv, ch, 0, "#5A3B28", "#8B5E3C", "#6E4A30")
    for u in range(int(cu) + 3, int(cu + cdu), 3):
        c.add(L(P(u, cv + cdv, 2), P(u, cv + cdv, 14), "#7A5234", 0.7))
    c.poly([P(cu, cv + cdv, 0), P(cu + cdu, cv + cdv, 0), P(cu + cdu, cv + cdv, 1.8), P(cu, cv + cdv, 1.8)], "#3A2418")
    c.poly([P(cu + cdu, cv, 0), P(cu + cdu, cv + cdv, 0), P(cu + cdu, cv + cdv, 1.8), P(cu + cdu, cv, 1.8)], "#2E1C12")
    c.box(cu - 0.5, cv - 0.5, cdu + 1, cdv + 1, 1.4, ch, "#4A2F20", "#3A2418", "#2E1C12")
    c.add(L(P(cu - 0.5, cv + cdv + 0.5, COUNTER_TOP), P(cu + cdu + 0.5, cv + cdv + 0.5, COUNTER_TOP), "#7A5234", 0.6))
    # 小費罐
    jx, jy = P(30, 25.5, COUNTER_TOP)
    c.add(f'<rect x="{f(jx - 1.8)}" y="{f(jy - 4.6)}" width="3.6" height="4.6" rx="0.8" fill="#DDF0F6" opacity="0.55" stroke="#FFFFFF" stroke-width="0.3"></rect>')
    c.add(f'<rect x="{f(jx - 1.4)}" y="{f(jy - 1.8)}" width="2.8" height="1.6" rx="0.4" fill="#F2C14E"></rect>')
    # 取餐處的杯子
    for k in range(2):
        cx_, cy_ = P(44 + k * 4, 25, COUNTER_TOP)
        c.cup(cx_, cy_)
    c.add('</g>')
    return c


def counter_region():
    cu, cv, cdu, cdv, ch = COUNTER
    x0 = P(cu - 0.5, cv + cdv + 0.5)[0] - 2
    x1 = P(cu + cdu + 0.5, cv - 0.5)[0] + 2
    y0 = P(cu - 0.5, cv - 0.5, COUNTER_TOP + 8)[1] - 2
    y1 = P(cu + cdu + 0.5, cv + cdv + 0.5)[1] + 2
    return (x0, y0, x1 - x0, y1 - y0)


# ---------------------------------------------------------------- 吊燈

def lamps(chandelier=False):
    c = Canvas()
    c.add('<g filter="url(#warm)">')
    for lu in LAMP_US:
        top_, bot_ = P(lu, LAMP_V, 140), P(lu, LAMP_V, LAMP_Z)
        bx, by = bot_
        if chandelier:
            brass, brass_dk = "#D9AE52", "#B08A3A"
            c.add(L(top_, (bx, by - 2), brass_dk, 0.5))
            c.add(f'<ellipse cx="{f(bx)}" cy="{f(by + 3)}" rx="6" ry="1.6" fill="{brass}"></ellipse>')
            c.add(f'<path d="M{f(bx - 2)} {f(by - 2)} L{f(bx + 2)} {f(by - 2)} L{f(bx + 1)} {f(by + 3)} L{f(bx - 1)} {f(by + 3)} Z" fill="{brass_dk}"></path>')
            for dx in (-5, -1.7, 1.7, 5):
                c.add(f'<rect x="{f(bx + dx - 0.6)}" y="{f(by - 0.4)}" width="1.2" height="3" fill="#F3E5C8"></rect>')
                c.add(f'<ellipse cx="{f(bx + dx)}" cy="{f(by - 1)}" rx="0.7" ry="1.1" fill="#FFE7A8"></ellipse>')
            c.add(f'<circle cx="{f(bx)}" cy="{f(by + 5)}" r="1" fill="{brass}"></circle>')
        else:
            c.add(L(top_, bot_, "#3A2A1E", 0.45))
            c.add(f'<path d="M{f(bx - 4.2)} {f(by + 4.4)} Q{f(bx - 3.6)} {f(by - 0.4)} {f(bx)} {f(by - 0.6)} Q{f(bx + 3.6)} {f(by - 0.4)} {f(bx + 4.2)} {f(by + 4.4)} Z" fill="#C8873A"></path>')
            c.add(f'<path d="M{f(bx + 0.8)} {f(by - 0.5)} Q{f(bx + 3.6)} {f(by - 0.4)} {f(bx + 4.2)} {f(by + 4.4)} L{f(bx + 2)} {f(by + 4.4)} Z" fill="#000000" opacity="0.2"></path>')
            c.add(f'<ellipse cx="{f(bx)}" cy="{f(by + 4.5)}" rx="4.2" ry="1.3" fill="#FFE7A8"></ellipse>')
            c.add(f'<circle cx="{f(bx)}" cy="{f(by + 4.8)}" r="1.3" fill="#FFF6D8"></circle>')
    c.add('</g>')
    return c


def lamps_region():
    xs = [P(u, LAMP_V)[0] for u in LAMP_US]
    y1 = P(LAMP_US[-1], LAMP_V, LAMP_Z)[1] + 8
    return (min(xs) - 8, 0, max(xs) - min(xs) + 16, y1)


# ---------------------------------------------------------------- 咖啡機（4 個等級，畫在第 0 站）

MACHINE_TIERS = [
    # 機身頂/左/右、外框、飾條
    dict(body=("#C9CCD0", "#AEB2B8", "#8D9299"), stroke="#6A6F76", accent="#3A3D44"),     # Lv 0+：基本款
    dict(body=("#DDE2E8", "#C3CAD3", "#9AA3AF"), stroke="#6F7884", accent="#2F5D50"),     # Lv 10+：不鏽鋼
    dict(body=("#E2A774", "#C98A52", "#A66C3A"), stroke="#7A4A26", accent="#2A1C14"),     # Lv 30+：紅銅
    dict(body=("#F2D27A", "#E0B44C", "#B88A2E"), stroke="#8A6418", accent="#2A1C14"),     # 滿級：金色
]


def machine(tier):
    t = MACHINE_TIERS[tier]
    c = Canvas()
    c.add('<g filter="url(#warm)">')
    u, v, du, dv, z0, h = STATION_U0, MACH_V, MACH_DU, MACH_DV, MACH_Z, MACH_H
    c.box(u, v, du, dv, h, z0, *t["body"], stroke=t["stroke"])
    for k in range(4):
        c.add(L(P(u + du, v + 1.2, z0 + 3 + k * 1.6), P(u + du, v + 4.4, z0 + 3 + k * 1.6), t["stroke"], 0.5))
    W_ = du * S5
    g1, g2 = W_ * 0.34, W_ * 0.68
    c.add(f'<g transform="{face_u(u, v + dv, z0 + h)}">'
          f'<rect x="0" y="0" width="{f(W_)}" height="2.4" fill="{t["accent"]}"></rect>'
          f'<rect x="{f(W_ / 2 - 3)}" y="0.7" width="6" height="1" rx="0.5" fill="#FFFFFF" opacity="0.6"></rect>'
          + "".join(f'<circle cx="{f(gx_)}" cy="4.6" r="1.5" fill="#FBFBFA" stroke="#4A4F57" stroke-width="0.45"></circle>'
                    f'<line x1="{f(gx_)}" y1="4.6" x2="{f(gx_ + 0.9)}" y2="3.8" stroke="#C0392B" stroke-width="0.35"></line>'
                    for gx_ in (3, W_ - 3))
          + "".join(f'<rect x="{f(gx_ - 2.1)}" y="5.4" width="4.2" height="1.8" rx="0.6" fill="#3A3D44"></rect>'
                    f'<rect x="{f(gx_ - 1.5)}" y="7.2" width="3" height="0.9" rx="0.3" fill="#23252A"></rect>'
                    for gx_ in (g1, g2))
          + f'<rect x="1.4" y="8.6" width="{f(W_ - 2.8)}" height="{f(h - 8.6)}" fill="#3A3D44"></rect>'
          + "".join(f'<line x1="{f(2 + k * 1.4)}" y1="{f(h - 0.8)}" x2="{f(2 + k * 1.4)}" y2="{f(h - 0.1)}" stroke="#6F7884" stroke-width="0.35"></line>'
                    for k in range(int((W_ - 4) / 1.4)))
          + '</g>')
    for fr in (0.34, 0.68):
        c.add(L(P(u + du * fr, v + dv, z0 + h - 8.6), P(u + du * fr - 0.3, v + dv + 1.9, z0 + h - 9.1), "#1E1E22", 1))
    c.add(L(P(u + du - 0.6, v + dv, z0 + h - 4), P(u + du - 0.2, v + dv + 1.4, z0 + 1.4), "#8F98A6", 0.6))
    rail = [P(u + 0.8, v + 0.8, z0 + h + 1.2), P(u + du - 0.8, v + 0.8, z0 + h + 1.2), P(u + du - 0.8, v + dv - 0.8, z0 + h + 1.2), P(u + 0.8, v + dv - 0.8, z0 + h + 1.2)]
    c.add(f'<polygon points="{pts(*rail)}" fill="none" stroke="#B0B8C2" stroke-width="0.45"></polygon>')
    for k in range(3):
        cx_, cy_ = P(u + 2.2 + k * 2.9, v + 3, z0 + h)
        c.add(f'<path d="M{f(cx_ - 1.1)} {f(cy_ - 1.8)} L{f(cx_ + 1.1)} {f(cy_ - 1.8)} L{f(cx_ + 0.8)} {f(cy_)} L{f(cx_ - 0.8)} {f(cy_)} Z" fill="#FBFBF8" stroke="#D8D4CC" stroke-width="0.25"></path>')
    c.add('</g>')
    return c


def machine_region():
    u, v, du, dv, z0, h = STATION_U0, MACH_V, MACH_DU, MACH_DV, MACH_Z, MACH_H
    x0 = P(u, v + dv + 2)[0] - 2
    x1 = P(u + du, v)[0] + 2
    y0 = P(u, v, z0 + h + 3)[1] - 1
    y1 = P(u + du, v + dv + 2, z0)[1] + 2
    return (x0, y0, x1 - x0, y1 - y0)


# ---------------------------------------------------------------- 裝飾（對應 internal/ui/decorui.go 的順序）

def decor_register():
    c = Canvas()
    c.add('<g filter="url(#warm)">')
    z = COUNTER_TOP
    c.box(11, 23, 6, 4.5, 2.4, z, "#4A4E58", "#3A3D44", "#2A2C31")
    for i in range(3):
        for j in range(2):
            kx, ky = P(12 + i * 1.6, 24 + j * 1.6, z + 2.4)
            c.add(f'<ellipse cx="{f(kx)}" cy="{f(ky)}" rx="0.7" ry="0.35" fill="#B8BCC6"></ellipse>')
    c.add(L(P(14, 24.5, z + 2.4), P(14, 24.5, z + 5), "#2A2C31", 0.8))
    scr = [P(12, 24, z + 5), P(16.5, 24, z + 5), P(16.5, 24, z + 9), P(12, 24, z + 9)]
    c.poly(scr, "#2A2C32")
    c.poly([P(12.5, 23.95, z + 5.5), P(16, 23.95, z + 5.5), P(16, 23.95, z + 8.5), P(12.5, 23.95, z + 8.5)], "#7FD9A0")
    c.add('</g>')
    return c


def decor_vase():
    c = Canvas()
    c.add('<g filter="url(#warm)">')
    x, y = P(79, 25.5, COUNTER_TOP)
    stem = "#4E8A46"
    for dx, dy in ((-4, -15), (1, -17), (5, -14)):
        c.add(L((x, y - 7), (x + dx, y + dy), stem, 0.8))
    for (dx, dy), col in zip(((-4, -15), (1, -17), (5, -14)), ("#F27A9A", "#F5D04A", "#E89AD8")):
        c.add(f'<circle cx="{f(x + dx)}" cy="{f(y + dy)}" r="2.2" fill="{col}"></circle>')
        c.add(f'<circle cx="{f(x + dx)}" cy="{f(y + dy)}" r="0.8" fill="#FFF4D0"></circle>')
    c.add(f'<ellipse cx="{f(x)}" cy="{f(y - 3.4)}" rx="4" ry="3.4" fill="#4F8FD9"></ellipse>')
    c.add(f'<rect x="{f(x - 2)}" y="{f(y - 8.6)}" width="4" height="3.6" fill="#4F8FD9"></rect>')
    c.add(f'<rect x="{f(x - 2.8)}" y="{f(y - 9)}" width="5.6" height="1.2" fill="#77A9E4"></rect>')
    c.add(f'<rect x="{f(x - 2.4)}" y="{f(y - 4.4)}" width="1" height="2.6" fill="#FFFFFF" opacity="0.35"></rect>')
    c.add('</g>')
    return c


def decor_paintings():
    c = Canvas()
    c.add('<g filter="url(#warm)">')
    for i, u in enumerate((66, 74.5)):
        c.add(f'<g transform="{face_u(u, 0, 44)}">'
              '<rect x="0" y="0" width="13.4" height="9" fill="#8A5A2E"></rect>'
              '<rect x="0" y="0" width="13.4" height="9" fill="none" stroke="#D9AE52" stroke-width="0.6"></rect>')
        if i == 0:
            c.add('<rect x="1.2" y="1.2" width="11" height="6.6" fill="#A8C8D8"></rect>'
                  '<circle cx="9" cy="3.2" r="1.2" fill="#F8D86A"></circle>'
                  '<path d="M1.2 7.8 L1.2 5 L4.4 3.4 L7.4 5.6 L12.2 4.4 L12.2 7.8 Z" fill="#6EA85E"></path>')
        else:
            c.add('<rect x="1.2" y="1.2" width="11" height="6.6" fill="#F2E4CC"></rect>'
                  '<path d="M4.6 3.4 L8.6 3.4 L8.1 6.8 L5.1 6.8 Z" fill="#F3E5C8" stroke="#8A5A34" stroke-width="0.3"></path>'
                  '<rect x="4.6" y="4.2" width="4" height="1.4" fill="#8A5A34"></rect>'
                  '<circle cx="9.4" cy="5" r="0.9" fill="none" stroke="#8A5A34" stroke-width="0.4"></circle>')
        c.add('</g>')
    c.add('</g>')
    return c


def garland_pts(a, b, sag, n):
    out = []
    for i in range(n + 1):
        t = i / n
        x = a[0] + (b[0] - a[0]) * t
        y = a[1] + (b[1] - a[1]) * t + sag * (1 - (2 * t - 1) ** 2)
        out.append((x, y))
    return out


def decor_garland():
    c = Canvas()
    c.add('<g filter="url(#warm)">')
    cols = ["#E55A4E", "#F2C14E", "#5FA85A", "#4F8FD9"]
    for a, b in ((P(30, 0, 54), P(88, 0, 54)), (P(0, 34, 42), P(0, 76, 42))):
        ps = garland_pts(a, b, 5, 30)
        c.add(f'<polyline points="{pts(*ps)}" fill="none" stroke="#3A2A20" stroke-width="0.6"></polyline>')
        for i in range(1, len(ps) - 1, 2):
            (x0, y0), (x1, y1) = ps[i], ps[i + 1]
            c.poly([(x0, y0), (x1, y1), ((x0 + x1) / 2, (y0 + y1) / 2 + 5)], cols[(i // 2) % 4])
    c.add('</g>')
    return c


def decor_aboard():
    c = Canvas()
    c.add('<g filter="url(#warm)">')
    x, y = P(*ABOARD_UV)
    wood = "#9A6A3E"
    c.shadow(x + 2, y + 0.5, 9, 2, 0.2)
    c.add(L((x - 6, y - 24), (x - 9, y), "#7A5432", 1.4))
    c.add(L((x + 6, y - 24), (x + 9, y), "#7A5432", 1.4))
    c.add(f'<rect x="{f(x - 8)}" y="{f(y - 26)}" width="16" height="20" rx="1.4" fill="{wood}"></rect>')
    c.add(f'<rect x="{f(x - 6.6)}" y="{f(y - 24.6)}" width="13.2" height="17.2" fill="#2E3A34"></rect>')
    c.add(f'<text x="{f(x)}" y="{f(y - 20)}" text-anchor="middle" font-size="3.6" font-weight="700" fill="#F3E5C8" font-family="Helvetica Neue, Arial, sans-serif">MENU</text>')
    for i in range(3):
        yy = y - 17 + i * 3.2
        c.add(f'<rect x="{f(x - 5)}" y="{f(yy)}" width="5.6" height="0.9" fill="#F3E5C8" opacity="0.6"></rect>')
        c.add(f'<rect x="{f(x + 2)}" y="{f(yy)}" width="2.8" height="0.9" fill="#F2C14E" opacity="0.7"></rect>')
    c.add('</g>')
    return c


def decor_pastry():
    c = Canvas()
    c.add('<g filter="url(#warm)">')
    z = COUNTER_TOP
    c.box(54, 22.6, 14, 6, 0.8, z, "#D9CFBF", "#B9AE9C", "#A39885")
    for k, col in enumerate(["#C89B6A", "#E6D2B0", "#D05A7A", "#8A4A2A", "#E0A850"]):
        cx_, cy_ = P(56 + k * 2.5, 26.4, z + 0.8)
        c.add(f'<ellipse cx="{f(cx_)}" cy="{f(cy_ - 1)}" rx="1.5" ry="1.05" fill="{col}"></ellipse>')
    c.poly([P(54, 28.6, z + 0.8), P(68, 28.6, z + 0.8), P(68, 28.6, z + 7.6), P(54, 28.6, z + 7.6)], "#DDF0F6", ' opacity="0.35" stroke="#FFFFFF" stroke-width="0.4"')
    c.poly([P(54, 22.6, z + 7.6), P(68, 22.6, z + 7.6), P(68, 28.6, z + 7.6), P(54, 28.6, z + 7.6)], "#EAF6FA", ' opacity="0.4" stroke="#FFFFFF" stroke-width="0.4"')
    c.poly([P(68, 22.6, z + 0.8), P(68, 28.6, z + 0.8), P(68, 28.6, z + 7.6), P(68, 22.6, z + 7.6)], "#CFE6EE", ' opacity="0.35" stroke="#FFFFFF" stroke-width="0.4"')
    c.add('</g>')
    return c


def decor_neon():
    """菜單板外的霓虹框（遊戲裡依時間調整透明度閃爍）。"""
    c = Canvas()
    c.add(f'<g transform="{face_u(MENU_U, 0, MENU_Z)}">'
          f'<rect x="-3" y="-2.6" width="{f(MENU_W + 6)}" height="{f(MENU_H + 5.2)}" rx="3" fill="none" stroke="#FF5EA8" stroke-width="3" opacity="0.25"></rect>'
          f'<rect x="-2.2" y="-1.8" width="{f(MENU_W + 4.4)}" height="{f(MENU_H + 3.6)}" rx="2.6" fill="none" stroke="#FF8AC0" stroke-width="0.9"></rect>'
          f'<rect x="-0.9" y="-0.6" width="{f(MENU_W + 1.8)}" height="{f(MENU_H + 1.2)}" rx="1.8" fill="none" stroke="#5EE6FF" stroke-width="0.5" opacity="0.85"></rect>'
          '</g>')
    return c


def menu_region(pad=5):
    a = P(MENU_U, 0, MENU_Z)
    b = P(MENU_U + MENU_W / S5, 0, MENU_Z - MENU_H)
    return (a[0] - pad, a[1] - pad, b[0] - a[0] + 2 * pad, b[1] - a[1] + 2 * pad)


# ---------------------------------------------------------------- 金額卡片（深色卡片 + 點陣世界地圖，參考照片）

CARD_W, CARD_H = 308.0, 52.0
LAND = [  # (cx, cy, rx, ry) 以 0..1 表示，粗略的大陸形狀
    (0.16, 0.32, 0.12, 0.2), (0.22, 0.2, 0.08, 0.12), (0.27, 0.7, 0.06, 0.22), (0.24, 0.55, 0.04, 0.08),
    (0.48, 0.25, 0.06, 0.12), (0.5, 0.6, 0.07, 0.24), (0.66, 0.28, 0.16, 0.2), (0.72, 0.5, 0.06, 0.1),
    (0.6, 0.45, 0.04, 0.1), (0.86, 0.76, 0.07, 0.1), (0.8, 0.58, 0.03, 0.06),
]


def card():
    c = Canvas()
    c.add(f'<rect x="0" y="0" width="{f(CARD_W)}" height="{f(CARD_H)}" rx="10" fill="#1C1612"></rect>')
    mw, mh, mx = 190.0, CARD_H, CARD_W - 196.0
    dots = []
    y = 1.6
    while y < mh - 1:
        x = 1.6
        while x < mw:
            nx, ny = x / mw, y / mh
            if any(((nx - a) / cx) ** 2 + ((ny - b) / cy) ** 2 < 1 for a, b, cx, cy in LAND):
                dots.append(f'<circle cx="{f(mx + x)}" cy="{f(y)}" r="0.62"></circle>')
            x += 2.6
        y += 2.6
    c.add(f'<g fill="#FFFFFF" opacity="0.13">{"".join(dots)}</g>')
    return c
