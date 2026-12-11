// 咖啡師（vex 向量圖，產出 assets/sprites/barista.png + .json）
// 重建（在 art/ 底下）：node <vex>/bin/vex.js build barista.vx.js --out out --only barista_sheet
//   再把 out/barista_sheet.png、.json 複製成 ../assets/sprites/barista.png、.json
// 圖集每單位 2 px：100%、200% 縮放都清楚；3 px 會讓記憶體多約 10 MB（見 sheet 的 scale）。
// 座標：1 單位 = 遊戲邏輯 1 px；中心 x = 16，腳底 y = 46（外框再往外 0.7）。光源左上。
// 配色與 internal/ui/draw.go、scene.go 一致。

pal({
  k: "#2A1C14", // 外框、眼睛
  s: "#F3E5C8", S: "#D8C49E", // 白襯衫
  a: "#2F5D50", A: "#23463C", aL: "#4A7A6A", // 綠圍裙
  y: "#F2C14E", // 圍裙上的小杯徽章
  m: "#C9CED6", M: "#8F98A6", mL: "#F4F6FA", // 鋼杯
  f: "#F5D0AE", F: "#E0B08C", // 膚色（變體會換）
  h: "#2E1F16", H: "#4A3424", // 髮色（變體會換）
  c: "#F09080", // 腮紅
})
ramps("S s", "A a aL", "M m mL", "F f", "h H")

const CX = 16, FEET = 46

// 五位咖啡師：膚色、髮色依 scene.go 的 skinTones / hairColors 規則（skin = i%3、hair = (i*2)%5），髮型各不同
const SKIN = [["#F5D0AE", "#E0B08C"], ["#E2AE82", "#C99268"], ["#B9825A", "#9C6A45"]]
const HAIR = [["#2E1F16", "#4A3424"], ["#5A3820", "#7A5030"], ["#8A5A2E", "#A8743E"], ["#C9A05A", "#E0BC78"], ["#55555F", "#73737E"]]
const STYLE = ["bangs", "pony", "bun", "cap", "spiky"]

// ---- 身體 ----
function torso(breath) {
  const top = 20 - breath
  return [
    // 襯衫
    rect(8, top, 16, FEET - top, { fill: "s", r: 4.5 }),
    clip(rect(8, top, 16, FEET - top, { fill: "s", r: 4.5 }),
      rect(19.5, top, 6, FEET - top, "S")),
    // 領口
    poly([13.2, top + 0.2, 16, top + 3.4, 18.8, top + 0.2], "S"),
    // 圍裙 + 肩帶
    line([11.2, top + 7.5, 12.6, top + 0.6], { stroke: "a", sw: 1.3 }),
    line([20.8, top + 7.5, 19.4, top + 0.6], { stroke: "a", sw: 1.3 }),
    rect(10, top + 7, 12, FEET - top - 7, { fill: "a", r: 2.2 }),
    clip(rect(10, top + 7, 12, FEET - top - 7, { fill: "a", r: 2.2 }),
      rect(18.5, top + 7, 4, FEET - top, "A"),
      rect(10, top + 7, 12, 1.1, "aL")),
    // 口袋與綁帶
    rect(12.6, top + 15, 6.8, 4.2, { fill: "A", r: 0.8 }),
    line([10, top + 11, 22, top + 11], { stroke: "A", sw: 0.8 }),
    // 胸前小杯徽章
    circle(16, top + 9.6, 1.5, "y"),
    rect(15.2, top + 9.2, 1.6, 1.5, { fill: "a", r: 0.4 }),
  ]
}

