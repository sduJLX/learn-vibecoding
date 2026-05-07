package handler

import (
	"strconv"

	"github.com/JLX/smartfinance/internal/pkg/response"
	"github.com/JLX/smartfinance/internal/service"
	"github.com/gin-gonic/gin"
)

type StockHandler struct {
	svc service.StockService
}

func NewStockHandler(svc service.StockService) StockHandler {
	return StockHandler{svc: svc}
}

func (h *StockHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filters := map[string]string{}
	if s := c.Query("sector"); s != "" {
		filters["sector"] = s
	}
	result, err := h.svc.List(c.Request.Context(), page, pageSize, filters)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, result)
}

func (h *StockHandler) Search(c *gin.Context) {
	keyword := c.Query("q")
	if keyword == "" {
		response.BadRequest(c, "query parameter 'q' is required")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	result, err := h.svc.Search(c.Request.Context(), keyword, page, pageSize)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, result)
}

func (h *StockHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid stock id")
		return
	}
	stock, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, stock)
}

func (h *StockHandler) GetPrices(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid stock id")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))
	prices, err := h.svc.GetPrices(c.Request.Context(), id, limit)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, prices)
}
