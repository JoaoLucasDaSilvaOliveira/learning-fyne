package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
	"image/color"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
)

// changing colors
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "Login")

	//color from image/color
	colorText := color.NRGBA{R: 0, G: 0, B: 255, A: 255}

	text := canvas.NewText("Hello, this is a text", colorText)

	w.SetContent(text)

	w.ShowAndRun()
}
