package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"
)

// icon
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	w.SetIcon(theme.FyneLogo())

	w.ShowAndRun()
}
