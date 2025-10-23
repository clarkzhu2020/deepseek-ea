package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"crypto-trading-bot/internal/config"
	"crypto-trading-bot/internal/trader"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create trader instance
	tradingBot, err := trader.New(cfg)
	if err != nil {
		log.Fatalf("Failed to create trading bot: %v", err)
	}

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutdown signal received, stopping trading bot...")
		cancel()
	}()

	// Start trading bot
	log.Println("Starting crypto trading bot...")
	if err := tradingBot.Start(ctx); err != nil {
		log.Fatalf("Trading bot error: %v", err)
	}

	log.Println("Trading bot stopped gracefully")
}
