package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/JLX/smartfinance/internal/model"
	apperrors "github.com/JLX/smartfinance/internal/pkg/errors"
	"github.com/JLX/smartfinance/internal/repository"
)

type PortfolioService interface {
	Create(ctx context.Context, userID uint64, name, description string) (*model.Portfolio, error)
	GetByID(ctx context.Context, id, userID uint64) (*model.Portfolio, error)
	List(ctx context.Context, userID uint64) ([]model.Portfolio, error)
	Delete(ctx context.Context, id, userID uint64) error
	AddTrade(ctx context.Context, userID, portfolioID uint64, req *AddTradeRequest) (*model.TradeRecord, error)
	GetTrades(ctx context.Context, userID, portfolioID uint64) ([]model.TradeRecord, error)
	CalculatePnL(ctx context.Context, userID, portfolioID uint64) (*PnLResult, error)
}

type AddTradeRequest struct {
	TargetType string    `json:"target_type" binding:"required,oneof=stock fund"`
	TargetID   uint64    `json:"target_id" binding:"required"`
	TradeType  string    `json:"trade_type" binding:"required,oneof=buy sell"`
	Quantity   float64   `json:"quantity" binding:"required,min=0.01"`
	Price      float64   `json:"price" binding:"required,min=0.01"`
	TradeDate  time.Time `json:"trade_date"`
	Fee        float64   `json:"fee"`
	Notes      string    `json:"notes"`
}

type PnLResult struct {
	TotalInvested float64            `json:"total_invested"`
	CurrentValue  float64            `json:"current_value"`
	TotalPnl      float64            `json:"total_pnl"`
	PnlPercentage float64            `json:"pnl_percentage"`
	Holdings      []HoldingDetail    `json:"holdings"`
}

type HoldingDetail struct {
	TargetType   string  `json:"target_type"`
	TargetID     uint64  `json:"target_id"`
	Quantity     float64 `json:"quantity"`
	AvgCost      float64 `json:"avg_cost"`
	CurrentPrice float64 `json:"current_price"`
	MarketValue  float64 `json:"market_value"`
	PnL          float64 `json:"pnl"`
	PnLPercent   float64 `json:"pnl_percent"`
}

type portfolioService struct {
	portfolioRepo repository.PortfolioRepository
	stockRepo     repository.StockRepository
	fundRepo      repository.FundRepository
}

func NewPortfolioService(portfolioRepo repository.PortfolioRepository, stockRepo repository.StockRepository, fundRepo repository.FundRepository) PortfolioService {
	return &portfolioService{
		portfolioRepo: portfolioRepo,
		stockRepo:     stockRepo,
		fundRepo:      fundRepo,
	}
}

func (s *portfolioService) Create(ctx context.Context, userID uint64, name, description string) (*model.Portfolio, error) {
	p := &model.Portfolio{
		UserID:      userID,
		Name:        name,
		Description: description,
		Status:      1,
	}
	if err := s.portfolioRepo.Create(ctx, p); err != nil {
		return nil, apperrors.ErrInternal
	}
	return p, nil
}

func (s *portfolioService) GetByID(ctx context.Context, id, userID uint64) (*model.Portfolio, error) {
	p, err := s.portfolioRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	if p.UserID != userID {
		return nil, apperrors.ErrNotFound
	}
	return p, nil
}

func (s *portfolioService) List(ctx context.Context, userID uint64) ([]model.Portfolio, error) {
	return s.portfolioRepo.ListByUser(ctx, userID)
}

func (s *portfolioService) Delete(ctx context.Context, id, userID uint64) error {
	if err := s.portfolioRepo.Delete(ctx, id, userID); err != nil {
		return apperrors.ErrInternal
	}
	return nil
}

