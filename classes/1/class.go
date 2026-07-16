package main

import (
	"fyne.io/fyne/v2/app"
)

// Fisrt simple application
func main() {
	//creating first app
	a := app.New()

	//creating new window
	w := a.NewWindow("My new title")

	w.ShowAndRun()
}
