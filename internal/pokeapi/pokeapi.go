package pokeapi

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const baseURL string = "https://pokeapi.co/api/v2/"

func MakeAPIGet(operation string, param []string) string {

	var URL strings.Builder

	URL.WriteString(baseURL)
	URL.WriteString(operation)
	URL.WriteString("/")

	if len(param) > 0 {
		for i := range param {
			if i == 0 {
				URL.WriteString("?")
			} else {
				URL.WriteString("&")
			}
			URL.WriteString(param[i])
		}
	}

	fmt.Println(URL.String())
	client := &http.Client{Timeout: 10 * time.Second}

	req, err := http.NewRequest(http.MethodGet, URL.String(), nil)
	if err != nil {
		fmt.Println("Error:", err)
		return ""
	}
	req.Header.Set("Accept", "application/json")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println("Error:", err)
		return ""
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		fmt.Println("Error:", fmt.Errorf("Response failed with status code: %d\n", res.StatusCode))
		return ""
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error:", err)
		return ""
	}

	return string(body)
}
