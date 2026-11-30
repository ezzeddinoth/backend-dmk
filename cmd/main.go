package main

import (
	"flag"

	"dhkr/internal/api/router"
	"dhkr/internal/config"
)

type args struct {
	env *string
}

// @title									dhkr
// @version									1.0
// @description								dhkr Specification
// @BasePath								/api
func main() {
	args := parseArgs()
	config.LoadEnv(*args.env)

	r := router.NewRouter()
	r.SetupRouter()
	r.Run()
}

func parseArgs() (args args) {
	args.env = flag.String("env", ".env", "path to environment file")
	flag.Parse()
	return args
}
