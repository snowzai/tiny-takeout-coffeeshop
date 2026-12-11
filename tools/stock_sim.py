# 庫存與進貨的數值驗證：產生 docs/SRS.md §2B.10 的表格與驗證範例。
# 用法：python tools/stock_sim.py（公式需與 internal/sim/config.go、stock.go 一致）
import math
import balance_sim as B

RECIPE = [(1, 0, 1), (1, 2, 1), (1, 1, 1), (1, 2, 1), (2, 0, 1), (2, 1, 1)]  # 豆、奶、杯
NAMES = ["咖啡豆", "牛奶", "外帶杯"]
SHARE = [0.5, 0.35, 0.15]
COST_RATIO = 0.25
WAREHOUSE_MAX = 20
KEEP_MIN = 15  # 模擬玩家：倉庫撐不到 15 分鐘就升級


def cap(L): return round(150 * 1.387 ** L / 10) * 10
def wcost(L): return math.ceil(40 * 1.75 ** L - 1e-9)


def use(n):
    return [sum(r[i] for r in RECIPE[:n]) / n for i in range(3)]


def ep(n): return sum(d[1] for d in B.DRINKS[:n]) / n
def served(s): return min(B.lam(s.mkt), B.capacity(s))
def net_rate(s): return served(s) * ep(s.drinks) * (B.pmult(s.pri) - COST_RATIO)


def unit_prices(n):
    u = use(n); per = ep(n) * COST_RATIO
    tot = sum(SHARE[i] for i in range(3) if u[i] > 0)
    return [per * SHARE[i] / tot / u[i] if u[i] > 0 else per * SHARE[i] for i in range(3)]


def greedy():
    s = B.S(); s.w = 0; t = 0.0; mil = {}; spent = 0.0
    saved = B.rate
    B.rate = net_rate  # 以「收入 − 原料成本」跑貪婪
    try:
        while True:
            need = served(s) * max(use(s.drinks)) * KEEP_MIN * 60
            if s.w < WAREHOUSE_MAX and cap(s.w) < need:
                c = wcost(s.w)
                if s.money >= c:
                    s.money -= c; spent += c; s.w += 1
                    continue
                r0 = net_rate(s); step = max(1.0, min((c - s.money) / r0, 600)); s.money += r0 * step; t += step
                continue
            if s.q < 5 and B.QUEUE_COST[s.q] <= 60 * net_rate(s) and s.money >= B.QUEUE_COST[s.q]:
                s.money -= B.QUEUE_COST[s.q]; s.q += 1; continue
            opts = B.options(s)
            if not opts: break
            r0 = net_rate(s); best = None
            for k, c in opts:
                B.apply(s, k); d = net_rate(s) - r0; B.apply(s, k, -1)
                pay = c / d if d > 1e-12 else float("inf")
                if best is None or pay < best[2]: best = (k, c, pay)
            k, c, _ = best
            if s.money >= c:
                s.money -= c; B.apply(s, k)
                if k == "drink": mil[f"解鎖 {B.DRINKS[s.drinks-1][0]}"] = (t, s.w)
                if k == "staff": mil[f"咖啡師 {s.staff} 位"] = (t, s.w)
                continue
            step = max(1.0, min((c - s.money) / r0, 600)); s.money += r0 * step; t += step
    finally:
        B.rate = saved
    mil["其他升級全滿"] = (t, s.w)
    while s.w < WAREHOUSE_MAX:
        c = wcost(s.w); r0 = net_rate(s)
        if s.money < c: t += (c - s.money) / r0; s.money = c
        s.money -= c; spent += c; s.w += 1
    mil["倉庫升滿"] = (t, s.w)
    return mil, spent, s


if __name__ == "__main__":
    print("== 倉庫等級表 ==")
    print("Lv | 每種上限 | 升級費用 | 開局可撐 | 終局可撐（線上與離線同效率）")
    end_served, end_use = 2.55, max(use(6))
    open_served = 0.15
    for L in (0, 1, 2, 4, 6, 8, 10, 12, 14, 16, 18, 19, 20):
        c = cap(L)
        print(L, c, B.fmt(wcost(L)) if L < WAREHOUSE_MAX else "-",
              B.hms(c / open_served), B.hms(c / (end_served * end_use)))
    print("倉庫總費用", B.fmt(sum(wcost(L) for L in range(WAREHOUSE_MAX))))
    print("== 原料單價（每份）==")
    for n in range(1, 7):
        p = unit_prices(n)
        print(n, B.DRINKS[n-1][0], " ".join(f"{NAMES[i]} {p[i]:.4f}" for i in range(3)),
              " 每杯用量", " ".join(f"{x:.3f}" for x in use(n)), " 每杯成本", f"{ep(n)*COST_RATIO:.3f}")
    print(f"== 貪婪模擬（扣原料成本、倉庫撐不到 {KEEP_MIN} 分就升）==")
    mil, spent, s = greedy()
    for k, (t, w) in mil.items(): print(k, B.hms(t), f"倉庫 Lv{w}")
    print("倉庫總花費", B.fmt(spent))
    print("== 驗證範例 ==")
    # 開局：只有美式，豆 50、杯 50 → 補滿 100 + 100 份
    p = unit_prices(1)
    print("開局補滿 100 豆 100 杯 =", f"{100*p[0] + 100*p[2]:.4f}")
    # 開局離線 1h：每秒 0.15 杯，150 份豆
    print("開局離線營業秒數", 150 / 0.15, "收入", 0.15 * (150 / 0.15) * 3)
    # 範例 A（拿鐵已解鎖、2 位咖啡師、咖啡機 Lv10、行銷 Lv5、定價 Lv3），豆 150、奶 20、杯 150，離線
    pm = B.pmult(3); r = 0.35
    t1 = 20 / r; t2 = 130 / r
    print("A 階段一", f"{t1:.2f}s", "階段二", f"{t2:.2f}s", "收入", f"{r*t1*5.5*pm + r*t2*3*pm:.4f}")
