package views

import (
	"fmt"
	"plan/ui"
	"plan/ui/handler"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// ShowAddPlanTable 展示添加计划表单
func (s *AppState) ShowAddPlanTable() {

	titleEntry := widget.NewEntry()
	titleEntry.PlaceHolder = "please enter plan title..."

	contentEntry := widget.NewMultiLineEntry()
	contentEntry.PlaceHolder = "please enter plan content..."
	contentEntry.SetMinRowsVisible(5)

	prioritySelect := widget.NewSelect(ui.PriorityOptions, func(selected string) {})
	prioritySelect.SetSelected("Normal")

	deadlineEntry := widget.NewEntry()
	deadlineEntry.PlaceHolder = "YYYY/MM/DD"

	scheduleHBox := container.NewGridWithColumns(1, deadlineEntry)

	form := widget.NewForm(
		widget.NewFormItem("Title", titleEntry),
		widget.NewFormItem("Priority", prioritySelect),
		widget.NewFormItem("Deadline", scheduleHBox),
		widget.NewFormItem("Content", contentEntry),
	)

	d := dialog.NewCustomConfirm(
		ui.AddPlan,
		ui.Create,
		ui.Cancel,
		form,
		func(confirmed bool) {
			if confirmed {
				if err := handler.AddPlan(
					titleEntry.Text,
					contentEntry.Text,
					prioritySelect.Selected,
					deadlineEntry.Text,
				); err != nil {
					fmt.Println(err)
					s.ShowFailTopNotification(ui.AddPlanFail, 1*time.Second)
					return
				}
				s.ShowSuccessTopNotification(ui.AddPlanSuccess, 1*time.Second)
				s.SwitchPage(s.ShowPlanList())
			}
		},
		*s.window,
	)

	d.Resize(fyne.NewSize(500, 300))
	d.Show()
}
