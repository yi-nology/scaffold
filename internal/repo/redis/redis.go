// Package redis 封装 oekit/redisx（Close(ctx) 契约由 bootstrap 托管）。
package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/oekit/logx"
	"github.com/oekit/redisx"
	"github.com/redis/go-redis/v9"

	"scaffold/internal/conf"
)

var client *redisx.Client

// Init 连接并 Ping。
func Init(cfg *conf.RedisConfig) error {
	c, err := redisx.NewClientFromAddr(cfg.Addr(), cfg.Password, cfg.DB)
	if err != nil {
		return fmt.Errorf("failed to connect redis: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close(context.Background())
		return fmt.Errorf("failed to ping redis: %w", err)
	}
	client = c
	logx.Info("redis connected", "addr", cfg.Addr())
	return nil
}

// GetClient 返回 *redisx.Client；未初始化为 nil。
func GetClient() *redisx.Client { return client }

// Enabled 是否已连接。
func Enabled() bool { return client != nil }

// Close 关闭（bootstrap 已托管）。
func Close(ctx context.Context) error {
	if client != nil {
		return client.Close(ctx)
	}
	return nil
}

// IsNil 判断 go-redis 空值错误。
func IsNil(err error) bool {
	return err == redis.Nil
}

func Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return client.Set(ctx, key, value, expiration).Err()
}

func Get(ctx context.Context, key string) (string, error) {
	return client.Get(ctx, key).Result()
}

func Del(ctx context.Context, keys ...string) error {
	return client.Del(ctx, keys...).Err()
}

func Exists(ctx context.Context, keys ...string) (int64, error) {
	return client.Exists(ctx, keys...).Result()
}
