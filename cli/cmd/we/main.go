package main

import (
	"os"

	"github.com/F2077/we/cli/internal/app"
)

func main() {
	os.Exit(app.New().Run(os.Args[1:]))
}
