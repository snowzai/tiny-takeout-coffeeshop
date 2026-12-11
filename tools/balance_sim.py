# 拋棄式數值驗證腳本：tiny-takeout-coffeeshop SRS 的所有推導數值都由這裡算出
import math, random, sys

DRINKS = [  # name, price, prep_sec, unlock_cost
    ("美式咖啡", 3, 4, 0),
    ("拿鐵", 8, 6, 400),
    ("卡布奇諾", 18, 8, 5_000),
    ("焦糖瑪奇朵", 40, 10, 80_000),
    ("手沖單品", 90, 13, 1_500_000),
    ("季節特調", 200, 16, 15_000_000),
]
STAFF_COST = [300, 6_000, 150_000, 4_000_000]   # 第 2~5 位咖啡師
QUEUE_COST = [100, 600, 3_600, 21_600, 129_600]  # 候位區 Lv1~5

def machine_cost(L): return 25 * 1.17 ** L          # 買 L -> L+1
def market_cost(L):  return 20 * 1.19 ** L
def price_cost(L):   return 60 * 1.27 ** L
MACHINE_MAX, MARKET_MAX, PRICE_MAX = 50, 60, 50

def speed(L):  return 1 + 0.08 * L
def lam(L):    return 0.15 + 0.04 * L
def pmult(L):  return 1.06 ** L

class S:
    def __init__(s):
        s.money = 0.0; s.drinks = 1; s.staff = 1; s.mach = 0; s.mkt = 0; s.pri = 0; s.q = 0
def capacity(s):
    ET = sum(d[2] for d in DRINKS[:s.drinks]) / s.drinks
    return s.staff * speed(s.mach) / ET
def rate(s):
    EP = sum(d[1] for d in DRINKS[:s.drinks]) / s.drinks
    return min(lam(s.mkt), capacity(s)) * EP * pmult(s.pri)

def options(s):
    o = []
    if s.drinks < len(DRINKS): o.append(("drink", DRINKS[s.drinks][3]))
    if s.staff < 5: o.append(("staff", STAFF_COST[s.staff - 1]))
    if s.mach < MACHINE_MAX: o.append(("mach", machine_cost(s.mach)))
    if s.mkt < MARKET_MAX: o.append(("mkt", market_cost(s.mkt)))
    if s.pri < PRICE_MAX: o.append(("pri", price_cost(s.pri)))
    return o
def apply(s, k, sign=1):
    if k == "drink": s.drinks += sign
    elif k == "staff": s.staff += sign
    elif k == "mach": s.mach += sign
    elif k == "mkt": s.mkt += sign
    elif k == "pri": s.pri += sign

def greedy_sim(verbose=False):
    s = S(); t = 0.0; dt = 1.0; log = []; mil = {}
    while True:
        # 候位區：便宜時就買（解析模型不計，實際影響流失）
        if s.q < 5 and QUEUE_COST[s.q] <= 60 * rate(s) and s.money >= QUEUE_COST[s.q]:
            s.money -= QUEUE_COST[s.q]; s.q += 1; continue
        opts = options(s)
        if not opts: break
        r0 = rate(s); best = None
        for k, c in opts:
            apply(s, k); d = rate(s) - r0; apply(s, k, -1)
            pay = c / d if d > 1e-12 else float("inf")
            if best is None or pay < best[2]: best = (k, c, pay)
        if best[2] == float("inf"):
            best = min(((k, c, 0) for k, c in opts), key=lambda x: x[1])
        k, c, _ = best
        if s.money >= c:
            s.money -= c; apply(s, k)
            key = None
            if k == "drink": key = f"解鎖 {DRINKS[s.drinks-1][0]}"
            if k == "staff": key = f"咖啡師 {s.staff} 位"
            if key: mil[key] = (t, rate(s))
            continue
        need = (c - s.money) / r0
        step = max(dt, min(need, 600))
        s.money += r0 * step; t += step
        if t > 3600 * 500: break
    mil["全部升級滿級"] = (t, rate(s))
    return mil, s

def fmt(x):
    for v, u in ((1e9, "B"), (1e6, "M"), (1e3, "K")):
        if abs(x) >= v: return f"{x/v:.2f}{u}"
    return f"{x:.2f}"

