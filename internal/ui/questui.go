package ui

import (
	"fmt"
	"image/color"

	"tinytakeout/internal/sim"
)

// 每日任務分頁與 ×2 加成顯示（docs/SRS.md §2B.12）。

var questIcons = map[sim.QuestKind]string{
	sim.QuestServe: "客", sim.QuestEarn: "$", sim.QuestTip: "賞",
	sim.QuestVIP: "V", sim.QuestRestock: "貨", sim.QuestUpgrade: "升",
}

var questTints = map[sim.QuestKind]color.RGBA{
	sim.QuestServe:   rgb(0x4E, 0x9A, 0x6A),
	sim.QuestEarn:    rgb(0xD9, 0xA0, 0x3C),
	sim.QuestTip:     rgb(0xC9, 0x8A, 0x3A),
	sim.QuestVIP:     rgb(0x9A, 0x72, 0xC9),
	sim.QuestRestock: rgb(0xA8, 0x7A, 0x4E),
	sim.QuestUpgrade: rgb(0x4F, 0x8F, 0xD9),
}

// questTitle 是任務名稱，例如「服務 90 位客人」。
func questTitle(q sim.Quest) string {
	n := Money(q.Target)
	switch q.Kind {
	case sim.QuestServe:
		return "服務 " + n + " 位客人"
	case sim.QuestEarn:
		return "賺 $" + n
	case sim.QuestTip:
		return "點 " + n + " 次小費"
	case sim.QuestVIP:
		return "接 " + n + " 單 VIP"
	case sim.QuestRestock:
		return "進貨 " + n + " 次"
	default:
		return "升級 " + n + " 級"
	}
}

func questProgressText(q sim.Quest) string {
	if q.Kind == sim.QuestEarn {
		return "$" + Money(q.Progress) + " / $" + Money(q.Target)
	}
	return Money(q.Progress) + " / " + Money(q.Target)
}

func (g *Game) drawQuests(c canvas) {
	qs := g.s.Quests
	for i, q := range qs {
		y := g.rowFrame(c, i)
		tint := questTints[q.Kind]
		c.roundRect(8, y+8, 28, 28, 6, darken(tint, 0.45))
		c.roundRect(8, y+8, 28, 26, 6, darken(tint, 0.15))
		c.textMid(22, y+7, 28, questIcons[q.Kind], 13, colCream, alignCenter)
		nameCol := colCream
		if q.Claimed {
			nameCol = colDim
		}
		c.text(44, y+5, questTitle(q), 12, nameCol, alignLeft)
		c.text(44, y+22, questProgressText(q)+" · 獎勵 $"+Money(q.Reward), 10, colDim, alignLeft)
		frac := clampF(q.Progress/q.Target, 0, 1)
		c.roundRect(44, y+37, 160, 2.5, 1.2, colPanel2)
		if frac > 0 {
			c.roundRect(44, y+37, 160*frac, 2.5, 1.2, tint)
		}
		b := rowButton(y)
		switch {
		case q.Claimed:
			c.roundFrame(b.x+0.5, b.y+0.5, b.w-1, b.h-1, 4, 1, withAlpha(colGreen, 0.6))
			c.textMid(b.x+b.w/2, b.y, b.h, "✓ 已領取", 11, colGreen, alignCenter)
		case q.Done():
			c.buttonFill(b, "領取 $"+Money(q.Reward), 11, true, true, 1)
		default:
			c.buttonFill(b, fmt.Sprintf("%d%%", int(frac*100)), 11, false, false, frac)
		}
	}
	g.drawQuestBonus(c, len(qs))
}

func (g *Game) drawQuestBonus(c canvas, row int) {
	y := g.rowFrame(c, row)
	c.roundRect(4, y+2, W-8, rowH-5, 6, withAlpha(colGold, 0.08))
	c.roundRect(8, y+8, 28, 28, 6, darken(colGold, 0.5))
	drawStar(c, 22, y+22, 9, colGold)
	c.text(44, y+5, "全部完成：收入 ×2", 12, colGold, alignLeft)
	remain, boosting := g.s.Boost()
	claimed := 0
	for _, q := range g.s.Quests {
		if q.Claimed {
			claimed++
		}
	}
	sub := fmt.Sprintf("領完 %d 個任務後可領 · 持續 10 分鐘", len(g.s.Quests))
	switch {
	case boosting:
		sub = "加成中 · 剩 " + ClockText(remain)
	case g.s.QuestBonusClaimed:
		sub = "今天已領 · 明天換新任務"
	}
	c.text(44, y+22, sub, 10, colDim, alignLeft)
	b := rowButton(y)
	switch {
	case g.s.QuestBonusReady():
		c.buttonFill(b, "領取 ×2", 11, true, true, 1)
	case boosting:
		c.roundRect(b.x, b.y, b.w, b.h, 4, withAlpha(colGold, 0.22))
		c.textMid(b.x+b.w/2, b.y, b.h, "×2 "+ClockText(remain), 12, colGold, alignCenter)
	case g.s.QuestBonusClaimed:
		c.roundFrame(b.x+0.5, b.y+0.5, b.w-1, b.h-1, 4, 1, withAlpha(colGreen, 0.6))
		c.textMid(b.x+b.w/2, b.y, b.h, "✓ 已領取", 11, colGreen, alignCenter)
	default:
		n := max(len(g.s.Quests), 1)
		c.buttonFill(b, fmt.Sprintf("%d / %d", claimed, n), 11, false, false, float64(claimed)/float64(n))
	}
}

func (g *Game) clickQuests(x, y float64) {
	for i := range g.s.Quests {
		if b := rowButton(rowY(i) - g.scroll); b.has(x, y) {
			if _, err := g.s.ClaimQuest(i); err == nil {
				g.markDirty()
				g.celebrate(b, i)
			}
		}
	}
	row := len(g.s.Quests)
	if b := rowButton(rowY(row) - g.scroll); b.has(x, y) {
		if err := g.s.ClaimQuestBonus(); err == nil {
			g.markDirty()
			g.celebrate(b, row)
			g.showToast("收入 ×2，持續 10 分鐘！")
		}
	}
}

// watchQuests 在任務剛達成時提示（換日時只重設計數）。
func (g *Game) watchQuests() {
	done := 0
	for _, q := range g.s.Quests {
		if q.Done() {
			done++
		}
	}
	if g.s.QuestDay == g.questDay && done > g.questDone {
		for _, q := range g.s.Quests {
			if q.Done() && !q.Claimed {
				g.showToast("任務完成：" + questTitle(q) + "，到「任務」領獎")
				break
			}
		}
	}
	g.questDay, g.questDone = g.s.QuestDay, done
}
