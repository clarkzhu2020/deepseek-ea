package position

import (
	"sync"
	"time"

	"crypto-trading-bot/internal/config"
)

// Manager handles position management
type Manager struct {
	mu        sync.RWMutex
	quantity  float64
	avgPrice  float64
	totalCost float64
	openTime  time.Time
	config    config.TradingConfig
}

// Position represents current position status
type Position struct {
	Quantity    float64   `json:"quantity"`
	AvgPrice    float64   `json:"avg_price"`
	TotalCost   float64   `json:"total_cost"`
	OpenTime    time.Time `json:"open_time"`
	CurrentPnL  float64   `json:"current_pnl"`
	HasPosition bool      `json:"has_position"`
}

// New creates a new position manager
func New(cfg config.TradingConfig) *Manager {
	return &Manager{
		config: cfg,
	}
}

// AddPosition adds to the current position
func (m *Manager) AddPosition(quantity, price float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	cost := quantity * price

	if m.quantity == 0 {
		// New position
		m.quantity = quantity
		m.avgPrice = price
		m.totalCost = cost
		m.openTime = time.Now()
	} else {
		// Add to existing position (average down/up)
		newTotalCost := m.totalCost + cost
		newQuantity := m.quantity + quantity
		m.avgPrice = newTotalCost / newQuantity
		m.quantity = newQuantity
		m.totalCost = newTotalCost
	}
}

// ClosePosition closes the entire position
func (m *Manager) ClosePosition() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.quantity = 0
	m.avgPrice = 0
	m.totalCost = 0
	m.openTime = time.Time{}
}

// ReducePosition reduces the position by the specified quantity
func (m *Manager) ReducePosition(quantity, price float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if quantity >= m.quantity {
		// Close entire position
		m.quantity = 0
		m.avgPrice = 0
		m.totalCost = 0
		m.openTime = time.Time{}
	} else {
		// Partial close
		m.quantity -= quantity
		m.totalCost = m.quantity * m.avgPrice
	}
}

// HasPosition returns true if there's an open position
func (m *Manager) HasPosition() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.quantity > 0
}

// GetQuantity returns the current position quantity
func (m *Manager) GetQuantity() float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.quantity
}

// GetAvgPrice returns the average price of the position
func (m *Manager) GetAvgPrice() float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.avgPrice
}

// CalculatePnL calculates profit/loss based on current price
func (m *Manager) CalculatePnL(currentPrice float64) float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.quantity == 0 {
		return 0
	}

	currentValue := m.quantity * currentPrice
	return currentValue - m.totalCost
}

// CalculatePnLPercentage calculates profit/loss percentage
func (m *Manager) CalculatePnLPercentage(currentPrice float64) float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.quantity == 0 || m.totalCost == 0 {
		return 0
	}

	pnl := m.CalculatePnL(currentPrice)
	return (pnl / m.totalCost) * 100
}

// CanBuy checks if we can buy more based on position limits
func (m *Manager) CanBuy(tradeAmount, maxPosition float64) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.totalCost+tradeAmount <= maxPosition
}

// ShouldTakeProfit checks if we should take profit
func (m *Manager) ShouldTakeProfit(currentPrice float64) bool {
	if !m.HasPosition() {
		return false
	}

	pnlPercentage := m.CalculatePnLPercentage(currentPrice)
	return pnlPercentage >= m.config.TakeProfit*100
}

// ShouldStopLoss checks if we should stop loss
func (m *Manager) ShouldStopLoss(currentPrice float64) bool {
	if !m.HasPosition() {
		return false
	}

	pnlPercentage := m.CalculatePnLPercentage(currentPrice)
	return pnlPercentage <= -m.config.StopLoss*100
}

// GetStatus returns the current position status
func (m *Manager) GetStatus() Position {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return Position{
		Quantity:    m.quantity,
		AvgPrice:    m.avgPrice,
		TotalCost:   m.totalCost,
		OpenTime:    m.openTime,
		HasPosition: m.quantity > 0,
	}
}

// GetStatusWithPnL returns the position status with current PnL
func (m *Manager) GetStatusWithPnL(currentPrice float64) Position {
	m.mu.RLock()
	defer m.mu.RUnlock()

	status := Position{
		Quantity:    m.quantity,
		AvgPrice:    m.avgPrice,
		TotalCost:   m.totalCost,
		OpenTime:    m.openTime,
		HasPosition: m.quantity > 0,
	}

	if m.quantity > 0 {
		status.CurrentPnL = m.CalculatePnL(currentPrice)
	}

	return status
}
