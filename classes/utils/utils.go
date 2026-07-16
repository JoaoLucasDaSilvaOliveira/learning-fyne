package utils

import "fyne.io/fyne/v2"

func NewWindowWithSize(app fyne.App, title string) fyne.Window {
	w := app.NewWindow(title)

	w.Resize(fyne.NewSize(1000, 600))
	w.CenterOnScreen()

	return w
}

func NewWindowWithCustomSize(app fyne.App, title string, widthSize float32, heightSize float32) fyne.Window {
	w := app.NewWindow(title)

	w.Resize(fyne.NewSize(widthSize, heightSize))
	w.CenterOnScreen()

	return w
}


