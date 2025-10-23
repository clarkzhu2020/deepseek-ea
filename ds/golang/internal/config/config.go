package config

import (
	"encoding/json"
	"os"
)

// Config holds all configuration for the trading bot
type Config struct {
	// Binance API configuration
	Binance BinanceConfig `json:"binance"`

	// DeepSeek API configuration
	DeepSeek DeepSeekConfig `json:"deepseek"`

	// Trading configuration
	Trading TradingConfig `json:"trading"`

	// Logging configuration
	Logging LoggingConfig `json:"logging"`
}

// BinanceConfig holds Binance API settings
type BinanceConfig struct {
	APIKey    string `json:"api_key"`
	APISecret string `json:"api_secret"`
	BaseURL   string `json:"base_url"`
	TestNet   bool   `json:"testnet"`
}

// DeepSeekConfig holds DeepSeek API settings
type DeepSeekConfig struct {
	APIKey  string `json:"api_key"`
	BaseURL string `json:"base_url"`
	Model   string `json:"model"`
}

// TradingConfig holds trading parameters
type TradingConfig struct {
	Symbol       string  `json:"symbol"`
	Interval     string  `json:"interval"`
	TradeAmount  float64 `json:"trade_amount"`
	MaxPosition  float64 `json:"max_position"`
	StopLoss     float64 `json:"stop_loss"`
	TakeProfit   float64 `json:"take_profit"`
	PollInterval int     `json:"poll_interval_seconds"`
}

// LoggingConfig holds logging settings
type LoggingConfig struct {
	Level  string `json:"level"`
	Format string `json:"format"`
	File   string `json:"file"`
}

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
	// Default configuration
	cfg := &Config{
		Binance: BinanceConfig{
			BaseURL: "https://api.binance.com",
			TestNet: true,
		},
		DeepSeek: DeepSeekConfig{
			BaseURL: "https://api.deepseek.com",
			Model:   "deepseek-chat",
		},
		Trading: TradingConfig{
			Symbol:       "BTCUSDT",
			Interval:     "1m",
			TradeAmount:  100.0,
			MaxPosition:  1000.0,
			StopLoss:     0.02,
			TakeProfit:   0.05,
			PollInterval: 60,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
			File:   "trading.log",
		},
	}

	// Load from config file if exists
	if configFile := os.Getenv("CONFIG_FILE"); configFile != "" {
		if err := loadFromFile(cfg, configFile); err != nil {
			return nil, err
		}
	} else if _, err := os.Stat("configs/config.json"); err == nil {
		if err := loadFromFile(cfg, "configs/config.json"); err != nil {
			return nil, err
		}
	}

	// Override with environment variables
	loadFromEnv(cfg)

	return cfg, nil
}

// loadFromFile loads configuration from JSON file
func loadFromFile(cfg *Config, filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, cfg)
}

// loadFromEnv loads configuration from environment variables
func loadFromEnv(cfg *Config) {
	if key := os.Getenv("BINANCE_API_KEY"); key != "" {
		cfg.Binance.APIKey = key
	}
	if secret := os.Getenv("BINANCE_API_SECRET"); secret != "" {
		cfg.Binance.APISecret = secret
	}
	if key := os.Getenv("DEEPSEEK_API_KEY"); key != "" {
		cfg.DeepSeek.APIKey = key
	}
	if testnet := os.Getenv("BINANCE_TESTNET"); testnet == "false" {
		cfg.Binance.TestNet = false
	}
}
