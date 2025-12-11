package redis

import (
	"context"
	"time"

	dlm "github.com/heytom-labs/heytom-dlm"
	"github.com/redis/go-redis/v9"
)

// RedisLocker 基于Redis实现的分布式锁
type RedisLocker struct {
	client *redis.Client
}

// NewRedisLocker 创建Redis分布式锁实例
func NewRedisLocker(client *redis.Client) *RedisLocker {
	return &RedisLocker{
		client: client,
	}
}

// Lock 获取锁
func (r *RedisLocker) Lock(ctx context.Context, key string, ttl time.Duration, waitTimeout time.Duration) (dlm.LockToken, error) {
	token := dlm.LockToken(generateToken())
	deadline := time.Now().Add(waitTimeout)

	for {
		// 尝试获取锁
		ok, err := r.client.SetNX(ctx, key, string(token), ttl).Result()
		if err != nil {
			return "", err
		}

		if ok {
			return token, nil
		}

		// 检查是否超时
		if time.Now().After(deadline) {
			return "", dlm.ErrLockFailed
		}

		// 等待一小段时间后重试
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(50 * time.Millisecond):
			continue
		}
	}
}

// Unlock 释放锁
func (r *RedisLocker) Unlock(ctx context.Context, key string, token dlm.LockToken) error {
	// 使用Lua脚本确保原子性：只有token匹配时才删除
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`

	result, err := r.client.Eval(ctx, script, []string{key}, string(token)).Result()
	if err != nil {
		return err
	}

	if result.(int64) == 0 {
		return dlm.ErrInvalidToken
	}

	return nil
}

// Refresh 刷新锁的过期时间
func (r *RedisLocker) Refresh(ctx context.Context, key string, token dlm.LockToken, ttl time.Duration) error {
	// 使用Lua脚本确保原子性：只有token匹配时才刷新
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("pexpire", KEYS[1], ARGV[2])
		else
			return 0
		end
	`

	result, err := r.client.Eval(ctx, script, []string{key}, string(token), ttl.Milliseconds()).Result()
	if err != nil {
		return err
	}

	if result.(int64) == 0 {
		return dlm.ErrInvalidToken
	}

	return nil
}

// IsLocked 检查锁是否被持有
func (r *RedisLocker) IsLocked(ctx context.Context, key string) (bool, error) {
	exists, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

// LockAndExecute 获取锁后自动执行回调函数，执行完成后自动释放锁
func (r *RedisLocker) LockAndExecute(ctx context.Context, key string, ttl time.Duration, waitTimeout time.Duration, callback func(ctx context.Context) error) error {
	// 获取锁
	token, err := r.Lock(ctx, key, ttl, waitTimeout)
	if err != nil {
		return err
	}

	// 确保释放锁
	defer func() {
		unlockCtx := context.Background()
		if err := r.Unlock(unlockCtx, key, token); err != nil {
			// 记录错误但不影响回调的返回值
		}
	}()

	// 执行回调
	return callback(ctx)
}
