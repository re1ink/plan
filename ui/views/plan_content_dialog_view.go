package views

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func (s *AppState) GetPlanContentMenu(content string) {
	d := dialog.NewCustom(
		"content detail",
		"Ok",
		widget.NewLabel(content),
		*s.window,
	)
	d.Resize(fyne.NewSize(1000, 750))
	d.Show()
}
