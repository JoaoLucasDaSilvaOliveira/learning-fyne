package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
)

// showing images
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "Login")

	img := canvas.NewImageFromFile("/home/dev_jao/Downloads/image.jpg")

	w.SetContent(img)

	w.ShowAndRun()
}
