package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// themes
func main() {
	a := app.New()

	//setting new theme
	a.Settings().SetTheme(theme.DarkTheme())

	w := utils.NewWindowWithSize(a, "")

	btn := widget.NewButton("", func() {})

	w.SetContent(btn)

	w.ShowAndRun()
}