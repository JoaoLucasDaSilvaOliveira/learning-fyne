package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
)

// drawing shapes
func main() {
	a := app.New()

	// Circle(a)
	// Rectangle(a)
	Line(a)

	a.Run()
}

func Circle(a fyne.App) {
	w := utils.NewWindowWithSize(a, "")

	circlePurple := canvas.NewCircle(color.RGBA{R: 255, G: 0, B: 255, A: 255})

	circlePurple.StrokeColor = color.Black
	circlePurple.StrokeWidth = 10

	w.SetContent(circlePurple)
	w.Show()
}
func Rectangle(a fyne.App) {
	w := utils.NewWindowWithSize(a, "")
	rectangle := canvas.NewRectangle(color.Black)

	rectangle.StrokeColor = color.RGBA{R: 0, G: 0, B: 255, A: 255}
	rectangle.StrokeWidth = 3

	w.SetContent(rectangle)

	w.Show()
}
func Line(a fyne.App) {
	w := utils.NewWindowWithSize(a, "")

	line := canvas.NewLine(color.Black)

	w.SetContent(line)
	w.Show()
}
