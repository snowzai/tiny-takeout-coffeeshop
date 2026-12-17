"""等角店面的繪圖工具：座標轉換、方塊、陰影與 SVG 輸出。

場景座標與 internal/ui/iso.go 一致：地面座標 (u, v)，u 沿右牆、v 沿左牆，z 是高度。
螢幕座標 x = CX + 2u - 2v，y = CY + u + v - z（2:1 等角）。
"""
import math

CX, CY = 148.0, 44.0  # 房間後方牆角在場景中的位置（場景 0..320 × 0..200）
SW, SH = 320, 200


def P(u, v, z=0.0):
    return (CX + 2 * u - 2 * v, CY + u + v - z)


def f(n):
    s = f"{n:.2f}".rstrip("0").rstrip(".")
    return s if s not in ("", "-0") else "0"


def pts(*ps):
    return " ".join(f"{f(x)},{f(y)}" for x, y in ps)


class Canvas:
    """收集 SVG 元素的小工具；每一塊素材用一個 Canvas。"""

    def __init__(self):
        self.out = []

    def add(self, s):
        self.out.append(s)

    def svg(self):
        return "".join(self.out)

    def poly(self, ps, fill, extra=""):
        self.add(f'<polygon points="{pts(*ps)}" fill="{fill}"{extra}></polygon>')

    def line(self, a, b, col, w, extra=""):
        self.add(L(a, b, col, w, extra))

    def box(self, u, v, du, dv, h, z0, top, left, right, stroke=None):
        """等角方塊：畫朝左下的面（v 最大）、朝右下的面（u 最大）與頂面。"""
        z1 = z0 + h
        ex = f' stroke="{stroke}" stroke-width="0.4" stroke-linejoin="round"' if stroke else ""
        self.poly([P(u, v + dv, z0), P(u + du, v + dv, z0), P(u + du, v + dv, z1), P(u, v + dv, z1)], left, ex)
        self.poly([P(u + du, v, z0), P(u + du, v + dv, z0), P(u + du, v + dv, z1), P(u + du, v, z1)], right, ex)
        self.poly([P(u, v, z1), P(u + du, v, z1), P(u + du, v + dv, z1), P(u, v + dv, z1)], top, ex)

    def tilted(self, u0, u1, v0, v1, z0, z1, axis, lean, top, left, right):
        """上緣往後傾的方塊（椅背）。axis='v' 往 -v 傾，'u' 往 -u 傾。"""
        du_, dv_ = (-lean, 0) if axis == "u" else (0, -lean)
        T = lambda uu, vv: P(uu + du_, vv + dv_, z1)
        B = lambda uu, vv: P(uu, vv, z0)
        self.poly([B(u0, v1), B(u1, v1), T(u1, v1), T(u0, v1)], left)
        self.poly([B(u1, v0), B(u1, v1), T(u1, v1), T(u1, v0)], right)
        self.poly([T(u0, v0), T(u1, v0), T(u1, v1), T(u0, v1)], top)

    def shadow(self, x, y, rx, ry, op=0.2):
        self.add(f'<ellipse cx="{f(x)}" cy="{f(y)}" rx="{f(rx)}" ry="{f(ry)}" fill="#2A1A0E" opacity="{op}" filter="url(#soft)"></ellipse>')

    def floor_shadow(self, u, v, du, dv, grow=1.2, op=0.18):
        self.poly([P(u - grow, v - grow * 0.2), P(u + du + grow, v - grow * 0.2), P(u + du + grow, v + dv + grow), P(u - grow, v + dv + grow)],
                  "#2A1A0E", f' opacity="{op}" filter="url(#soft)"')

    def cup(self, x, y, s=1.0):
        """外帶杯，(x, y) 是杯底中心。"""
        self.add(f'<path d="M{f(x - 1.6 * s)} {f(y - 4.4 * s)} L{f(x + 1.6 * s)} {f(y - 4.4 * s)} L{f(x + 1.2 * s)} {f(y)} L{f(x - 1.2 * s)} {f(y)} Z" fill="#FBF7EF"></path>')
        self.add(f'<rect x="{f(x - 1.8 * s)}" y="{f(y - 5.2 * s)}" width="{f(3.6 * s)}" height="{f(1 * s)}" rx="0.4" fill="#6B4226"></rect>')
        self.add(f'<rect x="{f(x - 1.4 * s)}" y="{f(y - 3.2 * s)}" width="{f(2.8 * s)}" height="{f(1.2 * s)}" fill="#C89B6A"></rect>')


