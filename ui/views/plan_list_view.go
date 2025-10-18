package views

import (
	"fmt"
	"plan/dal/sqlite/plan"
	"plan/pkg/utils/convert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func (s *AppState) ShowPlanList() fyne.CanvasObject {

	showAddPlanTableBtn := widget.NewButton("add plan", s.ShowAddPlanTable)

	topHBox := container.NewHBox(showAddPlanTableBtn)

	plans, err := plan.GetAll()
	if err != nil {
		fmt.Println(err)
	}

	cardsWithOp := make([]fyne.CanvasObject, len(plans))

	for idx, item := range plans {
		card := widget.NewCard(
			item.Title,
			convert.TimeFormat10(item.StartAt)+"~"+convert.TimeFormat10(item.EndAt),
			widget.NewLabel(item.Content),
		)

		opMenu := s.GetOpMenu(item)

		cardWithOp := container.New(
			layout.NewBorderLayout(nil, nil, nil, opMenu),
			card,
			opMenu,
		)

		cardsWithOp[idx] = cardWithOp
	}
	vBox := container.NewVBox(cardsWithOp...)
	scroll := container.NewVScroll(vBox)
	return container.NewBorder(
		topHBox,
		nil,
		nil,
		nil,
		scroll,
	)
}
