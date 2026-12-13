package main

import (
	"github.com/alexlangev/rss-aggregator/internal/config"
	"fmt"
)

func main() {
	// do something
	cfg := config.Read()
	fmt.Println(cfg)

	config.SetUser(cfg, "Alex")

	cfg = config.Read()
	fmt.Println(cfg)
}
