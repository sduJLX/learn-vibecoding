package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JLX/smartfinance/internal/cache"
	"github.com/JLX/smartfinance/internal/config"
	"github.com/JLX/smartfinance/internal/database"
	"github.com/JLX/smartfinance/internal/handler"
	"github.com/JLX/smartfinance/internal/pkg/jwt"
	"github.com/JLX/smartfinance/internal/pkg/llm"
	"github.com/JLX/smartfinance/internal/repository"
	"github.com/JLX/smartfinance/internal/router"
	"github.com/JLX/smartfinance/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.NewMySQL(&cfg.Database)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	rdb, err := cache.NewRedis(&cfg.Redis)
	if err != nil {
		log.Printf("[WARN] redis not available, cache disabled: %v", err)
		rdb = nil
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("auto migrate: %v", err)
	}

	jwtManager := jwt.New(cfg.JWT.Secret, cfg.JWT.ExpiryHours)
	llmClient := llm.New(&cfg.LLM)

	userRepo := repository.NewUserRepo(db)
	stockRepo := repository.NewStockRepo(db)
	fundRepo := repository.NewFundRepo(db)
	favRepo := repository.NewFavoriteRepo(db)
	portfolioRepo := repository.NewPortfolioRepo(db)
	analysisRepo := repository.NewAnalysisRepo(db)

	cacheSvc := service.NewCacheService(rdb)

	userSvc := service.NewUserService(userRepo, jwtManager)
	stockSvc := service.NewStockService(stockRepo, cacheSvc)
	fundSvc := service.NewFundService(fundRepo)
	favSvc := service.NewFavoriteService(favRepo, stockRepo, fundRepo, cacheSvc)
	portfolioSvc := service.NewPortfolioService(portfolioRepo, stockRepo, fundRepo)
	analysisSvc := service.NewAnalysisService(analysisRepo, stockRepo, fundRepo, llmClient, &cfg.LLM)

	h := handler.New(userSvc, stockSvc, fundSvc, favSvc, portfolioSvc, analysisSvc)

	r := router.Setup(h, jwtManager)

	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: r,
	}

	go func() {
		log.Printf("[Server] starting on port %s (mode: %s)", cfg.Server.Port, cfg.Server.Mode)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("[Server] shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("[Server] stopped")
}
