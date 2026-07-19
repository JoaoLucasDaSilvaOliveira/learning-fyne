package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/widget"
)

// slicer
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	sliderBind := binding.NewFloat()

	slider1 := widget.NewSliderWithData(0, 100, sliderBind)
	label := widget.NewLabelWithData(binding.FloatToString(sliderBind))

	vBox := container.NewVBox(label, slider1)
	
	w.SetContent(container.NewCenter(vBox))

	w.ShowAndRun()
}
