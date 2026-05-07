package handler

import (
	"strconv"

	"github.com/JLX/smartfinance/internal/pkg/response"
	"github.com/JLX/smartfinance/internal/service"
	"github.com/gin-gonic/gin"
)

type FavoriteHandler struct {
	svc service.FavoriteService
}

func NewFavoriteHandler(svc service.FavoriteService) FavoriteHandler {
	return FavoriteHandler{svc: svc}
}

type addFavoriteRequest struct {
	TargetType string `json:"target_type" binding:"required,oneof=stock fund"`
	TargetID   uint64 `json:"target_id" binding:"required"`
}

func (h *FavoriteHandler) Add(c *gin.Context) {
	userID := c.GetUint64("user_id")
	var req addFavoriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid input: "+err.Error())
		return
	}
	fav, err := h.svc.Add(c.Request.Context(), userID, req.TargetType, req.TargetID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, fav)
}

func (h *FavoriteHandler) Remove(c *gin.Context) {
	userID := c.GetUint64("user_id")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid favorite id")
		return
	}
	if err := h.svc.Remove(c.Request.Context(), id, userID); err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *FavoriteHandler) RemoveByTarget(c *gin.Context) {
	userID := c.GetUint64("user_id")
	targetType := c.Query("target_type")
	targetID, err := strconv.ParseUint(c.Query("target_id"), 10, 64)
	if targetType == "" || err != nil {
		response.BadRequest(c, "target_type and target_id are required")
		return
	}
	if err := h.svc.RemoveByTarget(c.Request.Context(), userID, targetType, targetID); err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *FavoriteHandler) List(c *gin.Context) {
	userID := c.GetUint64("user_id")
	favs, err := h.svc.List(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, favs)
}

func (h *FavoriteHandler) Check(c *gin.Context) {
	userID := c.GetUint64("user_id")
	targetType := c.Query("target_type")
	targetID, err := strconv.ParseUint(c.Query("target_id"), 10, 64)
	if targetType == "" || err != nil {
		response.BadRequest(c, "target_type and target_id are required")
		return
	}
	exists, err := h.svc.Check(c.Request.Context(), userID, targetType, targetID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, gin.H{"exists": exists})
}
