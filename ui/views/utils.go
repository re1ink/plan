package views

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func (s *AppState) ShowSuccessTopNotification(msg string, duration time.Duration) {
	s.ShowTopNotification(msg, duration, color.NRGBA{R: 0, G: 255, B: 0, A: 255})
}

func (s *AppState) ShowFailTopNotification(msg string, duration time.Duration) {
	s.ShowTopNotification(msg, duration, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
}

func (s *AppState) ShowTopNotification(msg string, duration time.Duration, color color.Color) {
	text := &canvas.Text{
		Color:     color,
		Text:      msg,
		TextSize:  float32(18),
		Alignment: fyne.TextAlignCenter,
	}

	content := container.New(
		layout.NewCenterLayout(),
		container.New(
			layout.NewGridWrapLayout(fyne.NewSize(200, 40)),
			text,
		),
	)

	c := (*s.window).Canvas()
	popUpContent := container.NewPadded(content)
	popUp := widget.NewModalPopUp(popUpContent, c)
	popUp.Refresh()

	wSize := (*s.window).Canvas().Size()
	popupSize := popUp.MinSize()

	xPos := (wSize.Width - popupSize.Width) / 2
	topPosition := fyne.NewPos(xPos, 20)

	topPopup := widget.NewPopUp(popUpContent, c)
	topPopup.Move(topPosition)
	topPopup.Show()

	if duration > 0 {
		go func() {
			time.Sleep(duration)
			fyne.Do(func() {
				topPopup.Hide()
			})
		}()
	}
}
