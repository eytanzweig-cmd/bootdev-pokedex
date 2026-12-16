package pokeapi

import (
	"fmt"
	"encoding/json"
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

func GetLocAreaData(url string) (string, string, []string) {
	rawData := MakeAPIGet(url)

	locArea := LocArea{}
	err := json.Unmarshal(rawData, &locArea)
	if err != nil {
    fmt.Println(err)
	}

	results := make([]string,0)
	for i := range locArea.Results {
		results = append(results,locArea.Results[i].Name)
	}
	return locArea.Next, locArea.Previous, results
}
