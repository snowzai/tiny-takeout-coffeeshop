// 客人（vex 向量圖，產出 assets/sprites/customer.png + .json）
// 重建（在 art/ 底下）：node <vex>/bin/vex.js build customer.vx.js --out out --only customer_sheet
//   再把 out/customer_sheet.png、.json 複製成 ../assets/sprites/customer.png、.json
// 座標：1 單位 = 遊戲邏輯 1 px；中心 x = 11，腳底 y = 39（外框再往外 0.7）。光源左上。
// 16 種造型 × 站立（4 格呼吸）/ 走路（6 格）。站立與走路每格的上下位移公式要和 internal/ui/sprites.go 的 customerPose 一致。

pal({
  k: "#2A1C14", // 外框、眼睛
  z: "#2A2220", // 鞋子
  f: "#F5D0AE", F: "#E0B08C",
  h: "#2E1F16", H: "#4A3424",
  t: "#D96C4F", T: "#B8563E", tL: "#E8927A",
  p: "#333A55", P: "#262C42",
  q: "#4F8FD9", Q: "#3A6FB0",
  c: "#F09080",
})

const CX = 11, FEET = 39

// 與 internal/ui/scene.go、draw.go 相同的色票
const SKIN = [["#F5D0AE", "#E0B08C"], ["#E2AE82", "#C99268"], ["#B9825A", "#9C6A45"]]
const HAIR = [["#2E1F16", "#4A3424"], ["#5A3820", "#7A5030"], ["#8A5A2E", "#A8743E"], ["#C9A05A", "#E0BC78"], ["#55555F", "#73737E"]]
const SHIRT = ["#D96C4F", "#4F8FD9", "#8E6FC9", "#5FB08A", "#E0A83C", "#C95F8F", "#607080", "#9AB84A"]
const PANTS = ["#333A55", "#40342C", "#2E2E32", "#5A6A7A"]
const STYLES = ["bangs", "long", "bun", "cap"]

function mixHex(hex, to, k) {
  const a = parseInt(hex.slice(1), 16), b = parseInt(to.slice(1), 16)
  const ch = (v, s) => (v >> s) & 255
  const m = (s) => Math.round(ch(a, s) + (ch(b, s) - ch(a, s)) * k).toString(16).padStart(2, "0")
  return "#" + m(16) + m(8) + m(0)
}
const darker = (hex, k = 0.18) => mixHex(hex, "#000000", k)
const lighter = (hex, k = 0.28) => mixHex(hex, "#FFFFFF", k)

// 每格的上下位移（bob）與手腳擺動：走路 ph = sin(2π t)；站立只有呼吸
function motion(walk, f) {
  if (walk) {
    const ph = Math.sin(f.t * Math.PI * 2)
    return { bob: Math.abs(ph) * 1.2, l1: Math.max(0, ph) * 2, l2: Math.max(0, -ph) * 2, swing: ph * 2.5 }
  }
  return { bob: Math.sin(f.t * Math.PI * 2) * 0.4, l1: 0, l2: 0, swing: 0 }
}

function hairBack(style, hx, hy) {
  if (style === "long") return [path(`M ${hx - 6.6} ${hy - 2} Q ${hx - 7} ${hy + 6} ${hx - 5.4} ${hy + 8.6} L ${hx + 5.4} ${hy + 8.6} Q ${hx + 7} ${hy + 6} ${hx + 6.6} ${hy - 2} Z`, "h")]
  if (style === "bun") return [circle(hx, hy - 7.6, 2.8, "h"), circle(hx - 0.8, hy - 8.4, 0.9, { fill: "H", opacity: 0.7 })]
  return []
}
function hairFront(style, hx, hy) {
  const bangs = (lift) => path(`M ${hx - 5.9} ${hy + 0.4} Q ${hx - 6.1} ${hy - 6.6} ${hx} ${hy - 6.6} Q ${hx + 6.1} ${hy - 6.6} ${hx + 5.9} ${hy + 0.4}
    Q ${hx + 3.6} ${hy - 3.2 - lift} ${hx + 0.8} ${hy - 3} Q ${hx - 2.6} ${hy - 1.6 - lift} ${hx - 5.9} ${hy + 0.4} Z`, "h")
  switch (style) {
    case "bangs": return [bangs(0), curve([hx - 3.2, hy - 5.4, hx - 0.8, hy - 6, hx + 1.4, hy - 5.8], { stroke: "H", sw: 0.7 })]
    case "long": return [bangs(0.6), curve([hx - 3, hy - 5.4, hx, hy - 6, hx + 3, hy - 5.4], { stroke: "H", sw: 0.7 })]
    case "bun": return [path(`M ${hx - 5.9} ${hy + 0.6} Q ${hx - 6} ${hy - 6.4} ${hx} ${hy - 6.4} Q ${hx + 6} ${hy - 6.4} ${hx + 5.9} ${hy + 0.6}
      Q ${hx + 4.4} ${hy - 3.6} ${hx} ${hy - 3.8} Q ${hx - 4.4} ${hy - 3.6} ${hx - 5.9} ${hy + 0.6} Z`, "h")]
    case "cap": return [
      path(`M ${hx - 6} ${hy - 0.4} Q ${hx - 6} ${hy - 3.4} ${hx - 4.6} ${hy - 3.8} L ${hx + 4.6} ${hy - 3.8} Q ${hx + 6} ${hy - 3.4} ${hx + 6} ${hy - 0.4} Z`, "h"),
      path(`M ${hx - 6.3} ${hy - 2.6} Q ${hx - 6.3} ${hy - 8.4} ${hx} ${hy - 8.4} Q ${hx + 6.3} ${hy - 8.4} ${hx + 6.3} ${hy - 2.6} Z`, "q"),
      rect(hx - 6.8, hy - 3.6, 13.6, 1.7, { fill: "Q", r: 0.85 }),
      circle(hx, hy - 8.2, 0.9, "Q")]
  }
  return []
}

