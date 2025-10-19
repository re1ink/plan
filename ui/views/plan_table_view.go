package views

import (
	"fmt"
	"image/color"
	"plan/dal/sqlite/plan"
	"plan/pkg/enums"
	"plan/pkg/utils/convert"
	types "plan/ui"
	"plan/ui/handler"
	"plan/ui/utils"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func (s *AppState) ShowPlanTable() fyne.CanvasObject {
	showAddPlanTableBtn := widget.NewButton("add plan", s.ShowAddPlanTable)
	topHBox := container.NewHBox(showAddPlanTableBtn, layout.NewSpacer())

	plans, err := plan.GetAll()
	if err != nil {
		fmt.Println(err)
	}

	planTable := widget.NewTable(
		func() (int, int) {
			return len(plans) + 1, 8
		},
		func() fyne.CanvasObject {
			text := canvas.NewText("", color.Black)
			text.Alignment = fyne.TextAlignCenter
			return text
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			text := o.(*canvas.Text)
			if i.Row == 0 {
				text.Text = []string{"Title", "Content", "Priority", "Status", "StartAt", "EndAt", "", ""}[i.Col]
				text.TextStyle = fyne.TextStyle{Bold: true}
				return
			}
			item := plans[i.Row-1]
			switch i.Col {
			case 0:
				text.Text = item.Title
			case 1:
				text.Text = utils.GetOmittedText(item.Content)
			case 2:
				priority := enums.Priority(item.Priority)
				text.Text = priority.String()
				text.Color = priority.Color()
			case 3:
				text.Text = strconv.Itoa(int(item.Status))
			case 4:
				text.Text = convert.TimeFormat10(item.StartAt)
			case 5:
				text.Text = convert.TimeFormat10(item.EndAt)
			case 6:
				text.Text = "Edit"
				text.Color = color.NRGBA{R: 0, G: 0, B: 255, A: 255}
			case 7:
				text.Text = "Delete"
				text.Color = color.NRGBA{R: 255, G: 0, B: 0, A: 255}
			}
		},
	)

	planTable.SetColumnWidth(0, 100)
	planTable.SetColumnWidth(1, 200)
	planTable.SetColumnWidth(2, 60)
	planTable.SetColumnWidth(3, 60)
	planTable.SetColumnWidth(4, 100)
	planTable.SetColumnWidth(5, 100)
	planTable.SetColumnWidth(6, 40)
	planTable.SetColumnWidth(7, 50)

	planTable.OnSelected = func(id widget.TableCellID) {
		if id.Row == 0 {
			return
		}
		item := plans[id.Row-1]
		switch id.Col {
		case 1:
			s.GetPlanContentMenu(item.Content)
		case 6:
			s.ShowEditPlanTable(&item)
		case 7:
			handler.DeletePlan(item.ID)
			s.ShowSuccessTopNotification(types.DeletePlanSuccess, 1*time.Second)
			s.SwitchPage(s.ShowPlanTable())
		default:
			return
		}
	}

	return container.NewBorder(
		topHBox,
		nil,
		nil,
		nil,
		planTable,
	)
}
