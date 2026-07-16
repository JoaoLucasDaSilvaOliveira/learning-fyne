package main

import (
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"

	"fyne.io/fyne/v2/app"
)

// working with multiple windows
func main() {
	a := app.New()

	loginWindow := utils.NewWindowWithSize(a, "Login")
	dashboardWindow := utils.NewWindowWithSize(a, "Dashboard")

	loginWindow.Show()
	dashboardWindow.Show()

	a.Run()
}
