package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

// multiline entry widget
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	multi := widget.NewMultiLineEntry()
	multi.SetText("Oi, meu nome é fyne\nSou uma aplicação desktop")
	multi.Wrapping = fyne.TextWrapWord

	w.SetContent(multi)

	w.ShowAndRun()
}
