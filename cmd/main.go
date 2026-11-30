package main

import (
	"dhkr/internal/api/router"
)

type args struct {
	env *string
}

// @title									dhkr
// @version									1.0
// @description								dhkr Specification
// @BasePath								/api
func main() {
	r := router.NewRouter()
	r.SetupRouter()
	r.Run()
}
