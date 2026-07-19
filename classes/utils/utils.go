package utils

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var (
	def_window_width float32 = 1000
	def_window_height float32 = 600
	DEF_WINDOW_SIZE = fyne.NewSize(def_window_width, def_window_height)
	
)

func NewWindowWithSize(app fyne.App, title string) fyne.Window {
	w := app.NewWindow(title)

	w.Resize(DEF_WINDOW_SIZE)
	w.CenterOnScreen()

	return w
}

func NewWindowWithCustomSize(app fyne.App, title string, widthSize float32, heightSize float32) fyne.Window {
	w := app.NewWindow(title)

	w.Resize(fyne.NewSize(widthSize, heightSize))
	w.CenterOnScreen()

	return w
}

func NewColor(R uint8, G uint8, B uint8, Alpha uint8) color.Color {
	return color.RGBA{R: R, B: B, G: G, A: Alpha}
}

type buttonTheme struct {
	fyne.Theme
	primary    color.Color
	foreground color.Color
}

func (t buttonTheme) Color(
	name fyne.ThemeColorName,
	variant fyne.ThemeVariant,
) color.Color {
	switch name {
	case theme.ColorNameButton:
		return t.primary

	case theme.ColorNameForeground:
		return t.foreground

	default:
		return t.Theme.Color(name, variant)
	}
}

type ColoredButton struct {
	Button *widget.Button
	Appearance fyne.CanvasObject
}

func NewColoredButton(text string, bgColor color.Color, textColor color.Color, onTapped func()) ColoredButton {
	btn := widget.NewButton(text, onTapped)

	return ColoredButton{
		Button: btn,
		Appearance: container.NewThemeOverride(
			btn,
			buttonTheme{
				Theme:      theme.DefaultTheme(),
				primary:    bgColor,
				foreground: textColor,
			},
		),
	}
}
