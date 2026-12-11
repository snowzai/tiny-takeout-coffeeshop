import math, sys
sys.path.insert(0, ".")
from balance_sim import *
c = lambda f, L: math.ceil(f(L) - 1e-9)
print("| Lv | 咖啡機 cost | speed | 行銷 cost | λ | 定價 cost | 倍率 |")
for L in (0,1,2,5,10,20,30,40,49,50,59,60):
    m = f"{c(machine_cost,L):,}" if L < MACHINE_MAX else "MAX"
    sp = f"{speed(L):.2f}" if L <= MACHINE_MAX else "—"
    k = f"{c(market_cost,L):,}" if L < MARKET_MAX else "MAX"
    p = f"{c(price_cost,L):,}" if L < PRICE_MAX else ("MAX" if L == PRICE_MAX else "—")
    pm = f"{pmult(L):.3f}" if L <= PRICE_MAX else "—"
    print(L, m, sp, k, f"{lam(L):.2f}", p, pm)
print("全滿總成本 machine", f"{sum(c(machine_cost,L) for L in range(MACHINE_MAX)):,}",
      "market", f"{sum(c(market_cost,L) for L in range(MARKET_MAX)):,}",
      "price", f"{sum(c(price_cost,L) for L in range(PRICE_MAX)):,}")
print("咖啡機 Lv0->1,1->2,2->3:", [c(machine_cost,L) for L in range(3)])
print("咖啡機 x10 from Lv0:", sum(c(machine_cost,L) for L in range(10)))
print("行銷 x10 from Lv5:", sum(c(market_cost,L) for L in range(5,15)))
# Max 範例：持有 1000 元，咖啡機 Lv0 可買幾級
money=1000; L=0; tot=0
while L < MACHINE_MAX and tot + c(machine_cost,L) <= money: tot += c(machine_cost,L); L += 1
print("Max 範例 1000 元 咖啡機 Lv0 ->", L, "花費", tot)
for i in range(1,7):
    EP = sum(d[1] for d in DRINKS[:i]) / i; ET = sum(d[2] for d in DRINKS[:i]) / i
    print("menu", i, f"EP={EP:.3f} ET={ET:.3f} cap1(1師,Lv0)={1/ET:.4f}")
