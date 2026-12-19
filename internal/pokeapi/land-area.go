package pokeapi

import (
	"encoding/json"
	"net/http"

	"github.com/eytanzweig-cmd/bootdev-pokedex/internal/pokecache"
)

type LocAreaList struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type LocAreaDetail struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	GameIndex            int    `json:"game_index"`
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	Location struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Names []struct {
		Name     string `json:"name"`
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
			MaxChance        int `json:"max_chance"`
			EncounterDetails []struct {
				MinLevel int `json:"min_level"`
				MaxLevel int `json:"max_level"`
				Chance   int `json:"chance"`
				Method   struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				ConditionValues []any `json:"condition_values"`
				PokemonDetails  any   `json:"pokemon_details"`
			} `json:"encounter_details"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

func getData(client *http.Client, cache *pokecache.Cache, url string) ([]byte, error) {
	// Get data from cache if it's there
	rawData, found := cache.Get(url)

	var err error = nil
	// If it's not there, make an API call and cache it
	if !found {
		rawData, err = MakeAPIGet(client, url)
		if err == nil {
			cache.Add(url, rawData)
		}
	}

	return rawData, err
}

func GetLocAreaDetail(client *http.Client, cache *pokecache.Cache, url string) ([]string, error) {
	rawData, err := getData(client, cache, url)
	if err != nil {
		return []string{}, err
	}

	areaDetails := LocAreaDetail{}
	err = json.Unmarshal(rawData, &areaDetails)
	if err != nil {
		return []string{}, err
	}

	results := make([]string, 0)
	for i := range areaDetails.PokemonEncounters {
		results = append(results, areaDetails.PokemonEncounters[i].Pokemon.Name)
	}
	return results, nil
}

func GetLocAreaList(client *http.Client, cache *pokecache.Cache, url string) (string, string, []string, error) {
	rawData, err := getData(client, cache, url)
	if err != nil {
		return "", "", []string{}, err
	}

	locArea := LocAreaList{}
	err = json.Unmarshal(rawData, &locArea)
	if err != nil {
		return "", "", []string{}, err
	}

	results := make([]string, 0)
	for i := range locArea.Results {
		results = append(results, locArea.Results[i].Name)
	}
	return locArea.Next, locArea.Previous, results, nil
}
