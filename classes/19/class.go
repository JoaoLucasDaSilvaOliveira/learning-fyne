package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

// child menus
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	menuItem1 := fyne.NewMenuItem("file", func() {
		
	})
	menuItem1.ChildMenu = fyne.NewMenu("", 
		fyne.NewMenuItem("import", func() {
			
		}),
		fyne.NewMenuItem("export", func() {
			
		}),
	)
	
	menu1 := fyne.NewMenu("Options", menuItem1)
	
	mainMenu := fyne.NewMainMenu(menu1)

	w.SetMainMenu(mainMenu)

	w.ShowAndRun()
}
