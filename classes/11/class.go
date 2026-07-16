package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// showing icons
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	icon := widget.NewIcon(theme.CancelIcon())

	w.SetContent(icon)

	w.ShowAndRun()
}
