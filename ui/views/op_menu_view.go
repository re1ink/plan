package views

import (
	"plan/dal/model"
	types "plan/ui"
	"plan/ui/handler"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func (s *AppState) GetOpMenu(item model.Plan) (opMenu *widget.Button) {
	opMenu = widget.NewButton("...", func() {
		menu := fyne.NewMenu("",
			fyne.NewMenuItem("edit", func() {
				s.ShowEditPlanTable(&item)
			}),
			fyne.NewMenuItem("delete", func() {
				handler.DeletePlan(item.ID)
				s.ShowSuccessTopNotification(types.DeletePlanSuccess, 1*time.Second)
				s.SwitchPage(s.ShowPlanList())
			}),
		)
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(opMenu)
		pos = pos.Add(fyne.NewPos(opMenu.Size().Width, opMenu.Size().Height))
		widget.ShowPopUpMenuAtPosition(menu, (*s.window).Canvas(), pos)
	})
	return
}
