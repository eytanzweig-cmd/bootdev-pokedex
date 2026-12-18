package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type LocArea struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func GetLocAreaData(client *http.Client, url string) (string, string, []string) {
	rawData := MakeAPIGet(client, url)

	locArea := LocArea{}
	err := json.Unmarshal(rawData, &locArea)
	if err != nil {
		fmt.Println(err)
	}

	results := make([]string, 0)
	for i := range locArea.Results {
		results = append(results, locArea.Results[i].Name)
	}
	return locArea.Next, locArea.Previous, results
}
