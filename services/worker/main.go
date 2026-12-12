package main

import (
	"github.com/GetCart-Commerce/open-tag/internal/platform/config"
	"github.com/GetCart-Commerce/open-tag/internal/platform/lifecycle"
)

func main() {
	lifecycle.Main("worker", 8082, config.Requirements{Database: true, NATS: true})
}
