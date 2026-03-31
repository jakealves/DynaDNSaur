package main

import (
	"flag"
	"log"
	"os"

	"github.com/jakealves/dynadnsaur/internal/config"
	"github.com/jakealves/dynadnsaur/internal/ip"
	"github.com/jakealves/dynadnsaur/internal/updater"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to YAML config file")
	flag.Parse()

	logger := log.New(os.Stdout, "", log.LstdFlags)

	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Fatalf("ERROR: failed to load config: %v", err)
	}

	logger.Println("DynaDNSaur starting")
	logger.Printf("IP source: %s", cfg.IPSourceURL)
	logger.Printf("Update endpoint: %s %s", cfg.UpdateMethod, cfg.UpdateURL)

	if len(cfg.Headers) > 0 {
		names := make([]string, 0, len(cfg.Headers))
		for k := range cfg.Headers {
			names = append(names, k)
		}
		logger.Printf("Request headers configured: %v", names)
	}

	for _, w := range cfg.Warnings() {
		logger.Printf("WARNING: %s", w)
	}

	currentIP, err := ip.Fetch(cfg.IPSourceURL)
	if err != nil {
		logger.Fatalf("ERROR: failed to fetch public IP: %v", err)
	}
	logger.Printf("Detected public IP: %s", currentIP)

	err = updater.Update(updater.Config{
		Method:       cfg.UpdateMethod,
		URL:          cfg.UpdateURL,
		Headers:      cfg.Headers,
		BodyTemplate: cfg.BodyTemplate,
		SuccessCode:  cfg.SuccessCode,
	}, currentIP)
	if err != nil {
		logger.Fatalf("ERROR: DNS update failed: %v", err)
	}

	logger.Println("DNS update succeeded")
}
