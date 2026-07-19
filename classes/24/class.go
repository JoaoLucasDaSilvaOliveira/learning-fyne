package main

import (
	"fmt"

	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
)

// collored buttons
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	button := utils.NewColoredButton("click-me", utils.NewColor(255, 0, 0, 255), utils.NewColor(255, 255, 255, 255), buttonFunc)

	w.SetContent(container.NewVBox(button.Appearance))

	w.ShowAndRun()
}

func buttonFunc() {
	fmt.Println("Tapped")
}
