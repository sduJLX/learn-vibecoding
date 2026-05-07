package service

import (
	"context"
	"fmt"
	"time"

	"github.com/JLX/smartfinance/internal/config"
	"github.com/JLX/smartfinance/internal/model"
	apperrors "github.com/JLX/smartfinance/internal/pkg/errors"
	"github.com/JLX/smartfinance/internal/pkg/llm"
	"github.com/JLX/smartfinance/internal/repository"
)

type AnalysisService interface {
	Analyze(ctx context.Context, userID uint64, req *AnalyzeRequest) (*model.AnalysisRecord, error)
	List(ctx context.Context, userID uint64, page, pageSize int) (*model.PaginatedData, error)
	Delete(ctx context.Context, id, userID uint64) error
}

type AnalyzeRequest struct {
	TargetType string `json:"target_type" binding:"required,oneof=stock fund"`
	TargetID   uint64 `json:"target_id" binding:"required"`
	Question   string `json:"question" binding:"required,min=5,max=500"`
}

type analysisService struct {
	analysisRepo repository.AnalysisRepository
	stockRepo    repository.StockRepository
	fundRepo     repository.FundRepository
	llmClient    *llm.Client
	llmCfg       *config.LLMConfig
}

func NewAnalysisService(
	analysisRepo repository.AnalysisRepository,
	stockRepo repository.StockRepository,
	fundRepo repository.FundRepository,
	llmClient *llm.Client,
	llmCfg *config.LLMConfig,
) AnalysisService {
	return &analysisService{
		analysisRepo: analysisRepo,
		stockRepo:    stockRepo,
		fundRepo:     fundRepo,
		llmClient:    llmClient,
		llmCfg:       llmCfg,
	}
}

func (s *analysisService) Analyze(ctx context.Context, userID uint64, req *AnalyzeRequest) (*model.AnalysisRecord, error) {
	if s.llmCfg.APIKey == "" {
		return nil, apperrors.NewAppError(400, 10001, "LLM API key not configured, please set DEEPSEEK_API_KEY")
	}

	prompt, err := s.buildPrompt(ctx, req)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	chatResp, err := s.llmClient.Chat(ctx, &llm.ChatRequest{
		Model:       s.llmCfg.Model,
		Temperature: s.llmCfg.Temperature,
		MaxTokens:   s.llmCfg.MaxTokens,
		Messages: []llm.Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: prompt},
		},
	})
	latency := time.Since(start).Milliseconds()

	if err != nil {
		return nil, apperrors.ErrLLMError
	}

	if len(chatResp.Choices) == 0 {
		return nil, apperrors.ErrLLMError
	}

	record := &model.AnalysisRecord{
		UserID:     userID,
		TargetType: req.TargetType,
		TargetID:   req.TargetID,
		Prompt:     prompt,
		Result:     chatResp.Choices[0].Message.Content,
		ModelUsed:  s.llmCfg.Model,
		TokensUsed: chatResp.Usage.TotalTokens,
		LatencyMs:  int(latency),
	}

	if err := s.analysisRepo.Create(ctx, record); err != nil {
		return nil, apperrors.ErrInternal
	}

	return record, nil
}

func (s *analysisService) buildPrompt(ctx context.Context, req *AnalyzeRequest) (string, error) {
	base := fmt.Sprintf("关于%s (ID: %d) 的分析请求。\n用户问题: %s\n\n", req.TargetType, req.TargetID, req.Question)
	base += "=== 参考数据 ===\n"

	if req.TargetType == "stock" {
		stock, err := s.stockRepo.FindByID(ctx, req.TargetID)
		if err != nil {
			return "", apperrors.ErrNotFound
		}
		base += fmt.Sprintf("股票名称: %s\n代码: %s\n交易所: %s\n行业: %s\n市值: %.2f\n",
			stock.Name, stock.Code, stock.Exchange, stock.Sector, stock.MarketCap)
		base += fmt.Sprintf("市盈率: %.2f\n市净率: %.2f\n股息率: %.4f\n\n",
			stock.PERatio, stock.PBRatio, stock.DividendYield)

		prices, err := s.stockRepo.GetPrices(ctx, req.TargetID, 30)
		if err == nil && len(prices) > 0 {
			base += "近期价格数据 (最近30条):\n"
			for _, p := range prices {
				base += fmt.Sprintf("日期: %s, 开盘: %.2f, 收盘: %.2f, 最高: %.2f, 最低: %.2f, 涨跌幅: %.3f%%\n",
					p.Date, p.Open, p.Close, p.High, p.Low, p.ChangePct)
			}
		}
	} else if req.TargetType == "fund" {
		fund, err := s.fundRepo.FindByID(ctx, req.TargetID)
		if err != nil {
			return "", apperrors.ErrNotFound
		}
		base += fmt.Sprintf("基金名称: %s\n代码: %s\n类型: %s\n基金经理: %s\n管理费率: %.4f\n基金规模: %.2f\n",
			fund.Name, fund.Code, fund.Type, fund.FundManager, fund.ManagementFee, fund.FundSize)
		if fund.InceptionDate != nil {
			base += fmt.Sprintf("成立日期: %s\n", *fund.InceptionDate)
		}
		base += "\n"

		navs, err := s.fundRepo.GetNAVs(ctx, req.TargetID, 30)
		if err == nil && len(navs) > 0 {
			base += "近期净值数据 (最近30条):\n"
			for _, n := range navs {
				base += fmt.Sprintf("日期: %s, 净值: %.4f, 累计净值: %.4f, 日收益率: %.4f%%\n",
					n.Date, n.NAV, n.AccumulatedNAV, n.DailyReturn)
			}
		}
	}

	return base, nil
}

func (s *analysisService) List(ctx context.Context, userID uint64, page, pageSize int) (*model.PaginatedData, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	items, total, err := s.analysisRepo.ListByUser(ctx, userID, page, pageSize)
	if err != nil {
		return nil, apperrors.ErrInternal
	}
	totalPages := (total + int64(pageSize) - 1) / int64(pageSize)
	return &model.PaginatedData{
		Items: items,
		Pagination: model.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *analysisService) Delete(ctx context.Context, id, userID uint64) error {
	return s.analysisRepo.Delete(ctx, id, userID)
}

const systemPrompt = `你是一位专业的金融分析助手，擅长对股票和基金进行技术面和基本面分析。

请你根据用户提供的金融数据和问题，给出专业、深入的分析。分析时请注意：

1. 结合技术指标（价格走势、涨跌幅等）和基本面指标（市盈率、市净率、行业等）
2. 分析风险和机会，给出合理的投资建议
3. 使用中文回答，结构清晰，可以使用Markdown格式
4. 明确指出分析的时间范围和局限性
5. 不要给出具体的买卖建议，而是提供分析视角和信息

请基于我提供的数据进行分析，如果数据有限也请说明局限性。`
