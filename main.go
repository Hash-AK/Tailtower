package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"time"
)

var apiKey = os.Getenv("TAILSCALE_API_KEY")
var tailnetID = os.Getenv("TAILNET_ID")

type ClientConnectivity struct {
	Endpoints []string
}
type Device struct {
	Addresses                 []string
	ID                        string
	NodeID                    string
	User                      string
	Name                      string
	Hostname                  string
	ClientVersion             string
	UpdateAvailable           bool
	OS                        string
	Created                   string
	ConnectedToControl        bool
	LastSeen                  string //Date string in RFC 3339
	KeyExpiryDisabled         bool
	Expires                   string
	Authorized                bool
	IsExternal                bool
	MultipleConnections       bool
	MachineKey                string
	NodeKey                   string
	BlocksIncomingConnections bool
	EnabledRoutes             []string
	AdvertisedRoutes          []string
	ClientConnectivity        ClientConnectivity
	Tags                      []string
	TailnetLockError          string
	TailnetLockKey            string
	SSHEnabled                bool
}
type TailnetDevices struct {
	Devices []Device
}

var deviceTemplate, _ = template.New("device.html").Funcs(template.FuncMap{"LocalTime": func(timeString string) string {
	if len(timeString) == 0 {
		return "Never connected"
	}
	localtime, err := time.Parse(time.RFC3339, timeString)
	if err != nil {
		return timeString // Deal with it
	}
	return localtime.Local().Format("Monday, 02 January 2006 15:04:05")
}}).ParseFiles("templates/device.html")

func getActive(w http.ResponseWriter, req *http.Request) {
	listTailnetURL := "https://api.tailscale.com/api/v2/tailnet/" + tailnetID + "/devices"
	GetRequest, _ := http.NewRequest("GET", listTailnetURL, nil)
	GetRequest.Header.Set("Authorization", "Bearer "+apiKey)
	response, err := http.DefaultClient.Do(GetRequest)
	if err != nil {
		fmt.Printf("Error making request: %s\n", err)
	}
	//fmt.Fprintf(w, "Status code: %d\n", response.StatusCode)
	var devices TailnetDevices
	err = json.NewDecoder(response.Body).Decode(&devices)
	if err != nil {
		fmt.Printf("Error decoding JSON: %s\n", err)
	}
	for i := 0; i < len(devices.Devices); i++ {
		//fmt.Fprintf(w, "Name: %s\nLast Seen: %s\nConnected to control? : %t\n\n", devices.Devices[i].Name, devices.Devices[i].LastSeen, devices.Devices[i].ConnectedToControl)
	}

	err = deviceTemplate.Execute(w, devices)
	if err != nil {
		fmt.Printf("Error running template: %s\n", err)
	}
}
func getDevice(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "test")
}
func main() {

	if len(tailnetID) == 0 {
		fmt.Println("Tailnet ID empty, defaulting to '-'...")
		tailnetID = "-"
	}
	if len(apiKey) == 0 {
		fmt.Printf("Error, no API key was provided. Please provide one (tailscale cli is not yet supported).\nExciting now...\n")
		os.Exit(1)
	}
	http.HandleFunc("/getactive", getActive)
	http.HandleFunc("/device", getDevice)
	http.HandleFunc("/static/styles.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./web/styles.css")
	})
	http.ListenAndServe("localhost:8080", nil)
}
