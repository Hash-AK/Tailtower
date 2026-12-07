package main

import (
	"fmt"
	"net/http"
	"os"
)

var apiKey = os.Getenv("TAILSCALE_API_KEY")
var tailnetID = os.Getenv("TAILNET_ID")

func getActive(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "test")
}
func main() {
	http.HandleFunc("/getactive", getActive)
	http.ListenAndServe("localhost:8080", nil)
}
