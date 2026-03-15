package main

import "github.com/flastors/gw-exchanger/internal/app"

func main() {
	c := app.NewContext()
	c.Run()
}
