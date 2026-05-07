package router

import (
	"github.com/JLX/smartfinance/internal/handler"
	"github.com/JLX/smartfinance/internal/middleware"
	"github.com/JLX/smartfinance/internal/pkg/jwt"
	"github.com/gin-gonic/gin"
)

func Setup(h *handler.Handler, jwtManager *jwt.JWTManager) *gin.Engine {
	r := gin.Default()

	r.Use(middleware.CORS())
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", h.User.Register)
			auth.POST("/login", h.User.Login)
		}

		authorized := api.Group("")
		authorized.Use(middleware.AuthMiddleware(jwtManager))
		{
			authorized.GET("/auth/me", h.User.GetProfile)

			stocks := authorized.Group("/stocks")
			{
				stocks.GET("", h.Stock.List)
				stocks.GET("/search", h.Stock.Search)
				stocks.GET("/:id", h.Stock.GetByID)
				stocks.GET("/:id/prices", h.Stock.GetPrices)
			}

			funds := authorized.Group("/funds")
			{
				funds.GET("", h.Fund.List)
				funds.GET("/search", h.Fund.Search)
				funds.GET("/:id", h.Fund.GetByID)
				funds.GET("/:id/navs", h.Fund.GetNAVs)
			}

			favorites := authorized.Group("/favorites")
			{
				favorites.GET("", h.Favorite.List)
				favorites.POST("", h.Favorite.Add)
				favorites.GET("/check", h.Favorite.Check)
				favorites.DELETE("/:id", h.Favorite.Remove)
				favorites.DELETE("/target", h.Favorite.RemoveByTarget)
			}

			portfolios := authorized.Group("/portfolios")
			{
				portfolios.GET("", h.Portfolio.List)
				portfolios.POST("", h.Portfolio.Create)
				portfolios.GET("/:id", h.Portfolio.GetByID)
				portfolios.DELETE("/:id", h.Portfolio.Delete)
				portfolios.GET("/:id/pnl", h.Portfolio.CalculatePnL)
				portfolios.POST("/:id/trades", h.Portfolio.AddTrade)
				portfolios.GET("/:id/trades", h.Portfolio.GetTrades)
			}

			analysis := authorized.Group("/analysis")
			{
				analysis.POST("/analyze", h.Analysis.Analyze)
				analysis.GET("/records", h.Analysis.List)
				analysis.DELETE("/records/:id", h.Analysis.Delete)
			}
		}
	}

	return r
}
