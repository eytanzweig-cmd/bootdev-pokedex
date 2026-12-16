package main

type config struct {
	landAreaNext  string
	landAreaPrev  string
	cmdRegistry   map[string]cliCommand
}

func main() {
	cfg := config{
		landAreaNext: "https://pokeapi.co/api/v2/location-area",
		landAreaPrev: "",
		cmdRegistry:    getCommands(),
	}
	startRepl(&cfg)

}
