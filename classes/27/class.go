package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
)

// file handling - images
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	btn := widget.NewButton("Open .txt files", func() {
		fyneDialog := dialog.NewFileOpen(dialogFunc, w)
		fyneDialog.SetFilter(storage.NewExtensionFileFilter([]string{".jpg", ".png"}))
		fyneDialog.Show()
		fyneDialog.Resize(fyne.NewSize(1200, 800))
	})

	w.SetContent(btn)

	w.ShowAndRun()
}

func dialogFunc(reader fyne.URIReadCloser, err error) {
	if err != nil || reader == nil {
		return
	}

	defer reader.Close()

	image := canvas.NewImageFromReader(reader, "")
	image.FillMode = canvas.ImageFillOriginal

	w := fyne.CurrentApp().NewWindow(reader.URI().Name())
	w.Resize(fyne.NewSize(400, 400))
	w.SetContent(image)
	w.Show()
}
