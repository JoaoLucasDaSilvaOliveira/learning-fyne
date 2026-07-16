package main

import (
	"encoding/json"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
	"net/http"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

// cards
func main() {
	a := app.New()

	w := utils.NewWindowWithSize(a, "")

	img := canvas.NewImageFromURI(GetPokemonSprite("pikachu"))
	img.FillMode = canvas.ImageFillOriginal

	card := widget.NewCard("Card", "This is a card", img)

	w.SetContent(container.NewVBox(card))

	w.ShowAndRun()
}

func GetPokemonSprite(namePokemon string) fyne.URI {
	url := "https://pokeapi.co/api/v2/pokemon/" + namePokemon

	reponse, err := http.Get(url)
	if err != nil {
		return nil
	}

	defer reponse.Body.Close()

	//struct made just to store the desired data
	type desiredData struct {
		Sprites struct {
			FrontDefault string `json:"front_default"`
		} `json:"sprites"`
	}

	data := new(desiredData)

	if err := json.NewDecoder(reponse.Body).Decode(data); err != nil {
		return nil
	}

	uriImg, err := storage.ParseURI(data.Sprites.FrontDefault)

	if err != nil {
		return nil
	}

	return uriImg
}
