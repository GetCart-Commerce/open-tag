package main

import (
	"github.com/GetCart-Commerce/open-tag/internal/platform/config"
	"github.com/GetCart-Commerce/open-tag/internal/platform/lifecycle"
)

func main() {
	lifecycle.Main("api", 8080, config.Requirements{Database: true, Redis: true})
}
