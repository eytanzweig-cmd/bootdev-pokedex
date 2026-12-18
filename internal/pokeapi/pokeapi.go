package pokeapi

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func NewClient() http.Client {
	return http.Client{Timeout: 10 * time.Second}
}

func MakeAPIGet(client *http.Client, url string) []byte {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		fmt.Println("Error:", err)
		return []byte{}
	}
	req.Header.Set("Accept", "application/json")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println("Error:", err)
		return []byte{}
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		fmt.Println("Error:", fmt.Errorf("Response failed with status code: %d\n", res.StatusCode))
		return []byte{}
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error:", err)
		return []byte{}
	}

	return body
}
