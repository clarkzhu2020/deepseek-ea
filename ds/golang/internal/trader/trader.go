package trader

import (
	"context"
	"fmt"
	"log"
	"time"

	"crypto-trading-bot/internal/binance"
	"crypto-trading-bot/internal/config"
	"crypto-trading-bot/internal/deepseek"
	"crypto-trading-bot/internal/position"
)

// Bot represents the trading bot
type Bot struct {
	config    *config.Config
	binance   *binance.Client
	deepseek  *deepseek.Client
	position  *position.Manager
	isRunning bool
}

// New creates a new trading bot instance
func New(cfg *config.Config) (*Bot, error) {
	// Create Binance client
	binanceClient, err := binance.New(cfg.Binance)
	if err != nil {
		return nil, fmt.Errorf("failed to create Binance client: %w", err)
	}

	// Create DeepSeek client
	deepseekClient, err := deepseek.New(cfg.DeepSeek)
	if err != nil {
		return nil, fmt.Errorf("failed to create DeepSeek client: %w", err)
	}

	// Create position manager
	positionManager := position.New(cfg.Trading)

	return &Bot{
		config:   cfg,
		binance:  binanceClient,
		deepseek: deepseekClient,
		position: positionManager,
	}, nil
}

// Start starts the trading bot
func (b *Bot) Start(ctx context.Context) error {
	if b.isRunning {
		return fmt.Errorf("bot is already running")
	}

	b.isRunning = true
	defer func() { b.isRunning = false }()

	log.Printf("Trading bot started for symbol %s", b.config.Trading.Symbol)

	ticker := time.NewTicker(time.Duration(b.config.Trading.PollInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Trading bot stopped by context")
			return ctx.Err()
		case <-ticker.C:
			if err := b.runTradingCycle(ctx); err != nil {
				log.Printf("Trading cycle error: %v", err)
				// Continue running even if one cycle fails
			}
		}
	}
}

// runTradingCycle executes one complete trading cycle
func (b *Bot) runTradingCycle(ctx context.Context) error {
	// 1. Get market data
	klines, err := b.binance.GetKlines(ctx, b.config.Trading.Symbol, b.config.Trading.Interval, 100)
	if err != nil {
		return fmt.Errorf("failed to get market data: %w", err)
	}

	// 2. Get current price
	currentPrice, err := b.binance.GetCurrentPrice(ctx, b.config.Trading.Symbol)
	if err != nil {
		return fmt.Errorf("failed to get current price: %w", err)
	}

	// 3. Analyze market with DeepSeek AI
	analysis, err := b.deepseek.AnalyzeMarket(ctx, klines, currentPrice)
	if err != nil {
		return fmt.Errorf("failed to analyze market: %w", err)
	}

	log.Printf("AI Analysis: Action=%s, Confidence=%.2f, Reason=%s",
		analysis.Action, analysis.Confidence, analysis.Reason)

	// 4. Execute trading decision
	return b.executeTradingDecision(ctx, analysis, currentPrice)
}

// executeTradingDecision executes the trading decision based on AI analysis
func (b *Bot) executeTradingDecision(ctx context.Context, analysis *deepseek.Analysis, currentPrice float64) error {
	switch analysis.Action {
	case "BUY":
		return b.executeBuy(ctx, currentPrice, analysis)
	case "SELL":
		return b.executeSell(ctx, currentPrice, analysis)
	case "HOLD":
		log.Printf("Holding position, current price: %.2f", currentPrice)
		return nil
	default:
		log.Printf("Unknown action: %s", analysis.Action)
		return nil
	}
}

// executeBuy executes a buy order
func (b *Bot) executeBuy(ctx context.Context, currentPrice float64, analysis *deepseek.Analysis) error {
	// Check if we can buy more
	if !b.position.CanBuy(b.config.Trading.TradeAmount, b.config.Trading.MaxPosition) {
		log.Println("Cannot buy: position limit reached")
		return nil
	}

	// Calculate quantity based on trade amount
	quantity := b.config.Trading.TradeAmount / currentPrice

	// Place buy order
	orderID, err := b.binance.PlaceBuyOrder(ctx, b.config.Trading.Symbol, quantity, currentPrice)
	if err != nil {
		return fmt.Errorf("failed to place buy order: %w", err)
	}

	// Update position
	b.position.AddPosition(quantity, currentPrice)

	log.Printf("BUY executed: OrderID=%s, Quantity=%.6f, Price=%.2f, Reason=%s",
		orderID, quantity, currentPrice, analysis.Reason)

	return nil
}

// executeSell executes a sell order
func (b *Bot) executeSell(ctx context.Context, currentPrice float64, analysis *deepseek.Analysis) error {
	// Check if we have position to sell
	if !b.position.HasPosition() {
		log.Println("Cannot sell: no position to sell")
		return nil
	}

	// Get quantity to sell (sell all position)
	quantity := b.position.GetQuantity()

	// Place sell order
	orderID, err := b.binance.PlaceSellOrder(ctx, b.config.Trading.Symbol, quantity, currentPrice)
	if err != nil {
		return fmt.Errorf("failed to place sell order: %w", err)
	}

	// Calculate profit/loss
	pnl := b.position.CalculatePnL(currentPrice)

	// Update position
	b.position.ClosePosition()

	log.Printf("SELL executed: OrderID=%s, Quantity=%.6f, Price=%.2f, PnL=%.2f, Reason=%s",
		orderID, quantity, currentPrice, pnl, analysis.Reason)

	return nil
}

// GetStatus returns the current status of the trading bot
func (b *Bot) GetStatus() map[string]interface{} {
	return map[string]interface{}{
		"is_running": b.isRunning,
		"symbol":     b.config.Trading.Symbol,
		"position":   b.position.GetStatus(),
	}
}
