package main

import (
	"fmt"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
	"image/color"
	"math/rand/v2"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// randomic number generator
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	label := canvas.NewText("Randomic Number Generator", color.Black)
	label.TextSize = 40

	randNumberGen := canvas.NewText("", color.Black)
	label.TextSize = 40

	btn := widget.NewButton("Generate", func() {
		rand := rand.IntN(101)
		randNumberGen.Text = fmt.Sprintf("%d", rand)
	})

	w.SetContent(
		container.NewVBox(
			label,
			btn,
			randNumberGen,
		),
	)

	w.ShowAndRun()
}
