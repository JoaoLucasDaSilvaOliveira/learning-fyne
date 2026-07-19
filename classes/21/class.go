package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

// accordion
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	item1 := widget.NewAccordionItem("Apple", widget.NewLabel("Hi I'm red"))
	item2 := widget.NewAccordionItem("Orange", widget.NewLabel("Hi I'm orange"))
	item3 := widget.NewAccordionItem("Pineapple", widget.NewLabel("Hi I'm yellow"))

	ac := widget.NewAccordion(item1, item2, item3)

	w.SetContent(ac)

	w.ShowAndRun()
}
