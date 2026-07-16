package main

import (
	"fmt"
	"image/color"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/classes/utils"
	"github.com/JoaoLucasDaSilvaOliveira/learning-fyne/games/weather-api/dto"
	"github.com/joho/godotenv"
)

var (
	client          = http.DefaultClient
	baseUrlApi      = "https://api.openweathermap.org/data/2.5/weather"
	apiKey          = ""
	WeatherResponse = new(dto.WeatherAPIResponse)
)

func init() {
	client.Timeout = time.Second * 5
	LoadEnviormentVariables()
	key := os.Getenv("WEATHER_API_KEY")
	apiKey = key
}

func main() {
	a := app.NewWithID("fyne.games.weather-api")

	w := utils.NewWindowWithSize(a, "Weather API in Fyne")

	bgColor := utils.NewColor(1, 7, 174, 255)
	
	ShowForm(w, bgColor)

	w.ShowAndRun()
}

func ShowForm(w fyne.Window, backGroundColor color.Color) {
	background := canvas.NewRectangle(backGroundColor)

	formCard := Card("Weather Fyne API", "Digit yours informations, please", Form(w, backGroundColor))

	content := container.NewStack(
		background,
		container.NewCenter(formCard),
	)

	w.SetContent(content)
}

func ShowWeatherInformation(w fyne.Window, backGroundColor color.Color) {
	background := canvas.NewRectangle(backGroundColor)

	weatherCard := WeatherInformationCard(w, backGroundColor)

	content := container.NewStack(
		background,
		container.NewCenter(weatherCard),
	)

	w.SetContent(content)
}

func callWeatherAPI(cityName string, countryFlag string) (*dto.WeatherAPIResponse, error) {
	url := baseUrlApi + fmt.Sprintf("?q=%s,%s&units=metric&lang=pt_br&appid=%s", cityName, countryFlag, apiKey)
	resp, err := client.Get(url)

	if err != nil {
		return nil, fmt.Errorf("error on api call: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("error on api call, check the city name, country flag and the api key")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading api response: %w", err)
	}

	apiResponse, err := dto.UnmarshalWeatherAPIResponse(body)

	if err != nil {
		return nil, fmt.Errorf("error on api parse: %w", err)
	}

	return apiResponse, nil
}

func LoadEnviormentVariables() {
	godotenv.Load(".env")
}

func Card(title string, subtitle string, obj fyne.CanvasObject) *widget.Card {
	card := widget.NewCard(title, subtitle, obj)
	return card
}

func Form(w fyne.Window, backGroundColor color.Color) fyne.CanvasObject {
	cityNameBind := binding.NewString()
	cityInput := widget.NewEntryWithData(cityNameBind)
	cityInput.SetPlaceHolder("Ex.: Amazonas")
	cityInputBox := container.NewGridWrap(
		fyne.NewSize(260, cityInput.MinSize().Height),
		cityInput,
	)
	cityFormItem := widget.NewFormItem("City name", cityInputBox)

	countryFlgBind := binding.NewString()
	countryInput := widget.NewEntryWithData(countryFlgBind)
	countryInput.SetPlaceHolder("Ex.: BR")
	countryInputBox := container.NewGridWrap(
		fyne.NewSize(260, countryInput.MinSize().Height),
		countryInput,
	)
	countryFormItem := widget.NewFormItem("Country flag", countryInputBox)

	form := widget.NewForm(
		cityFormItem,
		countryFormItem,
	)
	errorLabel := canvas.NewText("", utils.NewColor(255, 0, 0, 255))
	errorLabel.TextStyle.Bold = true

	cityInput.OnChanged = func(_ string) {
		errorLabel.Text = ""
	}
	countryInput.OnChanged = func(_ string) {
		errorLabel.Text = ""
	}

	buttonSubmit := widget.NewButton("Search", func() {
		countryFlgBindParsed, _ := countryFlgBind.Get()
		cityNameBindParsed, _ := cityNameBind.Get()
		countryFlgBindParsed = strings.TrimSpace(countryFlgBindParsed)
		cityNameBindParsed = strings.TrimSpace(cityNameBindParsed)
		if countryFlgBindParsed == "" || cityNameBindParsed == "" {
			return
		}
		resp, err := callWeatherAPI(cityNameBindParsed, countryFlgBindParsed)
		if err != nil {
			errorLabel.Text = err.Error()
			return
		}
		WeatherResponse = resp
		_ = cityNameBind.Set("")
		_ = countryFlgBind.Set("")
		ShowWeatherInformation(w, backGroundColor)
	})
	buttonSubmit.Importance = widget.HighImportance

	go func() {
		ticker := time.NewTicker(time.Millisecond)
		for range ticker.C {
			fyne.Do(func() {
				countryFlgBindParsed, _ := countryFlgBind.Get()
				cityNameBindParsed, _ := cityNameBind.Get()
				if strings.TrimSpace(countryFlgBindParsed) == "" || strings.TrimSpace(cityNameBindParsed) == "" {
					buttonSubmit.Disable()
					return
				}
				buttonSubmit.Enable()
			})
		}
	}()

	content := container.NewVBox(
		form,
		errorLabel,
		container.NewCenter(buttonSubmit),
	)

	return content
}

func WeatherInformationCard(w fyne.Window, backGroundColor color.Color) *widget.Card {
	weatherDescription := ""
	if len(WeatherResponse.Weather) > 0 {
		weatherDescription = WeatherResponse.Weather[0].Description
	}

	buttonCleanWeatherResponse := widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), func() {
		WeatherResponse = new(dto.WeatherAPIResponse)
		ShowForm(w, backGroundColor)
	})

	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("Temperature: %.1f°C", WeatherResponse.Main.Temp)),
		widget.NewLabel(fmt.Sprintf("Feels like: %.1f°C", WeatherResponse.Main.FeelsLike)),
		widget.NewLabel(fmt.Sprintf("Weather: %s", weatherDescription)),
		widget.NewLabel(fmt.Sprintf("Humidity: %d%%", WeatherResponse.Main.Humidity)),
		widget.NewLabel(fmt.Sprintf("Wind: %.1f m/s", WeatherResponse.Wind.Speed)),
		container.NewCenter(buttonCleanWeatherResponse),
	)

	return Card(WeatherResponse.Name, WeatherResponse.Sys.Country, container.NewCenter(content))
}
