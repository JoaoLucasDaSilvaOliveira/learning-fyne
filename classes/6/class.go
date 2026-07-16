package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
	"net/url"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

// creating hyperlinks
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "Login")

	//creating url
	url, _ := url.Parse("https://google.com")

	//hyperlink widget
	hyperlink := widget.NewHyperlink("Visit google", url)

	w.SetContent(hyperlink)

	w.ShowAndRun()
}
