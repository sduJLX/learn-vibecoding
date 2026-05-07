package response

import (
	"net/http"

	"github.com/JLX/smartfinance/internal/model"
	apperrors "github.com/JLX/smartfinance/internal/pkg/errors"
	"github.com/gin-gonic/gin"
)

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, model.Response{Code: 0, Message: "success", Data: data})
}

func ErrorWithCode(c *gin.Context, httpStatus int, code int, message string) {
	c.JSON(httpStatus, model.Response{Code: code, Message: message})
}

func BadRequest(c *gin.Context, message string) {
	ErrorWithCode(c, http.StatusBadRequest, 10001, message)
}

func Unauthorized(c *gin.Context, message string) {
	ErrorWithCode(c, http.StatusUnauthorized, 10002, message)
}

func NotFound(c *gin.Context, message string) {
	ErrorWithCode(c, http.StatusNotFound, 10004, message)
}

func InternalError(c *gin.Context, message string) {
	ErrorWithCode(c, http.StatusInternalServerError, 10006, message)
}

func Error(c *gin.Context, err error) {
	appErr := apperrors.GetAppError(err)
	if appErr != nil {
		ErrorWithCode(c, appErr.HttpCode, appErr.Code, appErr.Message)
		return
	}
	ErrorWithCode(c, http.StatusInternalServerError, 10006, err.Error())
}
