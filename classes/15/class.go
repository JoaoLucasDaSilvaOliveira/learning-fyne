package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// HSplits
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	label1 := widget.NewLabel("label1")
	label2 := widget.NewLabel("label2")

	w.SetContent(container.NewVSplit(
		label1,
		label2,
	))

	w.ShowAndRun()
}