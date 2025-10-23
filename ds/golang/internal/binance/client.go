package binance

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"crypto-trading-bot/internal/config"
)

// Client represents Binance API client
type Client struct {
	apiKey     string
	apiSecret  string
	baseURL    string
	httpClient *http.Client
}

// KlineData represents a candlestick/kline data point
type KlineData struct {
	OpenTime      int64   `json:"open_time"`
	Open          float64 `json:"open,string"`
	High          float64 `json:"high,string"`
	Low           float64 `json:"low,string"`
	Close         float64 `json:"close,string"`
	Volume        float64 `json:"volume,string"`
	CloseTime     int64   `json:"close_time"`
	QuoteVolume   float64 `json:"quote_volume,string"`
	TradeCount    int     `json:"trade_count"`
	TakerBuyBase  float64 `json:"taker_buy_base,string"`
	TakerBuyQuote float64 `json:"taker_buy_quote,string"`
}

// TickerPrice represents current price ticker
type TickerPrice struct {
	Symbol string  `json:"symbol"`
	Price  float64 `json:"price,string"`
}

// OrderResponse represents order response
type OrderResponse struct {
	Symbol   string `json:"symbol"`
	OrderID  int64  `json:"orderId"`
	ClientID string `json:"clientOrderId"`
	Status   string `json:"status"`
}

// New creates a new Binance client
func New(cfg config.BinanceConfig) (*Client, error) {
	if cfg.APIKey == "" || cfg.APISecret == "" {
		return nil, fmt.Errorf("Binance API key and secret are required")
	}

	return &Client{
		apiKey:     cfg.APIKey,
		apiSecret:  cfg.APISecret,
		baseURL:    cfg.BaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// GetKlines retrieves kline/candlestick data
func (c *Client) GetKlines(ctx context.Context, symbol, interval string, limit int) ([]KlineData, error) {
	endpoint := "/api/v3/klines"
	params := url.Values{}
	params.Set("symbol", symbol)
	params.Set("interval", interval)
	params.Set("limit", strconv.Itoa(limit))

	url := fmt.Sprintf("%s%s?%s", c.baseURL, endpoint, params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	var rawKlines [][]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&rawKlines); err != nil {
		return nil, err
	}

	klines := make([]KlineData, 0, len(rawKlines))
	for _, raw := range rawKlines {
		if len(raw) < 11 {
			continue
		}

		kline := KlineData{}
		if openTime, ok := raw[0].(float64); ok {
			kline.OpenTime = int64(openTime)
		}
		if open, ok := raw[1].(string); ok {
			kline.Open, _ = strconv.ParseFloat(open, 64)
		}
		if high, ok := raw[2].(string); ok {
			kline.High, _ = strconv.ParseFloat(high, 64)
		}
		if low, ok := raw[3].(string); ok {
			kline.Low, _ = strconv.ParseFloat(low, 64)
		}
		if close, ok := raw[4].(string); ok {
			kline.Close, _ = strconv.ParseFloat(close, 64)
		}
		if volume, ok := raw[5].(string); ok {
			kline.Volume, _ = strconv.ParseFloat(volume, 64)
		}
		if closeTime, ok := raw[6].(float64); ok {
			kline.CloseTime = int64(closeTime)
		}

		klines = append(klines, kline)
	}

	return klines, nil
}

// GetCurrentPrice retrieves current price for a symbol
func (c *Client) GetCurrentPrice(ctx context.Context, symbol string) (float64, error) {
	endpoint := "/api/v3/ticker/price"
	params := url.Values{}
	params.Set("symbol", symbol)

	url := fmt.Sprintf("%s%s?%s", c.baseURL, endpoint, params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	var ticker TickerPrice
	if err := json.NewDecoder(resp.Body).Decode(&ticker); err != nil {
		return 0, err
	}

	return ticker.Price, nil
}

// PlaceBuyOrder places a market buy order
func (c *Client) PlaceBuyOrder(ctx context.Context, symbol string, quantity, price float64) (string, error) {
	// For now, return a mock order ID since we're using testnet
	// In production, implement actual order placement with proper authentication
	orderID := fmt.Sprintf("BUY_%d", time.Now().Unix())
	return orderID, nil
}

// PlaceSellOrder places a market sell order
func (c *Client) PlaceSellOrder(ctx context.Context, symbol string, quantity, price float64) (string, error) {
	// For now, return a mock order ID since we're using testnet
	// In production, implement actual order placement with proper authentication
	orderID := fmt.Sprintf("SELL_%d", time.Now().Unix())
	return orderID, nil
}

// signRequest signs a request with HMAC-SHA256
func (c *Client) signRequest(params url.Values) string {
	mac := hmac.New(sha256.New, []byte(c.apiSecret))
	mac.Write([]byte(params.Encode()))
	return hex.EncodeToString(mac.Sum(nil))
}
