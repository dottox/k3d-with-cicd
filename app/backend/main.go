package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type Specs struct {
	Color   string `json:"color"`
	Version string `json:"version"`
}

func GetSpecs(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	specs := Specs{
		os.Getenv("APP_COLOR"),
		os.Getenv("APP_VERSION"),
	}

	if specs.Color == "" || specs.Version == "" {
		http.Error(w, "Environment variables APP_COLOR and APP_VERSION must be set", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(specs); err != nil {
		http.Error(w, "Failed to encode specs!!!!!", http.StatusInternalServerError)
		return
	}

}

func main() {
	http.HandleFunc("/specs", GetSpecs)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Initializing backend server on port %s..\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		panic(err)
	}
}
