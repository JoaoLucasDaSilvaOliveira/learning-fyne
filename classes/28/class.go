package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
)

//manual layout
// here you have control of everything:
// - position, size, ...
// but you will have to control also:
// - responsiveness; indexes, ...
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")
		
	c := container.NewWithoutLayout()

	label := widget.NewLabel("A")
	label.Move(fyne.NewPos(300, 300)) 
	//firts is x axis position, and second is y axis position:
	/*
			         |start y
			         | axis
			         |
	start	         |               end 
	x axis	         |               x axis
     ----------------+----------------->
			         |
			         |
			         |
					 | end y
			         V axis
	 */
	label.Resize(fyne.NewSize(90, 50))
	
	button := widget.NewButton("B", nil)
	button.Move(fyne.NewPos(150, 300)) 
	button.Resize(fyne.NewSize(50, 25))
	

	c.Add(label)
	c.Add(button)

	w.SetContent(c)
	w.ShowAndRun()
}
