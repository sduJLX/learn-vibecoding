package handler

import (
	"strconv"

	"github.com/JLX/smartfinance/internal/pkg/response"
	"github.com/JLX/smartfinance/internal/service"
	"github.com/gin-gonic/gin"
)

type FundHandler struct {
	svc service.FundService
}

func NewFundHandler(svc service.FundService) FundHandler {
	return FundHandler{svc: svc}
}

func (h *FundHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filters := map[string]string{}
	if t := c.Query("type"); t != "" {
		filters["type"] = t
	}
	result, err := h.svc.List(c.Request.Context(), page, pageSize, filters)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, result)
}

func (h *FundHandler) Search(c *gin.Context) {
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

func (h *FundHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid fund id")
		return
	}
	fund, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, fund)
}

func (h *FundHandler) GetNAVs(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid fund id")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))
	navs, err := h.svc.GetNAVs(c.Request.Context(), id, limit)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, navs)
}