def hms(t):
    h = int(t // 3600); m = int(t % 3600 // 60)
    return f"{h}h{m:02d}m" if h else f"{m}m{int(t%60):02d}s"

if __name__ == "__main__":
    print("== 飲品表（價格/秒）==")
    for n, p, T, u in DRINKS: print(n, p, T, u, f"{p/T:.3f}")
    print("== 累計平均 E[P], E[T] ==")
    for i in range(1, 7):
        EP = sum(d[1] for d in DRINKS[:i]) / i; ET = sum(d[2] for d in DRINKS[:i]) / i
        print(i, f"{EP:.3f}", f"{ET:.3f}", f"{EP/ET:.4f}")
    print("== 升級表 ==")
    for L in (0, 1, 5, 10, 20, 30, 40, 49, 50, 59):
        row = [L]
        row.append(fmt(machine_cost(L)) if L < MACHINE_MAX else "-")
        row.append(f"{speed(L):.2f}" if L <= MACHINE_MAX else "-")
        row.append(fmt(market_cost(L)) if L < MARKET_MAX else "-")
        row.append(f"{lam(L):.2f}")
        row.append(fmt(price_cost(L)) if L < PRICE_MAX else "-")
        row.append(f"{pmult(L):.3f}" if L <= PRICE_MAX else "-")
        print(*row)
    print("speed(50)", speed(50), "lam(60)", lam(60), "pmult(50)", f"{pmult(50):.3f}")
    print("總成本 machine", fmt(sum(machine_cost(L) for L in range(MACHINE_MAX))),
          "market", fmt(sum(market_cost(L) for L in range(MARKET_MAX))),
          "price", fmt(sum(price_cost(L) for L in range(PRICE_MAX))),
          "staff", fmt(sum(STAFF_COST)), "queue", fmt(sum(QUEUE_COST)),
          "drinks", fmt(sum(d[3] for d in DRINKS)))
    print("== 開局 / 滿級收入 ==")
    s = S(); print("開局 rate", rate(s), "cap", capacity(s), "lam", lam(0))
    s.drinks=6; s.staff=5; s.mach=50; s.mkt=60; s.pri=50
    print("滿級 rate", fmt(rate(s)), "cap", capacity(s), "lam", lam(60))
    print("== 貪婪模擬里程碑（線上、無小費、無尖峰）==")
    mil, s = greedy_sim()
    for k, (t, r) in mil.items(): print(k, hms(t), fmt(r))
    print("== 驗證範例（AC 用）==")
    # 例 A：拿鐵已解鎖、2 位咖啡師、咖啡機 Lv10、行銷 Lv5、定價 Lv3
    a = S(); a.drinks=2; a.staff=2; a.mach=10; a.mkt=5; a.pri=3
    print("A cap", f"{capacity(a):.4f}", "lam", f"{lam(a.mkt):.4f}", "rate", f"{rate(a):.4f}")
    print("A 離線 2h", f"{rate(a)*7200:.2f}", " 離線 12h(上限8h)", f"{rate(a)*8*3600:.2f}")
    print("A 小費泡泡 20s", f"{max(5, rate(a)*20):.2f}")
    # 例 B：開局
    b = S(); print("B 開局 rate", f"{rate(b):.4f}", "離線 1h", f"{rate(b)*3600*0.5:.2f}", "tip", max(5, rate(b)*20))
    # 例 C：產能瓶頸（行銷高）
    c = S(); c.drinks=3; c.staff=1; c.mach=0; c.mkt=20; c.pri=0
    print("C cap", f"{capacity(c):.4f}", "lam", f"{lam(c.mkt):.4f}", "rate", f"{rate(c):.4f}")
    # 購買 x10 成本
    print("咖啡機 Lv0->10 成本", f"{sum(machine_cost(L) for L in range(10)):.2f}")
    print("行銷 Lv5->15 成本", f"{sum(market_cost(L) for L in range(5,15)):.2f}")
    print("咖啡機 Lv0 cost", machine_cost(0), "Lv1", f"{machine_cost(1):.4f}", "Lv2", f"{machine_cost(2):.4f}")
