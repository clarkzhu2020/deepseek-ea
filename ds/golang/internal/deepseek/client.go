package deepseek

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"crypto-trading-bot/internal/binance"
	"crypto-trading-bot/internal/config"
)

// Client represents DeepSeek AI client using HTTP requests
type Client struct {
	apiKey     string
	baseURL    string
	model      string
	httpClient *http.Client
}

// Analysis represents the AI analysis result
type Analysis struct {
	Action     string  `json:"action"`     // BUY, SELL, HOLD
	Confidence float64 `json:"confidence"` // 0.0 to 1.0
	Reason     string  `json:"reason"`     // Explanation for the decision
	Price      float64 `json:"price"`      // Target price if applicable
}

// ChatMessage represents a chat message
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest represents the request to DeepSeek API
type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens"`
	Temperature float64       `json:"temperature"`
}

// ChatResponse represents the response from DeepSeek API
type ChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// New creates a new DeepSeek client
func New(cfg config.DeepSeekConfig) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("DeepSeek API key is required")
	}

	return &Client{
		apiKey:     cfg.APIKey,
		baseURL:    cfg.BaseURL,
		model:      cfg.Model,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// AnalyzeMarket analyzes market data and returns trading recommendation
func (c *Client) AnalyzeMarket(ctx context.Context, klines []binance.KlineData, currentPrice float64) (*Analysis, error) {
	// Prepare market data for analysis
	marketData := c.formatMarketData(klines, currentPrice)

	// Create prompt for AI analysis
	prompt := c.createAnalysisPrompt(marketData, currentPrice)

	// Create request to DeepSeek API
	request := ChatRequest{
		Model: c.model,
		Messages: []ChatMessage{
			{
				Role:    "system",
				Content: c.getSystemPrompt(),
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		MaxTokens:   1000,
		Temperature: 0.3,
	}

	// Send request to DeepSeek API
	response, err := c.sendChatRequest(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to get AI analysis: %w", err)
	}

	if len(response.Choices) == 0 {
		return nil, fmt.Errorf("no response from AI model")
	}

	// Parse AI response
	analysis, err := c.parseAnalysisResponse(response.Choices[0].Message.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	return analysis, nil
}

// sendChatRequest sends a chat request to DeepSeek API
func (c *Client) sendChatRequest(ctx context.Context, request ChatRequest) (*ChatResponse, error) {
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status: %d", resp.StatusCode)
	}

	var response ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return &response, nil
} // formatMarketData formats kline data for AI analysis
func (c *Client) formatMarketData(klines []binance.KlineData, currentPrice float64) string {
	var data strings.Builder
	data.WriteString("Recent market data (OHLCV):\n")

	// Get last 20 klines for analysis
	start := len(klines) - 20
	if start < 0 {
		start = 0
	}

	for i := start; i < len(klines); i++ {
		kline := klines[i]
		data.WriteString(fmt.Sprintf("Open: %.2f, High: %.2f, Low: %.2f, Close: %.2f, Volume: %.2f\n",
			kline.Open, kline.High, kline.Low, kline.Close, kline.Volume))
	}

	data.WriteString(fmt.Sprintf("\nCurrent Price: %.2f\n", currentPrice))

	return data.String()
}

// createAnalysisPrompt creates the analysis prompt for AI
func (c *Client) createAnalysisPrompt(marketData string, currentPrice float64) string {
	return fmt.Sprintf(`
Analyze the following cryptocurrency market data and provide a trading recommendation:

%s

Based on this data, please analyze:
1. Market trend (bullish/bearish/sideways)
2. Technical indicators (support/resistance levels, momentum)
3. Trading recommendation (BUY/SELL/HOLD)
4. Confidence level (0.0 to 1.0)
5. Reasoning for your decision

Please respond in the following JSON format:
{
    "action": "BUY|SELL|HOLD",
    "confidence": 0.75,
    "reason": "Your detailed reasoning here",
    "price": %.2f
}
`, marketData, currentPrice)
}

// getSystemPrompt returns the system prompt for the AI
func (c *Client) getSystemPrompt() string {
	return `You are an expert cryptocurrency trading analyst. Your task is to analyze market data and provide trading recommendations.

Key guidelines:
- Focus on technical analysis and market trends
- Consider risk management principles
- Provide clear reasoning for your decisions
- Use confidence levels to indicate certainty
- Be conservative in volatile markets
- Always respond in valid JSON format

Trading actions:
- BUY: Strong bullish signal with good entry point
- SELL: Strong bearish signal or profit-taking opportunity
- HOLD: Uncertain market conditions or wait for better signals

Confidence levels:
- 0.9-1.0: Very strong signal
- 0.7-0.9: Strong signal
- 0.5-0.7: Moderate signal
- 0.3-0.5: Weak signal
- 0.0-0.3: Very uncertain`
}

// parseAnalysisResponse parses the AI response into Analysis struct
func (c *Client) parseAnalysisResponse(response string) (*Analysis, error) {
	// Extract JSON from response (in case there's extra text)
	start := strings.Index(response, "{")
	end := strings.LastIndex(response, "}") + 1

	if start == -1 || end == 0 {
		return nil, fmt.Errorf("no JSON found in response")
	}

	jsonStr := response[start:end]

	var analysis Analysis
	if err := json.Unmarshal([]byte(jsonStr), &analysis); err != nil {
		// Fallback: try to parse manually if JSON parsing fails
		return c.parseManually(response)
	}

	// Validate action
	action := strings.ToUpper(analysis.Action)
	if action != "BUY" && action != "SELL" && action != "HOLD" {
		analysis.Action = "HOLD" // Default to HOLD for invalid actions
	} else {
		analysis.Action = action
	}

	// Validate confidence
	if analysis.Confidence < 0.0 {
		analysis.Confidence = 0.0
	} else if analysis.Confidence > 1.0 {
		analysis.Confidence = 1.0
	}

	return &analysis, nil
}

// parseManually attempts to manually parse the response if JSON parsing fails
func (c *Client) parseManually(response string) (*Analysis, error) {
	analysis := &Analysis{
		Action:     "HOLD",
		Confidence: 0.5,
		Reason:     "Unable to parse AI response properly",
		Price:      0.0,
	}

	response = strings.ToUpper(response)

	// Simple keyword-based parsing
	if strings.Contains(response, "BUY") || strings.Contains(response, "BULLISH") {
		analysis.Action = "BUY"
	} else if strings.Contains(response, "SELL") || strings.Contains(response, "BEARISH") {
		analysis.Action = "SELL"
	}

	// Try to extract confidence if mentioned
	if strings.Contains(response, "CONFIDENCE") {
		words := strings.Fields(response)
		for i, word := range words {
			if word == "CONFIDENCE" && i+1 < len(words) {
				if conf, err := strconv.ParseFloat(words[i+1], 64); err == nil {
					analysis.Confidence = conf
				}
			}
		}
	}

	analysis.Reason = "Parsed from unstructured response: " + response[:min(100, len(response))]

	return analysis, nil
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
