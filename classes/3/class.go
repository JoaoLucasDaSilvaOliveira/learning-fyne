package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

// creating label / TextLabel
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "Login")

	label := widget.NewLabel("Text")

	w.SetContent(label)

	w.ShowAndRun()
}
