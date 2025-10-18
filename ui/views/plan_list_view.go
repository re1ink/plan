package views

import (
	"fmt"
	"plan/dal/sqlite/plan"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func (s *AppState) ShowPlanList() fyne.CanvasObject {

	showAddPlanTableBtn := widget.NewButton("add plan", s.ShowAddPlanTable)

	topHBox := container.NewHBox(showAddPlanTableBtn)

	plans, err := plan.GetAll()
	if err != nil {
		fmt.Println(err)
	}

	cards := make([]fyne.CanvasObject, len(plans))

	for idx, item := range plans {
		card := widget.NewCard(
			item.Title,
			strconv.FormatInt(item.EndAt, 10),
			widget.NewLabel(item.Content),
		)
		cards[idx] = card
	}
	vBox := container.NewVBox(cards...)
	scroll := container.NewVScroll(vBox)
	return container.NewBorder(
		topHBox,
		nil,
		nil,
		nil,
		scroll,
	)
}