def L(a, b, col, w, extra=""):
    return f'<line x1="{f(a[0])}" y1="{f(a[1])}" x2="{f(b[0])}" y2="{f(b[1])}" stroke="{col}" stroke-width="{f(w)}" stroke-linecap="round"{extra}></line>'


def face_u(u, v, z):
    """以 (u, v, z) 為左上角、沿 u 方向的立面局部座標（1 單位 = 1 螢幕 px 長度，y 向下）。"""
    x0, y0 = P(u, v, z)
    return f'matrix(0.894 0.447 0 1 {f(x0)} {f(y0)})'


def face_v(u, v, z):
    """沿 v 方向的立面（左牆）局部座標，局部 x 往 +v。"""
    x0, y0 = P(u, v, z)
    return f'matrix(-0.894 0.447 0 1 {f(x0)} {f(y0)})'


S5 = math.sqrt(5)

# 所有素材共用的 SVG 定義。
DEFS = (
    '<filter id="soft" x="-30%" y="-30%" width="160%" height="160%"><feGaussianBlur stdDeviation="1.4"></feGaussianBlur></filter>'
    '<filter id="haze" x="-5%" y="-5%" width="110%" height="110%"><feGaussianBlur stdDeviation="0.35"></feGaussianBlur></filter>'
    # 疊在不透明背景以外的素材上：整體染暖（R 不變、G 略降、B 降較多），保留透明度
    '<filter id="warm" x="-10%" y="-10%" width="120%" height="120%" color-interpolation-filters="sRGB">'
    '<feColorMatrix type="matrix" values="1 0 0 0 0  0 0.96 0 0 0  0 0 0.87 0 0  0 0 0 1 0"></feColorMatrix></filter>'
    '<linearGradient id="shade" x1="0" y1="0" x2="1" y2="0"><stop offset="0" stop-color="#FFFFFF" stop-opacity="0.16"></stop>'
    '<stop offset="0.42" stop-color="#FFFFFF" stop-opacity="0"></stop><stop offset="0.58" stop-color="#000000" stop-opacity="0"></stop>'
    '<stop offset="1" stop-color="#000000" stop-opacity="0.3"></stop></linearGradient>'
    '<radialGradient id="warmbg" cx="0.35" cy="0.3" r="0.85"><stop offset="0" stop-color="#FFF6E6"></stop>'
    '<stop offset="0.7" stop-color="#F6DDB8"></stop><stop offset="1" stop-color="#E6C49A"></stop></radialGradient>'
    '<linearGradient id="sky" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#E6C9A2"></stop><stop offset="1" stop-color="#F8E7CC"></stop></linearGradient>'
    '<linearGradient id="floorLight" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#FFE4B0" stop-opacity="0.4"></stop>'
    '<stop offset="0.6" stop-color="#FFE4B0" stop-opacity="0"></stop><stop offset="1" stop-color="#5A3418" stop-opacity="0.22"></stop></linearGradient>'
    f'<pattern id="planks" width="24" height="5" patternUnits="userSpaceOnUse" patternTransform="matrix(0.894 0.447 -0.894 0.447 {f(CX)} {f(CY)})">'
    '<rect width="24" height="5" fill="#D6AC78"></rect>'
    '<rect y="4.4" width="24" height="0.6" fill="#A8773F" opacity="0.7"></rect>'
    '<rect x="11" width="0.5" height="5" fill="#A8773F" opacity="0.6"></rect>'
    '<rect x="2" y="1.3" width="6" height="0.5" fill="#E7C28A" opacity="0.6"></rect>'
    '<rect x="15" y="2.6" width="7" height="0.5" fill="#B9874F" opacity="0.5"></rect>'
    '</pattern>'
    # 右牆的木牆板（沿右牆的直條）
    f'<pattern id="panel" width="4.4" height="60" patternUnits="userSpaceOnUse" patternTransform="matrix(0.894 0.447 0 1 {f(CX)} {f(CY)})">'
    '<rect width="4.4" height="60" fill="#9A6A42"></rect>'
    '<rect width="0.45" height="60" fill="#6E4A2C" opacity="0.8"></rect>'
    '<rect x="1.4" width="1.2" height="60" fill="#B07C50" opacity="0.35"></rect>'
    '</pattern>'
)
