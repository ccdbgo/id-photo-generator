package main

import (
	_ "embed"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"github.com/ccdbp/id-photo-generator/internal/config"
	"github.com/ccdbp/id-photo-generator/internal/ui"
)

//go:embed assets/photo.png
var iconData []byte

func main() {
	// 创建应用
	myApp := app.NewWithID("com.ccdbp.idphotogenerator")
	myApp.Settings().SetTheme(nil) // 使用系统主题

	// 加载配置
	cfg := config.Load(myApp.Preferences())

	// 创建主窗口
	mainWin := myApp.NewWindow("证件照生成器")
	mainWin.Resize(fyne.NewSize(400, 500))

	// 设置应用图标（所有窗口均继承）
	icon := fyne.NewStaticResource("icon.png", iconData)
	myApp.SetIcon(icon)
	mainWin.SetIcon(icon)

	// 构建UI
	content := ui.BuildMainUI(myApp, cfg, mainWin)
	mainWin.SetContent(content)

	// 显示并运行
	mainWin.ShowAndRun()
}
