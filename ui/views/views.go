package views

import "fyne.io/fyne/v2"

type AppState struct {
	window    *fyne.Window
	container *fyne.Container
}

func NewAppState(w *fyne.Window, c *fyne.Container) *AppState {
	return &AppState{
		window:    w,
		container: c,
	}
}

func (s *AppState) SwitchPage(page fyne.CanvasObject) {
	s.container.Objects = nil
	s.container.Add(page)
	s.container.Refresh()
}
