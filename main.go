package main

func main() {
	cfg := config{
		cmdRegistry: getCommands(),
	}
	startRepl(&cfg)

}
