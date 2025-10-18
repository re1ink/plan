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
	w.Resize(fyne.NewSize(1500, 1000))

	c := container.NewStack()

	appState := views.NewAppState(&w, c)
	appState.SwitchPage(appState.ShowPlanList())

	w.SetContent(c)
	w.ShowAndRun()
}