// ---- 頭（髮型分前後兩層）----
function hairBack(style, hy) {
  switch (style) {
    case "pony": return [blob([22, hy - 3, 25.5, hy + 1, 24.8, hy + 7, 22.4, hy + 9.5, 21.4, hy + 4], "h")]
    case "bun": return [circle(CX, hy - 7.4, 3, "h"), circle(15, hy - 8.2, 1, { fill: "H", opacity: 0.7 })]
    default: return []
  }
}
function hairFront(style, hy) {
  switch (style) {
    case "bangs":
    case "pony":
      return [path(`M ${CX - 6.6} ${hy + 0.5} Q ${CX - 6.8} ${hy - 7.6} ${CX} ${hy - 7.6} Q ${CX + 6.8} ${hy - 7.6} ${CX + 6.6} ${hy + 0.5}
        Q ${CX + 4} ${hy - 3.6} ${CX + 1} ${hy - 3.4} Q ${CX - 3} ${hy - 1.6} ${CX - 6.6} ${hy + 0.5} Z`, "h"),
        curve([CX - 3.6, hy - 6.2, CX - 1, hy - 6.8, CX + 1.6, hy - 6.6], { stroke: "H", sw: 0.8 })]
    case "bun":
      return [path(`M ${CX - 6.6} ${hy + 0.8} Q ${CX - 6.8} ${hy - 7.4} ${CX} ${hy - 7.4} Q ${CX + 6.8} ${hy - 7.4} ${CX + 6.6} ${hy + 0.8}
        Q ${CX + 5} ${hy - 4.2} ${CX} ${hy - 4.4} Q ${CX - 5} ${hy - 4.2} ${CX - 6.6} ${hy + 0.8} Z`, "h"),
        curve([CX - 3.2, hy - 6, CX, hy - 6.6, CX + 3.2, hy - 6], { stroke: "H", sw: 0.7 })]
    case "cap":
      return [path(`M ${CX - 6.5} ${hy - 0.6} Q ${CX - 6.6} ${hy - 4} ${CX - 5} ${hy - 4.4} L ${CX + 5} ${hy - 4.4} Q ${CX + 6.6} ${hy - 4} ${CX + 6.5} ${hy - 0.6} Z`, "h"),
        // 咖啡色鴨舌帽
        path(`M ${CX - 6.9} ${hy - 3.2} Q ${CX - 6.9} ${hy - 9.4} ${CX} ${hy - 9.4} Q ${CX + 6.9} ${hy - 9.4} ${CX + 6.9} ${hy - 3.2} Z`, "a"),
        rect(CX - 7.6, hy - 4.2, 15.2, 1.8, { fill: "A", r: 0.9 }),
        circle(CX, hy - 6.6, 1.2, "y")]
    case "spiky":
      return [poly([CX - 6.8, hy + 0.2, CX - 7.2, hy - 5, CX - 4.8, hy - 6.4, CX - 3.6, hy - 9.2, CX - 1, hy - 7.6, CX + 1, hy - 9.8,
        CX + 2.8, hy - 7.4, CX + 5.4, hy - 8.4, CX + 5.4, hy - 5.6, CX + 7.4, hy - 4.2, CX + 6.8, hy + 0.2, CX + 4.4, hy - 3.4,
        CX + 1.6, hy - 2.4, CX - 1.4, hy - 3.6, CX - 4.4, hy - 2.2], "h")]
  }
  return []
}
function head(style, dy, blink) {
  const hy = 13 + dy
  return [
    ...hairBack(style, hy),
    circle(CX, hy - 0.6, 7.3, "h"), // 後腦
    rect(14.6, hy + 5, 2.8, 3, "F"), // 脖子
    circle(CX, hy + 0.6, 6.4, "f"), // 臉
    clip(circle(CX, hy + 0.6, 6.4, "f"), circle(CX + 3.6, hy + 3.6, 5.2, { fill: "F", opacity: 0.55 })),
    sym(CX, ellipse(CX - 6.4, hy + 1.2, 1.1, 1.5, "f")), // 耳朵
    ...hairFront(style, hy),
    // 眼睛 / 眨眼
    blink
      ? sym(CX, curve([CX - 3.2, hy + 1.2, CX - 2.3, hy + 1.7, CX - 1.4, hy + 1.2], { stroke: "k", sw: 0.7 }))
      : sym(CX, ellipse(CX - 2.3, hy + 1.2, 0.85, 1.05, "k"), circle(CX - 2.6, hy + 0.8, 0.3, "#FFFFFF")),
    sym(CX, ellipse(CX - 3.9, hy + 3.2, 1.2, 0.7, { fill: "c", opacity: 0.55 })),
    curve([CX - 1.2, hy + 3.7, CX, hy + 4.4, CX + 1.2, hy + 3.7], { stroke: "k", sw: 0.6 }),
  ]
}

// ---- 手臂 ----
function armDown(side, top) {
  const sx = side < 0 ? 8.8 : 23.2, hx = side < 0 ? 6.6 : 25.4
  return [curve([sx, top + 2, sx + side * 1.6, top + 7, hx, top + 12.5], { stroke: "s", sw: 3.6 }),
    circle(hx, top + 13.2, 1.7, "f")]
}
// 拿鋼杯打奶泡：手上下晃、杯子微傾
function armWork(top, lift, tilt) {
  const hx = 24.8, hy = top + 9 - lift
  return [
    curve([23.2, top + 2, 25.8, top + 5, hx, hy], { stroke: "s", sw: 3.6 }),
    tf({ x: hx + 1.8, y: hy - 1, rot: tilt, origin: [0, 3] },
      poly([-2.6, -1.6, 2.6, -1.6, 2, 4, -2, 4], "m"),
      poly([1.2, -1.6, 2.6, -1.6, 2, 4, 0.8, 4], "M"),
      rect(-2.6, -0.6, 0.8, 3.6, { fill: "mL", opacity: 0.8 }),
      poly([2.6, -1.6, 4.2, -2.6, 2.4, -0.4], "m"), // 尖嘴
      line([-2.6, 0.4, -4, 0.8, -4, 2.6, -2.4, 2.8], { stroke: "M", sw: 0.7 })), // 把手
    circle(hx, hy + 0.4, 1.7, "f"),
  ]
}

function barista(style, f, work) {
  const breath = work ? 0 : (1 - Math.cos(f.t * Math.PI * 2)) * 0.35
  const bob = work ? Math.abs(Math.sin(f.t * Math.PI * 4)) * 0.6 : breath * 0.6
  const top = 20 - breath
  const blink = !work && f.i === 5
  return [
    ...armDown(-1, top),
    ...(work ? [] : armDown(1, top)),
    ...torso(breath),
    ...head(style, -bob, blink),
    ...(work ? armWork(top, 2.8 + Math.sin(f.t * Math.PI * 4) * 2.2, Math.sin(f.t * Math.PI * 2) * 12 - 8) : []),
  ]
}

const names = []
for (let i = 0; i < 5; i++) {
  const swap = { f: SKIN[i % 3][0], F: SKIN[i % 3][1], h: HAIR[(i * 2) % 5][0], H: HAIR[(i * 2) % 5][1] }
  // 帽子款用圍裙綠，其他款的 "a" 不受髮色影響
  anim(`barista${i}_idle`, { w: 32, h: 48, frames: 8, fps: 4, outline: "k", ow: 0.7, swap },
    (f) => barista(STYLE[i], f, false))
  anim(`barista${i}_work`, { w: 32, h: 48, frames: 8, fps: 10, outline: "k", ow: 0.7, swap },
    (f) => barista(STYLE[i], f, true))
  names.push(`barista${i}_idle`, `barista${i}_work`)
}

sheet("barista_sheet", names, { pad: 2, scale: 2 })
