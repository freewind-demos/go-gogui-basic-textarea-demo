package main

import (
	// go-gui 的 gui 包提供窗口、控件和主题这些基础能力。
	"github.com/go-gui-org/go-gui/gui"
	// backend 包负责把窗口真正跑起来：创建系统窗口并驱动每一帧。
	"github.com/go-gui-org/go-gui/gui/backend"
)

// App 是这个 demo 的全部状态，只有一个字段：文本框里当前的文字。
// go-gui 的界面是「每帧根据状态重建」的，所以状态放在这里而不是控件里。
type App struct {
	Text string
}

func main() {
	// 用深色主题，和系统的浅色窗口对比明显一些。
	gui.SetTheme(gui.ThemeDark)

	// 创建一个普通窗口：宽 720、高 520，标题就是控件的名字。
	w := gui.NewWindow(gui.WindowCfg{
		// State 挂在窗口上，视图中用 gui.State[App](w) 取回来。
		State: &App{Text: ""},
		// 窗口标题。
		Title: "go-gui - Textarea",
		// 初始尺寸。
		Width:  720,
		Height: 520,
		// OnInit 只在窗口创建时执行一次，用来装界面和设置初始焦点。
		OnInit: func(w *gui.Window) {
			// 告诉窗口每一帧调用哪个函数来生成界面。
			w.SetView(view)
			// 光标直接落在文本框里，打开就能打字。
			w.SetFocus("editor")
		},
	})

	// 进入事件循环，直到窗口关闭。
	backend.Run(w)
}

// view 生成整个界面。go-gui 会在每一帧重新调用它。
func view(w *gui.Window) gui.View {
	// 取回窗口状态。
	app := gui.State[App](w)
	// 当前主题，用来给文字取配色和字号。
	theme := gui.CurrentTheme()

	// Column 是纵向排列的容器，这里让它铺满整个窗口。
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill,
		// 四周留白，文本框不贴着窗口边。
		Padding: gui.PaddingMedium,
		// 标题和文本框之间的间距。
		Spacing: gui.SpacingMedium,
		// 背景用主题的面板色。
		Color: theme.ColorBackground,
		Content: []gui.View{
			// 唯一的文字标签：控件名。
			gui.Text(gui.TextCfg{
				Text:      "Textarea",
				TextStyle: theme.TextStyleTitle,
			}),
			// 多行输入框：Mode 设为 InputMultiline 就是 Textarea。
			gui.Input(gui.InputCfg{
				// ID 同时是滚动状态的键，下面 Scrollable 需要它。
				ID: "editor",
				// 多行模式。
				Mode: gui.InputMultiline,
				// 文本超出高度后可以滚动。
				Scrollable: true,
				// 占满剩余空间。
				Sizing: gui.FillFill,
				// 显示状态里的文字。
				Text: app.Text,
				// 空的时候显示一句提示。
				Placeholder: "在这里输入…",
				// 每次文字变化都写回状态，下一帧自然显示新内容。
				OnTextChanged: func(s string, ctx gui.EventCtx) {
					gui.State[App](ctx.Window).Text = s
				},
			}),
		},
	})
}