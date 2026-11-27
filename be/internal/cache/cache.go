// Package cache bọc Redis. Mọi lỗi Redis đều được nuốt (chỉ log + metric):
// Redis chết thì app vẫn chạy bằng DB.
package cache

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/keyboard-shop/be/internal/metrics"
)

// Cache là interface để service test được với bản giả.
type Cache interface {
	// Get trả về (value, true) khi trúng cache.
	Get(ctx context.Context, key string) ([]byte, bool)
	Set(ctx context.Context, key string, val []byte)
	// Version trả về "thế hệ" hiện tại của một nhóm key; Bump làm mọi key cũ hết hiệu lực.
	Version(ctx context.Context, group string) string
	Bump(ctx context.Context, group string)
}

type Redis struct {
	client *redis.Client
	ttl    time.Duration
	log    *slog.Logger
}

func NewRedis(client *redis.Client, ttl time.Duration, log *slog.Logger) *Redis {
	return &Redis{client: client, ttl: ttl, log: log}
}

// Thao tác cache phải nhanh; nếu Redis treo thì bỏ qua thay vì làm chậm request.
const opTimeout = 200 * time.Millisecond

func (r *Redis) Get(ctx context.Context, key string) ([]byte, bool) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	b, err := r.client.Get(ctx, key).Bytes()
	switch {
	case err == nil:
		metrics.CacheRequests.WithLabelValues("hit").Inc()
		return b, true
	case errors.Is(err, redis.Nil):
		metrics.CacheRequests.WithLabelValues("miss").Inc()
	default:
		metrics.CacheRequests.WithLabelValues("error").Inc()
		r.log.WarnContext(ctx, "cache get failed", "key", key, "err", err)
	}
	return nil, false
}

func (r *Redis) Set(ctx context.Context, key string, val []byte) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	if err := r.client.Set(ctx, key, val, r.ttl).Err(); err != nil {
		r.log.WarnContext(ctx, "cache set failed", "key", key, "err", err)
	}
}

func (r *Redis) Version(ctx context.Context, group string) string {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	n, err := r.client.Get(ctx, group+":version").Int64()
	if err != nil && !errors.Is(err, redis.Nil) {
		return "" // Redis lỗi → caller sẽ bỏ qua cache
	}
	return strconv.FormatInt(n, 10)
}

func (r *Redis) Bump(ctx context.Context, group string) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	if err := r.client.Incr(ctx, group+":version").Err(); err != nil {
		r.log.WarnContext(ctx, "cache invalidate failed", "group", group, "err", err)
	}
}

// Ping dùng cho /ready (chỉ để báo degraded).
func (r *Redis) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}
