package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// scroll
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	redRectangle := canvas.NewRectangle(utils.NewColor(255, 0, 0, 255))
	redRectangle.SetMinSize(fyne.NewSquareSize(400))
	blueRectangle := canvas.NewRectangle(utils.NewColor(0, 0, 255, 255))
	blueRectangle.SetMinSize(fyne.NewSquareSize(400))

	vbox := container.NewVBox(redRectangle, blueRectangle)
	
	w.SetContent(container.NewVScroll(vbox))

	w.ShowAndRun()
}
