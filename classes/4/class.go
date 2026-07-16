package main

import (
	"fmt"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

// creating buttons
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "Login")

	button := widget.NewButton("Somenthig", func() {
		fmt.Println("Tapped")
	})

	w.SetContent(button)

	w.ShowAndRun()
}
