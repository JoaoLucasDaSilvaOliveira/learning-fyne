package main

import (
	"fmt"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

// creating checkboxes
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "Login")

	ckeckbox := widget.NewCheck("Somenthig", func(b bool) {
		if b {
			fmt.Println("value is true")
		} else {
			fmt.Println("value is false")
		}
	})

	w.SetContent(ckeckbox)

	w.ShowAndRun()
}
