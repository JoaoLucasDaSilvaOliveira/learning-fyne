package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

// main menu
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	menuItem1 := fyne.NewMenuItem("File", func() {
		
	})
	menuItem2 := fyne.NewMenuItem("Other", func() {
		
	})
	
	menu1 := fyne.NewMenu("Aff", menuItem1)
	menu2 := fyne.NewMenu("Veyr", menuItem2)
	
	mainMenu := fyne.NewMainMenu(menu1, menu2)

	w.SetMainMenu(mainMenu)

	w.ShowAndRun()
}
