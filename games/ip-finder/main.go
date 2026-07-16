package main

import (
	"encoding/json"
	"io"
	"net"
	"net/http"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.NewWithID("fyne.games.ip-finder")

	w := a.NewWindow("What's my ip")

	label := widget.NewLabel("What's yours ip?")
	
	labelPublicIp := widget.NewLabel("Your public ip is ")
	labelPublicValue := widget.NewLabel("...")
	ipInfoAndValue := container.NewHBox(labelPublicIp, labelPublicValue)
	
	labelPrivateIp := widget.NewLabel("Your private ip is ")
	labelPrivateValue := widget.NewLabel("...")
	privateipInfoAndValue := container.NewHBox(labelPrivateIp, labelPrivateValue)

	button := widget.NewButton("Run", func() {
		labelPublicValue.Text = myPublicIP()
		labelPublicValue.Refresh()
		labelPrivateValue.Text = myPrivateIP()
		labelPrivateValue.Refresh()
	})

	vBox := container.NewVBox(container.NewCenter(label), container.NewCenter(ipInfoAndValue), container.NewCenter(privateipInfoAndValue), container.NewCenter(button))

	w.SetContent(vBox)
	
	w.ShowAndRun()
}

func myPublicIP() string {
	req, err := http.Get("http://ip-api.com/json")

	if err != nil {
		return err.Error()
	}

	defer req.Body.Close()

	body, err := io.ReadAll(req.Body)

	type ip struct {
		Query string
	}

	ipObj := new(ip)

	if err := json.Unmarshal(body, ipObj); err != nil {
		return err.Error()
	}

	return ipObj.Query
}

func myPrivateIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return err.Error()
	}

	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}

		ip := ipNet.IP.To4()
		if ip == nil || ip.IsLoopback() {
			continue
		}

		if ip.IsPrivate() {
			return ip.String()
		}
	}

	return "IP privado não encontrado"
}
