package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
)

// file handling - saving
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	entry := widget.NewMultiLineEntry()
	entry.SetPlaceHolder("Write here ...")

	btn := widget.NewButton("Save file", func() {
		fyneDialog := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			dialogFunc(writer, err, []byte(entry.Text), w)
		}, w)
		fyneDialog.SetFileName("file.txt")
		fyneDialog.Show()
		fyneDialog.Resize(fyne.NewSize(1200, 800))
	})

	vbox := container.NewVBox(entry, btn)

	w.SetContent(vbox)

	w.ShowAndRun()
}

func dialogFunc(writer fyne.URIWriteCloser, err error, content []byte, parent fyne.Window) {
	if err != nil {
		return
	}
	defer writer.Close()

	_, error := writer.Write(content)

	if error != nil {
		dialog.ShowError(err, parent)
		return
	}

	dialog.ShowInformation("Sucess", "File saved", parent)
}