func (s *portfolioService) AddTrade(ctx context.Context, userID, portfolioID uint64, req *AddTradeRequest) (*model.TradeRecord, error) {
	p, err := s.portfolioRepo.FindByID(ctx, portfolioID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	if p.UserID != userID {
		return nil, apperrors.ErrNotFound
	}

	tradeDate := req.TradeDate
	if tradeDate.IsZero() {
		tradeDate = time.Now()
	}

	trade := &model.TradeRecord{
		PortfolioID: portfolioID,
		TargetType:  req.TargetType,
		TargetID:    req.TargetID,
		TradeType:   req.TradeType,
		Quantity:    req.Quantity,
		Price:       req.Price,
		TotalAmount: math.Round(req.Quantity*req.Price*100) / 100,
		TradeDate:   tradeDate,
		Fee:         req.Fee,
		Notes:       req.Notes,
	}

	if err := s.portfolioRepo.CreateTrade(ctx, trade); err != nil {
		return nil, apperrors.ErrInternal
	}

	if req.TradeType == "buy" {
		p.TotalInvested += req.Quantity * req.Price
	} else {
		p.TotalInvested -= req.Quantity * req.Price * 0.5
		if p.TotalInvested < 0 {
			p.TotalInvested = 0
		}
	}
	_ = s.portfolioRepo.Update(ctx, p)

	return trade, nil
}

func (s *portfolioService) GetTrades(ctx context.Context, userID, portfolioID uint64) ([]model.TradeRecord, error) {
	p, err := s.portfolioRepo.FindByID(ctx, portfolioID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	if p.UserID != userID {
		return nil, apperrors.ErrNotFound
	}
	return s.portfolioRepo.ListTrades(ctx, portfolioID)
}

func (s *portfolioService) CalculatePnL(ctx context.Context, userID, portfolioID uint64) (*PnLResult, error) {
	p, err := s.portfolioRepo.FindByID(ctx, portfolioID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	if p.UserID != userID {
		return nil, apperrors.ErrNotFound
	}

	trades, err := s.portfolioRepo.ListTrades(ctx, portfolioID)
	if err != nil {
		return nil, apperrors.ErrInternal
	}

	holdings := make(map[string]*holdingState)
	for _, t := range trades {
		key := t.TargetType + ":" + fmt.Sprint(t.TargetID)
		h, ok := holdings[key]
		if !ok {
			h = &holdingState{targetType: t.TargetType, targetID: t.TargetID}
			holdings[key] = h
		}

		if t.TradeType == "buy" {
			totalCost := h.totalQty*h.avgCost + t.Quantity*t.Price
			h.totalQty += t.Quantity
			if h.totalQty > 0 {
				h.avgCost = totalCost / h.totalQty
			}
		} else {
			h.totalQty -= t.Quantity
			if h.totalQty < 0 {
				h.totalQty = 0
			}
		}
	}

	var result PnLResult
	for _, h := range holdings {
		if h.totalQty <= 0 {
			continue
		}
		currentPrice := h.avgCost
		if h.targetType == "stock" {
			if prices, err := s.stockRepo.GetPrices(ctx, h.targetID, 1); err == nil && len(prices) > 0 {
				currentPrice = prices[0].Close
			}
		} else if h.targetType == "fund" {
			if navs, err := s.fundRepo.GetNAVs(ctx, h.targetID, 1); err == nil && len(navs) > 0 {
				currentPrice = navs[0].NAV
			}
		}

		marketValue := h.totalQty * currentPrice
		cost := h.totalQty * h.avgCost
		pnl := marketValue - cost
		pnlPct := 0.0
		if cost > 0 {
			pnlPct = (pnl / cost) * 100
		}

		result.TotalInvested += cost
		result.CurrentValue += marketValue
		result.TotalPnl += pnl
		result.Holdings = append(result.Holdings, HoldingDetail{
			TargetType:   h.targetType,
			TargetID:     h.targetID,
			Quantity:     math.Round(h.totalQty*100) / 100,
			AvgCost:      math.Round(h.avgCost*10000) / 10000,
			CurrentPrice: math.Round(currentPrice*10000) / 10000,
			MarketValue:  math.Round(marketValue*100) / 100,
			PnL:          math.Round(pnl*100) / 100,
			PnLPercent:   math.Round(pnlPct*100) / 100,
		})
	}

	if result.TotalInvested > 0 {
		result.PnlPercentage = math.Round((result.TotalPnl/result.TotalInvested)*10000) / 10000
	}

	result.TotalInvested = math.Round(result.TotalInvested*100) / 100
	result.CurrentValue = math.Round(result.CurrentValue*100) / 100
	result.TotalPnl = math.Round(result.TotalPnl*100) / 100

	return &result, nil
}

type holdingState struct {
	targetType string
	targetID   uint64
	totalQty   float64
	avgCost    float64
}

