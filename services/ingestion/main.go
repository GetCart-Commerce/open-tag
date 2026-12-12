package main

import (
	"github.com/GetCart-Commerce/open-tag/internal/platform/config"
	"github.com/GetCart-Commerce/open-tag/internal/platform/lifecycle"
)

func main() {
	lifecycle.Main("ingestion", 8081, config.Requirements{NATS: true})
}
