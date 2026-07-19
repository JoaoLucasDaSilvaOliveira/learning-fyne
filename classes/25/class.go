package main

import (
	"io"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
)

// file handling - loading
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	btn := widget.NewButton("Open .txt files", func() {
		fyneDialog := dialog.NewFileOpen(dialogFunc, w)
		fyneDialog.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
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

	data, err := io.ReadAll(reader)
	if err != nil {
		return
	}

	fileContent := widget.NewLabel(string(data))
	fileContent.Wrapping = fyne.TextWrapWord

	w := fyne.CurrentApp().NewWindow(reader.URI().Name())
	w.Resize(fyne.NewSize(400, 400))
	w.SetContent(container.NewScroll(fileContent))
	w.Show()
}
