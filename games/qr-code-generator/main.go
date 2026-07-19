package main

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/widget"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
	"github.com/skip2/go-qrcode"
)

func main() {
	a := app.NewWithID("fyne.games.qr-code-generator")

	w := utils.NewWindowWithSize(a, "QR Code - Generator")

	urlBind := binding.NewString()
	urlEntry := widget.NewEntryWithData(urlBind)
	urlEntry.SetPlaceHolder("https://google.com")

	errorText := canvas.NewText("", color.NRGBA{R: 220, G: 38, B: 38, A: 255})
	errorText.TextStyle = fyne.TextStyle{Bold: true}
	errorText.Alignment = fyne.TextAlignCenter

	setError := func(message string) {
		errorText.Text = message
		canvas.Refresh(errorText)
	}

	urlEntry.OnChanged = func(string) {
		setError("")
	}

	form := widget.NewForm(
		widget.NewFormItem("Url", urlEntry),
	)

	vbox := container.NewVBox(form, errorText)

	form.OnSubmit = func() {
		urlContent, err := urlBind.Get()

		if err != nil {
			setError(fmt.Sprintf("Não foi possível ler a URL: %v", err))
			return
		}

		imgByte, err := formOnSubmitFunction(urlContent)

		if err != nil {
			setError(fmt.Sprintf("Não foi possível gerar o QR Code: %v", err))
			return
		}

		imgResource := fyne.NewStaticResource("qr-code", imgByte)

		qrCodeImg := canvas.NewImageFromResource(imgResource)
		qrCodeImg.FillMode = canvas.ImageFillOriginal

		label := widget.NewLabel("")
		label.Alignment = fyne.TextAlignCenter

		qrCodeVBox := container.NewVBox(qrCodeImg, label)

		w.Resize(fyne.NewSize(qrCodeImg.Size().Width+label.Size().Width, qrCodeImg.Size().Height+label.Size().Height))
		w.SetContent(container.NewCenter(qrCodeVBox))
		w.CenterOnScreen()

		go func() {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()

			for i := 10; i >= 0; i-- {
				fyne.Do(func() {
					label.SetText(fmt.Sprintf("Returning on %ds", i))
				})
				<-ticker.C
			}

			fyne.Do(func() {
				urlEntry.SetText("")
				w.Resize(utils.DEF_WINDOW_SIZE)
				w.SetContent(vbox)
				w.CenterOnScreen()
			})
		}()
	}

	w.SetContent(vbox)

	w.ShowAndRun()
}

func formOnSubmitFunction(urlString string) ([]byte, error) {
	return qrcode.Encode(urlString, qrcode.Medium, 200)
}
