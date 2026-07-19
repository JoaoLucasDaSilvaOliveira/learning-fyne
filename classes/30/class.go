package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
)

// table
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	table := widget.NewTableWithHeaders(
		func() (rows int, cols int) { return 3, 3 },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(tci widget.TableCellID, co fyne.CanvasObject) {
			label := co.(*widget.Label)
			label.SetText(fmt.Sprintf("%d - %d", tci.Col, tci.Row))
		},
	)

	w.SetContent(table)

	w.ShowAndRun()
}
