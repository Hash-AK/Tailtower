package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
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
	LastSeen                  string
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
}
type TailnetDevices struct {
	Devices []Device
}

func getActive(w http.ResponseWriter, req *http.Request) {
	listTailnetURL := "https://api.tailscale.com/api/v2/tailnet/" + tailnetID + "/devices"
	GetRequest, _ := http.NewRequest("GET", listTailnetURL, nil)
	GetRequest.Header.Set("Authorization", "Bearer "+apiKey)
	response, err := http.DefaultClient.Do(GetRequest)
	if err != nil {
		fmt.Printf("error making request: %s\n", err)
	}
	fmt.Fprintf(w, "Status code: %d\n", response.StatusCode)
	//body, _ := io.ReadAll(response.Body)
	//stringifiedBody := string(body)
	var devices TailnetDevices
	err = json.NewDecoder(response.Body).Decode(&devices)
	//fmt.Fprintf(w, "%s\n", stringifiedBody)
	fmt.Fprintf(w, "%s\n", devices.Devices[0].ClientVersion)
}
func main() {
	http.HandleFunc("/getactive", getActive)
	http.ListenAndServe("localhost:8080", nil)
}
