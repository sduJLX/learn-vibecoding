package service

import (
	"context"
	"time"

	"github.com/JLX/smartfinance/internal/model"
	apperrors "github.com/JLX/smartfinance/internal/pkg/errors"
	"github.com/JLX/smartfinance/internal/pkg/hash"
	"github.com/JLX/smartfinance/internal/pkg/jwt"
	"github.com/JLX/smartfinance/internal/repository"
	"gorm.io/gorm"
)

type UserService interface {
	Register(ctx context.Context, req *RegisterRequest) (*UserDTO, error)
	Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error)
	GetProfile(ctx context.Context, userID uint64) (*UserDTO, error)
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserDTO struct {
	ID        uint64     `json:"id"`
	Username  string     `json:"username"`
	Email     string     `json:"email"`
	Nickname  string     `json:"nickname"`
	CreatedAt time.Time  `json:"created_at"`
}

type LoginResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
	User        *UserDTO  `json:"user"`
}

type userService struct {
	userRepo    repository.UserRepository
	jwtManager  *jwt.JWTManager
}

func NewUserService(userRepo repository.UserRepository, jwtManager *jwt.JWTManager) UserService {
	return &userService{userRepo: userRepo, jwtManager: jwtManager}
}

func (s *userService) Register(ctx context.Context, req *RegisterRequest) (*UserDTO, error) {
	if existing, _ := s.userRepo.FindByUsername(ctx, req.Username); existing != nil {
		return nil, apperrors.ErrDuplicateEntry
	}
	if existing, _ := s.userRepo.FindByEmail(ctx, req.Email); existing != nil {
		return nil, apperrors.ErrDuplicateEntry
	}

	pwdHash, err := hash.PasswordHash(req.Password)
	if err != nil {
		return nil, apperrors.ErrInternal
	}

	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: pwdHash,
		Nickname:     coalesce(req.Nickname, req.Username),
		Status:       1,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, apperrors.ErrInternal
	}

	return &UserDTO{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Nickname:  user.Nickname,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *userService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	user, err := s.userRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.ErrInvalidInput
		}
		return nil, apperrors.ErrInternal
	}

	if !hash.PasswordVerify(req.Password, user.PasswordHash) {
		return nil, apperrors.ErrInvalidInput
	}

	token, expiresAt, err := s.jwtManager.Generate(user.ID, user.Username)
	if err != nil {
		return nil, apperrors.ErrInternal
	}

	now := time.Now()
	user.LastLoginAt = &now
	_ = s.userRepo.Update(ctx, user)

	return &LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresAt:   expiresAt,
		User: &UserDTO{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
			Nickname: user.Nickname,
		},
	}, nil
}

func (s *userService) GetProfile(ctx context.Context, userID uint64) (*UserDTO, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.ErrNotFound
		}
		return nil, apperrors.ErrInternal
	}
	return &UserDTO{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Nickname:  user.Nickname,
		CreatedAt: user.CreatedAt,
	}, nil
}

func coalesce(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}
