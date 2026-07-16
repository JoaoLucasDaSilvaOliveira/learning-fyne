package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
	"image/color"
	"math/rand"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// layouts
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	rectangle := canvas.NewRectangle(color.Black)
	rectangle.SetMinSize(fyne.NewSize(100, 50))

	button := widget.NewButton("Clique para mudar a cor do retângulo", func() {
		x := uint8(rand.Intn(256))
		y := uint8(rand.Intn(256))
		z := uint8(rand.Intn(256))
		rectangle.FillColor = color.RGBA{R: x, G: y, B: z, A: 255}
		rectangle.Refresh()
	})

	vBox := container.NewHBox(button, rectangle)

	w.SetContent(vBox)

	w.ShowAndRun()
}
