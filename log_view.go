package main

import (
	"ciwang/translate/internal/pipeline"

	"github.com/egoist/mygo/ui"
)

// logView is the log page: a scrollable view of the latest translation
// run's detailed trace (routing, group requests/replies, per-line
// verdicts, rescue retries), reached from 设置 → 查看日志. Same page
// anatomy as the translate page: header row, body, bottom action bar.
func (a *app) logView(c *ui.Context) {
	t := c.Theme()
	text := a.log.Render()

	// Header: back button left, title — mirrors the translate page header.
	ui.Row(c).Gap(10).AlignItems(ui.Center).Height(32).Children(func() {
		if ui.Button(c, "← 返回").Clicked() {
			a.tab = 0
			c.Invalidate()
		}
		ui.Text(c, "翻译日志").Bold().FontSize(15)
		ui.Text(c, "").Grow(1)
	})

	// Body card: bordered container matching the translate page's cards.
	ui.Scroll(c).TrackScroll(&a.logScroll).Grow(1).
			Background(t.Surface).
			Border(1, t.Border).
			Radius(8).
			Padding(12).
			Children(func() {
			ui.Column(c).Fill().Children(func() {
				if text == "" {
					ui.Text(c, "暂无日志 — 翻译一次后这里会显示完整流程").
						FontSize(13).TextColor(t.TextMuted).LineHeight(1.6)
				} else {
					ui.Text(c, text).FontSize(12).LineHeight(1.5)
				}
			})
	})

	// Bottom bar: utilities left, hint right — mirrors the translate page.
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		if ui.Button(c, "复制日志").Clicked() && text != "" {
			c.WriteClipboard(text)
		}
		if ui.Button(c, "清空").Clicked() {
			a.log = pipeline.NewLogger()
			c.Invalidate()
		}
		ui.Text(c, "").Grow(1)
		ui.Text(c, "每次翻译生成一份新日志").FontSize(11).TextColor(t.TextMuted)
	})
}
