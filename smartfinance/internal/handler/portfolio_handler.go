package handler

import (
	"strconv"

	"github.com/JLX/smartfinance/internal/pkg/response"
	"github.com/JLX/smartfinance/internal/service"
	"github.com/gin-gonic/gin"
)

type PortfolioHandler struct {
	svc service.PortfolioService
}

func NewPortfolioHandler(svc service.PortfolioService) PortfolioHandler {
	return PortfolioHandler{svc: svc}
}

type createPortfolioRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=64"`
	Description string `json:"description" binding:"max=255"`
}

func (h *PortfolioHandler) Create(c *gin.Context) {
	userID := c.GetUint64("user_id")
	var req createPortfolioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input: "+err.Error())
		return
	}
	p, err := h.svc.Create(c.Request.Context(), userID, req.Name, req.Description)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, p)
}

func (h *PortfolioHandler) GetByID(c *gin.Context) {
	userID := c.GetUint64("user_id")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid portfolio id")
		return
	}
	p, err := h.svc.GetByID(c.Request.Context(), id, userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, p)
}

func (h *PortfolioHandler) List(c *gin.Context) {
	userID := c.GetUint64("user_id")
	portfolios, err := h.svc.List(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, portfolios)
}

func (h *PortfolioHandler) Delete(c *gin.Context) {
	userID := c.GetUint64("user_id")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid portfolio id")
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id, userID); err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *PortfolioHandler) AddTrade(c *gin.Context) {
	userID := c.GetUint64("user_id")
	portfolioID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid portfolio id")
		return
	}
	var req service.AddTradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input: "+err.Error())
		return
	}
	trade, err := h.svc.AddTrade(c.Request.Context(), userID, portfolioID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, trade)
}

func (h *PortfolioHandler) GetTrades(c *gin.Context) {
	userID := c.GetUint64("user_id")
	portfolioID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid portfolio id")
		return
	}
	trades, err := h.svc.GetTrades(c.Request.Context(), userID, portfolioID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, trades)
}

func (h *PortfolioHandler) CalculatePnL(c *gin.Context) {
	userID := c.GetUint64("user_id")
	portfolioID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid portfolio id")
		return
	}
	result, err := h.svc.CalculatePnL(c.Request.Context(), userID, portfolioID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, result)
}
