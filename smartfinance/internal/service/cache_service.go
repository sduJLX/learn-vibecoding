package service

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type CacheService interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error
	GetOrSet(ctx context.Context, key string, ttl time.Duration, fetchFn func() (interface{}, error)) (string, error)
}

type cacheService struct {
	rdb *redis.Client
}

func NewCacheService(rdb *redis.Client) CacheService {
	return &cacheService{rdb: rdb}
}

func (s *cacheService) Get(ctx context.Context, key string) (string, error) {
	return s.rdb.Get(ctx, key).Result()
}

func (s *cacheService) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	var data string
	switch v := value.(type) {
	case string:
		data = v
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		data = string(b)
	}
	return s.rdb.Set(ctx, key, data, ttl).Err()
}

func (s *cacheService) Delete(ctx context.Context, keys ...string) error {
	return s.rdb.Del(ctx, keys...).Err()
}

func (s *cacheService) GetOrSet(ctx context.Context, key string, ttl time.Duration, fetchFn func() (interface{}, error)) (string, error) {
	val, err := s.rdb.Get(ctx, key).Result()
	if err == nil {
		return val, nil
	}
	if err != redis.Nil {
		log.Printf("[Cache] redis error: %v", err)
	}

	data, err := fetchFn()
	if err != nil {
		return "", err
	}

	var jsonStr string
	switch v := data.(type) {
	case string:
		jsonStr = v
	default:
		b, _ := json.Marshal(data)
		jsonStr = string(b)
	}

	if err := s.rdb.Set(ctx, key, jsonStr, ttl).Err(); err != nil {
		log.Printf("[Cache] set error: %v", err)
	}
	return jsonStr, nil
}