function customer(style, walk, f) {
  const { bob, l1, l2, swing } = motion(walk, f)
  const by = FEET - bob
  const hx = CX, hy = by - 27
  return [
    ...hairBack(style, hx, hy),
    // 腿與鞋
    rect(CX - 4.5, FEET - 9 - bob, 3.5, 9 - l1 + bob, "p"),
    rect(CX + 1, FEET - 9 - bob, 3.5, 9 - l2 + bob, "p"),
    rect(CX + 2.8, FEET - 9 - bob, 1.7, 9 - l2 + bob, "P"),
    rect(CX - 5, FEET - 1.6 - l1, 4.6, 1.6, { fill: "z", r: 0.6 }),
    rect(CX + 0.5, FEET - 1.6 - l2, 4.6, 1.6, { fill: "z", r: 0.6 }),
    // 手臂（袖子）與手
    curve([CX - 6, by - 19, CX - 7.4 - swing * 0.2, by - 15, CX - 8 - swing * 0.4, by - 11.5 + Math.abs(swing) * 0.2], { stroke: "T", sw: 3 }),
    curve([CX + 6, by - 19, CX + 7.4 + swing * 0.2, by - 15, CX + 8 + swing * 0.4, by - 11.5 + Math.abs(swing) * 0.2], { stroke: "T", sw: 3 }),
    circle(CX - 8 - swing * 0.4, by - 10.6 + Math.abs(swing) * 0.2, 1.35, "f"),
    circle(CX + 8 + swing * 0.4, by - 10.6 + Math.abs(swing) * 0.2, 1.35, "f"),
    // 上衣
    rect(CX - 7, by - 22, 14, 14, { fill: "t", r: 3.5 }),
    clip(rect(CX - 7, by - 22, 14, 14, { r: 3.5, fill: "t" }),
      rect(CX + 3.2, by - 22, 4, 14, "T"),
      rect(CX - 7, by - 10.2, 14, 2.2, "T")),
    poly([CX - 2.6, by - 22, CX + 2.6, by - 22, CX, by - 19.4], "tL"),
    // 頭
    circle(hx, hy - 1, 6.4, "h"),
    rect(hx - 1.3, hy + 4, 2.6, 2.4, "F"),
    circle(hx, hy + 0.6, 5.6, "f"),
    clip(circle(hx, hy + 0.6, 5.6, "f"), circle(hx + 3.6, hy + 3.6, 4.4, { fill: "F", opacity: 0.35 })),
    ...hairFront(style, hx, hy),
    sym(hx, ellipse(hx - 2.1, hy + 0.9, 0.78, 0.95, "k")),
    sym(hx, ellipse(hx - 3.5, hy + 2.7, 1, 0.55, { fill: "c", opacity: 0.5 })),
    curve([hx - 0.9, hy + 3.1, hx, hy + 3.6, hx + 0.9, hy + 3.1], { stroke: "k", sw: 0.5 }),
  ]
}

// 16 種造型：髮型輪流，膚色 / 髮色 / 上衣 / 褲子 / 帽子用不同步長錯開，相鄰造型不會撞色
const LOOKS = 16 // 要和 sprites.go 的 customerLooks 一致
const names = []
for (let i = 0; i < LOOKS; i++) {
  const style = STYLES[i % 4]
  const skin = SKIN[(i * 2 + Math.floor(i / 4)) % 3]
  const hair = HAIR[(i * 3 + 1) % 5]
  const shirt = SHIRT[(i * 3) % 8]
  const pants = PANTS[(i + Math.floor(i / 4)) % 4]
  const capc = SHIRT[(i * 3 + 5) % 8]
  const swap = {
    f: skin[0], F: skin[1], h: hair[0], H: hair[1],
    t: shirt, T: darker(shirt), tL: lighter(shirt),
    p: pants, P: darker(pants, 0.25), q: capc, Q: darker(capc, 0.22),
  }
  anim(`customer${i}_stand`, { w: 22, h: 41, frames: 4, fps: 3, outline: "k", ow: 0.7, swap }, (f) => customer(style, false, f))
  anim(`customer${i}_walk`, { w: 22, h: 41, frames: 6, fps: 10, outline: "k", ow: 0.7, swap }, (f) => customer(style, true, f))
  names.push(`customer${i}_stand`, `customer${i}_walk`)
}

sheet("customer_sheet", names, { pad: 2, scale: 2 })
