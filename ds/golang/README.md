# Crypto Trading Bot

A Go-based cryptocurrency trading bot that uses DeepSeek AI for market analysis and automated trading decisions. This project is a Go port of the original Python `deepseek.py` trading logic, built with the CloudWeGo Eino framework.

## Features

- **AI-Powered Trading**: Uses DeepSeek AI for market analysis and trading signal generation
- **Binance Integration**: Real-time market data and automated trading execution via Binance API
- **Position Management**: Intelligent position sizing, stop-loss, and take-profit management
- **Risk Management**: Configurable position limits and risk controls
- **Real-time Analysis**: Continuous market monitoring with configurable polling intervals
- **Graceful Shutdown**: Proper signal handling for safe bot termination

## Architecture

```
├── cmd/                    # Application entry point
├── internal/
│   ├── config/            # Configuration management
│   ├── trader/            # Core trading bot logic
│   ├── binance/           # Binance API client
│   ├── deepseek/          # DeepSeek AI client
│   └── position/          # Position management
├── configs/               # Configuration files
└── pkg/                   # Public packages (if any)
```

## Prerequisites

- Go 1.18 or higher
- Binance API credentials (testnet recommended for development)
- DeepSeek API key

## Configuration

1. Copy the sample configuration:
   ```bash
   cp configs/config.json configs/config.local.json
   ```

2. Edit `configs/config.local.json` with your API credentials:
   ```json
   {
     "binance": {
       "api_key": "your_binance_api_key",
       "api_secret": "your_binance_api_secret",
       "testnet": true
     },
     "deepseek": {
       "api_key": "your_deepseek_api_key"
     }
   }
   ```

3. Alternatively, set environment variables:
   ```bash
   export BINANCE_API_KEY="your_binance_api_key"
   export BINANCE_API_SECRET="your_binance_api_secret"
   export DEEPSEEK_API_KEY="your_deepseek_api_key"
   export BINANCE_TESTNET="true"
   ```

## Installation & Running

### Using Go directly:
```bash
# Install dependencies
go mod tidy

# Build the application
go build -o bin/trading-bot ./cmd

# Run the trading bot
./bin/trading-bot
```

### Using VS Code Tasks:
1. Open the project in VS Code
2. Press `Ctrl+Shift+P` (or `Cmd+Shift+P` on Mac)
3. Type "Tasks: Run Task"
4. Select "Build Trading Bot" to build, or "Run Trading Bot" to run

### Development:
```bash
# Run in development mode
go run ./cmd

# Run tests
go test ./...

# Clean build artifacts
rm -rf bin/
```

## Configuration Options

| Section | Key | Description | Default |
|---------|-----|-------------|---------|
| binance | api_key | Binance API key | "" |
| binance | api_secret | Binance API secret | "" |
| binance | testnet | Use Binance testnet | true |
| deepseek | api_key | DeepSeek API key | "" |
| deepseek | model | AI model to use | "deepseek-chat" |
| trading | symbol | Trading pair | "BTCUSDT" |
| trading | interval | Kline interval | "1m" |
| trading | trade_amount | Trade amount in USDT | 100.0 |
| trading | max_position | Maximum position size | 1000.0 |
| trading | stop_loss | Stop loss percentage | 0.02 (2%) |
| trading | take_profit | Take profit percentage | 0.05 (5%) |
| trading | poll_interval_seconds | Market analysis interval | 60 |

## Trading Logic

The bot follows this trading cycle:

1. **Market Data Collection**: Fetches recent kline/candlestick data from Binance
2. **AI Analysis**: Sends market data to DeepSeek AI for analysis
3. **Signal Generation**: AI returns BUY/SELL/HOLD signal with confidence level
4. **Risk Management**: Checks position limits and risk parameters
5. **Order Execution**: Places orders based on AI recommendations
6. **Position Tracking**: Updates and monitors open positions

## Safety Features

- **Testnet Support**: Use Binance testnet for safe testing
- **Position Limits**: Configurable maximum position size
- **Stop Loss/Take Profit**: Automatic risk management
- **Graceful Shutdown**: Handles SIGINT/SIGTERM for safe termination
- **Error Handling**: Comprehensive error handling and logging

## Debugging

1. **Enable Debug Logging**: Set log level to "debug" in config
2. **Check Market Data**: Verify Binance API connectivity
3. **AI Analysis**: Review DeepSeek API responses
4. **Position Status**: Monitor position manager state

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## Disclaimer

This trading bot is for educational and research purposes. Cryptocurrency trading involves substantial risk of loss. Past performance does not guarantee future results. Use at your own risk and never trade with money you cannot afford to lose.

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For issues and questions:
- Create an issue on GitHub
- Check the documentation
- Review the configuration guide