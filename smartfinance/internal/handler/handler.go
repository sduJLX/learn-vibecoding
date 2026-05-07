package handler

import (
	"github.com/JLX/smartfinance/internal/service"
)

type Handler struct {
	User      UserHandler
	Stock     StockHandler
	Fund      FundHandler
	Favorite  FavoriteHandler
	Portfolio PortfolioHandler
	Analysis  AnalysisHandler
}

func New(
	userSvc service.UserService,
	stockSvc service.StockService,
	fundSvc service.FundService,
	favoriteSvc service.FavoriteService,
	portfolioSvc service.PortfolioService,
	analysisSvc service.AnalysisService,
) *Handler {
	return &Handler{
		User:      NewUserHandler(userSvc),
		Stock:     NewStockHandler(stockSvc),
		Fund:      NewFundHandler(fundSvc),
		Favorite:  NewFavoriteHandler(favoriteSvc),
		Portfolio: NewPortfolioHandler(portfolioSvc),
		Analysis:  NewAnalysisHandler(analysisSvc),
	}
}
