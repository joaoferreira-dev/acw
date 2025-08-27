package main

import (
	"github.com/joaoferreira-dev/acw/cmd"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	cmd.Execute()
}
