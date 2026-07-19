package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
)

// list
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	list := widget.NewList(
		func() int { return 3 },
		func() fyne.CanvasObject { return widget.NewLabel("I want coke") },
		func(lii widget.ListItemID, co fyne.CanvasObject) {
			label := co.(*widget.Label)
			if lii == 1 {
				label.Text = "I don't"
			}
		},
	)

	w.SetContent(list)

	w.ShowAndRun()
}
