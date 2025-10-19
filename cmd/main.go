package main

import (
	"plan/ui/views"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"

	"plan/assets"
)

func main() {

	a := app.New()
	a.SetIcon(fyne.NewStaticResource("AppIcon", assets.AppIcon))

	w := a.NewWindow("plan")
	w.Resize(fyne.NewSize(750, 500))
	w.SetFixedSize(true)

	c := container.NewStack()

	appState := views.NewAppState(&w, c)
	appState.SwitchPage(appState.ShowPlanTable())

	w.SetContent(c)
	w.CenterOnScreen()
	w.ShowAndRun()
}
