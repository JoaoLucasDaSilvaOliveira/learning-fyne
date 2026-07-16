package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
	"image/color"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
)

// gradients
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	gradient1 := canvas.NewRadialGradient(color.RGBA{R: 255, G: 0, B: 0, A: 255}, color.RGBA{R: 0, G: 0, B: 255, A: 255})
	w.SetContent(gradient1)

	w.ShowAndRun()
}
