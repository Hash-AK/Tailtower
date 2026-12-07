package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

var apiKey = os.Getenv("TAILSCALE_API_KEY")
var tailnetID = os.Getenv("TAILNET_ID")

func getActive(w http.ResponseWriter, req *http.Request) {
	listTailnetURL := "https://api.tailscale.com/api/v2/tailnet/" + tailnetID + "/devices"
	GetRequest, _ := http.NewRequest("GET", listTailnetURL, nil)
	GetRequest.Header.Set("Authorization", "Bearer "+apiKey)
	response, err := http.DefaultClient.Do(GetRequest)
	if err != nil {
		fmt.Printf("error making request: %s\n", err)
	}
	fmt.Fprintf(w, "Status code: %d\n", response.StatusCode)
	body, _ := io.ReadAll(response.Body)
	stringifiedBody := string(body)
	fmt.Fprintf(w, "%s\n", stringifiedBody)
}
func main() {
	http.HandleFunc("/getactive", getActive)
	http.ListenAndServe("localhost:8080", nil)
}
