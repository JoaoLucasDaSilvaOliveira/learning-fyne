package main

import (
	bundle "github.com/JoaoLucasDaSilvaOliveira/learning-fyne/games/dice/assets"
	"image/color"
	"math/rand/v2"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.NewWithID("fyne.games.dice")

	w := a.NewWindow("Dice Game")

	dices := []fyne.Resource{
		bundle.DicePng1,
		bundle.DicePng2,
		bundle.DicePng3,
		bundle.DicePng4,
		bundle.DicePng5,
		bundle.DicePng6,
	}

	currentDice := 0
	img := canvas.NewImageFromResource(dices[currentDice])
	img.FillMode = canvas.ImageFillOriginal

	input := widget.NewEntry()
	input.SetPlaceHolder("0")

	title := canvas.NewText("Tem dado em casa?", color.Black)
	title.Alignment = fyne.TextAlignCenter
	title.TextStyle = fyne.TextStyle{Bold: true}

	answer := canvas.NewText("", color.Black)
	answer.Alignment = fyne.TextAlignCenter
	answer.TextStyle = fyne.TextStyle{Bold: true}

	textBox := container.NewHBox(title, answer)

	var button *widget.Button
	button = widget.NewButton("Play", func() {
		changeDice(img, dices, input, answer)
		button.Disable()
	})
	button.Importance = widget.HighImportance
	button.Disable()

	label := canvas.NewText("Aposte o número do dado:", color.Black)

	input.OnChanged = onChangedGuessEntry(input, button, answer)

	hBox := container.NewHBox(
		label,
		input,
	)

	vBox := container.NewVBox(
		container.NewCenter(img),
		container.NewCenter(button),
		container.NewCenter(textBox),
		container.NewCenter(hBox),
	)

	w.SetContent(container.NewCenter(vBox))

	w.ShowAndRun()
}

func changeDice(img *canvas.Image, dices []fyne.Resource, entry *widget.Entry, answer *canvas.Text) {
	nextDice := rand.IntN(len(dices))
	img.Resource = dices[nextDice]
	img.Refresh()

	guess, _ := strconv.Atoi(entry.Text)
	diceNumber := nextDice + 1

	entry.SetText("")

	if guess == diceNumber {
		answer.Text = "Deu green"
		answer.Color = color.RGBA{G: 180, A: 255}
	} else {
		answer.Text = "Deu red"
		answer.Color = color.RGBA{R: 220, A: 255}
	}
	answer.Refresh()
}

func onChangedGuessEntry(entry *widget.Entry, button *widget.Button, answer *canvas.Text) func(string) {
	return func(value string) {
		answer.Text = ""
		answer.Refresh()

		if value == "" {
			if !button.Disabled() {
				button.Disable()
			}
			return
		}

		if len(value) > 1 {
			value = value[:1]
		}

		if value[0] < '1' || value[0] > '6' {
			entry.SetText("")
			if !button.Disabled() {
				button.Disable()
			}
			return
		}

		if entry.Text != value {
			entry.SetText(value)
		}

		if button.Disabled() {
			button.Enable()
		}
	}
}
