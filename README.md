# Go + Go-Gui 基础 Textarea 演示

## ⚠️ 先说运行环境：Intel Mac 跑不起来

go-gui 从 **v0.99.0** 起砍掉了 darwin/amd64：macOS 后端改用 purego 调 AppKit / Metal，float 和 struct 传参依赖 arm64 trampoline，只在 Apple Silicon 上成立。在 Intel Mac 上，任何走到 `backend.Run` 的程序都会在**链接阶段**失败：

```
relocation target .../gui/backend.macOS_requires_arm64__Intel_Macs_are_not_supported not defined
```

这不是性能问题，也不是少装了什么，改代码绕不过去。`go vet`、交叉编译到 arm64、`gui/backend/soft` 离屏渲染都不受影响，只有真正开窗口不行。

想看到窗口，三条路：

- 换 Apple Silicon 的 Mac（本 demo 就是按 v0.101 写的，直接能跑）
- 换 Linux（X11）或 Windows，已在 Ubuntu 22.04 上验证过
- 把依赖降到 **v0.98.0** 及更早：那时的 macOS 后端是 cgo + Objective-C，Intel Mac 能编译能跑，但组件和 API 与 v0.101 有出入，代码要改

## 简介

用最少的代码演示 go-gui 里的多行文本输入框：一个铺满窗口的 Textarea，打开就能打字、换行、滚动。

go-gui 没有单独的 `Textarea` 控件，多行输入就是 `gui.Input` 加上 `Mode: gui.InputMultiline`。

## 快速开始

### 环境要求

- Go 1.26+
- macOS 需要 Apple Silicon（Intel Mac 见开头说明）

### 运行

```bash
# 下载依赖
go mod download

# 编译并运行
go run .
```

## 注意事项

- `Scrollable: true` 的滚动状态以 `InputCfg.ID` 作为键，所以多行输入框必须显式给 `ID`，不能留空。
- 界面是每帧重建的：`OnTextChanged` 里只负责把文字写回状态，不要在回调里做耗时操作。
- 窗口打开时用 `SetFocus("editor")` 把光标放进输入框，省掉一次点击。

## 教程

1. **状态在 Go 结构体里，不在控件里**

   go-gui 没有虚拟 DOM，也没有控件实例。每一帧都会调用一次 `view(w)`，用当前状态重新生成整棵界面树。所以这个 demo 只有一个状态字段：

   ```go
   type App struct {
       Text string
   }
   ```

   窗口创建时把 `&App{}` 挂到 `WindowCfg.State`，视图里用 `gui.State[App](w)` 取回来。

2. **Textarea 就是多行的 Input**

   ```go
   gui.Input(gui.InputCfg{
       ID:         "editor",
       Mode:       gui.InputMultiline,
       Scrollable: true,
       Sizing:     gui.FillFill,
       Text:       app.Text,
       Placeholder: "在这里输入…",
       OnTextChanged: func(s string, ctx gui.EventCtx) {
           gui.State[App](ctx.Window).Text = s
       },
   })
   ```

   `Mode` 决定回车是换行还是提交；`Scrollable` 让内容超出高度后可以滚动；`Sizing: gui.FillFill` 让它吃满标题之外的剩余空间。

3. **一次输入的完整回路**

   按键 → go-gui 更新输入框内部文本 → 调用 `OnTextChanged` → 把新文字写进 `App.Text` → 下一帧 `view` 用新状态重建界面。这就是 go-gui 全部的「数据流」，没有绑定语法，也没有观察者。