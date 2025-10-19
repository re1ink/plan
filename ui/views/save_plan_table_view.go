package views

import (
	"fmt"
	"plan/dal/model"
	"plan/pkg/enums"
	types "plan/ui"
	"plan/ui/handler"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/data/validation"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func (s *AppState) ShowAddPlanTable() {
	s.ShowSavePlanTable(nil, false)
}

func (s *AppState) ShowEditPlanTable(item *model.Plan) {
	s.ShowSavePlanTable(item, true)
}

// ShowSavePlanTable 展示添加计划表单
func (s *AppState) ShowSavePlanTable(item *model.Plan, updated bool) {

	titleData := binding.NewString()
	contentData := binding.NewString()
	priorityData := binding.NewString()

	titleEntry := widget.NewEntryWithData(titleData)
	titleEntry.PlaceHolder = "please enter plan title..."
	titleEntry.Validator = validation.NewRegexp(`^.+$`, "must enter title")

	contentEntry := widget.NewEntryWithData(contentData)
	contentEntry.MultiLine = true
	contentEntry.PlaceHolder = "please enter plan content..."
	contentEntry.SetMinRowsVisible(13)

	prioritySelect := widget.NewSelectWithData(enums.PriorityStrOptions, priorityData)
	prioritySelect.SetSelected(enums.PriorityNormalStr)

	startTimeEntry := widget.NewDateEntry()
	startTimeEntry.PlaceHolder = "Start Date"
	now := time.Now()
	startTimeEntry.SetDate(&now)

	endTimeEntry := widget.NewDateEntry()
	endTimeEntry.PlaceHolder = "End Date"
	after := now.Add(24 * time.Hour)
	endTimeEntry.SetDate(&after)

	if item != nil {
		titleEntry.SetText(item.Title)
		contentEntry.SetText(item.Content)
		prioritySelect.SetSelected(enums.Priority(item.Priority).String())
		st := time.UnixMilli(item.StartAt)
		et := time.UnixMilli(item.EndAt)
		startTimeEntry.SetDate(&st)
		endTimeEntry.SetDate(&et)
	}

	scheduleHBox := container.NewGridWithColumns(2, startTimeEntry, endTimeEntry)

	form := widget.NewForm(
		widget.NewFormItem("*Title", titleEntry),
		widget.NewFormItem("*Priority", prioritySelect),
		widget.NewFormItem("*Period", scheduleHBox),
		widget.NewFormItem("Content", contentEntry),
	)

	d := dialog.NewCustomConfirm(
		types.SavePlan,
		types.Save,
		types.Cancel,
		form,
		func(confirmed bool) {
			if confirmed {
				if !updated {
					err := handler.AddPlan(
						titleEntry.Text,
						contentEntry.Text,
						prioritySelect.Selected,
						startTimeEntry.Text,
						endTimeEntry.Text,
					)
					if err != nil {
						fmt.Println(err)
						s.ShowFailTopNotification(types.SavePlanFail, 1*time.Second)
						return
					}
				} else {
					item.Title = titleEntry.Text
					item.Content = contentEntry.Text
					item.Priority = uint8(enums.ParsePriority(prioritySelect.Selected))
					st, err := time.ParseInLocation(types.DateFormtF10, startTimeEntry.Text, time.Local)
					if err != nil {
						fmt.Printf("start time parse failed: %v\n", err)
						s.ShowFailTopNotification(types.SavePlanFail, 1*time.Second)
						return
					}
					et, err := time.ParseInLocation(types.DateFormtF10, endTimeEntry.Text, time.Local)
					if err != nil {
						fmt.Printf("end time parse failed: %v\n", err)
						s.ShowFailTopNotification(types.SavePlanFail, 1*time.Second)
						return
					}
					item.StartAt = st.UnixMilli()
					item.EndAt = et.UnixMilli()
					handler.EditPlan(*item)
				}
				s.ShowSuccessTopNotification(types.SavePlanSuccess, 1*time.Second)
				s.SwitchPage(s.ShowPlanTable())
			}
		},
		*s.window,
	)

	d.Resize(fyne.NewSize(1400, 900))
	d.Show()
}
