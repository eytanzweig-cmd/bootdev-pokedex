package pokeapi

import (
	"fmt"
	"io"
	"net/http"
	"time"
	"github.com/eytanzweig-cmd/bootdev-pokedex/internal/pokecache"
)

func NewClient() http.Client {
	return http.Client{Timeout: 10 * time.Second}
}

func MakeAPIGet(client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return []byte{}, err
	}
	req.Header.Set("Accept", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return []byte{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return []byte{}, fmt.Errorf("Response failed with status code: %d\n", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return []byte{}, err
	}

	return body, nil
}

// Get raw data from either cache or API call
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
